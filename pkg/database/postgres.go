// Package database menyediakan helper koneksi PostgreSQL dengan connection pool standar.
package database

import (
	"context"
	"database/sql"
	"time"

	_ "github.com/lib/pq" // driver PostgreSQL untuk database/sql
)

// NewPostgresDB membuka koneksi PostgreSQL, mengatur pool, dan memverifikasi koneksi dengan Ping.
func NewPostgresDB(dsn string) (*sql.DB, error) {
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, err
	}

	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(10)
	db.SetConnMaxLifetime(5 * time.Minute)
	db.SetConnMaxIdleTime(2 * time.Minute)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		return nil, err
	}

	return db, nil
}
