package auth

import (
	"fmt"
	"log/slog"
	"time"
	"uuid"

	"github.com/dz-market/svc-auth/internal/domain/session"
)

type Options struct {
	Tx                    Transactor
	Users                 UserRepository
	Sessions              SessionRepository
	RefreshTokens         RefreshTokenRepository
	Outbox                OutboxRepository
	PasswordHasher        PasswordHasher
	AccessTokenIssuer     AccessTokenIssuer
	RefreshTokenGenerator RefreshTokenGenerator
	AccessTokenTTL        time.Duration
	SessionTTL            time.Duration
	Log                   *slog.Logger
}

type Service struct {
	tx                    Transactor
	users                 UserRepository
	sessions              SessionRepository
	refreshTokens         RefreshTokenRepository
	outbox                OutboxRepository
	passwordHasher        PasswordHasher
	accessTokenIssuer     AccessTokenIssuer
	refreshTokenGenerator RefreshTokenGenerator
	accessTokenTTL        time.Duration
	sessionTTL            time.Duration
	log                   *slog.Logger
}

func New(opts Options) *Service {
	return &Service{
		tx:                    opts.Tx,
		users:                 opts.Users,
		sessions:              opts.Sessions,
		refreshTokens:         opts.RefreshTokens,
		outbox:                opts.Outbox,
		passwordHasher:        opts.PasswordHasher,
		accessTokenIssuer:     opts.AccessTokenIssuer,
		refreshTokenGenerator: opts.RefreshTokenGenerator,
		accessTokenTTL:        opts.AccessTokenTTL,
		sessionTTL:            opts.SessionTTL,
		log:                   opts.Log,
	}
}

type Token struct {
	Value     string
	ExpiresAt time.Time
}

type issuedTokens struct {
	refreshToken session.RefreshToken
	access       Token
	refresh      Token
}

func (s *Service) issueTokens(sess session.Session, now time.Time) (issuedTokens, error) {
	accessTokenExpiresAt := now.Add(s.accessTokenTTL)

	accessTokenValue, err := s.accessTokenIssuer.Issue(sess.UserID, sess.ID, now, accessTokenExpiresAt)
	if err != nil {
		return issuedTokens{}, fmt.Errorf("issue access token: %w", err)
	}

	refreshTokenValue, refreshTokenHash, err := s.refreshTokenGenerator.Generate()
	if err != nil {
		return issuedTokens{}, fmt.Errorf("generate refresh token: %w", err)
	}

	return issuedTokens{
		refreshToken: session.NewRefreshToken(sess.ID, refreshTokenHash, now),
		access: Token{
			Value:     accessTokenValue,
			ExpiresAt: accessTokenExpiresAt,
		},
		refresh: Token{
			Value:     refreshTokenValue,
			ExpiresAt: sess.ExpiresAt,
		},
	}, nil
}

type issuedSession struct {
	issuedTokens

	session session.Session
}

func (s *Service) issueSession(userID uuid.UUID, now time.Time) (issuedSession, error) {
	sess := session.NewSession(userID, s.sessionTTL, now)

	tokens, err := s.issueTokens(sess, now)
	if err != nil {
		return issuedSession{}, err
	}

	return issuedSession{
		session:      sess,
		issuedTokens: tokens,
	}, nil
}
