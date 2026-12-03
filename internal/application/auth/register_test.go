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

func TestService_Register(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		setup   func(s testService)
		want    auth.RegisterOutput
		wantErr error
	}{
		{
			name: "success",
			setup: func(s testService) {
				expectPasswordHash(s)
				expectTokensIssued(s)
				expectTransaction(s)
				expectPersistence(s)
			},
			want: auth.RegisterOutput{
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
			name: "hash password error",
			setup: func(s testService) {
				s.hasher.EXPECT().
					Hash(mock.Anything, password).
					Return("", errFailed)
			},
			wantErr: errFailed,
		},
		{
			name: "issue access token error",
			setup: func(s testService) {
				expectPasswordHash(s)

				s.signer.EXPECT().
					Sign(mock.Anything, mock.Anything, mock.Anything, mock.Anything).
					Return("", errFailed)
			},
			wantErr: errFailed,
		},
		{
			name: "generate refresh token error",
			setup: func(s testService) {
				expectPasswordHash(s)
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
				expectPasswordHash(s)
				expectTokensIssued(s)

				s.txManager.EXPECT().
					Do(mock.Anything, mock.Anything).
					Return(errFailed)
			},
			wantErr: errFailed,
		},
		{
			name: "create user error",
			setup: func(s testService) {
				expectPasswordHash(s)
				expectTokensIssued(s)
				expectTransaction(s)

				s.users.EXPECT().
					Create(mock.Anything, mock.Anything).
					Return(errFailed)
			},
			wantErr: errFailed,
		},
		{
			name: "create session error",
			setup: func(s testService) {
				expectPasswordHash(s)
				expectTokensIssued(s)
				expectTransaction(s)

				s.users.EXPECT().
					Create(mock.Anything, mock.Anything).
					Return(nil)

				s.sessions.EXPECT().
					Create(mock.Anything, mock.Anything).
					Return(errFailed)
			},
			wantErr: errFailed,
		},
		{
			name: "create refresh token error",
			setup: func(s testService) {
				expectPasswordHash(s)
				expectTokensIssued(s)
				expectTransaction(s)

				s.users.EXPECT().
					Create(mock.Anything, mock.Anything).
					Return(nil)

				s.sessions.EXPECT().
					Create(mock.Anything, mock.Anything).
					Return(nil)

				s.refreshTokens.EXPECT().
					Create(mock.Anything, mock.Anything).
					Return(errFailed)
			},
			wantErr: errFailed,
		},
		{
			name: "add outbox event error",
			setup: func(s testService) {
				expectPasswordHash(s)
				expectTokensIssued(s)
				expectTransaction(s)

				s.users.EXPECT().
					Create(mock.Anything, mock.Anything).
					Return(nil)

				s.sessions.EXPECT().
					Create(mock.Anything, mock.Anything).
					Return(nil)

				s.refreshTokens.EXPECT().
					Create(mock.Anything, mock.Anything).
					Return(nil)

				s.outbox.EXPECT().
					AddUserRegistered(mock.Anything, mock.Anything).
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

						out, err := ts.service.Register(
							t.Context(), auth.RegisterInput{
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

func expectPasswordHash(s testService) {
	s.hasher.EXPECT().
		Hash(mock.Anything, password).
		Return(passwordHash, nil)
}

func expectPersistence(s testService) {
	s.t.Helper()

	var (
		userID    uuid.UUID
		sessionID uuid.UUID
	)

	s.users.EXPECT().
		Create(mock.Anything, mock.Anything).
		RunAndReturn(
			func(_ context.Context, u user.User) error {
				userID = u.ID

				assert.Equal(s.t, email, u.Email.String())
				assert.Equal(s.t, passwordHash, u.PasswordHash)
				assert.Equal(s.t, fixedNow, u.CreatedAt)

				return nil
			},
		)

	s.sessions.EXPECT().
		Create(mock.Anything, mock.Anything).
		RunAndReturn(
			func(_ context.Context, sess session.Session) error {
				sessionID = sess.ID

				assert.Equal(s.t, userID, sess.UserID)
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

	s.outbox.EXPECT().
		AddUserRegistered(mock.Anything, mock.Anything).
		RunAndReturn(
			func(_ context.Context, e user.Registered) error {
				assert.Equal(s.t, userID, e.UserID)
				assert.Equal(s.t, fixedNow, e.RegisteredAt)

				return nil
			},
		)
}
