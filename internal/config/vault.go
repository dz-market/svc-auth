package config

import (
	"fmt"

	vaultapi "github.com/hashicorp/vault/api"

	pconfig "github.com/dz-market/platform/config"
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

	client, err := vault.New(cfg)
	if err != nil {
		return nil, fmt.Errorf("create vault client: %w", err)
	}

	return client, nil
}
