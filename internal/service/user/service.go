package user

import (
	"Twitter/internal/config"
	"Twitter/internal/dto"
	"Twitter/internal/repository/user"
	"context"
)

type UserService interface {
	Register(ctx context.Context, request *dto.RegisterRequest) (int64, int, error)
	Login(ctx context.Context, request *dto.LoginRequest) (string, string, int, error)

	RefreshToken(ctx context.Context, request *dto.RefreshTokenRequest, userID int64) (string, string, int, error)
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
