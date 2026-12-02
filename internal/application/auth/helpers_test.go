package auth_test

import (
	"context"
	"errors"
	"log/slog"
	"testing"
	"time"
	"uuid"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/dz-market/svc-auth/internal/application/auth"
	"github.com/dz-market/svc-auth/internal/application/auth/mocks"
	"github.com/dz-market/svc-auth/internal/domain/session"
	"github.com/dz-market/svc-auth/internal/domain/user"
)

const (
	email        = "user@example.com"
	password     = "password"
	passwordHash = "password-hash"
	accessValue  = "access-token"
	refreshValue = "refresh-token"

	accessTTL  = 15 * time.Minute
	sessionTTL = 720 * time.Hour
)

//nolint:gochecknoglobals // test fixtures
var (
	fixedNow           = time.Date(2000, time.January, 1, 0, 0, 0, 0, time.UTC)
	refreshFingerprint = []byte("refresh-fingerprint")

	storedUser = user.User{
		ID:           uuid.NewV7(),
		Email:        email,
		PasswordHash: passwordHash,
		CreatedAt:    fixedNow,
	}

	storedSession = session.Session{
		ID:        uuid.NewV7(),
		UserID:    storedUser.ID,
		CreatedAt: fixedNow,
		ExpiresAt: fixedNow.Add(sessionTTL),
	}
)

var errFailed = errors.New("failed")

type testService struct {
	t *testing.T

	service       *auth.Service
	users         *mocks.MockUserRepository
	refreshTokens *mocks.MockRefreshTokenRepository
	sessions      *mocks.MockSessionRepository
	outbox        *mocks.MockOutboxRepository
	hasher        *mocks.MockPasswordHasher
	issuer        *mocks.MockAccessTokenIssuer
	generator     *mocks.MockRefreshTokenGenerator
	tx            *mocks.MockTransactor
}

func newTestService(t *testing.T) testService {
	t.Helper()

	s := testService{
		t:             t,
		users:         mocks.NewMockUserRepository(t),
		refreshTokens: mocks.NewMockRefreshTokenRepository(t),
		sessions:      mocks.NewMockSessionRepository(t),
		outbox:        mocks.NewMockOutboxRepository(t),
		hasher:        mocks.NewMockPasswordHasher(t),
		issuer:        mocks.NewMockAccessTokenIssuer(t),
		generator:     mocks.NewMockRefreshTokenGenerator(t),
		tx:            mocks.NewMockTransactor(t),
	}

	s.service = auth.New(
		auth.Options{
			Tx:                    s.tx,
			Users:                 s.users,
			Sessions:              s.sessions,
			RefreshTokens:         s.refreshTokens,
			Outbox:                s.outbox,
			PasswordHasher:        s.hasher,
			AccessTokenIssuer:     s.issuer,
			RefreshTokenGenerator: s.generator,
			AccessTokenTTL:        accessTTL,
			SessionTTL:            sessionTTL,
			Log:                   slog.New(slog.DiscardHandler),
		},
	)

	return s
}

func expectAccessIssue(s testService) {
	s.t.Helper()

	s.issuer.EXPECT().
		Issue(mock.Anything, mock.Anything, mock.Anything, mock.Anything).
		RunAndReturn(
			func(userID, sessionID uuid.UUID, issuedAt, expiresAt time.Time) (string, error) {
				assert.NotEqual(s.t, uuid.Nil(), userID)
				assert.NotEqual(s.t, uuid.Nil(), sessionID)
				assert.Equal(s.t, fixedNow, issuedAt)
				assert.Equal(s.t, fixedNow.Add(accessTTL), expiresAt)

				return accessValue, nil
			},
		)
}

func expectRefreshGenerate(s testService) {
	s.generator.EXPECT().
		Generate().
		Return(refreshValue, refreshFingerprint, nil)
}

func expectTokensIssued(s testService) {
	s.t.Helper()

	expectAccessIssue(s)
	expectRefreshGenerate(s)
}

func expectSessionFound(s testService) {
	s.sessions.EXPECT().
		ByID(mock.Anything, storedSession.ID).
		Return(storedSession, nil)
}

func expectTransaction(s testService) {
	s.t.Helper()

	s.tx.EXPECT().
		Do(mock.Anything, mock.Anything).
		RunAndReturn(
			func(ctx context.Context, fn func(context.Context) error) error {
				return fn(ctx)
			},
		)
}
