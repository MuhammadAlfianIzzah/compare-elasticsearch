package database

import (
	"database/sql"
	"fmt"
	"log"
	"net/url"
	"strings"

	_ "github.com/lib/pq"
	"product-search-benchmark/config"
)

var DB *sql.DB

func Connect(cfg *config.Config) {
	// Extract database name from URL
	dbName := extractDBName(cfg.DatabaseURL)

	// Connect to default "postgres" database to create target DB if needed
	defaultURL := replaceDBName(cfg.DatabaseURL, "postgres")
	tempDB, err := sql.Open("postgres", defaultURL)
	if err != nil {
		log.Fatalf("Failed to connect to postgres: %v", err)
	}
	defer tempDB.Close()

	if err = tempDB.Ping(); err != nil {
		log.Fatalf("Failed to ping postgres: %v", err)
	}

	// Check if database exists
	var exists bool
	err = tempDB.QueryRow("SELECT EXISTS(SELECT 1 FROM pg_database WHERE datname = $1)", dbName).Scan(&exists)
	if err != nil {
		log.Fatalf("Failed to check database: %v", err)
	}

	// Create database if not exists
	if !exists {
		_, err = tempDB.Exec(fmt.Sprintf("CREATE DATABASE %s", dbName))
		if err != nil {
			log.Fatalf("Failed to create database: %v", err)
		}
		fmt.Printf("✅ Database '%s' created\n", dbName)
	}

	// Connect to target database
	DB, err = sql.Open("postgres", cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	if err = DB.Ping(); err != nil {
		log.Fatalf("Failed to ping database: %v", err)
	}

	DB.SetMaxOpenConns(25)
	DB.SetMaxIdleConns(10)

	fmt.Println("✅ Connected to PostgreSQL")
}

func Migrate() {
	query := `
	CREATE TABLE IF NOT EXISTS products (
		id BIGSERIAL PRIMARY KEY,
		name VARCHAR(500) NOT NULL,
		slug VARCHAR(500) NOT NULL UNIQUE,
		description TEXT DEFAULT '',
		brand VARCHAR(200) DEFAULT '',
		category VARCHAR(200) DEFAULT '',
		tags TEXT DEFAULT '',
		price DOUBLE PRECISION DEFAULT 0,
		stock INTEGER DEFAULT 0,
		rating REAL DEFAULT 0,
		sold_count INTEGER DEFAULT 0,
		status VARCHAR(50) DEFAULT 'active',
		image_url TEXT DEFAULT '',
		created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
		updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
	);

	CREATE INDEX IF NOT EXISTS idx_products_name ON products USING gin(to_tsvector('simple', name));
	CREATE INDEX IF NOT EXISTS idx_products_brand ON products(brand);
	CREATE INDEX IF NOT EXISTS idx_products_category ON products(category);
	CREATE INDEX IF NOT EXISTS idx_products_status ON products(status);
	CREATE INDEX IF NOT EXISTS idx_products_price ON products(price);
	CREATE INDEX IF NOT EXISTS idx_products_rating ON products(rating);
	CREATE INDEX IF NOT EXISTS idx_products_slug ON products(slug);
	`

	_, err := DB.Exec(query)
	if err != nil {
		log.Fatalf("Failed to migrate database: %v", err)
	}

	fmt.Println("✅ Database migrated")
}

// extractDBName gets database name from connection URL
func extractDBName(databaseURL string) string {
	u, err := url.Parse(databaseURL)
	if err != nil {
		log.Fatalf("Invalid database URL: %v", err)
	}
	return strings.TrimPrefix(u.Path, "/")
}

// replaceDBName replaces database name in connection URL
func replaceDBName(databaseURL, newDB string) string {
	u, err := url.Parse(databaseURL)
	if err != nil {
		log.Fatalf("Invalid database URL: %v", err)
	}
	u.Path = "/" + newDB
	return u.String()
}
