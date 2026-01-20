package database

import (
	"database/sql"
	"errors"
	"fmt"
	"log"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/cockroachdb"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	_ "github.com/jackc/pgx/v5/stdlib"
)

func RunMigrations(databaseURL, migrationsPath string) error {
	log.Println("Iniciando ejecución de migraciones...")

	db, err := sql.Open("pgx", databaseURL)
	if err != nil {
		return fmt.Errorf("error abriendo conexión SQL: %w", err)
	}
	defer db.Close()

	driver, err := cockroachdb.WithInstance(db, &cockroachdb.Config{})
	if err != nil {
		return fmt.Errorf("error creando driver de migraciones: %w", err)
	}

	m, err := migrate.NewWithDatabaseInstance(
		migrationsPath,
		"cockroachdb",
		driver,
	)
	if err != nil {
		return fmt.Errorf("error inicializando migrate: %w", err)
	}

	currentVersion, dirty, err := m.Version()
	if err != nil && !errors.Is(err, migrate.ErrNilVersion) {
		return fmt.Errorf("error obteniendo versión actual: %w", err)
	}

	if dirty {
		return fmt.Errorf("la base de datos está en estado dirty (versión %d) - ejecutar rollback manual", currentVersion)
	}

	if !errors.Is(err, migrate.ErrNilVersion) {
		log.Printf("Versión actual de schema: %d", currentVersion)
	} else {
		log.Println("No hay migraciones previas aplicadas")
	}

	if err := m.Up(); err != nil {
		if errors.Is(err, migrate.ErrNoChange) {
			log.Println("✓ Base de datos ya está actualizada - no hay migraciones nuevas")
			return nil
		}
		return fmt.Errorf("error ejecutando migraciones: %w", err)
	}

	newVersion, _, err := m.Version()
	if err != nil {
		return fmt.Errorf("error obteniendo nueva versión: %w", err)
	}

	log.Printf("✓ Migraciones completadas exitosamente - versión actual: %d", newVersion)
	return nil
}

func RollbackMigration(databaseURL, migrationsPath string, steps int) error {
	log.Printf("Iniciando rollback de %d migración(es)...", steps)

	db, err := sql.Open("pgx", databaseURL)
	if err != nil {
		return fmt.Errorf("error abriendo conexión SQL: %w", err)
	}
	defer db.Close()

	driver, err := cockroachdb.WithInstance(db, &cockroachdb.Config{})
	if err != nil {
		return fmt.Errorf("error creando driver de migraciones: %w", err)
	}

	m, err := migrate.NewWithDatabaseInstance(migrationsPath, "cockroachdb", driver)
	if err != nil {
		return fmt.Errorf("error inicializando migrate: %w", err)
	}

	currentVersion, _, err := m.Version()
	if err != nil {
		if errors.Is(err, migrate.ErrNilVersion) {
			return fmt.Errorf("no hay migraciones para revertir")
		}
		return fmt.Errorf("error obteniendo versión actual: %w", err)
	}

	log.Printf("Versión actual: %d", currentVersion)

	if err := m.Steps(-steps); err != nil {
		return fmt.Errorf("error ejecutando rollback: %w", err)
	}

	newVersion, _, err := m.Version()
	if err != nil && !errors.Is(err, migrate.ErrNilVersion) {
		return fmt.Errorf("error obteniendo nueva versión: %w", err)
	}

	if errors.Is(err, migrate.ErrNilVersion) {
		log.Println("✓ Rollback completado - todas las migraciones revertidas")
	} else {
		log.Printf("✓ Rollback completado - versión actual: %d", newVersion)
	}

	return nil
}

func MigrationVersion(databaseURL, migrationsPath string) (uint, bool, error) {
	db, err := sql.Open("pgx", databaseURL)
	if err != nil {
		return 0, false, fmt.Errorf("error abriendo conexión SQL: %w", err)
	}
	defer db.Close()

	driver, err := cockroachdb.WithInstance(db, &cockroachdb.Config{})
	if err != nil {
		return 0, false, fmt.Errorf("error creando driver de migraciones: %w", err)
	}

	m, err := migrate.NewWithDatabaseInstance(migrationsPath, "cockroachdb", driver)
	if err != nil {
		return 0, false, fmt.Errorf("error inicializando migrate: %w", err)
	}

	version, dirty, err := m.Version()
	if err != nil && !errors.Is(err, migrate.ErrNilVersion) {
		return 0, false, fmt.Errorf("error obteniendo versión: %w", err)
	}

	return version, dirty, nil
}
