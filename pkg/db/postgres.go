package pkg

import (
	"registration/config"
	"context"
	"fmt"
	"log"

	"github.com/jackc/pgx/v5/pgxpool"
)

func ConnToDb(ctx context.Context, cfg config.PgConfig) *pgxpool.Pool {
	dsn := fmt.Sprintf("postgres://%s:%s@%s:%d/%s",
		cfg.DB_USER,
		cfg.DB_PASSWORD,
		cfg.DB_HOST,
		cfg.DB_PORT,
		cfg.DB_NAME,
	)
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		log.Fatalf("Database Connection error: %v", err)
	}
	log.Println("database connected doccessfully")
	return pool
}
