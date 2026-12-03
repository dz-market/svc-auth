package auth

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/dz-market/svc-auth/internal/domain/user"
)

type LoginInput struct {
	Email    string
	Password string
}

type LoginOutput struct {
	Access  Token
	Refresh Token
}

func (s *Service) Login(ctx context.Context, in LoginInput) (LoginOutput, error) {
	now := time.Now().UTC()

	u, err := s.users.ByEmail(ctx, user.NewEmail(in.Email))
	if err != nil {
		if errors.Is(err, user.ErrNotFound) {
			return LoginOutput{}, user.ErrInvalidCredentials
		}

		return LoginOutput{}, fmt.Errorf("find user: %w", err)
	}

	match, err := s.passwordHasher.Verify(ctx, in.Password, u.PasswordHash)
	if err != nil {
		return LoginOutput{}, fmt.Errorf("verify password: %w", err)
	}

	if !match {
		return LoginOutput{}, user.ErrInvalidCredentials
	}

	issued, err := s.issueSession(u.ID, now)
	if err != nil {
		return LoginOutput{}, err
	}

	err = s.txManager.Do(
		ctx, func(ctx context.Context) error {
			if err := s.sessions.Create(ctx, issued.session); err != nil {
				return err
			}

			return s.refreshTokens.Create(ctx, issued.refreshToken)
		},
	)
	if err != nil {
		return LoginOutput{}, err
	}

	s.log.InfoContext(
		ctx, "user logged in",
		slog.String("user_id", u.ID.String()),
		slog.String("session_id", issued.session.ID.String()),
	)

	return LoginOutput{
		Access:  issued.access,
		Refresh: issued.refresh,
	}, nil
}
