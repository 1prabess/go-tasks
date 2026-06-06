package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Port             string
	PostgresHost     string
	PostgresPort     string
	PostgresDB       string
	PostgresUser     string
	PostgresPassword string
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getRequiredEnv(key string) (string, error) {
	v := os.Getenv(key)
	if v == "" {
		return "", fmt.Errorf("missing required env: %s", key)
	}
	return v, nil
}

func Load() (*Config, error) {
	if os.Getenv("APP_ENV") != "production" {
		_ = godotenv.Load()
	}

	host, err := getRequiredEnv("POSTGRES_HOST")
	if err != nil {
		return nil, err
	}

	port, err := getRequiredEnv("POSTGRES_PORT")
	if err != nil {
		return nil, err
	}

	db, err := getRequiredEnv("POSTGRES_DB")
	if err != nil {
		return nil, err
	}

	user, err := getRequiredEnv("POSTGRES_USER")
	if err != nil {
		return nil, err
	}

	password, err := getRequiredEnv("POSTGRES_PASSWORD")
	if err != nil {
		return nil, err
	}

	return &Config{
		Port:             getEnv("PORT", "8080"),
		PostgresHost:     host,
		PostgresPort:     port,
		PostgresDB:       db,
		PostgresUser:     user,
		PostgresPassword: password,
	}, nil
}
