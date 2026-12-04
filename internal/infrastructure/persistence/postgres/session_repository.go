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

type SessionRepository struct {
	pool *pgxpool.Pool
}

func NewSessionRepository(pool *pgxpool.Pool) *SessionRepository {
	return &SessionRepository{
		pool: pool,
	}
}

func (r *SessionRepository) Create(ctx context.Context, s session.Session) error {
	db := trmpgx.DefaultCtxGetter.DefaultTrOrDB(ctx, r.pool)

	const query = `
		INSERT INTO sessions (id, user_id, created_at, expires_at)
		VALUES ($1, $2, $3, $4)
	`

	if _, err := db.Exec(ctx, query, s.ID, s.UserID, s.CreatedAt, s.ExpiresAt); err != nil {
		return fmt.Errorf("create session: %w", err)
	}

	return nil
}

func (r *SessionRepository) ByID(ctx context.Context, id uuid.UUID) (session.Session, error) {
	db := trmpgx.DefaultCtxGetter.DefaultTrOrDB(ctx, r.pool)

	const query = `
		SELECT id, user_id, created_at, expires_at, revoked_at
		FROM sessions
		WHERE id = $1
		FOR UPDATE
	`

	var s session.Session

	err := db.
		QueryRow(ctx, query, id).
		Scan(&s.ID, &s.UserID, &s.CreatedAt, &s.ExpiresAt, &s.RevokedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return session.Session{}, session.ErrSessionNotFound
		}

		return session.Session{}, fmt.Errorf("get session by id: %w", err)
	}

	return s, nil
}

func (r *SessionRepository) Revoke(ctx context.Context, id uuid.UUID, revokedAt time.Time) error {
	db := trmpgx.DefaultCtxGetter.DefaultTrOrDB(ctx, r.pool)

	const query = `
		UPDATE sessions
		SET revoked_at = $1
		WHERE id = $2 AND revoked_at IS NULL
	`

	if _, err := db.Exec(ctx, query, revokedAt, id); err != nil {
		return fmt.Errorf("revoke session: %w", err)
	}

	return nil
}

func (r *SessionRepository) DeleteInactive(ctx context.Context, cutoff time.Time, limit int) (int64, error) {
	db := trmpgx.DefaultCtxGetter.DefaultTrOrDB(ctx, r.pool)

	const query = `
		WITH batch AS (
            SELECT id
            FROM sessions
            WHERE expires_at <= $1 OR revoked_at <= $1
            ORDER BY id
            LIMIT $2
            FOR UPDATE SKIP LOCKED
		)
		DELETE FROM sessions AS s
		USING batch
		WHERE s.id = batch.id
	`

	tag, err := db.Exec(ctx, query, cutoff, limit)
	if err != nil {
		return 0, fmt.Errorf("delete inactive sessions: %w", err)
	}

	return tag.RowsAffected(), nil
}
