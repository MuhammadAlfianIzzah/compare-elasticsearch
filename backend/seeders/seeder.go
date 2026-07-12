package seeders

import (
	"fmt"
	"math/rand"
	"strings"
	"time"

	"product-search-benchmark/database"
	"product-search-benchmark/elasticsearch"
	"product-search-benchmark/models"
)

var categories = []string{
	"Elektronik", "Laptop", "Handphone", "Fashion", "Aksesoris", "Gaming", "Rumah Tangga",
	"Komputer", "Audio", "Kamera", "Tablet", "Smartwatch",
}

var brands = []string{
	"ASUS", "Lenovo", "Acer", "Samsung", "Apple", "Xiaomi", "Logitech", "Rexus", "Sony",
	"JBL", "Anker", "Huawei", "OPPO", "Vivo", "Realme", "MSI", "Dell", "HP",
}

var adjectives = []string{
	"Pro", "Ultra", "Max", "Lite", "Plus", "Premium", "Classic", "Neo", "Mini",
	"Advance", "Elite", "Gaming", "Sport", "Wireless", "Bluetooth", "RGB",
	"Original", "Terbaru", "Best Seller", "High Performance",
}

var productPrefixes = map[string][]string{
	"Elektronik":    {"Smart TV", "LED TV", "Speaker", "Power Bank", "Charger", "Kabel HDMI", "Adapter USB"},
	"Laptop":        {"Laptop", "Notebook", "Ultrabook", "Chromebook", "Workstation"},
	"Handphone":     {"Smartphone", "HP Android", "HP Flagship", "HP Budget"},
	"Fashion":       {"Kaos Polos", "Kemeja Formal", "Jaket Hoodie", "Celana Chino", "Sneakers", "Tas Ransel"},
	"Aksesoris":     {"Case HP", "Screen Protector", "Tempered Glass", "Phone Holder", "Tali Jam"},
	"Gaming":        {"Keyboard Mechanical", "Mouse Gaming", "Headset Gaming", "Gamepad", "Mousepad XL"},
	"Rumah Tangga":  {"Vacuum Cleaner", "Blender", "Rice Cooker", "Kipas Angin", "Lampu LED"},
	"Komputer":      {"PC Desktop", "SSD 512GB", "RAM 16GB", "VGA Card", "Motherboard", "Casing PC"},
	"Audio":         {"Earphone", "Headphone", "TWS", "Speaker Bluetooth", "Soundbar"},
	"Kamera":        {"DSLR Camera", "Mirrorless", "Action Cam", "Drone", "Lens Wide"},
	"Tablet":        {"Tablet Android", "iPad", "Drawing Tablet", "Tablet Kids"},
	"Smartwatch":    {"Smartwatch", "Fitness Tracker", "Smart Band", "Jam Digital"},
}

var tagPool = []string{
	"bestseller", "promo", "gratis-ongkir", "terlaris", "baru", "original", "garansi-resmi",
	"limited", "trending", "flash-sale", "recommended", "premium", "budget", "hits",
}

type ProgressUpdate struct {
	Phase     string  `json:"phase"`
	Current   int     `json:"current"`
	Total     int     `json:"total"`
	Percent   float64 `json:"percent"`
	Inserted  int     `json:"inserted"`
	Indexed   int     `json:"indexed"`
	Speed     float64 `json:"speed"`
	Message   string  `json:"message"`
}

type ProgressCallback func(update ProgressUpdate)

func SeedProductsWithProgress(count int, onProgress ProgressCallback) (int, int, error) {
	batchSize := 500
	totalInserted := 0
	totalIndexed := 0
	startTime := time.Now()

	onProgress(ProgressUpdate{
		Phase:   "starting",
		Current: 0,
		Total:   count,
		Percent: 0,
		Message: fmt.Sprintf("Menyiapkan %s produk...", formatNum(count)),
	})

	for offset := 0; offset < count; offset += batchSize {
		end := offset + batchSize
		if end > count {
			end = count
		}
		batch := end - offset

		// Generate products
		products := generateProducts(batch, offset)

		// Insert to PostgreSQL and get IDs back
		insertedProducts, err := batchInsertWithIDs(products)
		if err != nil {
			return totalInserted, totalIndexed, err
		}
		totalInserted += len(insertedProducts)

		// Update progress after PG insert
		elapsed := time.Since(startTime).Seconds()
		rps := float64(totalInserted) / elapsed
		pct := float64(totalInserted) / float64(count) * 100

		onProgress(ProgressUpdate{
			Phase:    "inserting",
			Current:  totalInserted,
			Total:    count,
			Percent:  pct,
			Inserted: totalInserted,
			Indexed:  totalIndexed,
			Speed:    rps,
			Message:  fmt.Sprintf("Insert ke PostgreSQL: %s/%s", formatNum(totalInserted), formatNum(count)),
		})

		// Index to Elasticsearch with correct IDs
		if len(insertedProducts) > 0 {
			indexed, failed := elasticsearch.BulkIndex(insertedProducts)
			totalIndexed += indexed
			if failed > 0 {
				fmt.Printf("⚠️ ES bulk index: %d success, %d failed\n", indexed, failed)
			}
		}

		elapsed = time.Since(startTime).Seconds()
		rps = float64(totalInserted) / elapsed
		pct = float64(totalInserted) / float64(count) * 100

		onProgress(ProgressUpdate{
			Phase:    "indexing",
			Current:  totalInserted,
			Total:    count,
			Percent:  pct,
			Inserted: totalInserted,
			Indexed:  totalIndexed,
			Speed:    rps,
			Message:  fmt.Sprintf("Index ke Elasticsearch: %s/%s", formatNum(totalIndexed), formatNum(count)),
		})
	}

	elapsed := time.Since(startTime).Seconds()
	onProgress(ProgressUpdate{
		Phase:    "completed",
		Current:  count,
		Total:    count,
		Percent:  100,
		Inserted: totalInserted,
		Indexed:  totalIndexed,
		Speed:    float64(totalInserted) / elapsed,
		Message:  fmt.Sprintf("Selesai! %s produk dalam %.1f detik", formatNum(totalInserted), elapsed),
	})

	return totalInserted, totalIndexed, nil
}

