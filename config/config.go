package config

import (
    "log"
    "os"
    "path/filepath"

    "github.com/joho/godotenv"
)

func LoadEnv() {
	rootDir, err := os.Getwd()
	if err != nil {
		log.Fatalf("Error getting current working directory: %v", err)
	}

	envPath := filepath.Join(rootDir, ".env")
	err = godotenv.Load(envPath)
	if err != nil {
        log.Fatalf("Error loading dotenv file: %v", err)
    }
    log.Println("Env Loaded :)")
}

func GetEnv(key string) string {
    return os.Getenv(key)
}