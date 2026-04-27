package post

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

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
