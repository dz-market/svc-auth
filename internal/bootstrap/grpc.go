package bootstrap

import (
	"fmt"
	"log/slog"

	"buf.build/go/protovalidate"

	authv1 "github.com/dz-market/protobuf/gen/go/auth/api/v1"

	"github.com/dz-market/svc-auth/internal/application/auth"
	"github.com/dz-market/svc-auth/internal/config"
	"github.com/dz-market/svc-auth/internal/delivery/grpc/handler"
	"github.com/dz-market/svc-auth/internal/delivery/grpc/server"
)

func buildGRPC(
	cfg config.Config, accessToken access, authService *auth.Service,
	ready func() bool, log *slog.Logger,
) (*server.Server, error) {
	validator, err := protovalidate.New()
	if err != nil {
		return nil, fmt.Errorf("protovalidate: %w", err)
	}

	srv := server.New(
		server.Options{
			Addr:                  cfg.GRPC.Addr,
			Reflection:            cfg.GRPC.Reflection,
			MaxRecvMsgSize:        cfg.GRPC.MaxRecvMsgSize.Bytes(),
			MaxConnectionAge:      cfg.GRPC.Keepalive.MaxConnectionAge,
			MaxConnectionAgeGrace: cfg.GRPC.Keepalive.MaxConnectionAgeGrace,
			ShutdownTimeout:       cfg.GRPC.ShutdownTimeout,
			Ready:                 ready,
			Validator:             validator,
			Verifier:              accessToken.verifier,
		},
		log,
	)

	authHandler := handler.NewAuth(
		handler.Options{
			Service: authService,
			Log:     log,
		},
	)

	authv1.RegisterAuthServiceServer(srv.Registrar(), authHandler)

	return srv, nil
}
