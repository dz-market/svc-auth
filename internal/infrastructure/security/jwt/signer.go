package jwt

import (
	"crypto/rsa"
	"errors"
	"fmt"
	"time"
	"uuid"

	jwtgo "github.com/golang-jwt/jwt/v5"
)

type Claims struct {
	jwtgo.RegisteredClaims

	SessionID uuid.UUID `json:"sid"`
}

type SignerOptions struct {
	Key      KeyPair
	Issuer   string
	Audience []string
}

type Signer struct {
	privateKey *rsa.PrivateKey
	kid        string
	issuer     string
	audience   []string
}

func NewSigner(opts SignerOptions) (*Signer, error) {
	if opts.Key.Private == nil {
		return nil, errors.New("private key is required")
	}

	return &Signer{
		privateKey: opts.Key.Private,
		kid:        opts.Key.ID,
		issuer:     opts.Issuer,
		audience:   opts.Audience,
	}, nil
}

func (s *Signer) Sign(userID, sessionID uuid.UUID, issuedAt, expiresAt time.Time) (string, error) {
	token := jwtgo.NewWithClaims(
		jwtgo.SigningMethodRS256, Claims{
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

	token.Header["kid"] = s.kid

	signed, err := token.SignedString(s.privateKey)
	if err != nil {
		return "", fmt.Errorf("sign token: %w", err)
	}

	return signed, nil
}
