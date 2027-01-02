package jwt

import (
	"errors"
	"fmt"
	"time"
	"uuid"

	jwtgo "github.com/golang-jwt/jwt/v5"

	pjwt "github.com/dz-market/platform/security/jwt"
)

type SignerOptions struct {
	KeySource SigningKeySource
	Issuer    string
	Audience  []string
}

type Signer struct {
	keySource SigningKeySource
	issuer    string
	audience  []string
}

func NewSigner(opts SignerOptions) (*Signer, error) {
	if opts.KeySource == nil {
		return nil, errors.New("signing key source is required")
	}

	return &Signer{
		keySource: opts.KeySource,
		issuer:    opts.Issuer,
		audience:  opts.Audience,
	}, nil
}

func (s *Signer) Sign(userID, sessionID uuid.UUID, issuedAt, expiresAt time.Time) (string, error) {
	key, ok := s.keySource.Get()
	if !ok {
		return "", ErrSigningKeyUnavailable
	}

	token := jwtgo.NewWithClaims(
		jwtgo.SigningMethodRS256, pjwt.Claims{
			SessionID: sessionID,
			RegisteredClaims: jwtgo.RegisteredClaims{
				Issuer:    s.issuer,
				Subject:   userID.String(),
				Audience:  s.audience,
				ID:        uuid.NewV7().String(),
				IssuedAt:  jwtgo.NewNumericDate(issuedAt),
				NotBefore: jwtgo.NewNumericDate(issuedAt),
				ExpiresAt: jwtgo.NewNumericDate(expiresAt),
			},
		},
	)

	token.Header["kid"] = key.ID

	signed, err := token.SignedString(key.Private)
	if err != nil {
		return "", fmt.Errorf("sign token: %w", err)
	}

	return signed, nil
}
