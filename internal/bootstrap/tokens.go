package bootstrap

import (
	"fmt"

	pjwt "github.com/dz-market/platform/security/jwt"

	"github.com/dz-market/svc-auth/internal/config"
	"github.com/dz-market/svc-auth/internal/infrastructure/security/jwt"
	"github.com/dz-market/svc-auth/internal/infrastructure/security/opaque"
)

type tokens struct {
	access  access
	refresh *opaque.Generator
}

type access struct {
	key      jwt.KeyPair
	signer   *jwt.Signer
	verifier *pjwt.Verifier
}

func buildTokens(cfg config.Tokens) (tokens, error) {
	accessKey, err := jwt.ParseKeyPair(cfg.Access.PrivateKeyPEM)
	if err != nil {
		return tokens{}, fmt.Errorf("load access token key pair: %w", err)
	}

	accessSigner, err := jwt.NewSigner(
		jwt.SignerOptions{
			Key:      accessKey,
			Issuer:   cfg.Access.Issuer,
			Audience: cfg.Access.Audience,
		},
	)
	if err != nil {
		return tokens{}, fmt.Errorf("create access token signer: %w", err)
	}

	accessVerifier, err := pjwt.NewVerifier(
		pjwt.VerifierOptions{
			PublicKey: accessKey.Public,
			Issuer:    cfg.Access.Issuer,
			Audience:  cfg.Access.Audience,
		},
	)
	if err != nil {
		return tokens{}, fmt.Errorf("access token verifier: %w", err)
	}

	refreshGenerator := opaque.New(
		opaque.Options{
			Length: cfg.Refresh.Length,
		},
	)

	return tokens{
		access: access{
			key:      accessKey,
			signer:   accessSigner,
			verifier: accessVerifier,
		},
		refresh: refreshGenerator,
	}, nil
}
