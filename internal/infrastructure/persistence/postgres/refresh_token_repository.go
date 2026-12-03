package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"
	"uuid"

	trmpgx "github.com/avito-tech/go-transaction-manager/drivers/pgxv5/v2"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/dz-market/svc-auth/internal/domain/session"
)

type RefreshTokenRepository struct {
	pool *pgxpool.Pool
}

func NewRefreshTokenRepository(pool *pgxpool.Pool) *RefreshTokenRepository {
	return &RefreshTokenRepository{
		pool: pool,
	}
}

func (r *RefreshTokenRepository) Create(ctx context.Context, t session.RefreshToken) error {
	db := trmpgx.DefaultCtxGetter.DefaultTrOrDB(ctx, r.pool)

	const query = `
		INSERT INTO refresh_tokens (id, session_id, token_hash, issued_at)
		VALUES ($1, $2, $3, $4)
	`

	if _, err := db.Exec(ctx, query, t.ID, t.SessionID, t.Hash, t.IssuedAt); err != nil {
		return fmt.Errorf("create refresh token: %w", err)
	}

	return nil
}

func (r *RefreshTokenRepository) ByHash(ctx context.Context, hash []byte) (session.RefreshToken, error) {
	db := trmpgx.DefaultCtxGetter.DefaultTrOrDB(ctx, r.pool)

	const query = `
		SELECT id, session_id, token_hash, issued_at, used_at
		FROM refresh_tokens
		WHERE token_hash = $1
	`

	var rt session.RefreshToken

	err := db.
		QueryRow(ctx, query, hash).
		Scan(&rt.ID, &rt.SessionID, &rt.Hash, &rt.IssuedAt, &rt.UsedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return session.RefreshToken{}, session.ErrRefreshTokenNotFound
		}

		return session.RefreshToken{}, fmt.Errorf("get refresh token by hash: %w", err)
	}

	return rt, nil
}

func (r *RefreshTokenRepository) MarkUsed(ctx context.Context, id uuid.UUID, usedAt time.Time) (bool, error) {
	db := trmpgx.DefaultCtxGetter.DefaultTrOrDB(ctx, r.pool)

	const query = `
		UPDATE refresh_tokens
		SET used_at = $1
		WHERE id = $2 AND used_at IS NULL
	`

	tag, err := db.Exec(ctx, query, usedAt, id)
	if err != nil {
		return false, fmt.Errorf("mark refresh token used: %w", err)
	}

	return tag.RowsAffected() > 0, nil
}

func (r *RefreshTokenRepository) MarkUsedBySessionID(ctx context.Context, sessionID uuid.UUID, usedAt time.Time) error {
	db := trmpgx.DefaultCtxGetter.DefaultTrOrDB(ctx, r.pool)

	const query = `
		UPDATE refresh_tokens
		SET used_at = $1
		WHERE session_id = $2 AND used_at IS NULL
	`

	if _, err := db.Exec(ctx, query, usedAt, sessionID); err != nil {
		return fmt.Errorf("mark refresh tokens used by session id: %w", err)
	}

	return nil
}
