package bootstrap

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	trmpgx "github.com/avito-tech/go-transaction-manager/drivers/pgxv5/v2"
	"github.com/avito-tech/go-transaction-manager/trm/v2/manager"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/twmb/franz-go/pkg/kgo"
	"golang.org/x/sync/errgroup"

	pconfig "github.com/dz-market/platform/config"
	grpchealth "github.com/dz-market/platform/grpc/health"
	"github.com/dz-market/platform/resilience/health"

	"github.com/dz-market/svc-auth/internal/application/auth"
	"github.com/dz-market/svc-auth/internal/config"
	"github.com/dz-market/svc-auth/internal/delivery/grpc/server"
	"github.com/dz-market/svc-auth/internal/infrastructure/messaging/kafka/producer"
	"github.com/dz-market/svc-auth/internal/infrastructure/persistence/postgres"
	"github.com/dz-market/svc-auth/internal/infrastructure/security/argon2id"
	"github.com/dz-market/svc-auth/internal/worker/outbox"
	"github.com/dz-market/svc-auth/internal/worker/session"
)

type app struct {
	cfgManager     *pconfig.Manager
	grpcServer     *server.Server
	healthServer   *grpchealth.Server
	checker        *health.Checker
	relay          *outbox.Relay
	sessionCleaner *session.Cleaner
	healthTimeout  time.Duration
	log            *slog.Logger
}

func buildApp(
	cfg config.Config, cfgManager *pconfig.Manager,
	postgresPool *pgxpool.Pool, kafkaProducerClient *kgo.Client, log *slog.Logger,
) (*app, error) {
	tokens, err := buildTokens(cfg.Tokens)
	if err != nil {
		return nil, err
	}

	passwordHasher := argon2id.New(
		argon2id.Params{
			//nolint:gosec // bounded by the validation on the config field
			MemoryKiB:   uint32(cfg.Password.Argon2ID.Memory.KiB()),
			Iterations:  cfg.Password.Argon2ID.Iterations,
			Parallelism: cfg.Password.Argon2ID.Parallelism,
			SaltLength:  cfg.Password.Argon2ID.SaltLength,
			KeyLength:   cfg.Password.Argon2ID.KeyLength,
			MaxInFlight: cfg.Password.Argon2ID.MaxInFlight,
		},
	)

	tx, err := manager.New(trmpgx.NewDefaultFactory(postgresPool))
	if err != nil {
		return nil, fmt.Errorf("create postgres transaction manager: %w", err)
	}

	outboxRepo := postgres.NewOutboxRepository(postgresPool)
	sessionRepo := postgres.NewSessionRepository(postgresPool)

	authService := auth.New(
		auth.Options{
			TxManager:       tx,
			Users:           postgres.NewUserRepository(postgresPool),
			Sessions:        sessionRepo,
			RefreshTokens:   postgres.NewRefreshTokenRepository(postgresPool),
			Outbox:          outboxRepo,
			PasswordHasher:  passwordHasher,
			JWTSigner:       tokens.access.signer,
			OpaqueGenerator: tokens.refresh,
			AccessTokenTTL:  cfg.Tokens.Access.TTL,
			SessionMaxAge:   cfg.Session.MaxAge,
			Log:             log,
		},
	)

	relay := outbox.New(
		outbox.Options{
			TxManager:         tx,
			Repo:              outboxRepo,
			Publisher:         producer.New(kafkaProducerClient),
			CheckAvailability: kafkaProducerClient.Ping,
			Log:               log,

			PollInterval: cfg.Outbox.PollInterval,
			BatchSize:    cfg.Outbox.BatchSize,
			BatchTimeout: cfg.Outbox.BatchTimeout,
			MaxAttempts:  cfg.Outbox.MaxAttempts,

			AvailabilityCheckTimeout: cfg.Outbox.PublisherRecovery.CheckTimeout,
			InitialRecoveryBackoff:   cfg.Outbox.PublisherRecovery.InitialBackoff,
			MaxRecoveryBackoff:       cfg.Outbox.PublisherRecovery.MaxBackoff,
		},
	)

	sessionCleaner := session.NewCleaner(
		session.Options{
			Repo:      sessionRepo,
			Log:       log,
			Retention: cfg.Session.Cleanup.Retention,
			Interval:  cfg.Session.Cleanup.Interval,
			BatchSize: cfg.Session.Cleanup.BatchSize,
		},
	)

	checker, healthServer, err := buildHealth(cfg.Health, cfgManager.Check, postgresPool.Ping, log)
	if err != nil {
		return nil, err
	}

	grpcSrv, err := buildGRPC(cfg, tokens.access, authService, checker.Ready, log)
	if err != nil {
		return nil, err
	}

	healthServer.Register(grpcSrv.Registrar())

	return &app{
		cfgManager:     cfgManager,
		grpcServer:     grpcSrv,
		healthServer:   healthServer,
		checker:        checker,
		relay:          relay,
		sessionCleaner: sessionCleaner,
		healthTimeout:  cfg.Health.Timeout,
		log:            log,
	}, nil
}

func (a *app) run(ctx context.Context) error {
	g, ctx := errgroup.WithContext(ctx)

	g.Go(
		func() error {
			return a.cfgManager.Run(ctx)
		},
	)

	g.Go(
		func() error {
			return a.checker.Run(ctx)
		},
	)

	g.Go(
		func() error {
			return a.grpcServer.Run(
				ctx, func() {
					a.healthServer.Shutdown()

					ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), a.healthTimeout)
					defer cancel()

					if err := a.checker.Shutdown(ctx); err != nil {
						a.log.WarnContext(
							ctx, "health checker shutdown failed",
							slog.Any("err", err),
						)
					}
				},
			)
		},
	)

	g.Go(
		func() error {
			return a.relay.Run(ctx)
		},
	)

	g.Go(
		func() error {
			return a.sessionCleaner.Run(ctx)
		},
	)

	return g.Wait()
}
