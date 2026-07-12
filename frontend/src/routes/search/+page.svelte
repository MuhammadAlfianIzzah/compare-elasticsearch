<script lang="ts">
  import { onMount } from 'svelte';
  import { api } from '$lib/api/client';

  let keyword = $state('');
  let category = $state('');
  let brand = $state('');
  let priceMin = $state('');
  let priceMax = $state('');
  let rating = $state('');
  let sortBy = $state('relevance');
  let page = $state(1);
  let limit = $state(20);

  let categories = $state<string[]>([]);
  let brands = $state<string[]>([]);

  let pgResult = $state<any>(null);
  let esResult = $state<any>(null);
  let compareResult = $state<any>(null);
  let searching = $state(false);
  let searchMode = $state('compare');

  onMount(async () => {
    try {
      [categories, brands] = await Promise.all([api.categories(), api.brands()]);
    } catch {}
  });

  function buildParams(): URLSearchParams {
    const p = new URLSearchParams();
    if (keyword) p.set('keyword', keyword);
    if (category) p.set('category', category);
    if (brand) p.set('brand', brand);
    if (priceMin) p.set('price_min', priceMin);
    if (priceMax) p.set('price_max', priceMax);
    if (rating) p.set('rating', rating);
    if (sortBy) p.set('sort_by', sortBy);
    p.set('page', String(page));
    p.set('limit', String(limit));
    return p;
  }

  async function searchPostgres() {
    searching = true;
    pgResult = null;
    esResult = null;
    compareResult = null;
    searchMode = 'postgres';
    try {
      pgResult = await api.searchPostgres(buildParams());
    } catch (e: any) {
      alert(`Error: ${e.message}`);
    }
    searching = false;
  }

  async function searchElastic() {
    searching = true;
    pgResult = null;
    esResult = null;
    compareResult = null;
    searchMode = 'elastic';
    try {
      esResult = await api.searchElastic(buildParams());
    } catch (e: any) {
      alert(`Error: ${e.message}`);
    }
    searching = false;
  }

  async function compareBoth() {
    searching = true;
    pgResult = null;
    esResult = null;
    compareResult = null;
    searchMode = 'compare';
    try {
      compareResult = await api.searchCompare(buildParams());
      pgResult = compareResult.postgres;
      esResult = compareResult.elasticsearch;
    } catch (e: any) {
      alert(`Error: ${e.message}`);
    }
    searching = false;
  }

  function goToPage(p: number) {
    page = p;
    if (searchMode === 'postgres') searchPostgres();
    else if (searchMode === 'elastic') searchElastic();
    else compareBoth();
  }

  function getTotalPages(): number {
    const total = pgResult?.total || esResult?.total || 0;
    return Math.ceil(total / limit);
  }

  function getPageNumbers(): number[] {
    const totalPages = getTotalPages();
    const pages: number[] = [];
    const maxShow = 5;
    let start = Math.max(1, page - Math.floor(maxShow / 2));
    let end = Math.min(totalPages, start + maxShow - 1);
    if (end - start + 1 < maxShow) {
      start = Math.max(1, end - maxShow + 1);
    }
    for (let i = start; i <= end; i++) {
      pages.push(i);
    }
    return pages;
  }

  function formatPrice(n: number) {
    return new Intl.NumberFormat('id-ID', { style: 'currency', currency: 'IDR', minimumFractionDigits: 0 }).format(n);
  }

  function getWinnerBadge(winner: string) {
    return winner === 'elasticsearch' ? '⚡ Elasticsearch' : '🐘 PostgreSQL';
  }
</script>

<div class="page-header">
  <h1>🔍 Search Benchmark</h1>
  <p>Bandingkan performa pencarian PostgreSQL vs Elasticsearch</p>
</div>

