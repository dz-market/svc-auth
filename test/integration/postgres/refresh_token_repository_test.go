//go:build integration

package postgres_test

import (
	"os"
	"testing"
	"time"
	"uuid"

	"github.com/stretchr/testify/require"

	testpostgres "github.com/dz-market/platform/testkit/integration/postgres"

	"github.com/dz-market/svc-auth/internal/domain/session"
	"github.com/dz-market/svc-auth/internal/domain/user"
	"github.com/dz-market/svc-auth/internal/infrastructure/persistence/postgres"
)

func TestRefreshTokenRepository(t *testing.T) {
	pool := testpostgres.Start(
		t, testpostgres.Options{
			MigrationsDir: os.DirFS("../../../migrations"),
		},
	)
	users := postgres.NewUserRepository(pool)
	sessions := postgres.NewSessionRepository(pool)
	repo := postgres.NewRefreshTokenRepository(pool)
	createdAt := time.Date(2000, time.January, 1, 0, 0, 0, 0, time.UTC)

	owner := user.New(user.NewEmail("test@example.com"), "password-hash", createdAt)
	require.NoError(t, users.Create(t.Context(), owner))

	newSession := func(t *testing.T) session.Session {
		t.Helper()

		s := session.NewSession(owner.ID, time.Hour, createdAt)
		require.NoError(t, sessions.Create(t.Context(), s))

		return s
	}

	storeToken := func(t *testing.T, sessionID uuid.UUID) session.RefreshToken {
		t.Helper()

		hash := uuid.NewV4()
		token := session.NewRefreshToken(sessionID, hash[:], createdAt)
		require.NoError(t, repo.Create(t.Context(), token))

		return token
	}

	t.Run(
		"create and find by hash", func(t *testing.T) {
			s := newSession(t)
			want := storeToken(t, s.ID)

			got, err := repo.ByHash(t.Context(), want.Hash)
			require.NoError(t, err)
			require.Equal(t, want.ID, got.ID)
			require.Equal(t, want.SessionID, got.SessionID)
			require.Equal(t, want.Hash, got.Hash)
			require.WithinDuration(t, want.IssuedAt, got.IssuedAt, 0)
			require.Nil(t, got.UsedAt)
		},
	)

	t.Run(
		"refresh token not found by hash", func(t *testing.T) {
			missingHash := uuid.NewV4()

			_, err := repo.ByHash(t.Context(), missingHash[:])
			require.ErrorIs(t, err, session.ErrRefreshTokenNotFound)
		},
	)

	t.Run(
		"mark token is used", func(t *testing.T) {
			s := newSession(t)
			token := storeToken(t, s.ID)
			usedAt := createdAt.Add(time.Minute)

			updated, err := repo.MarkUsed(t.Context(), token.ID, usedAt)
			require.NoError(t, err)
			require.True(t, updated)

			got, err := repo.ByHash(t.Context(), token.Hash)
			require.NoError(t, err)
			require.NotNil(t, got.UsedAt)
			require.WithinDuration(t, usedAt, *got.UsedAt, 0)
		},
	)

	t.Run(
		"mark already used token", func(t *testing.T) {
			s := newSession(t)
			token := storeToken(t, s.ID)
			usedAt := createdAt.Add(time.Minute)

			updated, err := repo.MarkUsed(t.Context(), token.ID, usedAt)
			require.NoError(t, err)
			require.True(t, updated)

			updated, err = repo.MarkUsed(t.Context(), token.ID, usedAt.Add(time.Minute))
			require.NoError(t, err)
			require.False(t, updated)

			got, err := repo.ByHash(t.Context(), token.Hash)
			require.NoError(t, err)
			require.NotNil(t, got.UsedAt)
			require.WithinDuration(t, usedAt, *got.UsedAt, 0)
		},
	)

	t.Run(
		"mark token used by session ID", func(t *testing.T) {
			s := newSession(t)
			token := storeToken(t, s.ID)
			usedAt := createdAt.Add(time.Minute)

			require.NoError(t, repo.MarkUsedBySessionID(t.Context(), s.ID, usedAt))

			got, err := repo.ByHash(t.Context(), token.Hash)
			require.NoError(t, err)
			require.NotNil(t, got.UsedAt)
			require.WithinDuration(t, usedAt, *got.UsedAt, 0)
		},
	)
}
