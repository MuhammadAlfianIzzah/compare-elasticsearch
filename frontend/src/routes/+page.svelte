<script lang="ts">
  import { onMount } from 'svelte';
  import { api, type ProgressUpdate } from '$lib/api/client';

  let dashboard = $state<any>(null);
  let health = $state<any>(null);
  let loading = $state(true);
  let seeding = $state(false);
  let reindexing = $state(false);
  let seedCount = $state(10000);
  let message = $state('');

  // Progress state
  let showProgressModal = $state(false);
  let progressPercent = $state(0);
  let progressMessage = $state('');
  let progressSpeed = $state(0);
  let progressInserted = $state(0);
  let progressIndexed = $state(0);
  let progressPhase = $state('');

  onMount(async () => {
    await loadData();
  });

  async function loadData() {
    loading = true;
    try {
      [dashboard, health] = await Promise.all([
        api.dashboard(),
        api.health()
      ]);
    } catch (e: any) {
      message = `Error: ${e.message}`;
    }
    loading = false;
  }

  async function handleSeed() {
    if (!confirm(`Seed ${seedCount} produk? Ini akan menambahkan data dummy.`)) return;
    seeding = true;
    showProgressModal = true;
    message = '';
    progressPercent = 0;
    progressInserted = 0;
    progressIndexed = 0;
    progressPhase = 'starting';

    try {
      await api.seedWithProgress(seedCount, (update) => {
        progressPhase = update.phase;
        progressPercent = update.percent;
        progressMessage = update.message;
        progressSpeed = update.speed;
        progressInserted = update.inserted;
        progressIndexed = update.indexed;
      });

      message = `✅ Berhasil seed ${progressInserted.toLocaleString()} produk`;
      await loadData();

      // Auto close after 2s
      setTimeout(() => {
        showProgressModal = false;
        seeding = false;
      }, 2000);
    } catch (e: any) {
      message = `❌ Error: ${e.message}`;
      seeding = false;
      showProgressModal = false;
    }
  }

  async function handleReindex() {
    if (!confirm('Reindex semua produk dari PostgreSQL ke Elasticsearch?')) return;
    reindexing = true;
    message = '';
    try {
      const result = await api.reindex();
      message = `✅ Reindex selesai: ${result.success} berhasil, ${result.failed} gagal`;
      await loadData();
    } catch (e: any) {
      message = `❌ Error: ${e.message}`;
    }
    reindexing = false;
  }

  function formatSpeed(n: number): string {
    if (n >= 1000000) return (n / 1000000).toFixed(1) + 'M';
    if (n >= 1000) return (n / 1000).toFixed(1) + 'K';
    return Math.round(n).toString();
  }
</script>

<div class="page-header">
  <h1>📊 Dashboard</h1>
  <p>Product Search Benchmark - Perbandingan PostgreSQL vs Elasticsearch</p>
</div>

