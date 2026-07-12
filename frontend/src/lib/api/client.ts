import { PUBLIC_API_URL } from '$env/static/public';

const BASE = `${PUBLIC_API_URL}/api`;

async function request<T>(path: string, options?: RequestInit): Promise<T> {
  const res = await fetch(`${BASE}${path}`, {
    headers: { 'Content-Type': 'application/json' },
    ...options
  });
  if (!res.ok) {
    const err = await res.json().catch(() => ({ error: res.statusText }));
    throw new Error(err.error || 'Request failed');
  }
  return res.json();
}

export interface ProgressUpdate {
  phase: string;
  current: number;
  total: number;
  percent: number;
  inserted: number;
  indexed: number;
  speed: number;
  message: string;
}

export const api = {
  // Health & Dashboard
  health: () => request<any>('/health'),
  dashboard: () => request<any>('/dashboard'),

  // Products
  getProducts: (page = 1, limit = 20) =>
    request<any>(`/products?page=${page}&limit=${limit}`),
  getProduct: (id: number) => request<any>(`/products/${id}`),
  createProduct: (data: any) =>
    request<any>('/products', { method: 'POST', body: JSON.stringify(data) }),
  updateProduct: (id: number, data: any) =>
    request<any>(`/products/${id}`, { method: 'PUT', body: JSON.stringify(data) }),
  deleteProduct: (id: number) =>
    request<any>(`/products/${id}`, { method: 'DELETE' }),

  // Search
  searchPostgres: (params: URLSearchParams) =>
    request<any>(`/search/postgres?${params}`),
  searchElastic: (params: URLSearchParams) =>
    request<any>(`/search/elastic?${params}`),
  searchCompare: (params: URLSearchParams) =>
    request<any>(`/search/compare?${params}`),

  // Benchmark
  benchmarkDetail: (id: number) => request<any>(`/benchmark/detail/${id}`),

  // Admin
  seed: (count: number) => request<any>(`/seed?count=${count}`, { method: 'POST' }),
  reindex: () => request<any>('/reindex/products', { method: 'POST' }),

  // SSE Seed with progress
  seedWithProgress(count: number, onProgress: (update: ProgressUpdate) => void): Promise<void> {
    return new Promise((resolve, reject) => {
      const eventSource = new EventSource(`${BASE}/seed/stream?count=${count}`);

      eventSource.onmessage = (event) => {
        try {
          const update: ProgressUpdate = JSON.parse(event.data);
          onProgress(update);

          if (update.phase === 'completed') {
            eventSource.close();
            resolve();
          }
        } catch (e) {
          // ignore parse errors
        }
      };

      eventSource.onerror = (err) => {
        eventSource.close();
        reject(new Error('SSE connection failed'));
      };
    });
  },

  // Filters
  categories: () => request<string[]>('/categories'),
  brands: () => request<string[]>('/brands')
};
