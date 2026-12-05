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

func TestSessionRepository(t *testing.T) {
	pool := testpostgres.Start(
		t, testpostgres.Options{
			MigrationsDir: os.DirFS("../../../migrations"),
		},
	)
	users := postgres.NewUserRepository(pool)
	refreshTokens := postgres.NewRefreshTokenRepository(pool)
	repo := postgres.NewSessionRepository(pool)
	createdAt := time.Date(2000, time.January, 1, 0, 0, 0, 0, time.UTC)
	cutoff := createdAt.Add(48 * time.Hour)

	owner := user.New(user.NewEmail("test@example.com"), "password-hash", createdAt)
	require.NoError(t, users.Create(t.Context(), owner))

	truncateSessions := func(t *testing.T) {
		t.Helper()

		_, err := pool.Exec(t.Context(), "TRUNCATE sessions CASCADE")
		require.NoError(t, err)
	}

	storeSession := func(t *testing.T, expiresAt time.Time) session.Session {
		t.Helper()

		s := session.NewSession(owner.ID, expiresAt.Sub(createdAt), createdAt)
		require.NoError(t, repo.Create(t.Context(), s))

		return s
	}

	storeRefreshToken := func(t *testing.T, sessionID uuid.UUID) session.RefreshToken {
		t.Helper()

		hash := uuid.NewV4()
		token := session.NewRefreshToken(sessionID, hash[:], createdAt)
		require.NoError(t, refreshTokens.Create(t.Context(), token))

		return token
	}

	t.Run(
		"create and find by ID", func(t *testing.T) {
			want := session.NewSession(owner.ID, time.Hour, createdAt)
			require.NoError(t, repo.Create(t.Context(), want))

			got, err := repo.ByID(t.Context(), want.ID)
			require.NoError(t, err)
			require.Equal(t, want.ID, got.ID)
			require.Equal(t, want.UserID, got.UserID)
			require.WithinDuration(t, want.CreatedAt, got.CreatedAt, 0)
			require.WithinDuration(t, want.ExpiresAt, got.ExpiresAt, 0)
			require.Nil(t, got.RevokedAt)
		},
	)

	t.Run(
		"session not found by ID", func(t *testing.T) {
			_, err := repo.ByID(t.Context(), uuid.NewV4())
			require.ErrorIs(t, err, session.ErrSessionNotFound)
		},
	)

	t.Run(
		"revoke active session", func(t *testing.T) {
			s := session.NewSession(owner.ID, time.Hour, createdAt)
			require.NoError(t, repo.Create(t.Context(), s))

			revokedAt := createdAt.Add(10 * time.Minute)
			require.NoError(t, repo.Revoke(t.Context(), s.ID, revokedAt))

			got, err := repo.ByID(t.Context(), s.ID)
			require.NoError(t, err)
			require.NotNil(t, got.RevokedAt)
			require.WithinDuration(t, revokedAt, *got.RevokedAt, 0)
		},
	)

	t.Run(
		"revoke already revoked session", func(t *testing.T) {
			s := session.NewSession(owner.ID, time.Hour, createdAt)
			require.NoError(t, repo.Create(t.Context(), s))

			revokedAt := createdAt.Add(10 * time.Minute)
			require.NoError(t, repo.Revoke(t.Context(), s.ID, revokedAt))

			require.NoError(t, repo.Revoke(t.Context(), s.ID, revokedAt.Add(time.Minute)))

			got, err := repo.ByID(t.Context(), s.ID)
			require.NoError(t, err)
			require.NotNil(t, got.RevokedAt)
			require.WithinDuration(t, revokedAt, *got.RevokedAt, 0)
		},
	)

	t.Run(
		"delete expired and revoked sessions", func(t *testing.T) {
			truncateSessions(t)

			expired := storeSession(t, cutoff)
			token := storeRefreshToken(t, expired.ID)
			revoked := storeSession(t, cutoff.Add(time.Hour))
			require.NoError(t, repo.Revoke(t.Context(), revoked.ID, cutoff))

			for range 2 {
				deleted, err := repo.DeleteInactive(t.Context(), cutoff, 1)
				require.NoError(t, err)
				require.Equal(t, int64(1), deleted)
			}

			for _, id := range []uuid.UUID{expired.ID, revoked.ID} {
				_, err := repo.ByID(t.Context(), id)
				require.ErrorIs(t, err, session.ErrSessionNotFound)
			}

			_, err := refreshTokens.ByHash(t.Context(), token.Hash)
			require.ErrorIs(t, err, session.ErrRefreshTokenNotFound)
		},
	)

	t.Run(
		"keep sessions that expire or are revoked after cutoff", func(t *testing.T) {
			truncateSessions(t)

			recentlyExpired := storeSession(t, cutoff.Add(time.Hour))
			recentlyRevoked := storeSession(t, cutoff.Add(time.Hour))
			require.NoError(t, repo.Revoke(t.Context(), recentlyRevoked.ID, cutoff.Add(time.Hour)))

			deleted, err := repo.DeleteInactive(t.Context(), cutoff, 100)
			require.NoError(t, err)
			require.Zero(t, deleted)

			for _, id := range []uuid.UUID{recentlyExpired.ID, recentlyRevoked.ID} {
				_, err := repo.ByID(t.Context(), id)
				require.NoError(t, err)
			}
		},
	)
}
