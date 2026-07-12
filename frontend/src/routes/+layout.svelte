<script lang="ts">
  import { page } from '$app/stores';

  const navItems = [
    { href: '/', label: 'Dashboard', icon: 'ri-dashboard-line' },
    { href: '/products', label: 'Products', icon: 'ri-shopping-bag-line' },
    { href: '/search', label: 'Search Benchmark', icon: 'ri-search-line' },
    { href: '/benchmark', label: 'Detail Benchmark', icon: 'ri-timer-line' }
  ];
</script>

<div class="app">
  <aside class="sidebar">
    <div class="logo">
      <i class="ri-search-eye-line"></i>
      <span>SearchBench</span>
    </div>
    <nav>
      {#each navItems as item}
        <a href={item.href} class:active={$page.url.pathname === item.href}>
          <i class={item.icon}></i>
          <span>{item.label}</span>
        </a>
      {/each}
    </nav>
    <div class="sidebar-footer">
      <div class="tech-stack">
        <span class="tech-badge svelte">SvelteKit</span>
        <span class="tech-badge go">Go</span>
        <span class="tech-badge pg">PostgreSQL</span>
        <span class="tech-badge es">Elasticsearch</span>
      </div>
    </div>
  </aside>

  <main class="main-content">
    <slot />
  </main>
</div>

<style>
  :global(*) {
    margin: 0;
    padding: 0;
    box-sizing: border-box;
  }

  :global(body) {
    font-family: 'Inter', -apple-system, BlinkMacSystemFont, sans-serif;
    background: #f0f2f5;
    color: #1a1a2e;
    line-height: 1.6;
  }

  .app {
    display: flex;
    min-height: 100vh;
  }

  .sidebar {
    width: 260px;
    background: linear-gradient(180deg, #1a1a2e 0%, #16213e 100%);
    color: white;
    padding: 24px 16px;
    display: flex;
    flex-direction: column;
    position: fixed;
    height: 100vh;
    overflow-y: auto;
  }

  .logo {
    display: flex;
    align-items: center;
    gap: 12px;
    padding: 8px 12px;
    margin-bottom: 32px;
  }

  .logo i {
    font-size: 28px;
    color: #646cff;
  }

  .logo span {
    font-size: 20px;
    font-weight: 700;
    letter-spacing: -0.5px;
  }

  nav {
    display: flex;
    flex-direction: column;
    gap: 4px;
    flex: 1;
  }

  nav a {
    display: flex;
    align-items: center;
    gap: 12px;
    padding: 12px 16px;
    color: rgba(255, 255, 255, 0.7);
    text-decoration: none;
    border-radius: 10px;
    transition: all 0.2s;
    font-size: 14px;
    font-weight: 500;
  }

  nav a:hover {
    background: rgba(255, 255, 255, 0.1);
    color: white;
  }

  nav a.active {
    background: #646cff;
    color: white;
    box-shadow: 0 4px 12px rgba(100, 108, 255, 0.4);
  }

  nav a i {
    font-size: 20px;
  }

  .sidebar-footer {
    padding-top: 16px;
    border-top: 1px solid rgba(255, 255, 255, 0.1);
  }

  .tech-stack {
    display: flex;
    flex-wrap: wrap;
    gap: 6px;
  }

  .tech-badge {
    font-size: 10px;
    padding: 4px 8px;
    border-radius: 6px;
    font-weight: 600;
  }

  .tech-badge.svelte { background: rgba(255, 62, 0, 0.2); color: #ff6b35; }
  .tech-badge.go { background: rgba(0, 173, 216, 0.2); color: #00d4ff; }
  .tech-badge.pg { background: rgba(51, 103, 145, 0.2); color: #6db3f2; }
  .tech-badge.es { background: rgba(254, 209, 48, 0.2); color: #fed130; }

  .main-content {
    flex: 1;
    margin-left: 260px;
    padding: 32px;
    min-height: 100vh;
  }

  :global(.page-header) {
    margin-bottom: 32px;
  }

  :global(.page-header h1) {
    font-size: 28px;
    font-weight: 700;
    color: #1a1a2e;
    margin-bottom: 4px;
  }

  :global(.page-header p) {
    color: #666;
    font-size: 14px;
  }

  :global(.card) {
    background: white;
    border-radius: 16px;
    padding: 24px;
    box-shadow: 0 1px 3px rgba(0, 0, 0, 0.08);
    border: 1px solid rgba(0, 0, 0, 0.04);
  }

  :global(.btn) {
    display: inline-flex;
    align-items: center;
    gap: 8px;
    padding: 10px 20px;
    border: none;
    border-radius: 10px;
    font-size: 14px;
    font-weight: 600;
    cursor: pointer;
    transition: all 0.2s;
    font-family: inherit;
  }

  :global(.btn-primary) {
    background: #646cff;
    color: white;
  }

  :global(.btn-primary:hover) {
    background: #535bf2;
    transform: translateY(-1px);
    box-shadow: 0 4px 12px rgba(100, 108, 255, 0.4);
  }

  :global(.btn-success) {
    background: #10b981;
    color: white;
  }

  :global(.btn-success:hover) {
    background: #059669;
  }

  :global(.btn-danger) {
    background: #ef4444;
    color: white;
  }

  :global(.btn-danger:hover) {
    background: #dc2626;
  }

  :global(.btn-outline) {
    background: transparent;
    border: 2px solid #e0e0e0;
    color: #666;
  }

  :global(.btn-outline:hover) {
    border-color: #646cff;
    color: #646cff;
  }

  :global(.input-group) {
    display: flex;
    flex-direction: column;
    gap: 6px;
  }

  :global(.input-group label) {
    font-size: 13px;
    font-weight: 600;
    color: #444;
  }

  :global(.input-group input),
  :global(.input-group select) {
    padding: 10px 14px;
    border: 2px solid #e8e8e8;
    border-radius: 10px;
    font-size: 14px;
    font-family: inherit;
    transition: border-color 0.2s;
    outline: none;
  }

  :global(.input-group input:focus),
  :global(.input-group select:focus) {
    border-color: #646cff;
  }

  :global(.badge) {
    display: inline-block;
    padding: 4px 10px;
    border-radius: 20px;
    font-size: 12px;
    font-weight: 600;
  }

  :global(.badge-success) {
    background: rgba(16, 185, 129, 0.1);
    color: #10b981;
  }

  :global(.badge-warning) {
    background: rgba(245, 158, 11, 0.1);
    color: #f59e0b;
  }

  :global(.badge-info) {
    background: rgba(59, 130, 246, 0.1);
    color: #3b82f6;
  }

  @media (max-width: 768px) {
    .sidebar {
      width: 70px;
      padding: 16px 8px;
    }

    .logo span, nav a span, .tech-stack {
      display: none;
    }

    .logo {
      justify-content: center;
    }

    nav a {
      justify-content: center;
      padding: 12px;
    }

    .main-content {
      margin-left: 70px;
      padding: 16px;
    }
  }
</style>
