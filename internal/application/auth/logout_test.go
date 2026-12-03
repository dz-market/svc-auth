package auth_test

import (
	"testing"
	"testing/synctest"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/dz-market/svc-auth/internal/application/auth"
	"github.com/dz-market/svc-auth/internal/domain/session"
)

func TestService_Logout(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		setup   func(s testService)
		wantErr error
	}{
		{
			name: "success",
			setup: func(s testService) {
				expectTransaction(s)
				expectSessionFound(s)
				expectSessionRevoked(s)
				expectSessionTokensMarkedUsed(s)
			},
		},
		{
			name: "transaction error",
			setup: func(s testService) {
				s.txManager.EXPECT().
					Do(mock.Anything, mock.Anything).
					Return(errFailed)
			},
			wantErr: errFailed,
		},
		{
			name: "find session error",
			setup: func(s testService) {
				expectTransaction(s)

				s.sessions.EXPECT().
					ByID(mock.Anything, storedSession.ID).
					Return(session.Session{}, errFailed)
			},
			wantErr: errFailed,
		},
		{
			name: "revoke session error",
			setup: func(s testService) {
				expectTransaction(s)
				expectSessionFound(s)

				s.sessions.EXPECT().
					Revoke(mock.Anything, storedSession.ID, fixedNow).
					Return(errFailed)
			},
			wantErr: errFailed,
		},
		{
			name: "mark session refresh tokens used error",
			setup: func(s testService) {
				expectTransaction(s)
				expectSessionFound(s)
				expectSessionRevoked(s)

				s.refreshTokens.EXPECT().
					MarkUsedBySessionID(mock.Anything, storedSession.ID, fixedNow).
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

						err := ts.service.Logout(
							t.Context(), auth.LogoutInput{
								SessionID: storedSession.ID,
							},
						)

						if tt.wantErr != nil {
							require.ErrorIs(t, err, tt.wantErr)

							return
						}

						require.NoError(t, err)
					},
				)
			},
		)
	}
}

func expectSessionRevoked(s testService) {
	s.sessions.EXPECT().
		Revoke(mock.Anything, storedSession.ID, fixedNow).
		Return(nil)
}

func expectSessionTokensMarkedUsed(s testService) {
	s.refreshTokens.EXPECT().
		MarkUsedBySessionID(mock.Anything, storedSession.ID, fixedNow).
		Return(nil)
}
