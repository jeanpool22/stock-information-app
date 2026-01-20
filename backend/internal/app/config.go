package app

import (
	"github.com/jcortesg/stock-information-app/backend/internal/config"
)

type Config struct {
	App      AppConfig
	Server   ServerConfig
	Database DatabaseConfig
	API      APIConfig
}

type AppConfig struct {
	Environment string
	LogLevel    string
}

type ServerConfig struct {
	Port string
}

type DatabaseConfig struct {
	URL string
}

type APIConfig struct {
	BaseURL string
	APIKey  string
}

func LoadConfig() (*Config, error) {
	cfg, err := config.LoadConfig()
	if err != nil {
		return nil, err
	}

	return &Config{
		App: AppConfig{
			Environment: cfg.App.Environment,
			LogLevel:    cfg.App.LogLevel,
		},
		Server: ServerConfig{
			Port: cfg.Server.Port,
		},
		Database: DatabaseConfig{
			URL: cfg.Database.URL,
		},
		API: APIConfig{
			BaseURL: cfg.API.BaseURL,
			APIKey:  cfg.API.APIKey,
		},
	}, nil
}

func (c *Config) IsProduction() bool {
	return c.App.Environment == "production"
}
