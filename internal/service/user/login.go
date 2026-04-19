package user

import (
	"Twitter/internal/dto"
	"Twitter/internal/model"
	"Twitter/pkg/jwt"
	"Twitter/pkg/refreshtoken"
	"context"
	"errors"
	"net/http"
	"time"

	"golang.org/x/crypto/bcrypt"
)

func (s *userService) Login(
	ctx context.Context,
	request *dto.LoginRequest,
) (string, string, int, error) {

	// 1. find user
	existingUser, err := s.repo.GetUserByEmailOrUsername(ctx, request.Email, "")
	if err != nil {
		return "", "", http.StatusInternalServerError, err
	}

	if existingUser == nil {
		return "", "", http.StatusUnauthorized, errors.New("invalid credentials")
	}

	// 2. check password
	if err := bcrypt.CompareHashAndPassword(
		[]byte(existingUser.Password),
		[]byte(request.Password),
	); err != nil {
		return "", "", http.StatusUnauthorized, errors.New("invalid credentials")
	}

	// 3. generate access token
	accessToken, err := jwt.CreateToken(
		existingUser.ID,
		existingUser.Username,
		s.cfg.SecretJwt,
	)
	if err != nil {
		return "", "", http.StatusInternalServerError, err
	}

	// 4. check existing refresh token
	existingRefreshToken, err := s.repo.GetRefreshToken(ctx, existingUser.ID, time.Now())
	if err != nil {
		return "", "", http.StatusInternalServerError, err
	}

	if existingRefreshToken != nil {
		return accessToken, existingRefreshToken.RefreshToken, http.StatusOK, nil
	}

	// 5. generate new refresh token
	newRefreshToken, err := refreshtoken.GenerateRefreshToken()
	if err != nil {
		return "", "", http.StatusInternalServerError, err
	}

	// 6. store refresh token
	err = s.repo.StoreRefreshToken(ctx, &model.RefreshTokenModel{
		UserID:       existingUser.ID,
		RefreshToken: newRefreshToken,
		ExpiredAt:    time.Now().Add(7 * 24 * time.Hour), // 7 days
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	})
	if err != nil {
		return "", "", http.StatusInternalServerError, err
	}

	return accessToken, newRefreshToken, http.StatusOK, nil
}
