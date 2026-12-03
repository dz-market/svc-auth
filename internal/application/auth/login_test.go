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
	"github.com/dz-market/svc-auth/internal/domain/user"
)

func TestService_Login(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		setup   func(s testService)
		want    auth.LoginOutput
		wantErr error
	}{
		{
			name: "success",
			setup: func(s testService) {
				expectUserFound(s)
				expectPasswordMatch(s)
				expectAccessTokenSigned(s)
				expectRefreshGenerate(s)
				expectTransaction(s)
				expectLoginPersistence(s)
			},
			want: auth.LoginOutput{
				Access: auth.Token{
					Value:     accessValue,
					ExpiresAt: fixedNow.Add(accessTTL),
				},
				Refresh: auth.Token{
					Value:     refreshValue,
					ExpiresAt: fixedNow.Add(sessionTTL),
				},
			},
		},
		{
			name: "user not found",
			setup: func(s testService) {
				s.users.EXPECT().
					ByEmail(mock.Anything, user.NewEmail(email)).
					Return(user.User{}, user.ErrNotFound)
			},
			wantErr: user.ErrInvalidCredentials,
		},
		{
			name: "find user error",
			setup: func(s testService) {
				s.users.EXPECT().
					ByEmail(mock.Anything, user.NewEmail(email)).
					Return(user.User{}, errFailed)
			},
			wantErr: errFailed,
		},
		{
			name: "wrong password",
			setup: func(s testService) {
				expectUserFound(s)

				s.hasher.EXPECT().
					Verify(mock.Anything, password, passwordHash).
					Return(false, nil)
			},
			wantErr: user.ErrInvalidCredentials,
		},
		{
			name: "verify password error",
			setup: func(s testService) {
				expectUserFound(s)

				s.hasher.EXPECT().
					Verify(mock.Anything, password, passwordHash).
					Return(false, errFailed)
			},
			wantErr: errFailed,
		},
		{
			name: "issue access token error",
			setup: func(s testService) {
				expectUserFound(s)
				expectPasswordMatch(s)

				s.signer.EXPECT().
					Sign(mock.Anything, mock.Anything, mock.Anything, mock.Anything).
					Return("", errFailed)
			},
			wantErr: errFailed,
		},
		{
			name: "generate refresh token error",
			setup: func(s testService) {
				expectUserFound(s)
				expectPasswordMatch(s)
				expectAccessTokenSigned(s)

				s.generator.EXPECT().
					Generate().
					Return("", nil, errFailed)
			},
			wantErr: errFailed,
		},
		{
			name: "transaction error",
			setup: func(s testService) {
				expectUserFound(s)
				expectPasswordMatch(s)
				expectAccessTokenSigned(s)
				expectRefreshGenerate(s)

				s.txManager.EXPECT().
					Do(mock.Anything, mock.Anything).
					Return(errFailed)
			},
			wantErr: errFailed,
		},
		{
			name: "create session error",
			setup: func(s testService) {
				expectUserFound(s)
				expectPasswordMatch(s)
				expectAccessTokenSigned(s)
				expectRefreshGenerate(s)
				expectTransaction(s)

				s.sessions.EXPECT().
					Create(mock.Anything, mock.Anything).
					Return(errFailed)
			},
			wantErr: errFailed,
		},
		{
			name: "create refresh token error",
			setup: func(s testService) {
				expectUserFound(s)
				expectPasswordMatch(s)
				expectAccessTokenSigned(s)
				expectRefreshGenerate(s)
				expectTransaction(s)

				s.sessions.EXPECT().
					Create(mock.Anything, mock.Anything).
					Return(nil)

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

						out, err := ts.service.Login(
							t.Context(), auth.LoginInput{
								Email:    email,
								Password: password,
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

func expectUserFound(s testService) {
	s.users.EXPECT().
		ByEmail(mock.Anything, user.NewEmail(email)).
		Return(storedUser, nil)
}

func expectPasswordMatch(s testService) {
	s.hasher.EXPECT().
		Verify(mock.Anything, password, passwordHash).
		Return(true, nil)
}

func expectLoginPersistence(s testService) {
	s.t.Helper()

	var sessionID uuid.UUID

	s.sessions.EXPECT().
		Create(mock.Anything, mock.Anything).
		RunAndReturn(
			func(_ context.Context, sess session.Session) error {
				sessionID = sess.ID

				assert.Equal(s.t, storedUser.ID, sess.UserID)
				assert.Equal(s.t, fixedNow, sess.CreatedAt)
				assert.Equal(s.t, fixedNow.Add(sessionTTL), sess.ExpiresAt)

				return nil
			},
		)

	s.refreshTokens.EXPECT().
		Create(mock.Anything, mock.Anything).
		RunAndReturn(
			func(_ context.Context, rt session.RefreshToken) error {
				assert.Equal(s.t, sessionID, rt.SessionID)
				assert.Equal(s.t, refreshFingerprint, rt.Hash)
				assert.Equal(s.t, fixedNow, rt.IssuedAt)

				return nil
			},
		)
}
