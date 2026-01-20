package database

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Database struct {
	pool *pgxpool.Pool
}

type Config struct {
	URL             string
	MaxOpenConns    int32
	MinConns        int32
	ConnMaxLifetime time.Duration
	ConnMaxIdleTime time.Duration
}

func NewDatabase(cfg Config) (*Database, error) {
	poolConfig, err := pgxpool.ParseConfig(cfg.URL)
	if err != nil {
		return nil, fmt.Errorf("error parseando URL de base de datos: %w", err)
	}

	poolConfig.MaxConns = cfg.MaxOpenConns
	poolConfig.MinConns = cfg.MinConns
	poolConfig.MaxConnLifetime = cfg.ConnMaxLifetime
	poolConfig.MaxConnIdleTime = cfg.ConnMaxIdleTime
	poolConfig.HealthCheckPeriod = 1 * time.Minute

	poolConfig.AfterConnect = func(ctx context.Context, conn *pgx.Conn) error {
		log.Printf("Nueva conexión establecida a CockroachDB")
		return nil
	}

	poolConfig.BeforeAcquire = func(ctx context.Context, conn *pgx.Conn) bool {
		return conn.Ping(ctx) == nil
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	pool, err := pgxpool.NewWithConfig(ctx, poolConfig)
	if err != nil {
		return nil, fmt.Errorf("error creando pool de conexiones: %w", err)
	}

	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("error verificando conexión inicial: %w", err)
	}

	log.Printf("✓ Conexión a CockroachDB establecida exitosamente (MaxConns: %d, MinConns: %d)",
		cfg.MaxOpenConns, cfg.MinConns)

	return &Database{pool: pool}, nil
}

func (db *Database) Ping(ctx context.Context) error {
	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	if err := db.pool.Ping(pingCtx); err != nil {
		return fmt.Errorf("ping a base de datos falló: %w", err)
	}

	return nil
}

func (db *Database) Close() {
	if db.pool != nil {
		log.Println("Cerrando conexiones a base de datos...")
		db.pool.Close()
		log.Println("✓ Conexiones cerradas exitosamente")
	}
}

func (db *Database) Pool() *pgxpool.Pool {
	return db.pool
}

func (db *Database) Stats() *pgxpool.Stat {
	return db.pool.Stat()
}

func (db *Database) LogStats() {
	stats := db.pool.Stat()
	log.Printf("Pool Stats - Total: %d, Idle: %d, Acquired: %d, Max: %d",
		stats.TotalConns(),
		stats.IdleConns(),
		stats.AcquiredConns(),
		stats.MaxConns(),
	)
}
