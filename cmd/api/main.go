package main

import (
	"Twitter/internal/config"
	userHandler "Twitter/internal/handler/user"
	userRepo "Twitter/internal/repository/user"
	userService "Twitter/internal/service/user"
	postHandler "Twitter/internal/handler/post"
	postRepo "Twitter/internal/repository/post"
	postService "Twitter/internal/service/post"
	"Twitter/pkg/internalsql"
	"fmt"
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

func main() {
	// gin
	gin.SetMode(gin.ReleaseMode)
	r := gin.Default()

	// validator
	validate := validator.New()

	// config
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatal("failed to load config:", err)
	}

	// DB
	db, err := internalsql.ConnectMySQL(cfg)
	if err != nil {
		log.Fatal("failed to connect to DB:", err)
	}
	defer func() {
		if err := db.Close(); err != nil {
			log.Printf("failed to close DB: %v", err)
		}
	}()

	// Repositories
	userRepository := userRepo.NewRepository(db)
	postRepository := postRepo.NewRepository(db)

	// Services
	userSvc := userService.NewUserService(cfg, userRepository)
	postSvc := postService.NewPostService(cfg, postRepository)

	// Handlers
	userHdl := userHandler.NewHandler(r, validate, userSvc)
	postHdl := postHandler.NewHandler(r, validate, postSvc)

	// Middleware (Logging)
	r.Use(func(c *gin.Context) {
		log.Printf("%s %s", c.Request.Method, c.Request.URL.Path)
		c.Next()
	})

	// Routes
	r.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "API is working 🚀",
		})
	})

	userHdl.RouteList(cfg.SecretJwt)
	postHdl.RouteList(cfg.SecretJwt)

	// ✅ PORT handling (Vercel compatible)
	port := os.Getenv("PORT")
	if port == "" {
		port = cfg.Port
	}
	if port == "" {
		port = "3000"
	}

	server := fmt.Sprintf(":%s", port)

	log.Printf("Server running on port %s", port)

	if err := r.Run(server); err != nil {
		log.Fatal("failed to start server:", err)
	}
}
