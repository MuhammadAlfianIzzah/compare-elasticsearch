package services

import (
	"fmt"
	"math/rand"
	"strconv"
	"strings"
	"time"

	"product-search-benchmark/elasticsearch"
	"product-search-benchmark/models"
	"product-search-benchmark/repositories"
)

func GetAllProducts(page, limit int) ([]models.Product, int64, error) {
	return repositories.GetAllProducts(page, limit)
}

func GetProductByID(id int64) (*models.Product, error) {
	return repositories.GetProductByID(id)
}

func CreateProduct(p *models.Product) error {
	if p.Slug == "" {
		p.Slug = generateSlug(p.Name)
	}
	if p.Status == "" {
		p.Status = "active"
	}

	err := repositories.CreateProduct(p)
	if err != nil {
		return err
	}

	go elasticsearch.IndexProduct(*p)
	return nil
}

func UpdateProduct(p *models.Product) error {
	err := repositories.UpdateProduct(p)
	if err != nil {
		return err
	}

	go elasticsearch.IndexProduct(*p)
	return nil
}

func DeleteProduct(id int64) error {
	err := repositories.DeleteProduct(id)
	if err != nil {
		return err
	}

	go elasticsearch.DeleteDocument(id)
	return nil
}

func SearchPostgres(req models.SearchRequest) (models.SearchResponse, error) {
	if req.Page < 1 {
		req.Page = 1
	}
	if req.Limit < 1 {
		req.Limit = 10
	}

	products, total, duration, err := repositories.SearchProducts(req)
	if err != nil {
		return models.SearchResponse{}, err
	}

	return models.SearchResponse{
		Source:     "postgres",
		DurationMs: duration,
		Total:      total,
		Page:       req.Page,
		Limit:      req.Limit,
		Data:       products,
	}, nil
}

func SearchElastic(req models.SearchRequest) (models.SearchResponse, error) {
	if req.Page < 1 {
		req.Page = 1
	}
	if req.Limit < 1 {
		req.Limit = 10
	}

	products, total, duration, err := elasticsearch.SearchProducts(req)
	if err != nil {
		return models.SearchResponse{}, err
	}

	return models.SearchResponse{
		Source:     "elasticsearch",
		DurationMs: duration,
		Total:      total,
		Page:       req.Page,
		Limit:      req.Limit,
		Data:       products,
	}, nil
}

func CompareSearch(req models.SearchRequest) (models.CompareResponse, error) {
	pgResult, err := SearchPostgres(req)
	if err != nil {
		return models.CompareResponse{}, err
	}

	esResult, err := SearchElastic(req)
	if err != nil {
		return models.CompareResponse{}, err
	}

	winner := "postgres"
	if esResult.DurationMs < pgResult.DurationMs {
		winner = "elasticsearch"
	}

	return models.CompareResponse{
		Keyword:       req.Keyword,
		Postgres:      pgResult,
		Elasticsearch: esResult,
		Winner:        winner,
	}, nil
}

func DetailBenchmark(id int64) (models.DetailBenchmarkResponse, error) {
	start := time.Now()
	pgProduct, err := repositories.GetProductByID(id)
	pgDuration := float64(time.Since(start).Microseconds()) / 1000.0
	if err != nil {
		return models.DetailBenchmarkResponse{}, err
	}

	docID := strconv.FormatInt(id, 10)
	esProduct, esDuration, esFound, err := elasticsearch.GetDocumentByID(docID)
	if err != nil {
		return models.DetailBenchmarkResponse{}, err
	}

	_ = esProduct
	_ = pgProduct

	return models.DetailBenchmarkResponse{
		ProductID:     id,
		PostgresMs:    pgDuration,
		ElasticMs:     esDuration,
		PostgresFound: pgProduct != nil,
		ElasticFound:  esFound,
		Note:          "PostgreSQL biasanya lebih cepat untuk lookup by ID karena langsung primary key lookup. Elasticsearch lebih unggul untuk full-text search dan filtering kompleks.",
	}, nil
}

