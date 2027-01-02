package jwt

import (
	"context"
	"errors"

	pjwt "github.com/dz-market/platform/security/jwt"
)

var _ pjwt.PublicKeySource = (*PublicKeySource)(nil)

type SigningKeySource interface {
	Get() (SigningKey, bool)
}

type PublicKeySource struct {
	source SigningKeySource
}

func NewPublicKeySource(source SigningKeySource) (*PublicKeySource, error) {
	if source == nil {
		return nil, errors.New("signing key source is required")
	}

	return &PublicKeySource{
		source: source,
	}, nil
}

func (s *PublicKeySource) Get() (pjwt.PublicKeySet, bool) {
	key, ok := s.source.Get()
	if !ok {
		return nil, false
	}

	return pjwt.PublicKeySet{
		key.ID: &key.Private.PublicKey,
	}, true
}

func (s *PublicKeySource) Refresh(context.Context) error {
	return nil
}
