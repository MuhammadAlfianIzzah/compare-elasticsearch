package elasticsearch

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strconv"
	"time"

	"product-search-benchmark/models"
)

type esSearchResponse struct {
	Hits struct {
		Total struct {
			Value int64 `json:"value"`
		} `json:"total"`
		Hits []struct {
			ID     string                 `json:"_id"`
			Score  float64                `json:"_score"`
			Source map[string]interface{} `json:"_source"`
		} `json:"hits"`
	} `json:"hits"`
}

func SearchProducts(req models.SearchRequest) ([]models.Product, int64, float64, error) {
	start := time.Now()

	must := []map[string]interface{}{}
	filter := []map[string]interface{}{}

	if req.Keyword != "" {
		must = append(must, map[string]interface{}{
			"multi_match": map[string]interface{}{
				"query":  req.Keyword,
				"fields": []string{"name^4", "brand^3", "category^2", "tags^2", "description^1"},
				"type":   "best_fields",
			},
		})
	} else {
		must = append(must, map[string]interface{}{
			"match_all": map[string]interface{}{},
		})
	}

	if req.Category != "" {
		filter = append(filter, map[string]interface{}{
			"term": map[string]interface{}{"category": req.Category},
		})
	}
	if req.Brand != "" {
		filter = append(filter, map[string]interface{}{
			"term": map[string]interface{}{"brand": req.Brand},
		})
	}
	if req.PriceMin > 0 || req.PriceMax > 0 {
		priceRange := map[string]interface{}{}
		if req.PriceMin > 0 {
			priceRange["gte"] = req.PriceMin
		}
		if req.PriceMax > 0 {
			priceRange["lte"] = req.PriceMax
		}
		filter = append(filter, map[string]interface{}{
			"range": map[string]interface{}{"price": priceRange},
		})
	}
	if req.Rating > 0 {
		filter = append(filter, map[string]interface{}{
			"range": map[string]interface{}{"rating": map[string]interface{}{"gte": req.Rating}},
		})
	}

	filter = append(filter, map[string]interface{}{
		"term": map[string]interface{}{"status": "active"},
	})

	query := map[string]interface{}{
		"bool": map[string]interface{}{
			"must":   must,
			"filter": filter,
		},
	}

	sort := buildSort(req.SortBy)
	from := (req.Page - 1) * req.Limit

	body := map[string]interface{}{
		"query": query,
		"from":  from,
		"size":  req.Limit,
		"sort":  sort,
	}

	jsonBody, err := json.Marshal(body)
	if err != nil {
		return nil, 0, 0, err
	}

	res, err := Client.Search(
		Client.Search.WithIndex(IndexName),
		Client.Search.WithBody(bytes.NewReader(jsonBody)),
		Client.Search.WithTrackTotalHits(true),
	)
	if err != nil {
		return nil, 0, 0, err
	}
	defer res.Body.Close()

	if res.IsError() {
		return nil, 0, 0, fmt.Errorf("elasticsearch search error: %s", res.String())
	}

	var esRes esSearchResponse
	if err := json.NewDecoder(res.Body).Decode(&esRes); err != nil {
		return nil, 0, 0, err
	}

	products := make([]models.Product, 0, len(esRes.Hits.Hits))
	for _, hit := range esRes.Hits.Hits {
		p := mapToProduct(hit.Source)
		products = append(products, p)
	}

	duration := float64(time.Since(start).Microseconds()) / 1000.0
	return products, esRes.Hits.Total.Value, duration, nil
}

func GetDocumentByID(id string) (*models.Product, float64, bool, error) {
	start := time.Now()

	res, err := Client.Get(IndexName, id)
	if err != nil {
		return nil, 0, false, err
	}
	defer res.Body.Close()

	duration := float64(time.Since(start).Microseconds()) / 1000.0

	if res.StatusCode == 404 {
		return nil, duration, false, nil
	}

	if res.IsError() {
		return nil, duration, false, fmt.Errorf("elasticsearch error: %s", res.String())
	}

	var result struct {
		Found  bool                   `json:"found"`
		Source map[string]interface{} `json:"_source"`
	}
	if err := json.NewDecoder(res.Body).Decode(&result); err != nil {
		return nil, duration, false, err
	}

	if !result.Found {
		return nil, duration, false, nil
	}

	product := mapToProduct(result.Source)
	return &product, duration, true, nil
}

func IndexProduct(p models.Product) error {
	doc := productToMap(p)
	jsonDoc, err := json.Marshal(doc)
	if err != nil {
		return err
	}

	docID := strconv.FormatInt(p.ID, 10)
	res, err := Client.Index(
		IndexName,
		bytes.NewReader(jsonDoc),
		Client.Index.WithDocumentID(docID),
	)
	if err != nil {
		return err
	}
	defer res.Body.Close()

	if res.IsError() {
		return fmt.Errorf("index error: %s", res.String())
	}
	return nil
}

