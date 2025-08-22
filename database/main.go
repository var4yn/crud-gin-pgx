package database

import (
	"context"
	"log"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
)

var Db *pgxpool.Pool

// init database
func Init() {

	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		log.Fatal("DATABASE_URL not set")
	}

	var err error
	Db, err = pgxpool.New(context.Background(), dsn)
	if err != nil {
		log.Fatal("DB connect error:", err)
	}

	_, err = Db.Exec(context.Background(), `
		CREATE TABLE IF NOT EXISTS users (
			id SERIAL PRIMARY KEY,
			name TEXT NOT NULL,
			useds INT NOT NULL
		)
	`)
	if err != nil {
		log.Fatalf("Failed to create table: %v\n", err)
	}

}
