package user

import (
	"Twitter/internal/service/user"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	api         *gin.Engine
	userService user.UserService
}

func NewHandler(api *gin.Engine, userService user.UserService) *Handler {
	return &Handler{
		api:         api,
		userService: userService,
	}
}

func (handler *Handler) RouteList() {
	authRouter := handler.api.Group("/auth")
	authRouter.POST("/register", handler.Register)
}
