package main

import (
	"Twitter/internal/config"
	userHandler "Twitter/internal/handler/user"
	userRepo "Twitter/internal/repository/user"
	userService "Twitter/internal/service/user"
	"Twitter/pkg/internalsql"
	"fmt"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

func main() {
	gin.SetMode(gin.ReleaseMode)
	r := gin.Default()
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
			log.Printf("failed to close database connection: %v", err)
		}
	}()

	// dependencies
	userRepository := userRepo.NewRepository(db)
	userSvc := userService.NewUserService(cfg, userRepository)
	userHdl := userHandler.NewHandler(r, validate, userSvc)

	// middleware debug (optional)
	r.Use(func(c *gin.Context) {
		log.Printf("%s %s", c.Request.Method, c.Request.URL.Path)
		c.Next()
	})

	// routes
	r.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "API is working",
		})
	})

	// register user routes
	userHdl.RouteList(cfg.SecretJwt)

	// run server
	server := fmt.Sprintf(":%s", cfg.Port)
	log.Printf("Server running at http://localhost:%s", cfg.Port)

	if err := r.Run(server); err != nil {
		log.Fatal("failed to start server:", err)
	}
}
