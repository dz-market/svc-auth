package auth

import (
	"context"
	"time"
	"uuid"

	"github.com/dz-market/svc-auth/internal/domain/session"
	"github.com/dz-market/svc-auth/internal/domain/user"
)

type UserRepository interface {
	Create(ctx context.Context, u user.User) error
	ByEmail(ctx context.Context, email user.Email) (user.User, error)
}

type RefreshTokenRepository interface {
	Create(ctx context.Context, t session.RefreshToken) error
	ByHash(ctx context.Context, hash []byte) (session.RefreshToken, error)
	MarkUsed(ctx context.Context, id uuid.UUID, usedAt time.Time) (bool, error)
	MarkUsedBySessionID(ctx context.Context, sessionID uuid.UUID, usedAt time.Time) error
}

type SessionRepository interface {
	Create(ctx context.Context, s session.Session) error
	ByID(ctx context.Context, id uuid.UUID) (session.Session, error)
	Revoke(ctx context.Context, id uuid.UUID, revokedAt time.Time) error
}

type OutboxRepository interface {
	AddUserRegistered(ctx context.Context, e user.Registered) error
}

type PasswordHasher interface {
	Hash(ctx context.Context, password string) (string, error)
	Verify(ctx context.Context, password, passwordHash string) (bool, error)
}

type JWTSigner interface {
	Sign(userID, sessionID uuid.UUID, issuedAt, expiresAt time.Time) (string, error)
}

type OpaqueGenerator interface {
	Generate() (string, []byte, error)
	Fingerprint(value string) []byte
}

//mockery:generate: false
type TransactionManager interface {
	Do(ctx context.Context, fn func(ctx context.Context) error) error
}