func GetDashboard() (models.DashboardResponse, error) {
	pgTotal, err := repositories.GetTotalProducts()
	if err != nil {
		return models.DashboardResponse{}, err
	}

	esTotal, err := elasticsearch.GetDocumentCount()
	if err != nil {
		esTotal = 0
	}

	clusterHealth, err := elasticsearch.GetClusterHealth()
	if err != nil {
		clusterHealth = "unavailable"
	}

	pgStatus := "connected"
	esStatus := "connected"
	if err != nil {
		esStatus = "disconnected"
	}

	return models.DashboardResponse{
		TotalPostgres:  pgTotal,
		TotalElastic:   esTotal,
		PostgresStatus: pgStatus,
		ElasticStatus:  esStatus,
		ClusterHealth:  clusterHealth,
	}, nil
}

func ReindexProducts() (models.ReindexResponse, error) {
	exists, _ := elasticsearch.IndexExists()
	if exists {
		elasticsearch.DeleteIndex()
	}

	if err := elasticsearch.CreateIndex(); err != nil {
		return models.ReindexResponse{}, err
	}

	batchSize := 1000
	offset := 0
	success := 0
	failed := 0

	for {
		products, err := repositories.GetAllProductsForReindex(batchSize, offset)
		if err != nil {
			return models.ReindexResponse{Success: success, Failed: failed}, err
		}

		if len(products) == 0 {
			break
		}

		s, f := elasticsearch.BulkIndex(products)
		success += s
		failed += f

		offset += batchSize

		if len(products) < batchSize {
			break
		}
	}

	return models.ReindexResponse{Success: success, Failed: failed}, nil
}

func generateSlug(name string) string {
	slug := strings.ToLower(name)
	slug = strings.ReplaceAll(slug, " ", "-")
	slug = strings.ReplaceAll(slug, "'", "")
	slug = strings.ReplaceAll(slug, "\"", "")
	slug = fmt.Sprintf("%s-%d", slug, rand.Intn(10000))
	return slug
}

// Seeder helpers
var categories = []string{
	"Elektronik", "Laptop", "Handphone", "Fashion", "Aksesoris", "Gaming", "Rumah Tangga",
	"Komputer", "Audio", "Kamera", "Tablet", "Smartwatch",
}

var brands = []string{
	"ASUS", "Lenovo", "Acer", "Samsung", "Apple", "Xiaomi", "Logitech", "Rexus", "Sony",
	"JBL", "Anker", "Huawei", "OPPO", "Vivo", "Realme", "MSI", "Dell", "HP",
}

var adjectives = []string{
	"Pro", "Ultra", "Max", "Lite", "Plus", "Premium", "Classic", "Neo", "Lite", "Mini",
	"Advance", "Elite", "Gaming", "Sport", "Wireless", "Bluetooth", "USB", "RGB",
	"Original", "Terbaru", "Best Seller", "Limited Edition", "High Performance",
}

var productPrefixes = map[string][]string{
	"Elektronik":    {"Smart TV", "LED TV", "Speaker", "Power Bank", "Charger", "Kabel", "Adapter", "Monitor"},
	"Laptop":        {"Laptop", "Notebook", "Ultrabook", "Chromebook", "Workstation"},
	"Handphone":     {"Smartphone", "HP", "Ponsel", "Feature Phone"},
	"Fashion":       {"Kaos", "Kemeja", "Jaket", "Celana", "Sepatu", "Tas", "Topi", "Kacamata"},
	"Aksesoris":     {"Case", "Screen Protector", "Tempered Glass", "Holder", "Mount", "Tali", "Sticker"},
	"Gaming":        {"Keyboard", "Mouse", "Headset", "Gamepad", "Mousepad", "Webcam", "Microphone", "Chair"},
	"Rumah Tangga":  {"Vacuum", "Blender", "Rice Cooker", "Kipas", "Lampu", "Dispenser", "Setrika"},
	"Komputer":      {"PC Desktop", "SSD", "RAM", "VGA Card", "Motherboard", "Processor", "Casing", "PSU"},
	"Audio":         {"Earphone", "Headphone", "TWS", "Speaker Bluetooth", "Soundbar", "Amplifier"},
	"Kamera":        {"DSLR", "Mirrorless", "Action Cam", "Drone", "Lens", "Tripod", "Flash"},
	"Tablet":        {"Tablet", "iPad", "Android Tablet", "Drawing Tablet"},
	"Smartwatch":    {"Smartwatch", "Fitness Tracker", "Smart Band", "Jam Tangan Digital"},
}
