package post

import (
	"Twitter/internal/middleware"
	"Twitter/internal/service/post"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

type Handler struct {
	api         *gin.Engine
	validate    *validator.Validate
	postService post.PostService
}

func NewHandler(api *gin.Engine, validate *validator.Validate, postService post.PostService) *Handler {
	return &Handler{
		api:         api,
		validate:    validate,
		postService: postService,
	}
}

func (handler *Handler) RouteList(secretKey string) {
	postGroup := handler.api.Group("/tweets")

	postGroup.Use(middleware.AuthMiddleware(secretKey))
	postGroup.POST("", handler.CreatePost)
	postGroup.PUT("/:post_id", handler.UpdatePost)
	postGroup.DELETE("/:post_id", handler.DeletePost)

}
