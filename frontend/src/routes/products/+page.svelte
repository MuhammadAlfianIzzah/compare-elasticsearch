<script lang="ts">
  import { onMount } from 'svelte';
  import { api } from '$lib/api/client';

  let products = $state<any[]>([]);
  let total = $state(0);
  let page = $state(1);
  let limit = $state(20);
  let loading = $state(true);
  let showModal = $state(false);
  let editMode = $state(false);
  let message = $state('');

  let form = $state<any>({
    name: '', description: '', brand: '', category: '',
    tags: '', price: 0, stock: 0, rating: 0, sold_count: 0,
    status: 'active', image_url: ''
  });

  let categories = $state<string[]>([]);
  let brands = $state<string[]>([]);

  onMount(async () => {
    await Promise.all([loadProducts(), loadFilters()]);
  });

  async function loadFilters() {
    try {
      [categories, brands] = await Promise.all([api.categories(), api.brands()]);
    } catch {}
  }

  async function loadProducts() {
    loading = true;
    try {
      const res = await api.getProducts(page, limit);
      products = res.data || [];
      total = res.total || 0;
    } catch (e: any) {
      message = `Error: ${e.message}`;
    }
    loading = false;
  }

  function openCreate() {
    editMode = false;
    form = { name: '', description: '', brand: '', category: '', tags: '', price: 0, stock: 0, rating: 0, sold_count: 0, status: 'active', image_url: '' };
    showModal = true;
  }

  function openEdit(p: any) {
    editMode = true;
    form = { ...p };
    showModal = true;
  }

  async function handleSave() {
    try {
      if (editMode) {
        await api.updateProduct(form.id, form);
        message = '✅ Produk berhasil diupdate';
      } else {
        await api.createProduct(form);
        message = '✅ Produk berhasil dibuat';
      }
      showModal = false;
      await loadProducts();
    } catch (e: any) {
      message = `❌ Error: ${e.message}`;
    }
  }

  async function handleDelete(id: number) {
    if (!confirm('Hapus produk ini?')) return;
    try {
      await api.deleteProduct(id);
      message = '✅ Produk berhasil dihapus';
      await loadProducts();
    } catch (e: any) {
      message = `❌ Error: ${e.message}`;
    }
  }

  function nextPage() { page++; loadProducts(); }
  function prevPage() { if (page > 1) { page--; loadProducts(); } }

  function formatPrice(n: number) {
    return new Intl.NumberFormat('id-ID', { style: 'currency', currency: 'IDR', minimumFractionDigits: 0 }).format(n);
  }
</script>

<div class="page-header">
  <h1>🛍️ Products</h1>
  <p>Kelola produk - CRUD operations dengan sync PostgreSQL & Elasticsearch</p>
</div>

