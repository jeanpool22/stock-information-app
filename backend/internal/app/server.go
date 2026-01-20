package app

import (
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jcortesg/stock-information-app/backend/internal/api/middleware"
	"github.com/jcortesg/stock-information-app/backend/internal/api/routes"
)

type HTTPServerConfig struct {
	Port         string
	ReadTimeout  time.Duration
	WriteTimeout time.Duration
	IdleTimeout  time.Duration
}

func NewServer(cfg *Config, deps *Dependencies) (*http.Server, error) {
	router := newRouter(cfg, deps)

	serverCfg := defaultHTTPServerConfig(cfg.Server.Port)

	return &http.Server{
		Addr:         ":" + serverCfg.Port,
		Handler:      router,
		ReadTimeout:  serverCfg.ReadTimeout,
		WriteTimeout: serverCfg.WriteTimeout,
		IdleTimeout:  serverCfg.IdleTimeout,
	}, nil
}

func defaultHTTPServerConfig(port string) HTTPServerConfig {
	return HTTPServerConfig{
		Port:         port,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}
}

func newRouter(cfg *Config, deps *Dependencies) *gin.Engine {
	setGinMode(cfg)

	router := gin.New()

	configureMiddleware(router)
	configureRoutes(router, deps)

	return router
}

func setGinMode(cfg *Config) {
	if cfg.IsProduction() {
		gin.SetMode(gin.ReleaseMode)
	} else {
		gin.SetMode(gin.DebugMode)
	}
}

func configureMiddleware(router *gin.Engine) {
	log.Println("Configuring middleware...")

	router.Use(gin.Recovery())
	router.Use(middleware.RequestLogger())
	router.Use(middleware.CORS())
	router.Use(middleware.SecurityHeaders())

	log.Println("Middleware configured")
}

func configureRoutes(router *gin.Engine, deps *Dependencies) {
	log.Println("Configuring routes...")

	routes.SetupHealthRoutes(router, deps.HealthHandler)
	routes.SetupStockRoutes(router, deps.StockHandler)
	routes.SetupRecommendationRoutes(router, deps.RecommendationHandler)

	log.Println("Routes configured")
}
