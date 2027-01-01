package config

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"syscall"
	"time"

	"github.com/hashicorp/vault/api"

	pconfig "github.com/dz-market/platform/config"
	"github.com/dz-market/platform/resilience/retry"
	"github.com/dz-market/platform/vault"
)

const vaultAddrEnv = "VAULT_ADDR"

func newVaultClient(env pconfig.Env) (*vault.Client, error) {
	addr, err := env.Required(vaultAddrEnv)
	if err != nil {
		return nil, err
	}

	client, err := vault.New(
		vault.Options{
			Address: addr,
			OverrideConfig: func(cfg *api.Config) error {
				cfg.MaxRetries = 0

				return nil
			},
		},
	)
	if err != nil {
		return nil, fmt.Errorf("create vault client: %w", err)
	}

	return client, nil
}

func retryVault(ctx context.Context, operation func(context.Context) error) error {
	opts := retry.Options{
		Timeout:   30 * time.Second,
		Jitter:    0.2,
		Retryable: isRetryableVaultError,
	}

	_, err := retry.Do(
		ctx, opts, func(ctx context.Context) (struct{}, error) {
			return struct{}{}, operation(ctx)
		},
	)

	return err
}

func isRetryableVaultError(err error) bool {
	if respErr, ok := errors.AsType[*api.ResponseError](err); ok {
		switch respErr.StatusCode {
		case http.StatusTooManyRequests,
			http.StatusInternalServerError,
			http.StatusBadGateway,
			http.StatusServiceUnavailable,
			http.StatusGatewayTimeout:
			return true

		default:
			return false
		}
	}

	if netErr, ok := errors.AsType[net.Error](err); ok && netErr.Timeout() {
		return true
	}

	return errors.Is(err, syscall.ECONNREFUSED) ||
		errors.Is(err, syscall.ECONNRESET)
}
