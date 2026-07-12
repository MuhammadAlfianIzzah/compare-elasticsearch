package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/rs/cors"
	"product-search-benchmark/config"
	"product-search-benchmark/database"
	"product-search-benchmark/elasticsearch"
	"product-search-benchmark/routes"
)

func main() {
	cfg := config.Load()

	// Connect to PostgreSQL
	database.Connect(cfg)
	database.Migrate()

	// Connect to Elasticsearch
	elasticsearch.Connect(cfg)

	// Ensure index exists
	exists, _ := elasticsearch.IndexExists()
	if !exists {
		if err := elasticsearch.CreateIndex(); err != nil {
			log.Printf("Warning: Could not create Elasticsearch index: %v", err)
		}
	}

	// Setup routes
	router := routes.Setup()

	// Setup CORS
	c := cors.New(cors.Options{
		AllowedOrigins:   []string{"*"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"*"},
		AllowCredentials: true,
	})

	handler := c.Handler(router)

	addr := fmt.Sprintf(":%s", cfg.AppPort)
	fmt.Printf("\n🚀 Server running on http://localhost%s\n", addr)
	fmt.Println("📚 API Documentation:")
	fmt.Println("   GET    /api/health")
	fmt.Println("   GET    /api/dashboard")
	fmt.Println("   GET    /api/products")
	fmt.Println("   POST   /api/products")
	fmt.Println("   GET    /api/products/:id")
	fmt.Println("   PUT    /api/products/:id")
	fmt.Println("   DELETE /api/products/:id")
	fmt.Println("   GET    /api/search/postgres")
	fmt.Println("   GET    /api/search/elastic")
	fmt.Println("   GET    /api/search/compare")
	fmt.Println("   GET    /api/benchmark/detail/:id")
	fmt.Println("   POST   /api/seed?count=10000")
	fmt.Println("   POST   /api/reindex/products")
	fmt.Println("   GET    /api/categories")
	fmt.Println("   GET    /api/brands")
	fmt.Println()

	log.Fatal(http.ListenAndServe(addr, handler))
}
