package user

import (
	"Twitter/internal/config"
	"Twitter/internal/repository/user"
)

type UserService interface {
	// Methods will be added later
}

type userService struct {
	cfg  *config.Config
	repo user.UserRepository
}

func NewUserService(cfg *config.Config, userRepo user.UserRepository) UserService {
	return &userService{
		cfg:  cfg,
		repo: userRepo,
	}
}
