package db

import (
	"fmt"
	"log"
	"rubicon/config"

	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq" // pq is required by sqlx for postgres driver
)

type DBConfig struct {
	Host     string
	User     string
	Password string
	Dbname   string
}

func LoadDBConfig() (*DBConfig, error) {
	log.Printf("Loading DB config")
	return &DBConfig{
		Host: config.GetEnv("DB_HOST"),
		User: config.GetEnv("DB_USER"),
		Password: config.GetEnv("DB_PASSWORD"),
		Dbname: config.GetEnv("DB_NAME"),
	}, nil
}

func BuildConnStr(cfg *DBConfig) string {
	return fmt.Sprintf("host=%s user=%s password=%s dbname=%s sslmode=disable",
		cfg.Host, cfg.User, cfg.Password, cfg.Dbname)
}

// InitDB initializes the database connection using the provided configuration
func InitDB(cfg *DBConfig) (*sqlx.DB, error) {
	connStr := BuildConnStr(cfg)

	db, err := sqlx.Connect("postgres", connStr)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to PostgreSQL: %w", err)
	}

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping PostgreSQL: %w", err)
	}

	log.Println("Connected to Postgres")
	return db, nil
}

// ConnDB loads the configuration and initializes the database connection
func ConnDB() (*sqlx.DB, error) {
	cfg, err := LoadDBConfig()
	if err != nil {
		return nil, fmt.Errorf("load config failed: %w", err)
	}

	db, err := InitDB(cfg)
	if err != nil {
		return nil, fmt.Errorf("connection to Postgres failed: %w", err)
	}

	return db, nil
}

// CloseDB safely closes the database connection
func CloseDB(db *sqlx.DB) {
	if db != nil {
		if err := db.Close(); err != nil {
			log.Printf("Error closing database: %v", err)
		}
	}
}