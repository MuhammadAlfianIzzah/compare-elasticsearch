package routes

import (
	"github.com/gorilla/mux"
	"product-search-benchmark/handlers"
)

func Setup() *mux.Router {
	r := mux.NewRouter()

	api := r.PathPrefix("/api").Subrouter()

	// Health & Dashboard
	api.HandleFunc("/health", handlers.Health).Methods("GET")
	api.HandleFunc("/dashboard", handlers.Dashboard).Methods("GET")

	// Products CRUD
	api.HandleFunc("/products", handlers.GetProducts).Methods("GET")
	api.HandleFunc("/products", handlers.CreateProduct).Methods("POST")
	api.HandleFunc("/products/{id:[0-9]+}", handlers.GetProduct).Methods("GET")
	api.HandleFunc("/products/{id:[0-9]+}", handlers.UpdateProduct).Methods("PUT")
	api.HandleFunc("/products/{id:[0-9]+}", handlers.DeleteProduct).Methods("DELETE")

	// Search
	api.HandleFunc("/search/postgres", handlers.SearchPostgres).Methods("GET")
	api.HandleFunc("/search/elastic", handlers.SearchElastic).Methods("GET")
	api.HandleFunc("/search/compare", handlers.SearchCompare).Methods("GET")

	// Benchmark
	api.HandleFunc("/benchmark/detail/{id:[0-9]+}", handlers.BenchmarkDetail).Methods("GET")

	// Admin
	api.HandleFunc("/seed", handlers.SeedProducts).Methods("POST")
	api.HandleFunc("/seed/stream", handlers.SeedProductsStream).Methods("GET")
	api.HandleFunc("/reindex/products", handlers.ReindexProducts).Methods("POST")

	// Filters
	api.HandleFunc("/categories", handlers.GetCategories).Methods("GET")
	api.HandleFunc("/brands", handlers.GetBrands).Methods("GET")

	return r
}
