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
)

func (s *userService) RefreshToken(
	ctx context.Context,
	req *dto.RefreshTokenRequest,
	userID int64,
) (string, string, int, error) {

	user, err := s.repo.GetUserByID(ctx, userID)
	if err != nil {
		return "", "", http.StatusInternalServerError, err
	}

	if user == nil {
		return "", "", http.StatusNotFound, errors.New("user not found")
	}

	storedRefreshToken, err := s.repo.GetRefreshToken(ctx, userID, time.Now())
	if err != nil {
		return "", "", http.StatusInternalServerError, err
	}

	if storedRefreshToken == nil {
		return "", "", http.StatusUnauthorized, errors.New("refresh token expired")
	}

	// validate refresh token
	if req.RefreshToken != storedRefreshToken.RefreshToken {
		return "", "", http.StatusUnauthorized, errors.New("invalid refresh token")
	}

	// generate new access token
	accessToken, err := jwt.CreateToken(userID, user.Username, s.cfg.SecretJwt)
	if err != nil {
		return "", "", http.StatusInternalServerError, err
	}

	// delete old refresh token
	err = s.repo.DeleteRefreshToken(ctx, userID)
	if err != nil {
		return "", "", http.StatusInternalServerError, err
	}

	// generate new refresh token
	newRefreshToken, err := refreshtoken.GenerateRefreshToken()
	if err != nil {
		return "", "", http.StatusInternalServerError, err
	}

	now := time.Now()
	err = s.repo.StoreRefreshToken(ctx, &model.RefreshTokenModel{
		UserID:       userID,
		RefreshToken: newRefreshToken,
		CreatedAt:    now,
		UpdatedAt:    now,
		ExpiredAt:    now.Add(7 * 24 * time.Hour),
	})
	if err != nil {
		return "", "", http.StatusInternalServerError, err
	}

	return accessToken, newRefreshToken, http.StatusOK, nil
}
