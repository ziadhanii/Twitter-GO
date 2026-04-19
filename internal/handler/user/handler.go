package user

import (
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

func (handler *Handler) RouteList() {
	authRouter := handler.api.Group("/auth")
	authRouter.POST("/register", handler.Register)
	authRouter.POST("/login", handler.Login)
}
