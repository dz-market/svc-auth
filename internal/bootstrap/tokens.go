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
	signer   *jwt.Signer
	verifier *pjwt.Verifier
}

func buildTokens(cfg config.Tokens) (tokens, error) {
	accessSigner, err := jwt.NewSigner(
		jwt.SignerOptions{
			KeySource: &cfg.Access.SigningKey,
			Issuer:    cfg.Access.Issuer,
			Audience:  cfg.Access.Audience,
		},
	)
	if err != nil {
		return tokens{}, fmt.Errorf("create access token signer: %w", err)
	}

	publicKeySource, err := jwt.NewPublicKeySource(&cfg.Access.SigningKey)
	if err != nil {
		return tokens{}, fmt.Errorf("create public key source: %w", err)
	}

	accessVerifier, err := pjwt.NewVerifier(
		pjwt.VerifierOptions{
			PublicKeys: publicKeySource,
			Issuer:     cfg.Access.Issuer,
			Audience:   cfg.Access.Audience,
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
			signer:   accessSigner,
			verifier: accessVerifier,
		},
		refresh: refreshGenerator,
	}, nil
}
