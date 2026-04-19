package user

import (
	"Twitter/internal/dto"
	"Twitter/internal/model"
	"context"
	"errors"
	"net/http"
	"time"

	"golang.org/x/crypto/bcrypt"
)

func (s *userService) Register(ctx context.Context, request *dto.RegisterRequest) (int64, int, error) {

	existingUser, err := s.repo.GetUserByEmailOrUsername(ctx, request.Email, request.Username)
	if err != nil {
		return 0, http.StatusInternalServerError, err
	}

	if existingUser != nil {
		return 0, http.StatusConflict, errors.New("user already exists")
	}

	if request.Password != request.PasswordConfirm {
		return 0, http.StatusBadRequest, errors.New("passwords do not match")
	}

	passwordHash, err := bcrypt.GenerateFromPassword([]byte(request.Password), bcrypt.DefaultCost)
	if err != nil {
		return 0, http.StatusInternalServerError, err
	}

	now := time.Now()

	userModel := &model.UserModel{
		Email:     request.Email,
		Username:  request.Username,
		Password:  string(passwordHash),
		CreatedAt: now,
		UpdatedAt: now,
	}

	userID, err := s.repo.CreateUser(ctx, userModel)
	if err != nil {
		return 0, http.StatusInternalServerError, err
	}

	// 7. success
	return userID, http.StatusCreated, nil
}
