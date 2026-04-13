package utils

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

type Config struct {
	Env            string
	ServerPort     int
	ContextTimeout time.Duration
	DBURL          string
	JWTSecret      string
	JWTExpiry      time.Duration
	MigrationsPath string
}

func NewConfig() *Config {
	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		panic("JWT_SECRET environment variable is required")
	}

	dbHost := getEnvOrDefault("DB_HOST", "localhost")
	dbPort := getEnvOrDefault("DB_PORT", "5432")
	dbName := getEnvOrDefault("DB_NAME", "taskflow")
	dbUser := getEnvOrDefault("DB_USER", "taskflow")
	dbPassword := getEnvOrDefault("DB_PASSWORD", "taskflow_secret")
	dbURL := fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s?sslmode=disable",
		dbUser, dbPassword, dbHost, dbPort, dbName,
	)

	serverPort := 8080
	if portStr := os.Getenv("SERVER_PORT"); portStr != "" {
		if p, err := strconv.Atoi(portStr); err == nil {
			serverPort = p
		}
	}

	return &Config{
		Env:            getEnvOrDefault("APP_ENV", "development"),
		ServerPort:     serverPort,
		ContextTimeout: 10 * time.Second,
		DBURL:          dbURL,
		JWTSecret:      jwtSecret,
		JWTExpiry:      24 * time.Hour,
		MigrationsPath: "file://migrations",
	}
}

func getEnvOrDefault(key, defaultValue string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return defaultValue
}
