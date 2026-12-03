package auth_test

import (
	"context"
	"testing"
	"testing/synctest"
	"uuid"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/dz-market/svc-auth/internal/application/auth"
	"github.com/dz-market/svc-auth/internal/domain/session"
)

const oldRefreshValue = "old-refresh-token"

//nolint:gochecknoglobals // test fixtures
var (
	oldRefreshFingerprint = []byte("old-refresh-fingerprint")

	storedRefreshToken = session.RefreshToken{
		ID:        uuid.NewV7(),
		SessionID: storedSession.ID,
		Hash:      oldRefreshFingerprint,
		IssuedAt:  fixedNow,
	}
)

func TestService_Refresh(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		setup   func(s testService)
		want    auth.RefreshOutput
		wantErr error
	}{
		{
			name: "success",
			setup: func(s testService) {
				expectFingerprint(s)
				expectRefreshTokenFound(s)
				expectSessionFound(s)
				expectTokensIssued(s)
				expectTransaction(s)
				expectTokenMarkedUsed(s)
				expectRefreshPersistence(s)
			},
			want: auth.RefreshOutput{
				Access: auth.Token{
					Value:     accessValue,
					ExpiresAt: fixedNow.Add(accessTTL),
				},
				Refresh: auth.Token{
					Value:     refreshValue,
					ExpiresAt: storedSession.ExpiresAt,
				},
			},
		},
		{
			name: "refresh token not found",
			setup: func(s testService) {
				expectFingerprint(s)

				s.refreshTokens.EXPECT().
					ByHash(mock.Anything, oldRefreshFingerprint).
					Return(session.RefreshToken{}, session.ErrRefreshTokenNotFound)
			},
			wantErr: session.ErrInvalidRefreshToken,
		},
		{
			name: "find refresh token error",
			setup: func(s testService) {
				expectFingerprint(s)

				s.refreshTokens.EXPECT().
					ByHash(mock.Anything, oldRefreshFingerprint).
					Return(session.RefreshToken{}, errFailed)
			},
			wantErr: errFailed,
		},
		{
			name: "transaction error",
			setup: func(s testService) {
				expectFingerprint(s)
				expectRefreshTokenFound(s)

				s.txManager.EXPECT().
					Do(mock.Anything, mock.Anything).
					Return(errFailed)
			},
			wantErr: errFailed,
		},
		{
			name: "session not found",
			setup: func(s testService) {
				expectFingerprint(s)
				expectRefreshTokenFound(s)
				expectTransaction(s)

				s.sessions.EXPECT().
					ByID(mock.Anything, storedSession.ID).
					Return(session.Session{}, session.ErrSessionNotFound)
			},
			wantErr: session.ErrInvalidRefreshToken,
		},
		{
			name: "find session error",
			setup: func(s testService) {
				expectFingerprint(s)
				expectRefreshTokenFound(s)
				expectTransaction(s)

				s.sessions.EXPECT().
					ByID(mock.Anything, storedSession.ID).
					Return(session.Session{}, errFailed)
			},
			wantErr: errFailed,
		},
		{
			name: "session revoked",
			setup: func(s testService) {
				expectFingerprint(s)
				expectRefreshTokenFound(s)
				expectTransaction(s)

				revokedAt := fixedNow

				revoked := storedSession
				revoked.RevokedAt = &revokedAt

				s.sessions.EXPECT().
					ByID(mock.Anything, storedSession.ID).
					Return(revoked, nil)
			},
			wantErr: session.ErrInvalidRefreshToken,
		},
		{
			name: "session expired",
			setup: func(s testService) {
				expectFingerprint(s)
				expectRefreshTokenFound(s)
				expectTransaction(s)

				expired := storedSession
				expired.ExpiresAt = fixedNow

				s.sessions.EXPECT().
					ByID(mock.Anything, storedSession.ID).
					Return(expired, nil)
			},
			wantErr: session.ErrInvalidRefreshToken,
		},
		{
			name: "mark refresh token used error",
			setup: func(s testService) {
				expectFingerprint(s)
				expectRefreshTokenFound(s)
				expectTransaction(s)
				expectSessionFound(s)

				s.refreshTokens.EXPECT().
					MarkUsed(mock.Anything, storedRefreshToken.ID, fixedNow).
					Return(false, errFailed)
			},
			wantErr: errFailed,
		},
		{
			name: "refresh token already used",
			setup: func(s testService) {
				expectFingerprint(s)
				expectRefreshTokenFound(s)
				expectTransaction(s)
				expectSessionFound(s)

				s.refreshTokens.EXPECT().
					MarkUsed(mock.Anything, storedRefreshToken.ID, fixedNow).
					Return(false, nil)
			},
			wantErr: session.ErrInvalidRefreshToken,
		},
		{
			name: "issue access token error",
			setup: func(s testService) {
				expectFingerprint(s)
				expectRefreshTokenFound(s)
				expectTransaction(s)
				expectSessionFound(s)
				expectTokenMarkedUsed(s)

				s.signer.EXPECT().
					Sign(mock.Anything, mock.Anything, mock.Anything, mock.Anything).
					Return("", errFailed)
			},
			wantErr: errFailed,
		},
		{
			name: "generate refresh token error",
			setup: func(s testService) {
				expectFingerprint(s)
				expectRefreshTokenFound(s)
				expectTransaction(s)
				expectSessionFound(s)
				expectTokenMarkedUsed(s)
				expectAccessTokenSigned(s)

				s.generator.EXPECT().
					Generate().
					Return("", nil, errFailed)
			},
			wantErr: errFailed,
		},
		{
			name: "create refresh token error",
			setup: func(s testService) {
				expectFingerprint(s)
				expectRefreshTokenFound(s)
				expectTransaction(s)
				expectSessionFound(s)
				expectTokenMarkedUsed(s)
				expectTokensIssued(s)

				s.refreshTokens.EXPECT().
					Create(mock.Anything, mock.Anything).
					Return(errFailed)
			},
			wantErr: errFailed,
		},
	}

	for _, tt := range tests {
		t.Run(
			tt.name, func(t *testing.T) {
				t.Parallel()

				synctest.Test(
					t, func(t *testing.T) {
						ts := newTestService(t)

						tt.setup(ts)

						out, err := ts.service.Refresh(
							t.Context(), auth.RefreshInput{
								RefreshToken: oldRefreshValue,
							},
						)

						if tt.wantErr != nil {
							require.ErrorIs(t, err, tt.wantErr)
							assert.Zero(t, out)

							return
						}

						require.NoError(t, err)
						assert.Equal(t, tt.want, out)
					},
				)
			},
		)
	}
}

func expectFingerprint(s testService) {
	s.generator.EXPECT().
		Fingerprint(oldRefreshValue).
		Return(oldRefreshFingerprint)
}

func expectRefreshTokenFound(s testService) {
	s.refreshTokens.EXPECT().
		ByHash(mock.Anything, oldRefreshFingerprint).
		Return(storedRefreshToken, nil)
}

func expectTokenMarkedUsed(s testService) {
	s.refreshTokens.EXPECT().
		MarkUsed(mock.Anything, storedRefreshToken.ID, fixedNow).
		Return(true, nil)
}

func expectRefreshPersistence(s testService) {
	s.t.Helper()

	s.refreshTokens.EXPECT().
		Create(mock.Anything, mock.Anything).
		RunAndReturn(
			func(_ context.Context, rt session.RefreshToken) error {
				assert.Equal(s.t, storedSession.ID, rt.SessionID)
				assert.Equal(s.t, refreshFingerprint, rt.Hash)
				assert.Equal(s.t, fixedNow, rt.IssuedAt)

				return nil
			},
		)
}
