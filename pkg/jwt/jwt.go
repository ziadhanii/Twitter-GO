package jwt

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type CustomClaims struct {
	UserID   int64  `json:"user_id"`
	Username string `json:"username"`
	jwt.RegisteredClaims
}

func CreateToken(userID int64, username string, secretKey string) (string, error) {
	claims := CustomClaims{
		UserID:   userID,
		Username: username,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(60 * time.Minute)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			Issuer:    "twitter-app",
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(secretKey))
}

func ValidateToken(tokenStr, secretKey string, allowExpired bool) (int64, string, error) {
	key := []byte(secretKey)
	claims := &CustomClaims{}

	parseFunc := func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return key, nil
	}

	var token *jwt.Token
	var err error

	if allowExpired {
		token, err = jwt.ParseWithClaims(tokenStr, claims, parseFunc, jwt.WithoutClaimsValidation())
	} else {
		token, err = jwt.ParseWithClaims(tokenStr, claims, parseFunc)
	}

	if err != nil {
		return 0, "", err
	}

	if !token.Valid {
		return 0, "", errors.New("invalid token")
	}

	if allowExpired && claims.ExpiresAt != nil {
		if claims.ExpiresAt.Time.Before(time.Now()) {
			return claims.UserID, claims.Username, errors.New("token expired")
		}
	}

	return claims.UserID, claims.Username, nil
}
