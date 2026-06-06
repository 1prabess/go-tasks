package user

import (
	"context"
	"errors"
	"go-tasks/internal/config"

	"golang.org/x/crypto/bcrypt"
)

type UserService interface {
	Create(ctx context.Context, email, username, password string) (int64, error)
	GetByEmail(ctx context.Context, email string) (*User, error)
}

type userService struct {
	cfg  *config.Config
	repo UserRepository
}

func NewService(cfg *config.Config, repo UserRepository) UserService {
	return &userService{
		cfg:  cfg,
		repo: repo,
	}
}

func (s *userService) Create(ctx context.Context, email, username, password string) (int64, error) {
	existing, err := s.repo.GetByEmail(ctx, email)
	if err != nil {
		return 0, err
	}

	if existing != nil {
		return 0, errors.New("user already exists")
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return 0, err
	}

	u := &User{
		Email:    email,
		Username: username,
		Password: string(hashed),
	}

	return s.repo.Create(ctx, u)
}

func (s *userService) GetByEmail(ctx context.Context, email string) (*User, error) {
	return s.repo.GetByEmail(ctx, email)
}
