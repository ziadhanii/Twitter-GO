package user

import (
	"Twitter/internal/dto"
	"net/http"

	"github.com/gin-gonic/gin"
)

func (handler *Handler) Register(c *gin.Context) {
	var (
		ctx = c.Request.Context()
		req dto.RegisterRequest
	)

	// 1. bind + validate request
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	if err := handler.validate.Struct(req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	// 2. call service
	userID, status, err := handler.userService.Register(ctx, &req)
	if err != nil {
		c.JSON(status, gin.H{
			"error": err.Error(),
		})
		return
	}

	// 3. success response
	c.JSON(http.StatusCreated, dto.RegisterResponse{
		ID: userID,
	})
}
