import api from '@/lib/api'

const store = new Map<string, any>()
const inflight = new Map<string, Promise<any>>()

export function peek<T = any>(key: string): T | undefined {
  return store.get(key)
}

export async function load<T = any>(key: string, url: string, params?: Record<string, unknown>): Promise<T> {
  const pending = inflight.get(key)
  if (pending) return pending
  const p = api
    .get(url, { params })
    .then((res) => {
      const data = res.data.data
      store.set(key, data)
      return data as T
    })
    .finally(() => inflight.delete(key))
  inflight.set(key, p)
  return p
}

export function prefetchLists() {
  const jobs: Array<[string, string, Record<string, unknown>?]> = [
    ['dashboard', '/dashboard/stats'],
    ['merchants', '/merchants', { page: 1, page_size: 50 }],
    ['agents', '/agents', { page: 1, page_size: 50 }],
    ['orders', '/orders', { page: 1, page_size: 50 }],
    ['commissions', '/commissions', { page: 1, page_size: 50 }],
    ['settlements', '/settlements', { page: 1, page_size: 50 }],
    ['rules', '/rules'],
  ]
  for (const [key, url, params] of jobs) {
    void load(key, url, params).catch(() => {})
  }
}
