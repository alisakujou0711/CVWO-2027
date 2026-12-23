package database

import (
	"context"
	"fmt"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
)

func Connect() (*pgxpool.Pool, error) {

	// Load .env
	err := godotenv.Load()

	if err != nil {
		fmt.Println("Error loading go .env")
		return nil, err
	}

	ctx := context.Background()
	dbURL := os.Getenv("DATABASE_URL")

	// load connection pool
	pool, err := pgxpool.New(ctx, dbURL)

	if err != nil {
		fmt.Println("Error loading connection pool")
		return nil, err
	}

	err = pool.Ping(ctx)
	if err != nil {
		fmt.Println("Error pinging database")
		return nil, err
	}

	return pool, err
}
