<script lang="ts">
  import { api } from '$lib/api/client';

  let productId = $state('');
  let result = $state<any>(null);
  let loading = $state(false);

  async function runBenchmark() {
    if (!productId) return;
    loading = true;
    result = null;
    try {
      result = await api.benchmarkDetail(Number(productId));
    } catch (e: any) {
      alert(`Error: ${e.message}`);
    }
    loading = false;
  }

  function getFaster() {
    if (!result) return '';
    if (result.postgres_ms < result.elastic_ms) return 'postgres';
    if (result.elastic_ms < result.postgres_ms) return 'elasticsearch';
    return 'tie';
  }
</script>

<div class="page-header">
  <h1>⏱️ Detail Benchmark</h1>
  <p>Bandingkan lookup by ID: PostgreSQL vs Elasticsearch</p>
</div>

<div class="card search-box">
  <div class="form-row">
    <div class="input-group">
      <label for="productId">Product ID</label>
      <input id="productId" type="number" bind:value={productId} placeholder="Masukkan ID produk" min="1"
        onkeydown={(e) => e.key === 'Enter' && runBenchmark()} />
    </div>
    <button class="btn btn-primary" onclick={runBenchmark} disabled={loading || !productId}>
      {#if loading}
        <i class="ri-loader-4-line spin"></i> Benchmarking...
      {:else}
        <i class="ri-timer-line"></i> Run Benchmark
      {/if}
    </button>
  </div>
  <p class="hint">
    <i class="ri-information-line"></i>
    Benchmark ini membandingkan waktu lookup produk by ID menggunakan primary key PostgreSQL vs GET document Elasticsearch.
  </p>
</div>

{#if result}
  <div class="benchmark-result">
    <div class="result-header">
      <h2>Hasil Benchmark - Product ID: {result.product_id}</h2>
      {#if getFaster() === 'postgres'}
        <span class="faster-badge pg">
          <i class="ri-database-2-line"></i> PostgreSQL lebih cepat
        </span>
      {:else if getFaster() === 'elasticsearch'}
        <span class="faster-badge es">
          <i class="ri-search-2-line"></i> Elasticsearch lebih cepat
        </span>
      {:else}
        <span class="faster-badge tie">
          <i class="ri-scales-3-line"></i> Seimbang
        </span>
      {/if}
    </div>

    <div class="comparison-grid">
      <div class="comparison-card pg" class:winner={getFaster() === 'postgres'}>
        <div class="comp-icon">
          <i class="ri-database-2-line"></i>
        </div>
        <h3>PostgreSQL</h3>
        <div class="comp-duration">{result.postgres_ms?.toFixed(3)} ms</div>
        <div class="comp-status" class:found={result.postgres_found} class:not-found={!result.postgres_found}>
          <i class={result.postgres_found ? 'ri-checkbox-circle-fill' : 'ri-close-circle-fill'}></i>
          {result.postgres_found ? 'Ditemukan' : 'Tidak ditemukan'}
        </div>
        <div class="comp-method">Primary Key Lookup</div>
        {#if getFaster() === 'postgres'}
          <div class="winner-label"><i class="ri-trophy-fill"></i> Pemenang</div>
        {/if}
      </div>

      <div class="vs-badge">VS</div>

      <div class="comparison-card es" class:winner={getFaster() === 'elasticsearch'}>
        <div class="comp-icon">
          <i class="ri-search-2-line"></i>
        </div>
        <h3>Elasticsearch</h3>
        <div class="comp-duration">{result.elastic_ms?.toFixed(3)} ms</div>
        <div class="comp-status" class:found={result.elastic_found} class:not-found={!result.elastic_found}>
          <i class={result.elastic_found ? 'ri-checkbox-circle-fill' : 'ri-close-circle-fill'}></i>
          {result.elastic_found ? 'Ditemukan' : 'Tidak ditemukan'}
        </div>
        <div class="comp-method">GET Document by _id</div>
        {#if getFaster() === 'elasticsearch'}
          <div class="winner-label"><i class="ri-trophy-fill"></i> Pemenang</div>
        {/if}
      </div>
    </div>

    <div class="note card">
      <h4><i class="ri-lightbulb-line"></i> Catatan</h4>
      <p>{result.note}</p>
      <div class="insights">
        <div class="insight">
          <strong>PostgreSQL</strong> menggunakan primary key index (B-tree) untuk lookup by ID. Ini sangat efisien karena langsung menunjuk ke baris data.
        </div>
        <div class="insight">
          <strong>Elasticsearch</strong> menggunakan GET API dengan document ID. Meskipun cepat, ada overhead karena Elasticsearch adalah distributed system.
        </div>
        <div class="insight">
          <strong>Kesimpulan:</strong> Untuk operasi CRUD single-document, PostgreSQL biasanya lebih cepat. Elasticsearch unggul untuk full-text search, filtering kompleks, dan aggregations.
        </div>
      </div>
    </div>
  </div>
{/if}

<style>
  .search-box {
    margin-bottom: 24px;
  }

  .form-row {
    display: flex;
    gap: 16px;
    align-items: flex-end;
    margin-bottom: 12px;
  }

  .form-row .input-group {
    flex: 1;
  }

  .hint {
    font-size: 13px;
    color: #888;
    display: flex;
    align-items: center;
    gap: 6px;
  }

  .hint i {
    color: #646cff;
  }

  .benchmark-result {
    margin-top: 8px;
  }

  .result-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    margin-bottom: 24px;
    flex-wrap: wrap;
    gap: 12px;
  }

  .result-header h2 {
    font-size: 20px;
  }

  .faster-badge {
    padding: 8px 16px;
    border-radius: 20px;
    font-size: 14px;
    font-weight: 600;
    display: flex;
    align-items: center;
    gap: 8px;
  }

  .faster-badge.pg {
    background: rgba(51, 103, 145, 0.1);
    color: #336791;
  }

  .faster-badge.es {
    background: rgba(254, 209, 48, 0.1);
    color: #b8941a;
  }

  .faster-badge.tie {
    background: rgba(100, 108, 255, 0.1);
    color: #646cff;
  }

  .comparison-grid {
    display: flex;
    align-items: center;
    gap: 20px;
    margin-bottom: 24px;
  }

  .comparison-card {
    flex: 1;
    background: white;
    border-radius: 20px;
    padding: 32px;
    text-align: center;
    box-shadow: 0 1px 3px rgba(0, 0, 0, 0.08);
    border: 2px solid transparent;
    transition: all 0.3s;
  }

  .comparison-card.winner {
    transform: scale(1.02);
    box-shadow: 0 8px 25px rgba(0, 0, 0, 0.1);
  }

  .comparison-card.pg.winner { border-color: #336791; }
  .comparison-card.es.winner { border-color: #fed130; }

  .comp-icon {
    width: 72px;
    height: 72px;
    border-radius: 20px;
    display: flex;
    align-items: center;
    justify-content: center;
    font-size: 32px;
    margin: 0 auto 16px;
  }

  .pg .comp-icon { background: rgba(51, 103, 145, 0.1); color: #336791; }
  .es .comp-icon { background: rgba(254, 209, 48, 0.1); color: #fed130; }

  .comparison-card h3 {
    font-size: 18px;
    margin-bottom: 12px;
  }

  .comp-duration {
    font-size: 36px;
    font-weight: 800;
    color: #10b981;
    margin-bottom: 12px;
    font-variant-numeric: tabular-nums;
  }

  .comp-status {
    font-size: 14px;
    font-weight: 600;
    margin-bottom: 8px;
    display: flex;
    align-items: center;
    justify-content: center;
    gap: 6px;
  }

  .comp-status.found { color: #10b981; }
  .comp-status.not-found { color: #ef4444; }

  .comp-method {
    font-size: 12px;
    color: #999;
    background: #f5f5f5;
    padding: 4px 12px;
    border-radius: 20px;
    display: inline-block;
  }

  .winner-label {
    margin-top: 16px;
    font-size: 14px;
    font-weight: 700;
    color: #f59e0b;
    display: flex;
    align-items: center;
    justify-content: center;
    gap: 6px;
  }

  .vs-badge {
    font-size: 24px;
    font-weight: 800;
    color: #ccc;
    flex-shrink: 0;
  }

  .note {
    background: #fffbeb;
    border: 1px solid rgba(245, 158, 11, 0.2);
  }

  .note h4 {
    font-size: 16px;
    margin-bottom: 8px;
    display: flex;
    align-items: center;
    gap: 8px;
    color: #d97706;
  }

  .note p {
    color: #666;
    font-size: 14px;
    margin-bottom: 16px;
    line-height: 1.6;
  }

  .insights {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(250px, 1fr));
    gap: 12px;
  }

  .insight {
    padding: 12px;
    background: white;
    border-radius: 10px;
    font-size: 13px;
    line-height: 1.5;
    color: #555;
  }

  .insight strong {
    color: #333;
  }

  input {
    padding: 10px 14px;
    border: 2px solid #e8e8e8;
    border-radius: 10px;
    font-size: 14px;
    font-family: inherit;
    transition: border-color 0.2s;
    outline: none;
    width: 100%;
  }

  input:focus {
    border-color: #646cff;
  }

  @keyframes spin {
    from { transform: rotate(0deg); }
    to { transform: rotate(360deg); }
  }

  :global(.spin) { animation: spin 1s linear infinite; }

  @media (max-width: 768px) {
    .comparison-grid {
      flex-direction: column;
    }

    .vs-badge {
      transform: rotate(90deg);
    }
  }
</style>
