package post

import (
	"Twitter/internal/dto"
	"net/http"

	"github.com/gin-gonic/gin"
)

func (handler *Handler) CreatePost(c *gin.Context) {
	var (
		ctx = c.Request.Context()
		req dto.CreateOrUpdatePostRequest
	)

	// 1. bind + validate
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

	userID := c.GetInt64("userID")

	// 2. call service
	id, statusCode, err := handler.postService.CreatePost(ctx, &req, userID)
	if err != nil {
		c.JSON(statusCode, gin.H{
			"error": err.Error(),
		})
		return
	}

	// 3. success response
	c.JSON(http.StatusCreated, dto.CreateOrUpdatePostResponse{
		ID: id,
	})
}
