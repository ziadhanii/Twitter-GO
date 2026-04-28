package post

import (
	"Twitter/internal/dto"
	"net/http"

	"github.com/gin-gonic/gin"
)

// @Summary Create Post
// @Description Create a new post for the authenticated user
// @Tags posts
// @Accept json
// @Produce json
// @Param request body dto.CreateOrUpdatePostRequest true "Post Data"
// @Success 201 {object} dto.CreateOrUpdatePostResponse
// @Failure 400 {object} map[string]string
// @Failure 401 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Security BearerAuth
// @Router /tweets [post]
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
