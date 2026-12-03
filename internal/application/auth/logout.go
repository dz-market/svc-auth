package auth

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"
	"uuid"

	"github.com/dz-market/svc-auth/internal/domain/session"
)

type LogoutInput struct {
	SessionID uuid.UUID
}

func (s *Service) Logout(ctx context.Context, in LogoutInput) error {
	err := s.txManager.Do(
		ctx, func(ctx context.Context) error {
			_, err := s.sessions.ByID(ctx, in.SessionID)
			if err != nil {
				if errors.Is(err, session.ErrSessionNotFound) {
					return nil
				}

				return fmt.Errorf("find session: %w", err)
			}

			now := time.Now().UTC()

			if err := s.sessions.Revoke(ctx, in.SessionID, now); err != nil {
				return err
			}

			return s.refreshTokens.MarkUsedBySessionID(ctx, in.SessionID, now)
		},
	)
	if err != nil {
		return err
	}

	s.log.InfoContext(
		ctx, "user logged out",
		slog.String("session_id", in.SessionID.String()),
	)

	return nil
}