{#if message}
  <div class="message" class:error={message.includes('❌')}>
    {message}
    <button onclick={() => message = ''}>&times;</button>
  </div>
{/if}

<div class="toolbar">
  <button class="btn btn-primary" onclick={openCreate}>
    <i class="ri-add-line"></i> Tambah Produk
  </button>
  <span class="total-info">Total: {total.toLocaleString()} produk</span>
</div>

{#if loading}
  <div class="loading"><i class="ri-loader-4-line spin"></i> Memuat...</div>
{:else if products.length === 0}
  <div class="empty">
    <i class="ri-inbox-line"></i>
    <p>Belum ada produk. Seed data dari Dashboard.</p>
  </div>
{:else}
  <div class="product-grid">
    {#each products as p}
      <div class="product-card">
        <div class="product-image">
          {#if p.image_url}
            <img src={p.image_url} alt={p.name} loading="lazy" />
          {:else}
            <div class="placeholder-img"><i class="ri-image-line"></i></div>
          {/if}
          <span class="status-badge" class:active={p.status === 'active'}>{p.status}</span>
        </div>
        <div class="product-info">
          <h3 title={p.name}>{p.name}</h3>
          <div class="product-meta">
            <span class="category">{p.category}</span>
            <span class="brand">{p.brand}</span>
          </div>
          <div class="product-price">{formatPrice(p.price)}</div>
          <div class="product-stats">
            <span title="Rating"><i class="ri-star-fill"></i> {p.rating?.toFixed(1)}</span>
            <span title="Terjual"><i class="ri-shopping-cart-line"></i> {p.sold_count?.toLocaleString()}</span>
            <span title="Stok"><i class="ri-archive-line"></i> {p.stock}</span>
          </div>
          <div class="product-actions">
            <button class="btn btn-outline" onclick={() => openEdit(p)}>
              <i class="ri-edit-line"></i> Edit
            </button>
            <button class="btn btn-danger" onclick={() => handleDelete(p.id)}>
              <i class="ri-delete-bin-line"></i>
            </button>
          </div>
        </div>
      </div>
    {/each}
  </div>

  <div class="pagination">
    <button class="btn btn-outline" onclick={prevPage} disabled={page <= 1}>
      <i class="ri-arrow-left-s-line"></i> Prev
    </button>
    <span>Page {page} of {Math.ceil(total / limit)}</span>
    <button class="btn btn-outline" onclick={nextPage} disabled={page >= Math.ceil(total / limit)}>
      Next <i class="ri-arrow-right-s-line"></i>
    </button>
  </div>
{/if}

{#if showModal}
  <!-- svelte-ignore a11y_no_static_element_interactions -->
  <div class="modal-overlay" onclick={() => showModal = false}>
    <!-- svelte-ignore a11y_no_static_element_interactions -->
    <div class="modal" onclick={(e) => e.stopPropagation()}>
      <div class="modal-header">
        <h2>{editMode ? 'Edit Produk' : 'Tambah Produk'}</h2>
        <button onclick={() => showModal = false}>&times;</button>
      </div>
      <div class="modal-body">
        <div class="form-grid">
          <div class="input-group full">
            <label>Nama Produk</label>
            <input bind:value={form.name} placeholder="Nama produk" />
          </div>
          <div class="input-group">
            <label>Brand</label>
            <input bind:value={form.brand} placeholder="Brand" list="brand-list" />
            <datalist id="brand-list">
              {#each brands as b}<option value={b} />{/each}
            </datalist>
          </div>
          <div class="input-group">
            <label>Kategori</label>
            <input bind:value={form.category} placeholder="Kategori" list="cat-list" />
            <datalist id="cat-list">
              {#each categories as c}<option value={c} />{/each}
            </datalist>
          </div>
          <div class="input-group">
            <label>Harga</label>
            <input type="number" bind:value={form.price} min="0" />
          </div>
          <div class="input-group">
            <label>Stok</label>
            <input type="number" bind:value={form.stock} min="0" />
          </div>
          <div class="input-group">
            <label>Rating</label>
            <input type="number" bind:value={form.rating} min="0" max="5" step="0.1" />
          </div>
          <div class="input-group">
            <label>Tags (koma pisah)</label>
            <input bind:value={form.tags} placeholder="tag1,tag2,tag3" />
          </div>
          <div class="input-group full">
            <label>Deskripsi</label>
            <textarea bind:value={form.description} rows="3" placeholder="Deskripsi produk"></textarea>
          </div>
          <div class="input-group full">
            <label>Image URL</label>
            <input bind:value={form.image_url} placeholder="https://..." />
          </div>
        </div>
      </div>
      <div class="modal-footer">
        <button class="btn btn-outline" onclick={() => showModal = false}>Batal</button>
        <button class="btn btn-primary" onclick={handleSave}>
          <i class="ri-save-line"></i> {editMode ? 'Update' : 'Simpan'}
        </button>
      </div>
    </div>
  </div>
{/if}

<style>
  .toolbar {
    display: flex;
    justify-content: space-between;
    align-items: center;
    margin-bottom: 24px;
  }

  .total-info {
    font-size: 14px;
    color: #666;
    font-weight: 500;
  }

  .product-grid {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(280px, 1fr));
    gap: 20px;
    margin-bottom: 24px;
  }

  .product-card {
    background: white;
    border-radius: 16px;
    overflow: hidden;
    box-shadow: 0 1px 3px rgba(0, 0, 0, 0.08);
    border: 1px solid rgba(0, 0, 0, 0.04);
    transition: transform 0.2s, box-shadow 0.2s;
  }

  .product-card:hover {
    transform: translateY(-4px);
    box-shadow: 0 8px 25px rgba(0, 0, 0, 0.1);
  }

  .product-image {
    position: relative;
    height: 180px;
    overflow: hidden;
    background: #f5f5f5;
  }

  .product-image img {
    width: 100%;
    height: 100%;
    object-fit: cover;
  }

  .placeholder-img {
    width: 100%;
    height: 100%;
    display: flex;
    align-items: center;
    justify-content: center;
    color: #ccc;
    font-size: 40px;
  }

  .status-badge {
    position: absolute;
    top: 10px;
    right: 10px;
    padding: 4px 10px;
    border-radius: 20px;
    font-size: 11px;
    font-weight: 600;
    background: rgba(0, 0, 0, 0.5);
    color: white;
  }

  .status-badge.active {
    background: rgba(16, 185, 129, 0.9);
  }

  .product-info {
    padding: 16px;
  }

  .product-info h3 {
    font-size: 15px;
    font-weight: 600;
    margin-bottom: 8px;
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }

  .product-meta {
    display: flex;
    gap: 8px;
    margin-bottom: 10px;
  }

  .category, .brand {
    font-size: 11px;
    padding: 3px 8px;
    border-radius: 6px;
    font-weight: 500;
  }

  .category { background: rgba(100, 108, 255, 0.1); color: #646cff; }
  .brand { background: rgba(245, 158, 11, 0.1); color: #d97706; }

  .product-price {
    font-size: 18px;
    font-weight: 700;
    color: #ef4444;
    margin-bottom: 10px;
  }

  .product-stats {
    display: flex;
    gap: 14px;
    font-size: 12px;
    color: #888;
    margin-bottom: 14px;
  }

  .product-stats i {
    color: #f59e0b;
    margin-right: 2px;
  }

  .product-actions {
    display: flex;
    gap: 8px;
  }

  .product-actions .btn {
    flex: 1;
    justify-content: center;
    padding: 8px 12px;
    font-size: 13px;
  }

  .pagination {
    display: flex;
    justify-content: center;
    align-items: center;
    gap: 16px;
    padding: 20px;
  }

  .pagination span {
    font-size: 14px;
    color: #666;
  }

  .message {
    padding: 14px 20px;
    border-radius: 12px;
    margin-bottom: 20px;
    font-size: 14px;
    font-weight: 500;
    background: rgba(16, 185, 129, 0.1);
    color: #059669;
    display: flex;
    justify-content: space-between;
    align-items: center;
  }

  .message.error {
    background: rgba(239, 68, 68, 0.1);
    color: #dc2626;
  }

  .message button {
    background: none;
    border: none;
    font-size: 20px;
    cursor: pointer;
    color: inherit;
  }

  .empty, .loading {
    text-align: center;
    padding: 60px;
    color: #888;
  }

  .empty i, .loading i {
    font-size: 48px;
    display: block;
    margin-bottom: 12px;
    color: #ccc;
  }

  .modal-overlay {
    position: fixed;
    inset: 0;
    background: rgba(0, 0, 0, 0.5);
    display: flex;
    align-items: center;
    justify-content: center;
    z-index: 1000;
    padding: 20px;
  }

  .modal {
    background: white;
    border-radius: 20px;
    width: 100%;
    max-width: 600px;
    max-height: 90vh;
    overflow-y: auto;
  }

  .modal-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    padding: 20px 24px;
    border-bottom: 1px solid #eee;
  }

  .modal-header h2 {
    font-size: 20px;
  }

  .modal-header button {
    background: none;
    border: none;
    font-size: 24px;
    cursor: pointer;
    color: #999;
  }

  .modal-body {
    padding: 24px;
  }

  .form-grid {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 16px;
  }

  .form-grid .full {
    grid-column: 1 / -1;
  }

  .form-grid textarea {
    padding: 10px 14px;
    border: 2px solid #e8e8e8;
    border-radius: 10px;
    font-size: 14px;
    font-family: inherit;
    resize: vertical;
    outline: none;
    width: 100%;
  }

  .form-grid textarea:focus {
    border-color: #646cff;
  }

  .modal-footer {
    display: flex;
    justify-content: flex-end;
    gap: 12px;
    padding: 16px 24px;
    border-top: 1px solid #eee;
  }

  @keyframes spin {
    from { transform: rotate(0deg); }
    to { transform: rotate(360deg); }
  }

  :global(.spin) { animation: spin 1s linear infinite; }
</style>
