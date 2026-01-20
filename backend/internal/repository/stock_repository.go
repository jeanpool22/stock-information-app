package repository

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jcortesg/stock-information-app/backend/internal/models"
)

const stockSelectColumns = `
	id, created_at, updated_at,
	ticker, company_name, target_from, target_to,
	analyst_firm, action, rating_prior, rating_current,
	published_at, external_id, raw_data
`

type StockRepository interface {
	Create(ctx context.Context, stock *models.Stock) error
	FindByID(ctx context.Context, id uuid.UUID) (*models.Stock, error)
	FindAll(ctx context.Context, limit, offset int) ([]*models.Stock, error)
	FindAllWithFilters(ctx context.Context, params FilterParams) ([]*models.Stock, error)
	Count(ctx context.Context) (int, error)
	CountWithFilters(ctx context.Context, search string) (int, error)
	BulkInsert(ctx context.Context, stocks []*models.Stock) (int, error)
	FindByExternalID(ctx context.Context, externalID string) (*models.Stock, error)
	FindByTicker(ctx context.Context, ticker string) ([]*models.Stock, error)
}

type FilterParams struct {
	Search    string
	SortBy    string
	SortOrder string
	Limit     int
	Offset    int
}

type stockRepository struct {
	db *pgxpool.Pool
}

func NewStockRepository(db *pgxpool.Pool) StockRepository {
	return &stockRepository{db: db}
}

func scanStock(row pgx.Row) (*models.Stock, error) {
	stock := &models.Stock{}
	err := row.Scan(
		&stock.ID,
		&stock.CreatedAt,
		&stock.UpdatedAt,
		&stock.Ticker,
		&stock.CompanyName,
		&stock.TargetFrom,
		&stock.TargetTo,
		&stock.AnalystFirm,
		&stock.Action,
		&stock.RatingPrior,
		&stock.RatingCurrent,
		&stock.PublishedAt,
		&stock.ExternalID,
		&stock.RawData,
	)
	if err != nil {
		return nil, err
	}
	return stock, nil
}

func scanStocks(rows pgx.Rows) ([]*models.Stock, error) {
	stocks := make([]*models.Stock, 0)
	for rows.Next() {
		stock := &models.Stock{}
		err := rows.Scan(
			&stock.ID,
			&stock.CreatedAt,
			&stock.UpdatedAt,
			&stock.Ticker,
			&stock.CompanyName,
			&stock.TargetFrom,
			&stock.TargetTo,
			&stock.AnalystFirm,
			&stock.Action,
			&stock.RatingPrior,
			&stock.RatingCurrent,
			&stock.PublishedAt,
			&stock.ExternalID,
			&stock.RawData,
		)
		if err != nil {
			return nil, fmt.Errorf("error al escanear stock: %w", err)
		}
		stocks = append(stocks, stock)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error al iterar stocks: %w", err)
	}
	return stocks, nil
}

func (r *stockRepository) Create(ctx context.Context, stock *models.Stock) error {
	query := `
		INSERT INTO stocks (
			id, ticker, company_name, target_from, target_to,
			analyst_firm, action, rating_prior, rating_current,
			published_at, external_id, raw_data,
			created_at, updated_at
		) VALUES (
			gen_random_uuid(), $1, $2, $3, $4,
			$5, $6, $7, $8,
			$9, $10, $11,
			NOW(), NOW()
		)
		RETURNING id, created_at, updated_at
	`

	err := r.db.QueryRow(ctx, query,
		stock.Ticker,
		stock.CompanyName,
		stock.TargetFrom,
		stock.TargetTo,
		stock.AnalystFirm,
		stock.Action,
		stock.RatingPrior,
		stock.RatingCurrent,
		stock.PublishedAt,
		stock.ExternalID,
		stock.RawData,
	).Scan(&stock.ID, &stock.CreatedAt, &stock.UpdatedAt)

	if err != nil {
		return fmt.Errorf("error al crear stock: %w", err)
	}

	return nil
}

func (r *stockRepository) FindByID(ctx context.Context, id uuid.UUID) (*models.Stock, error) {
	query := fmt.Sprintf(`SELECT %s FROM stocks WHERE id = $1`, stockSelectColumns)

	stock, err := scanStock(r.db.QueryRow(ctx, query, id))
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("stock con ID %s no encontrado", id)
		}
		return nil, fmt.Errorf("error al buscar stock por ID: %w", err)
	}

	return stock, nil
}

func (r *stockRepository) FindAll(ctx context.Context, limit, offset int) ([]*models.Stock, error) {
	query := fmt.Sprintf(`
		SELECT %s FROM stocks
		ORDER BY published_at DESC NULLS LAST, created_at DESC
		LIMIT $1 OFFSET $2
	`, stockSelectColumns)

	rows, err := r.db.Query(ctx, query, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("error al consultar stocks: %w", err)
	}
	defer rows.Close()

	return scanStocks(rows)
}

