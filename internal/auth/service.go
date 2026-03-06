package auth

import (
	"context"
	"errors"
	"time"

	"golang.org/x/crypto/bcrypt"

	"github.com/example/ai-gateway/internal/user"
)

var (
	ErrEmailTaken   = errors.New("email already registered")
	ErrInvalidCreds = errors.New("invalid email or password")
)

const bcryptCost = 12

type Service struct {
	userRepo  *user.Repository
	jwtSecret string
	jwtExpiry time.Duration
}

func NewService(userRepo *user.Repository, jwtSecret string, jwtExpiry time.Duration) *Service {
	return &Service{
		userRepo:  userRepo,
		jwtSecret: jwtSecret,
		jwtExpiry: jwtExpiry,
	}
}

func (s *Service) Register(ctx context.Context, email, password string) (*user.User, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcryptCost)
	if err != nil {
		return nil, err
	}
	existing, err := s.userRepo.GetByEmail(ctx, email)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return nil, ErrEmailTaken
	}
	return s.userRepo.Create(ctx, email, string(hash))
}

func (s *Service) Login(ctx context.Context, email, password string) (token string, expiresAt time.Time, err error) {
	u, err := s.userRepo.GetByEmail(ctx, email)
	if err != nil || u == nil {
		return "", time.Time{}, ErrInvalidCreds
	}
	if err := bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(password)); err != nil {
		return "", time.Time{}, ErrInvalidCreds
	}
	expiresAt = time.Now().Add(s.jwtExpiry)
	token, err = IssueToken(s.jwtSecret, s.jwtExpiry, u.ID, u.Email)
	if err != nil {
		return "", time.Time{}, err
	}
	return token, expiresAt, nil
}
