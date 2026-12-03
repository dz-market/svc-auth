package auth

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/dz-market/svc-auth/internal/domain/session"
)

type RefreshInput struct {
	RefreshToken string
}

type RefreshOutput struct {
	Access  Token
	Refresh Token
}

func (s *Service) Refresh(ctx context.Context, in RefreshInput) (RefreshOutput, error) {
	rt, err := s.refreshTokens.ByHash(ctx, s.opaqueGenerator.Fingerprint(in.RefreshToken))
	if err != nil {
		if errors.Is(err, session.ErrRefreshTokenNotFound) {
			return RefreshOutput{}, session.ErrInvalidRefreshToken
		}

		return RefreshOutput{}, fmt.Errorf("find refresh token: %w", err)
	}

	var issued issuedTokens

	err = s.txManager.Do(
		ctx, func(ctx context.Context) error {
			sess, err := s.sessions.ByID(ctx, rt.SessionID)
			if err != nil {
				if errors.Is(err, session.ErrSessionNotFound) {
					return session.ErrInvalidRefreshToken
				}

				return fmt.Errorf("find session: %w", err)
			}

			now := time.Now().UTC()
			if !sess.IsActive(now) {
				return session.ErrInvalidRefreshToken
			}

			marked, err := s.refreshTokens.MarkUsed(ctx, rt.ID, now)
			if err != nil {
				return err
			}

			if !marked {
				return session.ErrInvalidRefreshToken
			}

			issued, err = s.issueTokens(sess, now)
			if err != nil {
				return err
			}

			return s.refreshTokens.Create(ctx, issued.refreshToken)
		},
	)
	if err != nil {
		return RefreshOutput{}, err
	}

	return RefreshOutput{
		Access:  issued.access,
		Refresh: issued.refresh,
	}, nil
}
