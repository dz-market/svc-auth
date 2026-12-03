package postgres

import (
	"context"
	"errors"
	"fmt"

	trmpgx "github.com/avito-tech/go-transaction-manager/drivers/pgxv5/v2"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	ppostgres "github.com/dz-market/platform/database/postgres"

	"github.com/dz-market/svc-auth/internal/domain/user"
)

type UserRepository struct {
	pool *pgxpool.Pool
}

func NewUserRepository(pool *pgxpool.Pool) *UserRepository {
	return &UserRepository{
		pool: pool,
	}
}

func (r *UserRepository) Create(ctx context.Context, u user.User) error {
	db := trmpgx.DefaultCtxGetter.DefaultTrOrDB(ctx, r.pool)

	const query = `
		INSERT INTO users (id, email, password_hash, created_at)
		VALUES ($1, $2, $3, $4)
	`

	if _, err := db.Exec(ctx, query, u.ID, u.Email, u.PasswordHash, u.CreatedAt); err != nil {
		if ppostgres.IsUniqueViolation(err, "") {
			return fmt.Errorf("create user: %w", user.ErrEmailTaken)
		}

		return fmt.Errorf("create user: %w", err)
	}

	return nil
}

func (r *UserRepository) ByEmail(ctx context.Context, email user.Email) (user.User, error) {
	db := trmpgx.DefaultCtxGetter.DefaultTrOrDB(ctx, r.pool)

	const query = `
		SELECT id, email, password_hash, created_at, updated_at
		FROM users
		WHERE email = $1
	`

	var u user.User

	err := db.
		QueryRow(ctx, query, email.String()).
		Scan(&u.ID, &u.Email, &u.PasswordHash, &u.CreatedAt, &u.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return user.User{}, user.ErrNotFound
		}

		return user.User{}, fmt.Errorf("get user by email: %w", err)
	}

	return u, nil
}
