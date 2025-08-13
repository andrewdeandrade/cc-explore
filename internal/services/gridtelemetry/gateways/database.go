package gateways

import (
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/go-kratos/kratos/v2/log"
	_ "github.com/lib/pq"

	"github.com/andrewdeandrade/gridtelemetry/internal/services/gridtelemetry/config"
)

const (
	dbSourcePreviewLength      = 50
	dbSourceDebugPreviewLength = 60
)

// truncateString truncates a string to a maximum length with ellipsis
func truncateString(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen] + "..."
}

// Database wraps the SQL database connection
type Database struct {
	db  *sql.DB
	log *log.Helper
}

// NewDatabase creates a new database connection
func NewDatabase(dbConfig *config.Data_Database, logger log.Logger) (*Database, error) {
	helper := log.NewHelper(logger)

	// Debug: Log the exact database configuration being used
	helper.Errorw("DEBUG: NewDatabase called with configuration",
		"driver", dbConfig.Driver,
		"source_length", len(dbConfig.Source),
		"source_empty", dbConfig.Source == "",
		"source_starts_with_postgres", strings.HasPrefix(dbConfig.Source, "postgres://"),
		"source_preview", truncateString(dbConfig.Source, dbSourcePreviewLength))

	if dbConfig.Source == "" {
		helper.Errorf("Database source is empty - MUST be provided via environment variables")
		helper.Errorf("Set DATA_DATABASE_SOURCE environment variable")
		return nil, fmt.Errorf("database source is required but not provided - check environment variables")
	}

	// Debug: Log right before sql.Open
	helper.Errorf("DEBUG: About to call sql.Open with source: %s", truncateString(dbConfig.Source, dbSourceDebugPreviewLength))

	db, err := sql.Open(dbConfig.Driver, dbConfig.Source)
	if err != nil {
		helper.Errorf("failed to open database: %v", err)
		return nil, err
	}

	// Configure connection pool
	if dbConfig.MaxIdleConns > 0 {
		db.SetMaxIdleConns(int(dbConfig.MaxIdleConns))
	}
	if dbConfig.MaxOpenConns > 0 {
		db.SetMaxOpenConns(int(dbConfig.MaxOpenConns))
	}
	if dbConfig.MaxLifetime > 0 {
		db.SetConnMaxLifetime(time.Duration(dbConfig.MaxLifetime) * time.Second)
	}

	// Test the connection
	if err := db.Ping(); err != nil {
		helper.Errorf("failed to ping database: %v", err)
		if closeErr := db.Close(); closeErr != nil {
			helper.Errorf("failed to close database after ping failure: %v", closeErr)
		}
		return nil, err
	}

	helper.Infow("Database connection established successfully",
		"driver", dbConfig.Driver,
		"max_idle_conns", dbConfig.MaxIdleConns,
		"max_open_conns", dbConfig.MaxOpenConns,
		"max_lifetime_seconds", dbConfig.MaxLifetime)

	return &Database{
		db:  db,
		log: helper,
	}, nil
}

// Close closes the database connection
func (d *Database) Close() error {
	if d.db != nil {
		if err := d.db.Close(); err != nil {
			d.log.Errorf("Failed to close database connection: %v", err)
			return err
		}
		d.log.Info("Database connection closed successfully")
	}
	return nil
}

// DB returns the underlying sql.DB instance
func (d *Database) DB() *sql.DB {
	return d.db
}
