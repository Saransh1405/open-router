package config

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

type Config struct {
	Port         string
	OpenAIAPIKey string
	Environment  string
	DatabaseURL  DatabaseConfig
	JWT          JWTConfig
}

type JWTConfig struct {
	Secret     string        
	Expiry     time.Duration 
}

type DatabaseConfig struct {
	Host                  string
	Port                  string
	User                  string
	Password              string
	Name                  string
	URL                   string
	SSLMode               string
	MaxConnections        int
	MaxIdleConnections    int
	ConnectionMaxLifetime time.Duration
}

func Load() (*Config, error) {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	openAIKey := os.Getenv("OPENAI_API_KEY")
	if openAIKey == "" {
		return nil, fmt.Errorf("OPENAI_API_KEY is required")
	}

	environment := os.Getenv("ENVIRONMENT")
	if environment == "" {
		environment = "development"
	}

	database := DatabaseConfig{
		Host:               os.Getenv("DB_HOST"),
		Port:               os.Getenv("DB_PORT"),
		User:               os.Getenv("DB_USER"),
		Password:           os.Getenv("DB_PASSWORD"),
		URL:                os.Getenv("DB_URL"),
		Name:               os.Getenv("DB_NAME"),
		SSLMode:            os.Getenv("DB_SSL_MODE"),
		MaxConnections:     getEnvAsInt(os.Getenv("DB_MAX_CONNECTIONS"), 25),
		MaxIdleConnections: getEnvAsInt(os.Getenv("DB_MAX_IDLE_CONNECTIONS"), 5),
	}

	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		return nil, fmt.Errorf("JWT_SECRET is required")
	}
	jwtExpiryStr := os.Getenv("JWT_EXPIRY")
	if jwtExpiryStr == "" {
		jwtExpiryStr = "24h"
	}
	jwtExpiry, err := time.ParseDuration(jwtExpiryStr)
	if err != nil {
		jwtExpiry = 24 * time.Hour
	}

	return &Config{
		Port:         port,
		OpenAIAPIKey: openAIKey,
		Environment:  environment,
		DatabaseURL:  database,
		JWT: JWTConfig{
			Secret: jwtSecret,
			Expiry: jwtExpiry,
		},
	}, nil
}

func getEnvAsInt(key string, defaultValue int) int {
	valueStr := os.Getenv(key)
	if valueStr == "" {
		return defaultValue
	}
	value, err := strconv.Atoi(valueStr)
	if err != nil {
		return defaultValue
	}
	return value
}