func DeleteDocument(id int64) error {
	docID := strconv.FormatInt(id, 10)
	res, err := Client.Delete(IndexName, docID)
	if err != nil {
		return err
	}
	defer res.Body.Close()

	if res.IsError() && res.StatusCode != 404 {
		return fmt.Errorf("delete error: %s", res.String())
	}
	return nil
}

func BulkIndex(products []models.Product) (int, int) {
	var buf bytes.Buffer
	success := 0
	failed := 0

	for _, p := range products {
		docID := strconv.FormatInt(p.ID, 10)

		meta := map[string]interface{}{
			"index": map[string]interface{}{
				"_index": IndexName,
				"_id":    docID,
			},
		}
		metaJSON, _ := json.Marshal(meta)
		buf.Write(metaJSON)
		buf.WriteByte('\n')

		doc := productToMap(p)
		docJSON, _ := json.Marshal(doc)
		buf.Write(docJSON)
		buf.WriteByte('\n')
	}

	res, err := Client.Bulk(bytes.NewReader(buf.Bytes()))
	if err != nil {
		return 0, len(products)
	}
	defer res.Body.Close()

	var bulkRes struct {
		Items []map[string]map[string]interface{} `json:"items"`
	}
	json.NewDecoder(res.Body).Decode(&bulkRes)

	for _, item := range bulkRes.Items {
		if idx, ok := item["index"]; ok {
			if _, hasError := idx["error"]; hasError {
				failed++
			} else {
				success++
			}
		}
	}

	return success, failed
}

func GetClusterHealth() (string, error) {
	res, err := Client.Cluster.Health()
	if err != nil {
		return "", err
	}
	defer res.Body.Close()

	var health struct {
		Status string `json:"status"`
	}
	if err := json.NewDecoder(res.Body).Decode(&health); err != nil {
		return "", err
	}
	return health.Status, nil
}

func GetDocumentCount() (int64, error) {
	res, err := Client.Count(Client.Count.WithIndex(IndexName))
	if err != nil {
		return 0, err
	}
	defer res.Body.Close()

	var countRes struct {
		Count int64 `json:"count"`
	}
	if err := json.NewDecoder(res.Body).Decode(&countRes); err != nil {
		return 0, err
	}
	return countRes.Count, nil
}

func buildSort(sortBy string) []map[string]interface{} {
	switch sortBy {
	case "price_asc":
		return []map[string]interface{}{{"price": "asc"}}
	case "price_desc":
		return []map[string]interface{}{{"price": "desc"}}
	case "rating":
		return []map[string]interface{}{{"rating": "desc"}}
	case "sold_count":
		return []map[string]interface{}{{"sold_count": "desc"}}
	case "newest":
		return []map[string]interface{}{{"created_at": "desc"}}
	default:
		return []map[string]interface{}{{"_score": "desc"}}
	}
}

func productToMap(p models.Product) map[string]interface{} {
	return map[string]interface{}{
		"id":          strconv.FormatInt(p.ID, 10),
		"name":        p.Name,
		"slug":        p.Slug,
		"description": p.Description,
		"brand":       p.Brand,
		"category":    p.Category,
		"tags":        p.Tags,
		"price":       p.Price,
		"stock":       p.Stock,
		"rating":      p.Rating,
		"sold_count":  p.SoldCount,
		"status":      p.Status,
		"image_url":   p.ImageURL,
		"created_at":  p.CreatedAt.Format(time.RFC3339),
		"updated_at":  p.UpdatedAt.Format(time.RFC3339),
	}
}

func mapToProduct(m map[string]interface{}) models.Product {
	p := models.Product{}

	if v, ok := m["id"].(string); ok {
		p.ID, _ = strconv.ParseInt(v, 10, 64)
	}
	if v, ok := m["name"].(string); ok {
		p.Name = v
	}
	if v, ok := m["slug"].(string); ok {
		p.Slug = v
	}
	if v, ok := m["description"].(string); ok {
		p.Description = v
	}
	if v, ok := m["brand"].(string); ok {
		p.Brand = v
	}
	if v, ok := m["category"].(string); ok {
		p.Category = v
	}
	if v, ok := m["tags"].(string); ok {
		p.Tags = v
	}
	if v, ok := m["price"].(float64); ok {
		p.Price = v
	}
	if v, ok := m["stock"].(float64); ok {
		p.Stock = int(v)
	}
	if v, ok := m["rating"].(float64); ok {
		p.Rating = float32(v)
	}
	if v, ok := m["sold_count"].(float64); ok {
		p.SoldCount = int(v)
	}
	if v, ok := m["status"].(string); ok {
		p.Status = v
	}
	if v, ok := m["image_url"].(string); ok {
		p.ImageURL = v
	}
	if v, ok := m["created_at"].(string); ok {
		p.CreatedAt, _ = time.Parse(time.RFC3339, v)
	}
	if v, ok := m["updated_at"].(string); ok {
		p.UpdatedAt, _ = time.Parse(time.RFC3339, v)
	}

	return p
}
