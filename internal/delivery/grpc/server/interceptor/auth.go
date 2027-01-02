package interceptor

import (
	"context"
	"errors"
	"log/slog"
	"uuid"

	"github.com/grpc-ecosystem/go-grpc-middleware/v2/interceptors/auth"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/dz-market/platform/logctx"
	pjwt "github.com/dz-market/platform/security/jwt"

	"github.com/dz-market/svc-auth/internal/delivery/grpc/identity"
)

const schemeBearer = "bearer"

var (
	errInvalidAccessToken = status.Error(codes.Unauthenticated, "invalid access token")
	errServiceUnavailable = status.Error(codes.Unavailable, "service unavailable")
)

type TokenVerifier interface {
	Verify(ctx context.Context, token string) (pjwt.Claims, error)
}

func Auth(verifier TokenVerifier) grpc.UnaryServerInterceptor {
	return auth.UnaryServerInterceptor(
		func(ctx context.Context) (context.Context, error) {
			token, err := auth.AuthFromMD(ctx, schemeBearer)
			if err != nil {
				return nil, errInvalidAccessToken
			}

			claims, err := verifier.Verify(ctx, token)
			if err != nil {
				if errors.Is(err, pjwt.ErrPublicKeyUnavailable) {
					return nil, errServiceUnavailable
				}

				return nil, errInvalidAccessToken
			}

			userID, err := uuid.Parse(claims.Subject)
			if err != nil || claims.SessionID == uuid.Nil() {
				return nil, errInvalidAccessToken
			}

			ctx = identity.With(
				ctx, identity.Identity{
					SessionID: claims.SessionID,
				},
			)

			ctx = logctx.With(ctx, slog.String("user_id", userID.String()))

			return ctx, nil
		},
	)
}
