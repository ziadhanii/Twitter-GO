package user

import (
	"Twitter/internal/middleware"
	"Twitter/internal/service/user"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

type Handler struct {
	api         *gin.Engine
	validate    *validator.Validate
	userService user.UserService
}

func NewHandler(api *gin.Engine, validate *validator.Validate, userService user.UserService) *Handler {
	return &Handler{
		api:         api,
		validate:    validate,
		userService: userService,
	}
}

func (handler *Handler) RouteList(secretKey string) {
	auth := handler.api.Group("/auth")

	auth.POST("/register", handler.Register)
	auth.POST("/login", handler.Login)

	auth.POST("/refresh",
		middleware.AuthRefreshMiddleware(secretKey),
		handler.RefreshToken,
	)
}
