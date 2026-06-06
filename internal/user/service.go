package user

import "go-tasks/internal/config"

type UserService interface {

}

type userService struct {
	cfg *config.Config
	repo UserRepository
}

func NewService(cfg *config.Config, repo UserRepository) UserService {
	return &userService{
		cfg: cfg,
		repo: repo,
	}
}