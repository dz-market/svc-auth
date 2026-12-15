package jwt

import (
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"math/big"

	jwtgo "github.com/golang-jwt/jwt/v5"
)

const minKeyBits = 2048

type KeyPair struct {
	ID      string
	Private *rsa.PrivateKey
	Public  *rsa.PublicKey
}

func ParseKeyPair(privatePEM string) (KeyPair, error) {
	private, err := jwtgo.ParseRSAPrivateKeyFromPEM([]byte(privatePEM))
	if err != nil {
		return KeyPair{}, fmt.Errorf("parse RSA private key: %w", err)
	}

	if bits := private.N.BitLen(); bits < minKeyBits {
		return KeyPair{}, fmt.Errorf("RSA private key is %d bits, minimum is %d", bits, minKeyBits)
	}

	return KeyPair{
		ID:      thumbprint(&private.PublicKey),
		Private: private,
		Public:  &private.PublicKey,
	}, nil
}

func thumbprint(pub *rsa.PublicKey) string {
	canonical := fmt.Sprintf(
		`{"e":%q,"kty":"RSA","n":%q}`,
		base64.RawURLEncoding.EncodeToString(big.NewInt(int64(pub.E)).Bytes()),
		base64.RawURLEncoding.EncodeToString(pub.N.Bytes()),
	)

	sum := sha256.Sum256([]byte(canonical))

	return base64.RawURLEncoding.EncodeToString(sum[:])
}
