package auth

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/dz-market/svc-auth/internal/domain/user"
)

type RegisterInput struct {
	Email    string
	Password string
}

type RegisterOutput struct {
	Access  Token
	Refresh Token
}

func (s *Service) Register(ctx context.Context, in RegisterInput) (RegisterOutput, error) {
	now := time.Now().UTC()

	passwordHash, err := s.passwordHasher.Hash(ctx, in.Password)
	if err != nil {
		return RegisterOutput{}, fmt.Errorf("hash password: %w", err)
	}

	u := user.New(user.NewEmail(in.Email), passwordHash, now)

	issued, err := s.issueSession(u.ID, now)
	if err != nil {
		return RegisterOutput{}, err
	}

	err = s.txManager.Do(
		ctx, func(ctx context.Context) error {
			if err := s.users.Create(ctx, u); err != nil {
				return err
			}

			if err := s.sessions.Create(ctx, issued.session); err != nil {
				return err
			}

			if err := s.refreshTokens.Create(ctx, issued.refreshToken); err != nil {
				return err
			}

			return s.outbox.AddUserRegistered(ctx, user.NewRegistered(u))
		},
	)
	if err != nil {
		return RegisterOutput{}, err
	}

	s.log.InfoContext(
		ctx, "user registered",
		slog.String("user_id", u.ID.String()),
		slog.String("session_id", issued.session.ID.String()),
	)

	return RegisterOutput{
		Access:  issued.access,
		Refresh: issued.refresh,
	}, nil
}
