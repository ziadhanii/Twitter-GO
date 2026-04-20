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

func (s *userService) Register(
	ctx context.Context,
	req *dto.RegisterRequest,
) (int64, int, error) {

	existingUser, err := s.repo.GetUserByEmailOrUsername(ctx, req.Email, req.Username)
	if err != nil {
		return 0, http.StatusInternalServerError, err
	}

	if existingUser != nil {
		return 0, http.StatusConflict, errors.New("user already exists")
	}

	if req.Password != req.PasswordConfirm {
		return 0, http.StatusBadRequest, errors.New("passwords do not match")
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return 0, http.StatusInternalServerError, err
	}

	now := time.Now()

	user := &model.UserModel{
		Email:     req.Email,
		Username:  req.Username,
		Password:  string(hashedPassword),
		CreatedAt: now,
		UpdatedAt: now,
	}

	userID, err := s.repo.CreateUser(ctx, user)
	if err != nil {
		return 0, http.StatusInternalServerError, err
	}

	return userID, http.StatusCreated, nil
}
