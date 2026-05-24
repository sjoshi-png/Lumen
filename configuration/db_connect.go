package configuration

import (
	"context"
	"log"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
)

var DB *pgxpool.Pool

func InitDB() {
	_ = godotenv.Load()

	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		log.Println("ℹ️  DATABASE_URL not set — running in local-session mode (no Postgres needed)")
		DB = nil
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		log.Println("⚠️  Failed to connect to DB, falling back to local-session mode:", err)
		DB = nil
		return
	}

	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		log.Println("⚠️  Failed to ping DB, falling back to local-session mode:", err)
		DB = nil
		return
	}

	DB = pool
	log.Println("✅ Postgres Connected")
}
