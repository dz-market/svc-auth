//go:build integration

package postgres_test

import (
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	testpostgres "github.com/dz-market/platform/testkit/integration/postgres"

	"github.com/dz-market/svc-auth/internal/domain/user"
	"github.com/dz-market/svc-auth/internal/infrastructure/persistence/postgres"
)

func TestUserRepository(t *testing.T) {
	pool := testpostgres.Start(
		t, testpostgres.Options{
			MigrationsDir: os.DirFS("../../../migrations"),
		},
	)
	repo := postgres.NewUserRepository(pool)
	createdAt := time.Date(2000, time.January, 1, 0, 0, 0, 0, time.UTC)

	t.Run(
		"Create", func(t *testing.T) {
			t.Run(
				"duplicate email", func(t *testing.T) {
					email := user.NewEmail("duplicate@example.com")
					first := user.New(email, "first-hash", createdAt)
					second := user.New(email, "second-hash", createdAt)

					require.NoError(t, repo.Create(t.Context(), first))
					require.ErrorIs(t, repo.Create(t.Context(), second), user.ErrEmailTaken)
				},
			)
		},
	)

	t.Run(
		"ByEmail", func(t *testing.T) {
			t.Run(
				"found", func(t *testing.T) {
					want := user.New(user.NewEmail("test@example.com"), "password-hash", createdAt)
					require.NoError(t, repo.Create(t.Context(), want))

					got, err := repo.ByEmail(t.Context(), want.Email)
					require.NoError(t, err)
					require.Equal(t, want.ID, got.ID)
					require.Equal(t, want.Email, got.Email)
					require.Equal(t, want.PasswordHash, got.PasswordHash)
					require.Equal(t, want.CreatedAt, got.CreatedAt.UTC())
					require.Nil(t, got.UpdatedAt)
				},
			)

			t.Run(
				"not found", func(t *testing.T) {
					_, err := repo.ByEmail(t.Context(), user.NewEmail("unknown@example.com"))
					require.ErrorIs(t, err, user.ErrNotFound)
				},
			)
		},
	)
}
