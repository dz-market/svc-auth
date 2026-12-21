package config

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"syscall"
	"time"

	vaultapi "github.com/hashicorp/vault/api"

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

	cfg := vaultapi.DefaultConfig()
	cfg.Address = addr
	cfg.AgentAddress = ""
	cfg.MaxRetries = 0

	client, err := vault.New(cfg)
	if err != nil {
		return nil, fmt.Errorf("create vault client: %w", err)
	}

	return client, nil
}

func withVaultRetry(resolver pconfig.Resolver) pconfig.Resolver {
	opts := retry.Options{
		Timeout:   30 * time.Second,
		Jitter:    0.2,
		Retryable: isRetryableVaultError,
	}

	return pconfig.ResolverFunc(
		func(ctx context.Context, ref string) (any, error) {
			return retry.Do(
				ctx, opts, func(ctx context.Context) (any, error) {
					return resolver.Resolve(ctx, ref)
				},
			)
		},
	)
}

func isRetryableVaultError(err error) bool {
	if respErr, ok := errors.AsType[*vaultapi.ResponseError](err); ok {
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
