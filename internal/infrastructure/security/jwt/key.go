package jwt

import (
	"crypto/rsa"
	"fmt"

	jwtgo "github.com/golang-jwt/jwt/v5"

	pjwt "github.com/dz-market/platform/security/jwt"
)

const minKeyBits = 2048

type SigningKey struct {
	ID      string          `validate:"required"`
	Private *rsa.PrivateKey `validate:"required"`
}

func (k *SigningKey) UnmarshalText(text []byte) error {
	privateKey, err := jwtgo.ParseRSAPrivateKeyFromPEM(text)
	if err != nil {
		return fmt.Errorf("parse RSA private key: %w", err)
	}

	if bits := privateKey.N.BitLen(); bits < minKeyBits {
		return fmt.Errorf("RSA private key must be at least %d bits, got %d", minKeyBits, bits)
	}

	k.ID = pjwt.Thumbprint(&privateKey.PublicKey)
	k.Private = privateKey

	return nil
}
