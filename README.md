# 🔍 Product Search Benchmark App

Aplikasi fullstack untuk membandingkan performa dan kualitas pencarian antara **PostgreSQL** dan **Elasticsearch**.

## Stack Teknologi

| Layer | Technology |
|-------|-----------|
| Frontend | SvelteKit + TypeScript |
| Backend | Go (Golang) + Gorilla Mux |
| Database | PostgreSQL 16 |
| Search Engine | Elasticsearch 8.11 |

## Arsitektur

```
┌──────────────┐     ┌──────────────┐     ┌──────────────┐
│   Frontend   │────▶│   Backend    │────▶│  PostgreSQL  │
│  (SvelteKit) │     │    (Go API)  │     │ (Source of   │
│              │     │              │     │   Truth)     │
└──────────────┘     └──────┬───────┘     └──────────────┘
                            │
                            ▼
                     ┌──────────────┐
                     │ Elasticsearch│
                     │ (Search      │
                     │  Engine Only)│
                     └──────────────┘
```

**Prinsip:**
- PostgreSQL = **Source of Truth** (semua data utama)
- Elasticsearch = **Search Engine** (hanya untuk pencarian, filter, ranking)
- ID PostgreSQL digunakan sebagai `_id` Elasticsearch

## Fitur

### 1. Dashboard
- Total produk PostgreSQL & Elasticsearch
- Status koneksi database
- Cluster health Elasticsearch
- Seed data dummy (1K - 100K produk)
- Reindex PostgreSQL → Elasticsearch

### 2. Product List
- CRUD produk (Create, Read, Update, Delete)
- Pagination
- Filter kategori & brand

### 3. Search Benchmark
- Full-text search PostgreSQL (ILIKE) vs Elasticsearch (multi_match)
- Filter: kategori, brand, harga, rating
- Sort: relevance, harga, rating, terlaris, terbaru
- Side-by-side comparison hasil
- Badge pemenang dengan perbandingan kecepatan

### 4. Detail Benchmark
- Lookup by ID: PostgreSQL (primary key) vs Elasticsearch (GET document)
- Perbandingan durasi
- Catatan teknis tentang masing-masing keunggulan

## API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/health` | Health check |
| GET | `/api/dashboard` | Dashboard data |
| GET | `/api/products` | List produk (pagination) |
| POST | `/api/products` | Buat produk baru |
| GET | `/api/products/:id` | Detail produk |
| PUT | `/api/products/:id` | Update produk |
| DELETE | `/api/products/:id` | Hapus produk (soft delete) |
| GET | `/api/search/postgres` | Search PostgreSQL |
| GET | `/api/search/elastic` | Search Elasticsearch |
| GET | `/api/search/compare` | Compare both |
| GET | `/api/benchmark/detail/:id` | Benchmark by ID |
| POST | `/api/seed?count=10000` | Seed data dummy |
| POST | `/api/reindex/products` | Reindex PG → ES |
| GET | `/api/categories` | List kategori |
| GET | `/api/brands` | List brand |

## Cara Menjalankan

### Prerequisites
- Docker & Docker Compose
- Go 1.21+
- Node.js 18+

### 1. Start Database

```bash
# Jalankan PostgreSQL dan Elasticsearch
docker-compose up -d

# Cek status
docker-compose ps
```

### 2. Setup & Jalankan Backend

```bash
cd backend

# Download dependencies
go mod tidy

# Jalankan server
go run cmd/main.go
```

Server berjalan di `http://localhost:8080`

### 3. Setup & Jalankan Frontend

```bash
cd frontend

# Install dependencies
npm install

# Jalankan dev server
npm run dev
```

Frontend berjalan di `http://localhost:5173`

### 4. Seed Data

Buka Dashboard di `http://localhost:5173` dan klik tombol **Seed** untuk generate data dummy.

Atau via API:
```bash
curl -X POST "http://localhost:8080/api/seed?count=10000"
```

### 5. Reindex ke Elasticsearch

```bash
curl -X POST "http://localhost:8080/api/reindex/products"
```

## Environment Variables

Backend (`.env`):

```env
APP_PORT=8080
DATABASE_URL=postgres://postgres:postgres@localhost:5432/product_benchmark?sslmode=disable
ELASTICSEARCH_URL=http://localhost:9200
ELASTICSEARCH_USERNAME=
ELASTICSEARCH_PASSWORD=
ELASTICSEARCH_INDEX_PRODUCTS=products
```

## Elasticsearch Mapping

```json
{
  "id": "keyword",
  "name": "text",
  "slug": "keyword",
  "description": "text",
  "brand": "keyword",
  "category": "keyword",
  "tags": "keyword",
  "price": "double",
  "stock": "integer",
  "rating": "float",
  "sold_count": "integer",
  "status": "keyword",
  "image_url": "keyword",
  "created_at": "date",
  "updated_at": "date"
}
```

## Search Strategy

### PostgreSQL (ILIKE)
```sql
WHERE name ILIKE '%keyword%'
   OR description ILIKE '%keyword%'
   OR brand ILIKE '%keyword%'
   OR category ILIKE '%keyword%'
```

### Elasticsearch (multi_match + boost)
```json
{
  "multi_match": {
    "query": "keyword",
    "fields": ["name^4", "brand^3", "category^2", "tags^2", "description^1"]
  }
}
```

## Struktur Folder

```
kelasElastic/
├── README.md
├── docker-compose.yml
├── backend/
│   ├── go.mod
│   ├── .env
│   ├── cmd/
│   │   └── main.go
│   ├── config/
│   │   └── config.go
│   ├── database/
│   │   └── postgres.go
│   ├── elasticsearch/
│   │   ├── client.go
│   │   ├── health_check.go
│   │   └── search.go
│   ├── handlers/
│   │   └── product_handler.go
│   ├── models/
│   │   └── product.go
│   ├── repositories/
│   │   ├── health_check.go
│   │   └── product_repo.go
│   ├── routes/
│   │   └── routes.go
│   ├── seeders/
│   │   └── seeder.go
│   └── services/
│       └── product_service.go
└── frontend/
    ├── package.json
    ├── svelte.config.js
    ├── vite.config.ts
    ├── tsconfig.json
    └── src/
        ├── app.html
        ├── app.d.ts
        ├── lib/
        │   └── api/
        │       └── client.ts
        └── routes/
            ├── +layout.svelte
            ├── +page.svelte (Dashboard)
            ├── products/
            │   └── +page.svelte
            ├── search/
            │   └── +page.svelte
            └── benchmark/
                └── +page.svelte
```

## License

MIT
