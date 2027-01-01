package config

import (
	"context"
	"fmt"

	pconfig "github.com/dz-market/platform/config"
	vaultresolver "github.com/dz-market/platform/config/resolver/vault"
)

const envPath = ".env"

func Load(ctx context.Context) (Config, error) {
	env, err := pconfig.LoadEnv(envPath)
	if err != nil {
		return Config{}, fmt.Errorf("load env: %w", err)
	}

	vaultClient, err := newVaultClient(env)
	if err != nil {
		return Config{}, err
	}

	cfg, err := pconfig.Load[Config](
		ctx,
		pconfig.WithResolver("env", env),
		pconfig.WithResolver(
			"vault",
			vaultresolver.New(vaultClient),
			pconfig.WithRetry(retryVault),
		),
	)
	if err != nil {
		return cfg, err
	}

	if cfg.Kafka.DeliveryTimeout >= cfg.Outbox.BatchTimeout {
		return cfg, fmt.Errorf("%w: kafka.delivery_timeout must be less than outbox.batch_timeout", pconfig.ErrValidation)
	}

	return cfg, nil
}
