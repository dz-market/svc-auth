package bootstrap

import (
	"context"
	"fmt"

	grpchealth "github.com/dz-market/platform/grpc/health"
	"github.com/dz-market/platform/resilience/health"

	"github.com/dz-market/svc-auth/internal/config"
)

func buildHealth(cfg config.Health, pingPostgres func(context.Context) error) (*health.Checker, *grpchealth.Server, error) {
	healthSrv := grpchealth.New()

	checker, err := health.New(
		health.Options{
			Period:            cfg.Period,
			Timeout:           cfg.Timeout,
			FailureThreshold:  cfg.FailureThreshold,
			RecoveryThreshold: cfg.RecoveryThreshold,
			OnReadyChange:     healthSrv.SetReady,
		},
	)
	if err != nil {
		return nil, nil, fmt.Errorf("create health checker: %w", err)
	}

	if err := checker.Register("postgres", health.DependencyOptions{}, pingPostgres); err != nil {
		return nil, nil, fmt.Errorf("register postgres health checker: %w", err)
	}

	return checker, healthSrv, nil
}