func SeedProducts(count int) (int, int, error) {
	return SeedProductsWithProgress(count, func(update ProgressUpdate) {
		if update.Phase == "completed" {
			fmt.Printf("✅ %s\n", update.Message)
		}
	})
}

func formatNum(n int) string {
	if n >= 1000000 {
		return fmt.Sprintf("%.1fM", float64(n)/1000000)
	}
	if n >= 1000 {
		return fmt.Sprintf("%.1fK", float64(n)/1000)
	}
	return fmt.Sprintf("%d", n)
}

func generateProducts(count int, idOffset int) []models.Product {
	products := make([]models.Product, count)
	now := time.Now()

	for i := 0; i < count; i++ {
		cat := categories[rand.Intn(len(categories))]
		brand := brands[rand.Intn(len(brands))]
		prefixes := productPrefixes[cat]
		prefix := prefixes[rand.Intn(len(prefixes))]
		adj := adjectives[rand.Intn(len(adjectives))]
		suffix := rand.Intn(999999)

		name := fmt.Sprintf("%s %s %s", brand, prefix, adj)
		price := float64(rand.Intn(50000000)+10000) / 100 * 100
		rating := float32(rand.Intn(50)+25) / 10.0
		if rating > 5.0 {
			rating = 5.0
		}

		numTags := rand.Intn(4) + 1
		tags := make([]string, numTags)
		for t := 0; t < numTags; t++ {
			tags[t] = tagPool[rand.Intn(len(tagPool))]
		}

		createdAt := now.AddDate(0, 0, -rand.Intn(365))

		products[i] = models.Product{
			Name:        name,
			Slug:        fmt.Sprintf("%s-%d-%d", strings.ReplaceAll(strings.ToLower(name), " ", "-"), idOffset+i+1, suffix),
			Description: generateDescription(name, brand, cat),
			Brand:       brand,
			Category:    cat,
			Tags:        strings.Join(tags, ","),
			Price:       price,
			Stock:       rand.Intn(500),
			Rating:      rating,
			SoldCount:   rand.Intn(10000),
			Status:      "active",
			ImageURL:    fmt.Sprintf("https://picsum.photos/seed/%d/400/400", idOffset+i+1),
			CreatedAt:   createdAt,
			UpdatedAt:   createdAt,
		}
	}
	return products
}

func generateDescription(name, brand, category string) string {
	templates := []string{
		"%s adalah produk %s berkualitas tinggi dari %s. Dengan desain modern dan fitur lengkap, produk ini cocok untuk kebutuhan sehari-hari Anda.",
		"Dapatkan %s original dengan harga terbaik. Produk %s dari %s ini sudah terbukti kualitasnya dan mendapat review positif dari ribuan pembeli.",
		"%s hadir dengan spesifikasi premium. Brand %s selalu menghadirkan inovasi terbaik di kategori %s. Beli sekarang dan dapatkan garansi resmi.",
		"Produk unggulan %s dari %s. Dirancang khusus untuk kategori %s dengan performa maksimal dan daya tahan yang luar biasa.",
		"%s - solusi terbaik untuk kebutuhan %s Anda. Brand %s menjamin kualitas dan kepuasan. Tersedia dalam berbagai pilihan warna.",
	}
	template := templates[rand.Intn(len(templates))]
	return fmt.Sprintf(template, name, category, brand)
}

// batchInsertWithIDs inserts products and returns them with PostgreSQL IDs
func batchInsertWithIDs(products []models.Product) ([]models.Product, error) {
	tx, err := database.DB.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	stmt, err := tx.Prepare(`INSERT INTO products (name, slug, description, brand, category, tags,
		price, stock, rating, sold_count, status, image_url, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14)
		RETURNING id`)
	if err != nil {
		return nil, err
	}
	defer stmt.Close()

	var inserted []models.Product
	for _, p := range products {
		var id int64
		err := stmt.QueryRow(p.Name, p.Slug, p.Description, p.Brand, p.Category, p.Tags,
			p.Price, p.Stock, p.Rating, p.SoldCount, p.Status, p.ImageURL,
			p.CreatedAt, p.UpdatedAt).Scan(&id)
		if err != nil {
			continue
		}
		p.ID = id
		inserted = append(inserted, p)
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return inserted, nil
}