func (r *stockRepository) Count(ctx context.Context) (int, error) {
	query := `SELECT COUNT(*) FROM stocks`

	var count int
	err := r.db.QueryRow(ctx, query).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("error al contar stocks: %w", err)
	}

	return count, nil
}

func (r *stockRepository) BulkInsert(ctx context.Context, stocks []*models.Stock) (int, error) {
	if len(stocks) == 0 {
		return 0, nil
	}

	fmt.Printf("✅ BulkInsert: Iniciando inserción de %d stocks...\n", len(stocks))

	batch := &pgx.Batch{}

	insertQuery := `
		INSERT INTO stocks (
			id, ticker, company_name, target_from, target_to,
			analyst_firm, action, rating_prior, rating_current,
			published_at, external_id, raw_data,
			created_at, updated_at
		) VALUES (
			gen_random_uuid(), $1, $2, $3, $4,
			$5, $6, $7, $8,
			$9, $10, $11,
			NOW(), NOW()
		)
		ON CONFLICT (external_id) DO NOTHING
	`

	for _, s := range stocks {
		batch.Queue(insertQuery,
			s.Ticker,
			s.CompanyName,
			s.TargetFrom,
			s.TargetTo,
			s.AnalystFirm,
			s.Action,
			s.RatingPrior,
			s.RatingCurrent,
			s.PublishedAt,
			s.ExternalID,
			s.RawData,
		)
	}

	fmt.Printf("🔄 BulkInsert: Ejecutando batch de %d comandos INSERT...\n", batch.Len())

	batchResults := r.db.SendBatch(ctx, batch)
	defer batchResults.Close()

	insertedCount := 0
	for i := 0; i < len(stocks); i++ {
		_, err := batchResults.Exec()
		if err != nil {
			fmt.Printf("⚠️  BulkInsert: Error en stock %d: %v\n", i, err)
			continue
		}
		insertedCount++
	}

	fmt.Printf("✅ BulkInsert: Insertados %d stocks de %d totales\n", insertedCount, len(stocks))

	duplicates := len(stocks) - insertedCount
	if duplicates > 0 {
		fmt.Printf("ℹ️  BulkInsert: %d duplicados ignorados\n", duplicates)
	}

	return insertedCount, nil
}

func (r *stockRepository) FindByExternalID(ctx context.Context, externalID string) (*models.Stock, error) {
	query := fmt.Sprintf(`SELECT %s FROM stocks WHERE external_id = $1`, stockSelectColumns)

	stock, err := scanStock(r.db.QueryRow(ctx, query, externalID))
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("error al buscar stock por external_id: %w", err)
	}

	return stock, nil
}

func (r *stockRepository) FindByTicker(ctx context.Context, ticker string) ([]*models.Stock, error) {
	query := fmt.Sprintf(`
		SELECT %s FROM stocks
		WHERE ticker = $1
		ORDER BY published_at DESC NULLS LAST, created_at DESC
	`, stockSelectColumns)

	rows, err := r.db.Query(ctx, query, ticker)
	if err != nil {
		return nil, fmt.Errorf("error al consultar stocks por ticker: %w", err)
	}
	defer rows.Close()

	return scanStocks(rows)
}

func (r *stockRepository) FindAllWithFilters(ctx context.Context, params FilterParams) ([]*models.Stock, error) {
	query := fmt.Sprintf(`SELECT %s FROM stocks`, stockSelectColumns)

	args := []interface{}{}
	argPosition := 1

	if params.Search != "" {
		query += fmt.Sprintf(` WHERE (ticker ILIKE $%d OR company_name ILIKE $%d)`, argPosition, argPosition)
		searchPattern := "%" + params.Search + "%"
		args = append(args, searchPattern)
		argPosition++
	}

	query += fmt.Sprintf(` ORDER BY %s %s NULLS LAST`, params.SortBy, params.SortOrder)
	query += fmt.Sprintf(` LIMIT $%d OFFSET $%d`, argPosition, argPosition+1)
	args = append(args, params.Limit, params.Offset)

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("error al consultar stocks con filtros: %w", err)
	}
	defer rows.Close()

	return scanStocks(rows)
}

func (r *stockRepository) CountWithFilters(ctx context.Context, search string) (int, error) {
	var query string
	var args []interface{}

	if search != "" {
		query = `
			SELECT COUNT(*)
			FROM stocks
			WHERE (ticker ILIKE $1 OR company_name ILIKE $1)
		`
		searchPattern := "%" + search + "%"
		args = append(args, searchPattern)
	} else {
		query = `SELECT COUNT(*) FROM stocks`
	}

	var count int
	err := r.db.QueryRow(ctx, query, args...).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("error al contar stocks con filtros: %w", err)
	}

	return count, nil
}
