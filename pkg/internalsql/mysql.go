package internalsql

import (
	"Twitter/internal/config"
	"context"
	"database/sql"
	"fmt"
	"log"
	"time"

	_ "github.com/go-sql-driver/mysql"
)

func ConnectMySQL(cfg *config.Config) (*sql.DB, error) {

	log.Println("Initializing MySQL connection")
	log.Println("DBHost:", cfg.DBHost)
	log.Println("DBPort:", cfg.DBPort)

	dsn := fmt.Sprintf(
		"%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=true&loc=Local&tls=skip-verify&timeout=5s&readTimeout=5s&writeTimeout=5s",
		cfg.DBUser,
		cfg.DBPassword,
		cfg.DBHost,
		cfg.DBPort,
		cfg.DBName,
	)

	log.Println("Connecting to MySQL database")

	db, err := sql.Open("mysql", dsn)
	if err != nil {
		log.Println("Failed to open DB connection:", err)
		return nil, err
	}

	log.Println("Pinging database...")

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		log.Println("Database unreachable:", err)
		return nil, err
	}

	log.Println("MySQL connected successfully")

	// Pool settings
	db.SetConnMaxLifetime(3 * time.Minute)
	db.SetMaxIdleConns(10)
	db.SetMaxOpenConns(25)

	log.Println("Connection pool configured")

	return db, nil
}
