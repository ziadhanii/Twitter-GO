package config

import (
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Port           string
	DBUrlMigration string
	SecretJwt      string

	DBHost     string
	DBUser     string
	DBName     string
	DBPassword string
	DBPort     string
}

func LoadConfig() (*Config, error) {

	err := godotenv.Load()

	if err != nil {
		return nil, fmt.Errorf("failed to load .env file: %w", err)
	}

	log.Println("config loaded")

	return &Config{
		Port:           os.Getenv("PORT"),
		DBUrlMigration: os.Getenv("DATABASE_URL"),
		SecretJwt:      os.Getenv("SECRET_JWT"),

		DBHost:     os.Getenv("BLUEPRINT_DB_HOST"),
		DBUser:     os.Getenv("BLUEPRINT_DB_USERNAME"),
		DBName:     os.Getenv("BLUEPRINT_DB_DATABASE"),
		DBPassword: os.Getenv("BLUEPRINT_DB_PASSWORD"),
		DBPort:     os.Getenv("BLUEPRINT_DB_PORT"),
	}, nil
}
