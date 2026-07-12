package elasticsearch

import (
	"fmt"
	"log"
	"strings"

	"github.com/elastic/go-elasticsearch/v8"
	"product-search-benchmark/config"
)

var Client *elasticsearch.Client
var IndexName string

func Connect(cfg *config.Config) {
	IndexName = cfg.ElasticsearchIndex

	esCfg := elasticsearch.Config{
		Addresses: []string{cfg.ElasticsearchURL},
	}

	if cfg.ElasticsearchUsername != "" {
		esCfg.Username = cfg.ElasticsearchUsername
		esCfg.Password = cfg.ElasticsearchPassword
	}

	var err error
	Client, err = elasticsearch.NewClient(esCfg)
	if err != nil {
		log.Fatalf("Failed to create Elasticsearch client: %v", err)
	}

	res, err := Client.Info()
	if err != nil {
		log.Fatalf("Failed to connect to Elasticsearch: %v", err)
	}
	defer res.Body.Close()

	fmt.Println("✅ Connected to Elasticsearch")
}

func CreateIndex() error {
	mapping := `{
		"settings": {
			"number_of_shards": 1,
			"number_of_replicas": 0,
			"analysis": {
				"analyzer": {
					"product_analyzer": {
						"type": "standard",
						"stopwords": "_none_"
					}
				}
			}
		},
		"mappings": {
			"properties": {
				"id": { "type": "keyword" },
				"name": { "type": "text", "analyzer": "product_analyzer" },
				"slug": { "type": "keyword" },
				"description": { "type": "text", "analyzer": "product_analyzer" },
				"brand": { "type": "keyword" },
				"category": { "type": "keyword" },
				"tags": { "type": "keyword" },
				"price": { "type": "double" },
				"stock": { "type": "integer" },
				"rating": { "type": "float" },
				"sold_count": { "type": "integer" },
				"status": { "type": "keyword" },
				"image_url": { "type": "keyword" },
				"created_at": { "type": "date" },
				"updated_at": { "type": "date" }
			}
		}
	}`

	res, err := Client.Indices.Create(
		IndexName,
		Client.Indices.Create.WithBody(strings.NewReader(mapping)),
	)
	if err != nil {
		return fmt.Errorf("failed to create index: %w", err)
	}
	defer res.Body.Close()

	if res.IsError() {
		return fmt.Errorf("error creating index: %s", res.String())
	}

	fmt.Println("✅ Elasticsearch index created:", IndexName)
	return nil
}

func DeleteIndex() error {
	res, err := Client.Indices.Delete([]string{IndexName})
	if err != nil {
		return fmt.Errorf("failed to delete index: %w", err)
	}
	defer res.Body.Close()

	fmt.Println("🗑️ Elasticsearch index deleted:", IndexName)
	return nil
}

func IndexExists() (bool, error) {
	res, err := Client.Indices.Exists([]string{IndexName})
	if err != nil {
		return false, err
	}
	defer res.Body.Close()

	return res.StatusCode == 200, nil
}
