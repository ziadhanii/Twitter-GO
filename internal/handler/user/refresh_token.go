package user

import (
	"Twitter/internal/dto"
	"net/http"

	"github.com/gin-gonic/gin"

)

func (handler *Handler) RefreshToken(c *gin.Context) {
	var (
		ctx = c.Request.Context()
		req dto.RefreshTokenRequest
	)

	// 1. bind + validate
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}
	userID := c.GetInt64("userID")

	// 2. call service
	token, refreshToken, status, err := handler.userService.RefreshToken(ctx, &req, userID)
	if err != nil {
		c.JSON(status, gin.H{
			"error": err.Error(),
		})
		return
	}

	// 3. success response
	c.JSON(http.StatusOK, dto.RefreshTokenResponse{
		Token:        token,
		RefreshToken: refreshToken,
	})
}
