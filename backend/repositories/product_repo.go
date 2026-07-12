package repositories

import (
	"database/sql"
	"fmt"
	"strings"
	"time"

	"product-search-benchmark/database"
	"product-search-benchmark/models"
)

func GetAllProducts(page, limit int) ([]models.Product, int64, error) {
	offset := (page - 1) * limit
	var total int64

	countQuery := "SELECT COUNT(*) FROM products WHERE status = 'active'"
	err := database.DB.QueryRow(countQuery).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	query := `SELECT id, name, slug, description, brand, category, tags, price, stock,
		rating, sold_count, status, image_url, created_at, updated_at
		FROM products WHERE status = 'active' ORDER BY id DESC LIMIT $1 OFFSET $2`

	rows, err := database.DB.Query(query, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	products, err := scanProducts(rows)
	if err != nil {
		return nil, 0, err
	}

	return products, total, nil
}

func GetProductByID(id int64) (*models.Product, error) {
	query := `SELECT id, name, slug, description, brand, category, tags, price, stock,
		rating, sold_count, status, image_url, created_at, updated_at
		FROM products WHERE id = $1`

	row := database.DB.QueryRow(query, id)
	p := &models.Product{}
	err := row.Scan(&p.ID, &p.Name, &p.Slug, &p.Description, &p.Brand, &p.Category,
		&p.Tags, &p.Price, &p.Stock, &p.Rating, &p.SoldCount, &p.Status,
		&p.ImageURL, &p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return p, nil
}

func CreateProduct(p *models.Product) error {
	query := `INSERT INTO products (name, slug, description, brand, category, tags, price, stock,
		rating, sold_count, status, image_url, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14)
		RETURNING id`

	now := time.Now()
	p.CreatedAt = now
	p.UpdatedAt = now

	return database.DB.QueryRow(query, p.Name, p.Slug, p.Description, p.Brand, p.Category,
		p.Tags, p.Price, p.Stock, p.Rating, p.SoldCount, p.Status, p.ImageURL,
		p.CreatedAt, p.UpdatedAt).Scan(&p.ID)
}

func UpdateProduct(p *models.Product) error {
	p.UpdatedAt = time.Now()
	query := `UPDATE products SET name=$1, slug=$2, description=$3, brand=$4, category=$5,
		tags=$6, price=$7, stock=$8, rating=$9, sold_count=$10, status=$11,
		image_url=$12, updated_at=$13 WHERE id=$14`

	result, err := database.DB.Exec(query, p.Name, p.Slug, p.Description, p.Brand, p.Category,
		p.Tags, p.Price, p.Stock, p.Rating, p.SoldCount, p.Status, p.ImageURL,
		p.UpdatedAt, p.ID)
	if err != nil {
		return err
	}

	rows, _ := result.RowsAffected()
	if rows == 0 {
		return fmt.Errorf("product not found")
	}
	return nil
}

func DeleteProduct(id int64) error {
	query := `UPDATE products SET status='deleted', updated_at=$1 WHERE id=$2`
	result, err := database.DB.Exec(query, time.Now(), id)
	if err != nil {
		return err
	}
	rows, _ := result.RowsAffected()
	if rows == 0 {
		return fmt.Errorf("product not found")
	}
	return nil
}

func SearchProducts(req models.SearchRequest) ([]models.Product, int64, float64, error) {
	start := time.Now()

	where := []string{"status = 'active'"}
	args := []interface{}{}
	argIdx := 1

	if req.Keyword != "" {
		where = append(where, fmt.Sprintf(
			"(name ILIKE $%d OR description ILIKE $%d OR brand ILIKE $%d OR category ILIKE $%d)",
			argIdx, argIdx, argIdx, argIdx))
		args = append(args, "%"+req.Keyword+"%")
		argIdx++
	}
	if req.Category != "" {
		where = append(where, fmt.Sprintf("category = $%d", argIdx))
		args = append(args, req.Category)
		argIdx++
	}
	if req.Brand != "" {
		where = append(where, fmt.Sprintf("brand = $%d", argIdx))
		args = append(args, req.Brand)
		argIdx++
	}
	if req.PriceMin > 0 {
		where = append(where, fmt.Sprintf("price >= $%d", argIdx))
		args = append(args, req.PriceMin)
		argIdx++
	}
	if req.PriceMax > 0 {
		where = append(where, fmt.Sprintf("price <= $%d", argIdx))
		args = append(args, req.PriceMax)
		argIdx++
	}
	if req.Rating > 0 {
		where = append(where, fmt.Sprintf("rating >= $%d", argIdx))
		args = append(args, req.Rating)
		argIdx++
	}

	whereClause := strings.Join(where, " AND ")

	var total int64
	countQuery := "SELECT COUNT(*) FROM products WHERE " + whereClause
	err := database.DB.QueryRow(countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, 0, err
	}

	orderBy := "id DESC"
	switch req.SortBy {
	case "price_asc":
		orderBy = "price ASC"
	case "price_desc":
		orderBy = "price DESC"
	case "rating":
		orderBy = "rating DESC"
	case "sold_count":
		orderBy = "sold_count DESC"
	case "newest":
		orderBy = "created_at DESC"
	}

	offset := (req.Page - 1) * req.Limit
	query := fmt.Sprintf(`SELECT id, name, slug, description, brand, category, tags, price, stock,
		rating, sold_count, status, image_url, created_at, updated_at
		FROM products WHERE %s ORDER BY %s LIMIT $%d OFFSET $%d`,
		whereClause, orderBy, argIdx, argIdx+1)

	args = append(args, req.Limit, offset)

	rows, err := database.DB.Query(query, args...)
	if err != nil {
		return nil, 0, 0, err
	}
	defer rows.Close()

	products, err := scanProducts(rows)
	if err != nil {
		return nil, 0, 0, err
	}

	duration := float64(time.Since(start).Microseconds()) / 1000.0
	return products, total, duration, nil
}

func GetAllProductsForReindex(batchSize int, offset int) ([]models.Product, error) {
	query := `SELECT id, name, slug, description, brand, category, tags, price, stock,
		rating, sold_count, status, image_url, created_at, updated_at
		FROM products ORDER BY id LIMIT $1 OFFSET $2`

	rows, err := database.DB.Query(query, batchSize, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return scanProducts(rows)
}

func GetTotalProducts() (int64, error) {
	var total int64
	err := database.DB.QueryRow("SELECT COUNT(*) FROM products").Scan(&total)
	return total, err
}

func scanProducts(rows *sql.Rows) ([]models.Product, error) {
	var products []models.Product
	for rows.Next() {
		var p models.Product
		err := rows.Scan(&p.ID, &p.Name, &p.Slug, &p.Description, &p.Brand, &p.Category,
			&p.Tags, &p.Price, &p.Stock, &p.Rating, &p.SoldCount, &p.Status,
			&p.ImageURL, &p.CreatedAt, &p.UpdatedAt)
		if err != nil {
			return nil, err
		}
		products = append(products, p)
	}
	return products, nil
}

func GetDistinctCategories() ([]string, error) {
	rows, err := database.DB.Query("SELECT DISTINCT category FROM products WHERE status='active' ORDER BY category")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var categories []string
	for rows.Next() {
		var cat string
		if err := rows.Scan(&cat); err != nil {
			return nil, err
		}
		categories = append(categories, cat)
	}
	return categories, nil
}

func GetDistinctBrands() ([]string, error) {
	rows, err := database.DB.Query("SELECT DISTINCT brand FROM products WHERE status='active' ORDER BY brand")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var brands []string
	for rows.Next() {
		var brand string
		if err := rows.Scan(&brand); err != nil {
			return nil, err
		}
		brands = append(brands, brand)
	}
	return brands, nil
}
