package models

import "time"

type Product struct {
	ID          int64     `json:"id"`
	Name        string    `json:"name"`
	Slug        string    `json:"slug"`
	Description string    `json:"description"`
	Brand       string    `json:"brand"`
	Category    string    `json:"category"`
	Tags        string    `json:"tags"`
	Price       float64   `json:"price"`
	Stock       int       `json:"stock"`
	Rating      float32   `json:"rating"`
	SoldCount   int       `json:"sold_count"`
	Status      string    `json:"status"`
	ImageURL    string    `json:"image_url"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type SearchRequest struct {
	Keyword  string  `json:"keyword"`
	Category string  `json:"category"`
	Brand    string  `json:"brand"`
	PriceMin float64 `json:"price_min"`
	PriceMax float64 `json:"price_max"`
	Rating   float32 `json:"rating"`
	Status   string  `json:"status"`
	SortBy   string  `json:"sort_by"`
	Page     int     `json:"page"`
	Limit    int     `json:"limit"`
}

type SearchResponse struct {
	Source     string    `json:"source"`
	DurationMs float64   `json:"duration_ms"`
	Total      int64     `json:"total"`
	Page       int       `json:"page"`
	Limit      int       `json:"limit"`
	Data       []Product `json:"data"`
}

type CompareResponse struct {
	Keyword       string         `json:"keyword"`
	Postgres      SearchResponse `json:"postgres"`
	Elasticsearch SearchResponse `json:"elasticsearch"`
	Winner        string         `json:"winner"`
}

type DashboardResponse struct {
	TotalPostgres      int64  `json:"total_postgres"`
	TotalElastic       int64  `json:"total_elastic"`
	PostgresStatus     string `json:"postgres_status"`
	ElasticStatus      string `json:"elastic_status"`
	ClusterHealth      string `json:"cluster_health"`
}

type DetailBenchmarkResponse struct {
	ProductID     int64   `json:"product_id"`
	PostgresMs    float64 `json:"postgres_ms"`
	ElasticMs     float64 `json:"elastic_ms"`
	PostgresFound bool    `json:"postgres_found"`
	ElasticFound  bool    `json:"elastic_found"`
	Note          string  `json:"note"`
}

type SeedResponse struct {
	Requested int `json:"requested"`
	Inserted  int `json:"inserted"`
	Indexed   int `json:"indexed"`
}

type ReindexResponse struct {
	Success int `json:"success"`
	Failed  int `json:"failed"`
}
