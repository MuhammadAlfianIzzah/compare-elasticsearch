package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
	"product-search-benchmark/elasticsearch"
	"product-search-benchmark/models"
	"product-search-benchmark/repositories"
	"product-search-benchmark/seeders"
	"product-search-benchmark/services"
)

func respondJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func respondError(w http.ResponseWriter, status int, message string) {
	respondJSON(w, status, map[string]string{"error": message})
}

// GET /api/health
func Health(w http.ResponseWriter, r *http.Request) {
	pgOK := repositories.CheckPostgres()
	esOK := elasticsearch.CheckConnection()

	status := "ok"
	if !pgOK || !esOK {
		status = "degraded"
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"status":       status,
		"postgres":     pgOK,
		"elasticsearch": esOK,
	})
}

// GET /api/dashboard
func Dashboard(w http.ResponseWriter, r *http.Request) {
	data, err := services.GetDashboard()
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	respondJSON(w, http.StatusOK, data)
}

// GET /api/products
func GetProducts(w http.ResponseWriter, r *http.Request) {
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 20
	}

	products, total, err := services.GetAllProducts(page, limit)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"total": total,
		"page":  page,
		"limit": limit,
		"data":  products,
	})
}

// POST /api/products
func CreateProduct(w http.ResponseWriter, r *http.Request) {
	var p models.Product
	if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if p.Name == "" {
		respondError(w, http.StatusBadRequest, "Name is required")
		return
	}

	if err := services.CreateProduct(&p); err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondJSON(w, http.StatusCreated, p)
}

// GET /api/products/{id}
func GetProduct(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(mux.Vars(r)["id"], 10, 64)
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid product ID")
		return
	}

	product, err := services.GetProductByID(id)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if product == nil {
		respondError(w, http.StatusNotFound, "Product not found")
		return
	}

	respondJSON(w, http.StatusOK, product)
}

// PUT /api/products/{id}
func UpdateProduct(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(mux.Vars(r)["id"], 10, 64)
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid product ID")
		return
	}

	var p models.Product
	if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	p.ID = id

	if err := services.UpdateProduct(&p); err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondJSON(w, http.StatusOK, p)
}

// DELETE /api/products/{id}
func DeleteProduct(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(mux.Vars(r)["id"], 10, 64)
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid product ID")
		return
	}

	if err := services.DeleteProduct(id); err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondJSON(w, http.StatusOK, map[string]string{"message": "Product deleted"})
}

// GET /api/search/postgres
func SearchPostgres(w http.ResponseWriter, r *http.Request) {
	req := parseSearchRequest(r)

	result, err := services.SearchPostgres(req)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondJSON(w, http.StatusOK, result)
}

// GET /api/search/elastic
func SearchElastic(w http.ResponseWriter, r *http.Request) {
	req := parseSearchRequest(r)

	result, err := services.SearchElastic(req)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondJSON(w, http.StatusOK, result)
}

// GET /api/search/compare
func SearchCompare(w http.ResponseWriter, r *http.Request) {
	req := parseSearchRequest(r)

	result, err := services.CompareSearch(req)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondJSON(w, http.StatusOK, result)
}

// GET /api/benchmark/detail/{id}
func BenchmarkDetail(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(mux.Vars(r)["id"], 10, 64)
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid product ID")
		return
	}

	result, err := services.DetailBenchmark(id)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondJSON(w, http.StatusOK, result)
}

// POST /api/seed
func SeedProducts(w http.ResponseWriter, r *http.Request) {
	countStr := r.URL.Query().Get("count")
	count, err := strconv.Atoi(countStr)
	if err != nil || count < 1 {
		count = 10000
	}

	inserted, indexed, err := seeders.SeedProducts(count)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondJSON(w, http.StatusOK, models.SeedResponse{
		Requested: count,
		Inserted:  inserted,
		Indexed:   indexed,
	})
}

// GET /api/seed/stream - SSE endpoint for seed with progress
func SeedProductsStream(w http.ResponseWriter, r *http.Request) {
	countStr := r.URL.Query().Get("count")
	count, err := strconv.Atoi(countStr)
	if err != nil || count < 1 {
		count = 10000
	}

	// Set SSE headers
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	flusher, ok := w.(http.Flusher)
	if !ok {
		respondError(w, http.StatusInternalServerError, "Streaming unsupported")
		return
	}

	_, _, err = seeders.SeedProductsWithProgress(count, func(update seeders.ProgressUpdate) {
		data, _ := json.Marshal(update)
		fmt.Fprintf(w, "data: %s\n\n", data)
		flusher.Flush()
	})

	if err != nil {
		data, _ := json.Marshal(map[string]string{"error": err.Error()})
		fmt.Fprintf(w, "data: %s\n\n", data)
		flusher.Flush()
	}
}

// POST /api/reindex/products
func ReindexProducts(w http.ResponseWriter, r *http.Request) {
	result, err := services.ReindexProducts()
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondJSON(w, http.StatusOK, result)
}

// GET /api/categories
func GetCategories(w http.ResponseWriter, r *http.Request) {
	categories, err := repositories.GetDistinctCategories()
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	respondJSON(w, http.StatusOK, categories)
}

// GET /api/brands
func GetBrands(w http.ResponseWriter, r *http.Request) {
	brands, err := repositories.GetDistinctBrands()
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	respondJSON(w, http.StatusOK, brands)
}

func parseSearchRequest(r *http.Request) models.SearchRequest {
	q := r.URL.Query()

	page, _ := strconv.Atoi(q.Get("page"))
	limit, _ := strconv.Atoi(q.Get("limit"))
	priceMin, _ := strconv.ParseFloat(q.Get("price_min"), 64)
	priceMax, _ := strconv.ParseFloat(q.Get("price_max"), 64)
	rating, _ := strconv.ParseFloat(q.Get("rating"), 32)

	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}

	return models.SearchRequest{
		Keyword:  q.Get("keyword"),
		Category: q.Get("category"),
		Brand:    q.Get("brand"),
		PriceMin: priceMin,
		PriceMax: priceMax,
		Rating:   float32(rating),
		Status:   q.Get("status"),
		SortBy:   q.Get("sort_by"),
		Page:     page,
		Limit:    limit,
	}
}
