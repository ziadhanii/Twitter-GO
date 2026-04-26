package config

import (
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

	if os.Getenv("APP_ENV") != "production" {
		err := godotenv.Load()
		if err != nil {
			log.Println("No .env file found (this is OK in production)")
		}
	}

	log.Println("config loaded")

	cfg := &Config{
		Port:           getEnv("PORT", "3000"),
		DBUrlMigration: getEnv("DATABASE_URL", ""),
		SecretJwt:      getEnv("SECRET_JWT", ""),

		DBHost:     getEnv("BLUEPRINT_DB_HOST", ""),
		DBUser:     getEnv("BLUEPRINT_DB_USERNAME", ""),
		DBName:     getEnv("BLUEPRINT_DB_DATABASE", ""),
		DBPassword: getEnv("BLUEPRINT_DB_PASSWORD", ""),
		DBPort:     getEnv("BLUEPRINT_DB_PORT", "3306"),
	}

	return cfg, nil
}

func getEnv(key, fallback string) string {
	if value, exists := os.LookupEnv(key); exists && value != "" {
		return value
	}
	return fallback
}
