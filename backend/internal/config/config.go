package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Database DatabaseConfig
	API      APIConfig
	Server   ServerConfig
	App      AppConfig
}

type DatabaseConfig struct {
	URL string
}

type APIConfig struct {
	BaseURL string
	APIKey  string
}

type ServerConfig struct {
	Port string
}

type AppConfig struct {
	Environment string
	LogLevel    string
}

func LoadConfig() (*Config, error) {
	_ = godotenv.Load()

	cfg := &Config{
		Database: DatabaseConfig{
			URL: getEnv("DATABASE_URL", ""),
		},
		API: APIConfig{
			BaseURL: getEnv("EXTERNAL_API_URL", ""),
			APIKey:  getEnv("EXTERNAL_API_KEY", ""),
		},
		Server: ServerConfig{
			Port: getEnv("SERVER_PORT", "8080"),
		},
		App: AppConfig{
			Environment: getEnv("APP_ENV", "development"),
			LogLevel:    getEnv("LOG_LEVEL", "info"),
		},
	}

	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("configuración inválida: %w", err)
	}

	return cfg, nil
}

func (c *Config) Validate() error {
	if c.Database.URL == "" {
		return fmt.Errorf("DATABASE_URL es requerida")
	}

	if c.API.BaseURL == "" {
		return fmt.Errorf("EXTERNAL_API_URL es requerida")
	}
	if c.API.APIKey == "" {
		return fmt.Errorf("EXTERNAL_API_KEY es requerida")
	}

	validEnvs := map[string]bool{
		"development": true,
		"production":  true,
		"test":        true,
	}
	if !validEnvs[c.App.Environment] {
		return fmt.Errorf("APP_ENV debe ser: development, production o test")
	}

	validLevels := map[string]bool{
		"debug": true,
		"info":  true,
		"warn":  true,
		"error": true,
	}
	if !validLevels[c.App.LogLevel] {
		return fmt.Errorf("LOG_LEVEL debe ser: debug, info, warn o error")
	}

	return nil
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
