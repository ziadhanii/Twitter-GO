package user

import (
	"Twitter/internal/model"
	"context"
	"database/sql"
	"time"
)

type UserRepository interface {
	GetUserByEmailOrUsername(ctx context.Context, email, username string) (*model.UserModel, error)
	CreateUser(ctx context.Context, user *model.UserModel) (int64, error)
	GetRefreshToken(ctx context.Context, userId int64, now time.Time) (*model.RefreshTokenModel, error)
	StoreRefreshToken(ctx context.Context, token *model.RefreshTokenModel) error

	GetUserByID(ctx context.Context, userID int64) (*model.UserModel, error)

	DeleteRefreshToken(ctx context.Context, userID int64) error
}

type userRepository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) UserRepository {
	return &userRepository{
		db: db,
	}
}