{#if message}
  <div class="message" class:error={message.includes('❌')}>
    {message}
  </div>
{/if}

{#if loading}
  <div class="loading">
    <i class="ri-loader-4-line spin"></i>
    <p>Memuat data...</p>
  </div>
{:else}
  <div class="stats-grid">
    <div class="stat-card postgres">
      <div class="stat-icon">
        <i class="ri-database-2-line"></i>
      </div>
      <div class="stat-info">
        <span class="stat-label">PostgreSQL Products</span>
        <span class="stat-value">{dashboard?.total_postgres?.toLocaleString() || 0}</span>
        <span class="stat-status" class:connected={dashboard?.postgres_status === 'connected'}>
          <i class="ri-checkbox-circle-fill"></i>
          {dashboard?.postgres_status || 'unknown'}
        </span>
      </div>
    </div>

    <div class="stat-card elastic">
      <div class="stat-icon">
        <i class="ri-search-2-line"></i>
      </div>
      <div class="stat-info">
        <span class="stat-label">Elasticsearch Documents</span>
        <span class="stat-value">{dashboard?.total_elastic?.toLocaleString() || 0}</span>
        <span class="stat-status" class:connected={dashboard?.elastic_status === 'connected'}>
          <i class="ri-checkbox-circle-fill"></i>
          {dashboard?.elastic_status || 'unknown'}
        </span>
      </div>
    </div>

    <div class="stat-card health">
      <div class="stat-icon">
        <i class="ri-heart-pulse-line"></i>
      </div>
      <div class="stat-info">
        <span class="stat-label">ES Cluster Health</span>
        <span class="stat-value health-status" class:green={dashboard?.cluster_health === 'green'} class:yellow={dashboard?.cluster_health === 'yellow'}>
          {dashboard?.cluster_health || 'N/A'}
        </span>
        <span class="stat-status">
          <i class="ri-information-line"></i>
          Cluster Status
        </span>
      </div>
    </div>

    <div class="stat-card api">
      <div class="stat-icon">
        <i class="ri-server-line"></i>
      </div>
      <div class="stat-info">
        <span class="stat-label">API Status</span>
        <span class="stat-value">{health?.status || 'unknown'}</span>
        <span class="stat-status" class:connected={health?.status === 'ok'}>
          <i class="ri-checkbox-circle-fill"></i>
          PostgreSQL: {health?.postgres ? '✓' : '✗'} | ES: {health?.elasticsearch ? '✓' : '✗'}
        </span>
      </div>
    </div>
  </div>

  <div class="actions-grid">
    <div class="card action-card">
      <h3><i class="ri-seedling-line"></i> Seed Data</h3>
      <p>Generate produk dummy untuk testing. Data akan dimasukkan ke PostgreSQL dan di-index ke Elasticsearch.</p>

      <div class="action-form">
        <div class="input-group">
          <label for="seedCount">Jumlah Produk</label>
          <input id="seedCount" type="number" bind:value={seedCount} min="1" max="10000000" step="1000" />
        </div>
        <button class="btn btn-primary" onclick={handleSeed} disabled={seeding}>
          {#if seeding}
            <i class="ri-loader-4-line spin"></i> Seeding...
          {:else}
            <i class="ri-play-fill"></i> Seed {seedCount.toLocaleString()} Produk
          {/if}
        </button>
      </div>

      <div class="quick-seeds">
        <button class="btn btn-outline" onclick={() => { seedCount = 1000; handleSeed(); }}>1K</button>
        <button class="btn btn-outline" onclick={() => { seedCount = 10000; handleSeed(); }}>10K</button>
        <button class="btn btn-outline" onclick={() => { seedCount = 100000; handleSeed(); }}>100K</button>
        <button class="btn btn-outline" onclick={() => { seedCount = 500000; handleSeed(); }}>500K</button>
        <button class="btn btn-outline" onclick={() => { seedCount = 1000000; handleSeed(); }}>1M</button>
        <button class="btn btn-outline" onclick={() => { seedCount = 5000000; handleSeed(); }}>5M</button>
      </div>
    </div>

    <div class="card action-card">
      <h3><i class="ri-refresh-line"></i> Reindex ke Elasticsearch</h3>
      <p>Sinkronkan semua data dari PostgreSQL ke Elasticsearch. Index lama akan dihapus dan dibuat ulang.</p>
      <button class="btn btn-success" onclick={handleReindex} disabled={reindexing}>
        {#if reindexing}
          <i class="ri-loader-4-line spin"></i> Reindexing...
        {:else}
          <i class="ri-loop-left-line"></i> Reindex Sekarang
        {/if}
      </button>
    </div>
  </div>
{/if}

<!-- Progress Modal -->
{#if showProgressModal}
  <div class="modal-backdrop">
    <div class="modal-container" class:done={progressPercent >= 100}>
      <!-- Animated background -->
      <div class="modal-bg-animation"></div>

      <!-- Header -->
      <div class="modal-top">
        {#if progressPercent >= 100}
          <div class="success-icon">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="3">
              <path d="M20 6L9 17l-5-5" stroke-linecap="round" stroke-linejoin="round"/>
            </svg>
          </div>
          <h2>Selesai! 🎉</h2>
        {:else}
          <div class="spinner-icon">
            <svg viewBox="0 0 24 24" fill="none">
              <circle cx="12" cy="12" r="10" stroke="rgba(255,255,255,0.3)" stroke-width="3"/>
              <path d="M12 2a10 10 0 0 1 10 10" stroke="white" stroke-width="3" stroke-linecap="round">
                <animateTransform attributeName="transform" type="rotate" from="0 12 12" to="360 12 12" dur="1s" repeatCount="indefinite"/>
              </path>
            </svg>
          </div>
          <h2>Seeding Data</h2>
        {/if}
      </div>

      <!-- Body -->
      <div class="modal-body-custom">
        <!-- Percentage -->
        <div class="percent-display">
          <div class="percent-ring">
            <svg viewBox="0 0 120 120">
              <circle cx="60" cy="60" r="54" fill="none" stroke="#eee" stroke-width="8"/>
              <circle cx="60" cy="60" r="54" fill="none" stroke="url(#gradient)" stroke-width="8"
                stroke-dasharray="{progressPercent * 3.39} 339"
                stroke-dashoffset="0" stroke-linecap="round"
                transform="rotate(-90 60 60)"/>
              <defs>
                <linearGradient id="gradient" x1="0%" y1="0%" x2="100%" y2="0%">
                  <stop offset="0%" stop-color="#646cff"/>
                  <stop offset="100%" stop-color="#a855f7"/>
                </linearGradient>
              </defs>
            </svg>
            <div class="percent-text">
              <span class="percent-num">{progressPercent.toFixed(1)}</span>
              <span class="percent-sign">%</span>
            </div>
          </div>
        </div>

        <!-- Stats Grid -->
        <div class="stats-row">
          <div class="mini-stat">
            <div class="mini-icon pg-icon">
              <i class="ri-database-2-line"></i>
            </div>
            <div class="mini-info">
              <span class="mini-label">PostgreSQL</span>
              <span class="mini-value">{progressInserted.toLocaleString()}</span>
            </div>
          </div>

          <div class="mini-stat">
            <div class="mini-icon es-icon">
              <i class="ri-search-2-line"></i>
            </div>
            <div class="mini-info">
              <span class="mini-label">Elasticsearch</span>
              <span class="mini-value">{progressIndexed.toLocaleString()}</span>
            </div>
          </div>

          <div class="mini-stat">
            <div class="mini-icon speed-icon">
              <i class="ri-speed-line"></i>
            </div>
            <div class="mini-info">
              <span class="mini-label">Kecepatan</span>
              <span class="mini-value">{formatSpeed(progressSpeed)}/s</span>
            </div>
          </div>
        </div>

        <!-- Phase Badge -->
        <div class="phase-indicator">
          <div class="phase-dot" class:completed={progressPercent >= 100}></div>
          <span>
            {#if progressPercent >= 100}
              Semua data berhasil di-seed
            {:else if progressPhase === 'inserting'}
              Menginsert ke PostgreSQL...
            {:else if progressPhase === 'indexing'}
              Mengindex ke Elasticsearch...
            {:else}
              Memproses...
            {/if}
          </span>
        </div>

        <!-- Message -->
        <p class="progress-msg">{progressMessage}</p>
      </div>
    </div>
  </div>
{/if}

<style>
  .stats-grid {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(240px, 1fr));
    gap: 20px;
    margin-bottom: 32px;
  }

  .stat-card {
    background: white;
    border-radius: 16px;
    padding: 24px;
    display: flex;
    gap: 16px;
    align-items: center;
    box-shadow: 0 1px 3px rgba(0, 0, 0, 0.08);
    border: 1px solid rgba(0, 0, 0, 0.04);
    transition: transform 0.2s;
  }

  .stat-card:hover { transform: translateY(-2px); }

  .stat-icon {
    width: 56px;
    height: 56px;
    border-radius: 14px;
    display: flex;
    align-items: center;
    justify-content: center;
    font-size: 24px;
  }

  .postgres .stat-icon { background: rgba(51, 103, 145, 0.1); color: #336791; }
  .elastic .stat-icon { background: rgba(254, 209, 48, 0.1); color: #fed130; }
  .health .stat-icon { background: rgba(16, 185, 129, 0.1); color: #10b981; }
  .api .stat-icon { background: rgba(100, 108, 255, 0.1); color: #646cff; }

  .stat-info { display: flex; flex-direction: column; }

  .stat-label { font-size: 13px; color: #888; font-weight: 500; }

  .stat-value { font-size: 28px; font-weight: 700; color: #1a1a2e; line-height: 1.2; }
  .stat-value.health-status.green { color: #10b981; }
  .stat-value.health-status.yellow { color: #f59e0b; }

  .stat-status { font-size: 12px; color: #999; display: flex; align-items: center; gap: 4px; margin-top: 4px; }
  .stat-status.connected { color: #10b981; }

  .actions-grid {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(320px, 1fr));
    gap: 20px;
  }

  .action-card h3 {
    font-size: 18px;
    font-weight: 600;
    margin-bottom: 8px;
    display: flex;
    align-items: center;
    gap: 8px;
  }

  .action-card p { color: #666; font-size: 14px; margin-bottom: 20px; line-height: 1.6; }

  .action-form {
    display: flex;
    gap: 12px;
    align-items: flex-end;
    margin-bottom: 16px;
    flex-wrap: wrap;
  }

  .action-form .input-group { flex: 1; min-width: 150px; }

  .quick-seeds { display: flex; gap: 8px; flex-wrap: wrap; }
  .quick-seeds .btn { flex: 1; justify-content: center; min-width: 60px; }

  /* ===== MODAL ===== */
  .modal-backdrop {
    position: fixed;
    inset: 0;
    background: rgba(15, 15, 30, 0.7);
    backdrop-filter: blur(12px);
    display: flex;
    align-items: center;
    justify-content: center;
    z-index: 9999;
    padding: 20px;
    animation: backdropIn 0.3s ease;
  }

  .modal-container {
    background: white;
    border-radius: 28px;
    width: 100%;
    max-width: 420px;
    overflow: hidden;
    box-shadow: 0 30px 80px rgba(0, 0, 0, 0.4);
    animation: modalIn 0.4s cubic-bezier(0.34, 1.56, 0.64, 1);
    position: relative;
  }

  .modal-container.done {
    animation: modalBounce 0.5s cubic-bezier(0.34, 1.56, 0.64, 1);
  }

  .modal-bg-animation {
    position: absolute;
    top: 0;
    left: 0;
    right: 0;
    height: 200px;
    background: linear-gradient(135deg, #646cff 0%, #a855f7 50%, #646cff 100%);
    background-size: 200% 200%;
    animation: gradientShift 3s ease infinite;
  }

  .modal-top {
    position: relative;
    padding: 32px 32px 24px;
    text-align: center;
    color: white;
  }

  .spinner-icon {
    width: 64px;
    height: 64px;
    margin: 0 auto 16px;
  }

  .success-icon {
    width: 64px;
    height: 64px;
    margin: 0 auto 16px;
    background: rgba(16, 185, 129, 0.3);
    border-radius: 50%;
    display: flex;
    align-items: center;
    justify-content: center;
    animation: successPop 0.5s cubic-bezier(0.34, 1.56, 0.64, 1);
  }

  .success-icon svg {
    width: 32px;
    height: 32px;
    color: white;
  }

  .modal-top h2 {
    font-size: 22px;
    font-weight: 700;
    margin: 0;
  }

  .modal-body-custom {
    padding: 0 32px 32px;
    position: relative;
    z-index: 1;
  }

  /* Percent Ring */
  .percent-display {
    display: flex;
    justify-content: center;
    margin: -20px 0 24px;
  }

  .percent-ring {
    width: 120px;
    height: 120px;
    position: relative;
    background: white;
    border-radius: 50%;
    box-shadow: 0 8px 30px rgba(0, 0, 0, 0.12);
    display: flex;
    align-items: center;
    justify-content: center;
  }

  .percent-ring svg {
    position: absolute;
    top: 0;
    left: 0;
    width: 100%;
    height: 100%;
    transform: rotate(0deg);
  }

  .percent-text {
    display: flex;
    align-items: baseline;
    gap: 2px;
    z-index: 1;
  }

  .percent-num {
    font-size: 28px;
    font-weight: 800;
    color: #1a1a2e;
    font-variant-numeric: tabular-nums;
  }

  .percent-sign {
    font-size: 14px;
    font-weight: 600;
    color: #999;
  }

  /* Stats Row */
  .stats-row {
    display: grid;
    grid-template-columns: repeat(3, 1fr);
    gap: 12px;
    margin-bottom: 20px;
  }

  .mini-stat {
    background: #f8f9fb;
    border-radius: 14px;
    padding: 14px;
    text-align: center;
  }

  .mini-icon {
    width: 36px;
    height: 36px;
    border-radius: 10px;
    display: flex;
    align-items: center;
    justify-content: center;
    font-size: 16px;
    margin: 0 auto 8px;
  }

  .pg-icon { background: rgba(51, 103, 145, 0.1); color: #336791; }
  .es-icon { background: rgba(254, 209, 48, 0.15); color: #b8941a; }
  .speed-icon { background: rgba(16, 185, 129, 0.1); color: #10b981; }

  .mini-info { display: flex; flex-direction: column; }
  .mini-label { font-size: 10px; color: #999; text-transform: uppercase; letter-spacing: 0.5px; margin-bottom: 2px; }
  .mini-value { font-size: 16px; font-weight: 700; color: #333; }

  /* Phase */
  .phase-indicator {
    display: flex;
    align-items: center;
    justify-content: center;
    gap: 8px;
    padding: 10px 16px;
    background: rgba(100, 108, 255, 0.06);
    border-radius: 10px;
    margin-bottom: 12px;
    font-size: 13px;
    font-weight: 600;
    color: #646cff;
  }

  .phase-dot {
    width: 8px;
    height: 8px;
    border-radius: 50%;
    background: #646cff;
    animation: blink 1s infinite;
  }

  .phase-dot.completed {
    background: #10b981;
    animation: none;
  }

  .progress-msg {
    font-size: 12px;
    color: #aaa;
    text-align: center;
    margin: 0;
    line-height: 1.5;
  }

  .message {
    padding: 14px 20px;
    border-radius: 12px;
    margin-bottom: 24px;
    font-size: 14px;
    font-weight: 500;
    background: rgba(16, 185, 129, 0.1);
    color: #059669;
    border: 1px solid rgba(16, 185, 129, 0.2);
  }

  .message.error { background: rgba(239, 68, 68, 0.1); color: #dc2626; border-color: rgba(239, 68, 68, 0.2); }

  .loading {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    padding: 60px;
    color: #888;
  }

  .loading i { font-size: 40px; margin-bottom: 12px; color: #646cff; }

  @keyframes spin {
    from { transform: rotate(0deg); }
    to { transform: rotate(360deg); }
  }

  :global(.spin) { animation: spin 1s linear infinite; }

  @keyframes backdropIn {
    from { opacity: 0; }
    to { opacity: 1; }
  }

  @keyframes modalIn {
    from { transform: translateY(30px) scale(0.95); opacity: 0; }
    to { transform: translateY(0) scale(1); opacity: 1; }
  }

  @keyframes modalBounce {
    0% { transform: scale(1); }
    50% { transform: scale(1.03); }
    100% { transform: scale(1); }
  }

  @keyframes gradientShift {
    0% { background-position: 0% 50%; }
    50% { background-position: 100% 50%; }
    100% { background-position: 0% 50%; }
  }

  @keyframes successPop {
    0% { transform: scale(0); }
    80% { transform: scale(1.2); }
    100% { transform: scale(1); }
  }

  @keyframes blink {
    0%, 100% { opacity: 1; }
    50% { opacity: 0.3; }
  }

  input[type="number"] {
    padding: 10px 14px;
    border: 2px solid #e8e8e8;
    border-radius: 10px;
    font-size: 14px;
    font-family: inherit;
    transition: border-color 0.2s;
    outline: none;
    width: 100%;
  }

  input[type="number"]:focus { border-color: #646cff; }
</style>
