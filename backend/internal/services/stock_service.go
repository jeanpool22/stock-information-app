package services

import (
	"context"
	"fmt"
	"log"
	"strings"

	"github.com/google/uuid"
	"github.com/jcortesg/stock-information-app/backend/internal/models"
	"github.com/jcortesg/stock-information-app/backend/internal/repository"
	"github.com/jcortesg/stock-information-app/backend/pkg/client"
)

type StockService interface {
	SyncStocksFromAPI(ctx context.Context) (int, error)
	GetStockByID(ctx context.Context, id uuid.UUID) (*models.Stock, error)
	GetStocks(ctx context.Context, page, pageSize int) ([]*models.Stock, int, error)
	GetStocksWithFilters(ctx context.Context, params StockQueryParams) ([]*models.Stock, int, error)
	GetStocksByTicker(ctx context.Context, ticker string) ([]*models.Stock, error)
	GetTotalCount(ctx context.Context) (int, error)
}

type StockQueryParams struct {
	Page      int
	PageSize  int
	Search    string
	SortBy    string
	SortOrder string
}

type stockService struct {
	stockRepo repository.StockRepository
	apiClient *client.Client
}

func NewStockService(repo repository.StockRepository, apiClient *client.Client) StockService {
	return &stockService{
		stockRepo: repo,
		apiClient: apiClient,
	}
}

func (s *stockService) SyncStocksFromAPI(ctx context.Context) (int, error) {
	log.Println("Iniciando sincronización con API externa...")

	externalStocks, err := s.apiClient.FetchAllStocks(ctx)
	if err != nil {
		return 0, fmt.Errorf("error obteniendo stocks de API externa: %w", err)
	}

	log.Printf("Obtenidos %d stocks de la API externa", len(externalStocks))

	if len(externalStocks) == 0 {
		log.Println("Advertencia: la API no retornó stocks")
		return 0, nil
	}

	var stocks []*models.Stock
	var conversionErrors int

	for i, extStock := range externalStocks {
		stock, err := models.FromExternalStock(&extStock)
		if err != nil {
			log.Printf("Error convirtiendo stock #%d (ticker: %s): %v",
				i+1, extStock.Ticker, err)
			conversionErrors++
			continue
		}
		stocks = append(stocks, stock)
	}

	if conversionErrors > 0 {
		log.Printf("Advertencia: %d stocks no pudieron ser convertidos", conversionErrors)
	}

	if len(stocks) == 0 {
		return 0, fmt.Errorf("no hay stocks válidos para insertar (todos fallaron conversión)")
	}

	log.Printf("Stocks válidos para insertar: %d de %d totales", len(stocks), len(externalStocks))

	insertedCount, err := s.stockRepo.BulkInsert(ctx, stocks)
	if err != nil {
		return 0, fmt.Errorf("error insertando stocks en BD: %w", err)
	}

	duplicates := len(stocks) - insertedCount
	if duplicates > 0 {
		log.Printf("Sincronización completada: %d stocks insertados, %d duplicados omitidos automáticamente",
			insertedCount, duplicates)
	} else {
		log.Printf("Sincronización completada: %d stocks insertados (sin duplicados)",
			insertedCount)
	}

	return insertedCount, nil
}

func (s *stockService) GetStockByID(ctx context.Context, id uuid.UUID) (*models.Stock, error) {
	stock, err := s.stockRepo.FindByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("error obteniendo stock por ID: %w", err)
	}
	return stock, nil
}

func (s *stockService) GetStocks(ctx context.Context, page, pageSize int) ([]*models.Stock, int, error) {
	if page < 1 {
		log.Printf("Advertencia: page=%d inválido, usando page=1", page)
		page = 1
	}

	if pageSize < 1 || pageSize > 100 {
		log.Printf("Advertencia: pageSize=%d inválido, usando pageSize=20", pageSize)
		pageSize = 20
	}

	offset := (page - 1) * pageSize

	stocks, err := s.stockRepo.FindAll(ctx, pageSize, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("error obteniendo stocks: %w", err)
	}

	totalCount, err := s.stockRepo.Count(ctx)
	if err != nil {
		return nil, 0, fmt.Errorf("error obteniendo total count: %w", err)
	}

	return stocks, totalCount, nil
}

func (s *stockService) GetStocksByTicker(ctx context.Context, ticker string) ([]*models.Stock, error) {
	if ticker == "" {
		return nil, fmt.Errorf("ticker es requerido")
	}

	stocks, err := s.stockRepo.FindByTicker(ctx, ticker)
	if err != nil {
		return nil, fmt.Errorf("error obteniendo stocks por ticker: %w", err)
	}

	return stocks, nil
}

func (s *stockService) GetTotalCount(ctx context.Context) (int, error) {
	count, err := s.stockRepo.Count(ctx)
	if err != nil {
		return 0, fmt.Errorf("error obteniendo total count: %w", err)
	}
	return count, nil
}

func (s *stockService) GetStocksWithFilters(ctx context.Context, params StockQueryParams) ([]*models.Stock, int, error) {
	if params.Page < 1 {
		log.Printf("Advertencia: page=%d inválido, usando page=1", params.Page)
		params.Page = 1
	}

	if params.PageSize < 1 || params.PageSize > 100 {
		log.Printf("Advertencia: pageSize=%d inválido, usando pageSize=20", params.PageSize)
		params.PageSize = 20
	}

	validSortFields := map[string]bool{
		"ticker":       true,
		"company_name": true,
		"target_from":  true,
		"target_to":    true,
		"created_at":   true,
	}

	if !validSortFields[params.SortBy] {
		log.Printf("Advertencia: sortBy=%s inválido, usando 'ticker'", params.SortBy)
		params.SortBy = "ticker"
	}

	params.SortOrder = strings.ToUpper(params.SortOrder)
	if params.SortOrder != "ASC" && params.SortOrder != "DESC" {
		log.Printf("Advertencia: sortOrder=%s inválido, usando 'DESC'", params.SortOrder)
		params.SortOrder = "DESC"
	}

	offset := (params.Page - 1) * params.PageSize

	filterParams := repository.FilterParams{
		Search:    params.Search,
		SortBy:    params.SortBy,
		SortOrder: params.SortOrder,
		Limit:     params.PageSize,
		Offset:    offset,
	}

	stocks, err := s.stockRepo.FindAllWithFilters(ctx, filterParams)
	if err != nil {
		return nil, 0, fmt.Errorf("error obteniendo stocks con filtros: %w", err)
	}

	totalCount, err := s.stockRepo.CountWithFilters(ctx, params.Search)
	if err != nil {
		return nil, 0, fmt.Errorf("error obteniendo total count con filtros: %w", err)
	}

	return stocks, totalCount, nil
}