<div class="search-form card">
  <div class="form-row">
    <div class="input-group flex-2">
      <label for="keyword">Keyword</label>
      <input id="keyword" bind:value={keyword} placeholder="Cari produk..." onkeydown={(e) => e.key === 'Enter' && compareBoth()} />
    </div>
    <div class="input-group">
      <label for="category">Kategori</label>
      <select id="category" bind:value={category}>
        <option value="">Semua</option>
        {#each categories as cat}
          <option value={cat}>{cat}</option>
        {/each}
      </select>
    </div>
    <div class="input-group">
      <label for="brand">Brand</label>
      <select id="brand" bind:value={brand}>
        <option value="">Semua</option>
        {#each brands as b}
          <option value={b}>{b}</option>
        {/each}
      </select>
    </div>
  </div>

  <div class="form-row">
    <div class="input-group">
      <label for="priceMin">Harga Min</label>
      <input id="priceMin" type="number" bind:value={priceMin} placeholder="0" />
    </div>
    <div class="input-group">
      <label for="priceMax">Harga Max</label>
      <input id="priceMax" type="number" bind:value={priceMax} placeholder="999999999" />
    </div>
    <div class="input-group">
      <label for="rating">Min Rating</label>
      <input id="rating" type="number" bind:value={rating} min="0" max="5" step="0.1" placeholder="0" />
    </div>
    <div class="input-group">
      <label for="sortBy">Sort By</label>
      <select id="sortBy" bind:value={sortBy}>
        <option value="relevance">Relevance</option>
        <option value="price_asc">Harga ↑</option>
        <option value="price_desc">Harga ↓</option>
        <option value="rating">Rating</option>
        <option value="sold_count">Terlaris</option>
        <option value="newest">Terbaru</option>
      </select>
    </div>
    <div class="input-group">
      <label for="limit">Per Page</label>
      <select id="limit" bind:value={limit} onchange={() => { page = 1; }}>
        <option value="10">10</option>
        <option value="20">20</option>
        <option value="50">50</option>
        <option value="100">100</option>
      </select>
    </div>
  </div>

  <div class="form-actions">
    <button class="btn btn-outline pg-btn" onclick={searchPostgres} disabled={searching}>
      <i class="ri-database-2-line"></i> Search PostgreSQL
    </button>
    <button class="btn btn-outline es-btn" onclick={searchElastic} disabled={searching}>
      <i class="ri-search-2-line"></i> Search Elasticsearch
    </button>
    <button class="btn btn-primary" onclick={compareBoth} disabled={searching}>
      {#if searching}
        <i class="ri-loader-4-line spin"></i> Searching...
      {:else}
        <i class="ri-scales-3-line"></i> Compare Both
      {/if}
    </button>
  </div>
</div>

{#if pgResult || esResult}
  <div class="benchmark-results">
    {#if compareResult}
      <div class="winner-banner">
        <i class="ri-trophy-fill"></i>
        <span>Pemenang: <strong>{getWinnerBadge(compareResult.winner)}</strong></span>
        <span class="diff">
          {#if compareResult.postgres.duration_ms > 0 && compareResult.elasticsearch.duration_ms > 0}
            {((compareResult.postgres.duration_ms / compareResult.elasticsearch.duration_ms)).toFixed(1)}x lebih cepat
          {/if}
        </span>
      </div>
    {/if}

    <div class="results-grid">
      {#if pgResult}
        <div class="result-panel pg">
          <div class="panel-header">
            <h3><i class="ri-database-2-line"></i> PostgreSQL</h3>
            <div class="metrics">
              <span class="duration">{pgResult.duration_ms?.toFixed(2)} ms</span>
              <span class="total">{pgResult.total?.toLocaleString()} hasil</span>
            </div>
          </div>
          <div class="result-list">
            {#if pgResult.data?.length}
              {#each pgResult.data as item}
                <div class="result-item">
                  <div class="result-image">
                    {#if item.image_url}
                      <img src={item.image_url} alt={item.name} loading="lazy" />
                    {:else}
                      <div class="placeholder"><i class="ri-image-line"></i></div>
                    {/if}
                  </div>
                  <div class="result-info">
                    <h4>{item.name}</h4>
                    <div class="result-meta">
                      <span>{item.category}</span>
                      <span>{item.brand}</span>
                    </div>
                    <div class="result-price">{formatPrice(item.price)}</div>
                    <div class="result-stats">
                      <span><i class="ri-star-fill"></i> {item.rating?.toFixed(1)}</span>
                      <span>Terjual {item.sold_count?.toLocaleString()}</span>
                    </div>
                  </div>
                </div>
              {/each}
            {:else}
              <div class="no-results">Tidak ada hasil</div>
            {/if}
          </div>
        </div>
      {/if}

      {#if esResult}
        <div class="result-panel es">
          <div class="panel-header">
            <h3><i class="ri-search-2-line"></i> Elasticsearch</h3>
            <div class="metrics">
              <span class="duration">{esResult.duration_ms?.toFixed(2)} ms</span>
              <span class="total">{esResult.total?.toLocaleString()} hasil</span>
            </div>
          </div>
          <div class="result-list">
            {#if esResult.data?.length}
              {#each esResult.data as item}
                <div class="result-item">
                  <div class="result-image">
                    {#if item.image_url}
                      <img src={item.image_url} alt={item.name} loading="lazy" />
                    {:else}
                      <div class="placeholder"><i class="ri-image-line"></i></div>
                    {/if}
                  </div>
                  <div class="result-info">
                    <h4>{item.name}</h4>
                    <div class="result-meta">
                      <span>{item.category}</span>
                      <span>{item.brand}</span>
                    </div>
                    <div class="result-price">{formatPrice(item.price)}</div>
                    <div class="result-stats">
                      <span><i class="ri-star-fill"></i> {item.rating?.toFixed(1)}</span>
                      <span>Terjual {item.sold_count?.toLocaleString()}</span>
                    </div>
                  </div>
                </div>
              {/each}
            {:else}
              <div class="no-results">Tidak ada hasil</div>
            {/if}
          </div>
        </div>
      {/if}
    </div>

    <!-- Pagination -->
    {#if getTotalPages() > 1}
      <div class="pagination-container">
        <div class="pagination-info">
          Halaman {page} dari {getTotalPages().toLocaleString()} • Menampilkan {((page-1)*limit+1)}-{Math.min(page*limit, pgResult?.total || esResult?.total || 0)} dari {(pgResult?.total || esResult?.total || 0).toLocaleString()} hasil
        </div>
        <div class="pagination-controls">
          <button class="page-btn" onclick={() => goToPage(1)} disabled={page <= 1}>
            <i class="ri-arrow-left-double-line"></i>
          </button>
          <button class="page-btn" onclick={() => goToPage(page - 1)} disabled={page <= 1}>
            <i class="ri-arrow-left-s-line"></i>
          </button>

          {#each getPageNumbers() as p}
            <button class="page-btn" class:active={p === page} onclick={() => goToPage(p)}>
              {p}
            </button>
          {/each}

          <button class="page-btn" onclick={() => goToPage(page + 1)} disabled={page >= getTotalPages()}>
            <i class="ri-arrow-right-s-line"></i>
          </button>
          <button class="page-btn" onclick={() => goToPage(getTotalPages())} disabled={page >= getTotalPages()}>
            <i class="ri-arrow-right-double-line"></i>
          </button>
        </div>
      </div>
    {/if}
  </div>
{/if}

<style>
  .search-form {
    margin-bottom: 24px;
  }

  .form-row {
    display: flex;
    gap: 16px;
    margin-bottom: 16px;
    flex-wrap: wrap;
  }

  .form-row .input-group {
    flex: 1;
    min-width: 120px;
  }

  .form-row .flex-2 {
    flex: 2;
  }

  .form-actions {
    display: flex;
    gap: 12px;
    flex-wrap: wrap;
  }

  .pg-btn { border-color: #336791; color: #336791; }
  .pg-btn:hover { background: rgba(51, 103, 145, 0.1); }
  .es-btn { border-color: #fed130; color: #b8941a; }
  .es-btn:hover { background: rgba(254, 209, 48, 0.1); }

  .benchmark-results {
    margin-top: 8px;
  }

  .winner-banner {
    background: linear-gradient(135deg, #646cff 0%, #535bf2 100%);
    color: white;
    padding: 16px 24px;
    border-radius: 14px;
    display: flex;
    align-items: center;
    gap: 12px;
    margin-bottom: 20px;
    font-size: 16px;
  }

  .winner-banner i { font-size: 24px; color: #ffd700; }

  .winner-banner .diff {
    margin-left: auto;
    font-size: 14px;
    opacity: 0.9;
    background: rgba(255, 255, 255, 0.2);
    padding: 4px 12px;
    border-radius: 20px;
  }

  .results-grid {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(400px, 1fr));
    gap: 20px;
  }

  .result-panel {
    background: white;
    border-radius: 16px;
    overflow: hidden;
    box-shadow: 0 1px 3px rgba(0, 0, 0, 0.08);
    border: 2px solid transparent;
  }

  .result-panel.pg { border-color: rgba(51, 103, 145, 0.3); }
  .result-panel.es { border-color: rgba(254, 209, 48, 0.3); }

  .panel-header {
    padding: 16px 20px;
    display: flex;
    justify-content: space-between;
    align-items: center;
    border-bottom: 1px solid #eee;
  }

  .panel-header h3 {
    font-size: 16px;
    display: flex;
    align-items: center;
    gap: 8px;
  }

  .pg .panel-header h3 i { color: #336791; }
  .es .panel-header h3 i { color: #fed130; }

  .metrics {
    display: flex;
    gap: 12px;
    align-items: center;
  }

  .duration {
    font-size: 18px;
    font-weight: 700;
    color: #10b981;
  }

  .total {
    font-size: 13px;
    color: #888;
    background: #f5f5f5;
    padding: 4px 10px;
    border-radius: 20px;
  }

  .result-list {
    max-height: 500px;
    overflow-y: auto;
  }

  .result-item {
    display: flex;
    gap: 14px;
    padding: 14px 20px;
    border-bottom: 1px solid #f5f5f5;
    transition: background 0.2s;
  }

  .result-item:hover { background: #fafafa; }

  .result-image {
    width: 70px;
    height: 70px;
    border-radius: 10px;
    overflow: hidden;
    flex-shrink: 0;
    background: #f5f5f5;
  }

  .result-image img { width: 100%; height: 100%; object-fit: cover; }

  .placeholder {
    width: 100%;
    height: 100%;
    display: flex;
    align-items: center;
    justify-content: center;
    color: #ddd;
  }

  .result-info h4 {
    font-size: 14px;
    font-weight: 600;
    margin-bottom: 4px;
    display: -webkit-box;
    -webkit-line-clamp: 2;
    -webkit-box-orient: vertical;
    overflow: hidden;
  }

  .result-meta {
    display: flex;
    gap: 6px;
    margin-bottom: 4px;
  }

  .result-meta span {
    font-size: 11px;
    padding: 2px 6px;
    border-radius: 4px;
    background: #f0f0f0;
    color: #666;
  }

  .result-price {
    font-size: 15px;
    font-weight: 700;
    color: #ef4444;
    margin-bottom: 4px;
  }

  .result-stats {
    display: flex;
    gap: 12px;
    font-size: 12px;
    color: #888;
  }

  .result-stats i { color: #f59e0b; }

  .no-results {
    padding: 40px;
    text-align: center;
    color: #999;
  }

  /* Pagination */
  .pagination-container {
    margin-top: 24px;
    padding: 20px;
    background: white;
    border-radius: 16px;
    box-shadow: 0 1px 3px rgba(0, 0, 0, 0.08);
  }

  .pagination-info {
    text-align: center;
    font-size: 13px;
    color: #888;
    margin-bottom: 16px;
  }

  .pagination-controls {
    display: flex;
    justify-content: center;
    gap: 8px;
    flex-wrap: wrap;
  }

  .page-btn {
    min-width: 40px;
    height: 40px;
    display: flex;
    align-items: center;
    justify-content: center;
    border: 2px solid #e8e8e8;
    background: white;
    border-radius: 10px;
    font-size: 14px;
    font-weight: 600;
    color: #666;
    cursor: pointer;
    transition: all 0.2s;
    font-family: inherit;
  }

  .page-btn:hover:not(:disabled) {
    border-color: #646cff;
    color: #646cff;
    background: rgba(100, 108, 255, 0.05);
  }

  .page-btn.active {
    background: #646cff;
    border-color: #646cff;
    color: white;
    box-shadow: 0 4px 12px rgba(100, 108, 255, 0.4);
  }

  .page-btn:disabled {
    opacity: 0.4;
    cursor: not-allowed;
  }

  input, select {
    padding: 10px 14px;
    border: 2px solid #e8e8e8;
    border-radius: 10px;
    font-size: 14px;
    font-family: inherit;
    transition: border-color 0.2s;
    outline: none;
    width: 100%;
  }

  input:focus, select:focus { border-color: #646cff; }

  @keyframes spin {
    from { transform: rotate(0deg); }
    to { transform: rotate(360deg); }
  }

  :global(.spin) { animation: spin 1s linear infinite; }

  @media (max-width: 768px) {
    .results-grid {
      grid-template-columns: 1fr;
    }
  }
</style>
