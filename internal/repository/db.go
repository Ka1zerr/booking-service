package repository

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/pgx/v5"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	"github.com/jackc/pgx/v5/pgxpool"

	"room-booking/migrations"
)

// DB wraps a pgxpool.Pool for all repository operations.
type DB struct {
	Pool *pgxpool.Pool
}

// NewDB connects to PostgreSQL and runs migrations.
func NewDB(ctx context.Context, databaseURL string) (*DB, error) {
	var pool *pgxpool.Pool
	var err error

	// Retry connection (wait for postgres to be ready in Docker)
	for i := 0; i < 30; i++ {
		pool, err = pgxpool.New(ctx, databaseURL)
		if err == nil {
			if pingErr := pool.Ping(ctx); pingErr == nil {
				break
			}
		}
		log.Printf("Waiting for database... attempt %d/30", i+1)
		time.Sleep(2 * time.Second)
	}
	if err != nil {
		return nil, fmt.Errorf("connect to database: %w", err)
	}
	if pingErr := pool.Ping(ctx); pingErr != nil {
		return nil, fmt.Errorf("ping database: %w", pingErr)
	}

	log.Println("Connected to database")

	// Run migrations
	if err := runMigrations(databaseURL); err != nil {
		log.Printf("Migration warning: %v", err)
	}

	return &DB{Pool: pool}, nil
}

func runMigrations(databaseURL string) error {
	src, err := iofs.New(migrations.FS, ".")
	if err != nil {
		return fmt.Errorf("create migration source: %w", err)
	}

	// golang-migrate pgx5 driver uses "pgx5://" scheme
	migrateURL := "pgx5" + databaseURL[len("postgres"):]

	m, err := migrate.NewWithSourceInstance("iofs", src, migrateURL)
	if err != nil {
		return fmt.Errorf("create migrate instance: %w", err)
	}

	if err := m.Up(); err != nil && err != migrate.ErrNoChange {
		return fmt.Errorf("run migrations: %w", err)
	}

	log.Println("Migrations applied successfully")
	return nil
}

func (db *DB) Close() {
	db.Pool.Close()
}
