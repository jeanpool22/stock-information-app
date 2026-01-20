package app

import (
	"fmt"
	"log"
	"time"

	"github.com/jcortesg/stock-information-app/backend/internal/api/handlers"
	"github.com/jcortesg/stock-information-app/backend/internal/database"
	"github.com/jcortesg/stock-information-app/backend/internal/repository"
	"github.com/jcortesg/stock-information-app/backend/internal/services"
	"github.com/jcortesg/stock-information-app/backend/pkg/client"
)

type Dependencies struct {
	Database              *database.Database
	APIClient             *client.Client
	StockHandler          *handlers.StockHandler
	RecommendationHandler *handlers.RecommendationHandler
	HealthHandler         *handlers.HealthHandler
}

func NewDependencies(cfg *Config) (*Dependencies, error) {
	deps := &Dependencies{}

	if err := deps.initDatabase(cfg); err != nil {
		return nil, fmt.Errorf("database initialization failed: %w", err)
	}

	if err := deps.runMigrations(cfg); err != nil {
		deps.Close()
		return nil, fmt.Errorf("migrations failed: %w", err)
	}

	deps.initAPIClient(cfg)
	deps.initHandlers(cfg)

	return deps, nil
}

func (d *Dependencies) initDatabase(cfg *Config) error {
	log.Println("Connecting to database...")

	db, err := database.NewDatabase(database.Config{
		URL:             cfg.Database.URL,
		MaxOpenConns:    25,
		MinConns:        5,
		ConnMaxLifetime: 5 * time.Minute,
		ConnMaxIdleTime: 30 * time.Second,
	})
	if err != nil {
		return err
	}

	d.Database = db
	log.Println("Database connection established")

	return nil
}

func (d *Dependencies) runMigrations(cfg *Config) error {
	log.Println("Running database migrations...")

	migrationsPath := "file://./internal/database/migrations"
	if err := database.RunMigrations(cfg.Database.URL, migrationsPath); err != nil {
		return err
	}

	log.Println("Migrations completed successfully")
	return nil
}

func (d *Dependencies) initAPIClient(cfg *Config) {
	log.Println("Initializing external API client...")

	d.APIClient = client.NewClient(client.Config{
		BaseURL: cfg.API.BaseURL,
		APIKey:  cfg.API.APIKey,
		Timeout: 30 * time.Second,
	})

	log.Println("External API client initialized")
}

func (d *Dependencies) initHandlers(cfg *Config) {
	log.Println("Initializing handlers...")

	stockRepo := repository.NewStockRepository(d.Database.Pool())

	stockService := services.NewStockService(stockRepo, d.APIClient)
	recommendationService := services.NewRecommendationService(stockRepo)

	d.StockHandler = handlers.NewStockHandler(stockService)
	d.RecommendationHandler = handlers.NewRecommendationHandler(recommendationService)
	d.HealthHandler = handlers.NewHealthHandler(d.Database)

	log.Println("Handlers initialized")
}

func (d *Dependencies) Close() {
	log.Println("Closing dependencies...")

	if d.APIClient != nil {
		d.APIClient.Close()
	}

	if d.Database != nil {
		d.Database.Close()
	}

	log.Println("Dependencies closed")
}
