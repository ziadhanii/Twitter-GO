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
	req *dto.LoginRequest,
) (string, string, int, error) {

	// 1. find user
	user, err := s.repo.GetUserByEmailOrUsername(ctx, req.Email, "")
	if err != nil {
		return "", "", http.StatusInternalServerError, err
	}

	if user == nil {
		return "", "", http.StatusUnauthorized, errors.New("invalid credentials")
	}

	// 2. check password
	if err := bcrypt.CompareHashAndPassword(
		[]byte(user.Password),
		[]byte(req.Password),
	); err != nil {
		return "", "", http.StatusUnauthorized, errors.New("invalid credentials")
	}

	// 3. generate access token
	accessToken, err := jwt.CreateToken(
		user.ID,
		user.Username,
		s.cfg.SecretJwt,
	)
	if err != nil {
		return "", "", http.StatusInternalServerError, err
	}

	now := time.Now()

	// 4. check existing valid refresh token
	storedRefreshToken, err := s.repo.GetRefreshToken(ctx, user.ID, now)
	if err != nil {
		return "", "", http.StatusInternalServerError, err
	}

	if storedRefreshToken != nil {
		return accessToken, storedRefreshToken.RefreshToken, http.StatusOK, nil
	}

	// 5. generate new refresh token
	newRefreshToken, err := refreshtoken.GenerateRefreshToken()
	if err != nil {
		return "", "", http.StatusInternalServerError, err
	}

	// 6. store refresh token
	err = s.repo.StoreRefreshToken(ctx, &model.RefreshTokenModel{
		UserID:       user.ID,
		RefreshToken: newRefreshToken,
		ExpiredAt:    now.Add(7 * 24 * time.Hour),
		CreatedAt:    now,
		UpdatedAt:    now,
	})
	if err != nil {
		return "", "", http.StatusInternalServerError, err
	}

	return accessToken, newRefreshToken, http.StatusOK, nil
}
