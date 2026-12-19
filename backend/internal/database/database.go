// Package database opens the PostgreSQL connection pool.
package database

import (
	"database/sql"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
)

// Open prepares a connection pool. Connections are created lazily, on the first
// query, so this does not fail when PostgreSQL is down.
//
// It returns the standard *sql.DB, which the Ent ORM can use directly.
func Open(databaseURL string) (*sql.DB, error) {
	connConfig, err := pgx.ParseConfig(databaseURL)
	if err != nil {
		// The original error is left out because it can contain the connection string.
		return nil, errors.New("DATABASE_URL is not a valid PostgreSQL connection string")
	}

	db := stdlib.OpenDB(*connConfig)

	// Pool limits: reuse connections, but never exhaust PostgreSQL.
	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(10)
	db.SetConnMaxLifetime(30 * time.Minute)

	return db, nil
}
