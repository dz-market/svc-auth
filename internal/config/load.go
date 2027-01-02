package config

import (
	"context"
	"fmt"

	pconfig "github.com/dz-market/platform/config"
	vaultresolver "github.com/dz-market/platform/config/resolver/vault"
)

const envPath = ".env"

func Load(ctx context.Context) (Config, *pconfig.Manager, error) {
	env, err := pconfig.LoadEnv(envPath)
	if err != nil {
		return Config{}, nil, fmt.Errorf("load env: %w", err)
	}

	vaultClient, err := newVaultClient(env)
	if err != nil {
		return Config{}, nil, err
	}

	cfg, manager, err := pconfig.LoadWithManager[Config](
		ctx,
		pconfig.Options{},
		pconfig.WithEnv(env),
		pconfig.WithResolver(
			"vault",
			vaultresolver.New(vaultClient),
			pconfig.WithRetry(retryVault),
		),
	)
	if err != nil {
		return cfg, nil, err
	}

	if cfg.Kafka.DeliveryTimeout >= cfg.Outbox.BatchTimeout {
		return cfg, nil, fmt.Errorf("%w: kafka.delivery_timeout must be less than outbox.batch_timeout", pconfig.ErrValidation)
	}

	return cfg, manager, nil
}
