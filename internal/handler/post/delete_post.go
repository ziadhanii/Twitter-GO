package post

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// @Summary Delete Post
// @Description Delete a post by ID
// @Tags posts
// @Produce json
// @Param post_id path int true "Post ID"
// @Success 200 {object} map[string]string
// @Failure 400 {object} map[string]string
// @Failure 401 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Security BearerAuth
// @Router /tweets/{post_id} [delete]
func (handler *Handler) DeletePost(c *gin.Context) {
	var (
		ctx       = c.Request.Context()
		userID    = c.GetInt64("userID")
		postIDStr = c.Param("post_id")
	)

	postId, err := strconv.ParseInt(postIDStr, 10, 64)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid post ID",
		})
		return
	}
	statusCode, err := handler.postService.DeletePost(ctx, postId, userID)

	if err != nil {
		c.JSON(statusCode, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(statusCode, gin.H{
		"message": "tweet deleted",
	})
}
