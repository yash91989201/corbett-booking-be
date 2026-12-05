package db

import (
	"fmt"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/jmoiron/sqlx"
	"log/slog"
	"time"
)

const (
	databaseDriver  = "pgx"
	databaseDialect = "postgres"
)

func Init(connection string) (*sqlx.DB, error) {
	database, err := sqlx.Connect(databaseDriver, connection)
	if err != nil {
		return nil, fmt.Errorf("connect to database: %w", err)
	}
	database.SetMaxOpenConns(25)
	database.SetMaxIdleConns(5)
	database.SetConnMaxLifetime(5 * time.Minute)
	if err := database.Ping(); err != nil {
		_ = database.Close()
		return nil, fmt.Errorf("ping database: %w", err)
	}
	slog.Info("database connected", "driver", databaseDriver)
	return database, nil
}

func Close(database *sqlx.DB) error {
	if database != nil {
		return database.Close()
	}
	return nil
}
