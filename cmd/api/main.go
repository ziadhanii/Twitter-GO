package main

import (
	_ "Twitter/docs"
	"Twitter/internal/config"
	postHandler "Twitter/internal/handler/post"
	userHandler "Twitter/internal/handler/user"
	postRepo "Twitter/internal/repository/post"
	userRepo "Twitter/internal/repository/user"
	postService "Twitter/internal/service/post"
	userService "Twitter/internal/service/user"
	"Twitter/pkg/internalsql"
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Type "Bearer" followed by a space and JWT token.
func main() {
	// Gin
	gin.SetMode(gin.ReleaseMode)
	r := gin.Default()

	// Middleware (Logging)
	r.Use(func(c *gin.Context) {
		log.Printf("%s %s", c.Request.Method, c.Request.URL.Path)
		c.Next()
	})

	// Validator
	validate := validator.New()

	// Config
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatal("failed to load config:", err)
	}

	// DB
	db, err := internalsql.ConnectMySQL(cfg)
	if err != nil {
		log.Fatal("failed to connect to DB:", err)
	}
	defer db.Close()

	// Repositories
	userRepository := userRepo.NewRepository(db)
	postRepository := postRepo.NewRepository(db)

	// Services
	userSvc := userService.NewUserService(cfg, userRepository)
	postSvc := postService.NewPostService(cfg, postRepository)

	// Handlers
	userHdl := userHandler.NewHandler(r, validate, userSvc)
	postHdl := postHandler.NewHandler(r, validate, postSvc)

	// Swagger route
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// Root → Swagger
	r.GET("/", func(c *gin.Context) {
		c.Redirect(302, "/swagger/index.html")
	})

	// API Routes
	userHdl.RouteList(cfg.SecretJwt)
	postHdl.RouteList(cfg.SecretJwt)

	// Port
	port := os.Getenv("PORT")
	if port == "" {
		port = cfg.Port
	}
	if port == "" {
		port = "3000"
	}

	log.Printf("Server running on port %s", port)

	if err := r.Run(":" + port); err != nil {
		log.Fatal("failed to start server:", err)
	}
}
