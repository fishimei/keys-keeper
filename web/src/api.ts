export type Platform = {
  id: number
  name: string
  note: string
  color: string
  createdAt: string
  available: number
  taken: number
  total: number
}

export type Me = {
  loggedIn: boolean
  apiKeyEnabled: boolean
  apiKeyPrefix?: string
  apiKeyCreatedAt?: string
}

export type TakeResult = {
  batchId: number
  count: number
  format: string
  keys: string[]
  text: string
}

export type ImportResult = {
  added: number
  skippedDuplicate: number
  invalid: number
}

export type Stats = {
  platforms: Array<{
    id: number
    name: string
    available: number
    taken: number
    total: number
    color?: string
  }>
  takenLast7Days: number
  lowStockThreshold: number
  lowStock: Array<{ id: number; name: string; available: number }>
}

export type APIKeyResult = {
  key: string
  prefix: string
  createdAt: string
}

export type TakeBatch = {
  id: number
  platformId: number
  platformName: string
  count: number
  format: string
  via: string
  createdAt: string
  keysMasked?: string[]
}

async function req<T>(path: string, init?: RequestInit): Promise<T> {
  const res = await fetch(path, {
    credentials: 'same-origin',
    headers: {
      'Content-Type': 'application/json',
      ...(init?.headers || {}),
    },
    ...init,
  })
  const text = await res.text()
  let data: any = null
  try {
    data = text ? JSON.parse(text) : null
  } catch {
    data = { error: text || res.statusText }
  }
  if (!res.ok) {
    throw new Error(data?.error || res.statusText || 'request failed')
  }
  return data as T
}

export const api = {
  me: () => req<Me>('/api/me'),
  login: (password: string) =>
    req<Me>('/api/login', { method: 'POST', body: JSON.stringify({ password }) }),
  logout: () => req<{ ok: boolean }>('/api/logout', { method: 'POST', body: '{}' }),
  platforms: () => req<Platform[]>('/api/platforms'),
  createPlatform: (body: { name: string; note?: string; color?: string }) =>
    req<Platform>('/api/platforms', { method: 'POST', body: JSON.stringify(body) }),
  updatePlatform: (id: number, body: Partial<{ name: string; note: string; color: string }>) =>
    req<Platform>(`/api/platforms/${id}`, { method: 'PATCH', body: JSON.stringify(body) }),
  deletePlatform: (id: number) =>
    req<{ ok: boolean }>(`/api/platforms/${id}`, { method: 'DELETE' }),
  importKeys: (id: number, text: string) =>
    req<ImportResult>(`/api/platforms/${id}/keys/import`, {
      method: 'POST',
      body: JSON.stringify({ text }),
    }),
  take: (id: number, count: number, format: string) =>
    req<TakeResult>(`/api/platforms/${id}/take`, {
      method: 'POST',
      body: JSON.stringify({ count, format }),
    }),
  stats: () => req<Stats>('/api/stats'),
  batches: (limit = 50) => req<TakeBatch[]>(`/api/batches?limit=${limit}`),
  batch: (id: number) => req<TakeBatch>(`/api/batches/${id}`),
  genAPIKey: () => req<APIKeyResult>('/api/settings/api-key', { method: 'POST', body: '{}' }),
  clearAPIKey: () => req<{ ok: boolean }>('/api/settings/api-key', { method: 'DELETE' }),
  changePassword: (current: string, next: string) =>
    req<{ ok: boolean }>('/api/settings/password', {
      method: 'POST',
      body: JSON.stringify({ current, new: next }),
    }),
}

export async function copyText(text: string): Promise<boolean> {
  try {
    if (navigator.clipboard?.writeText) {
      await navigator.clipboard.writeText(text)
      return true
    }
  } catch {
    /* fall through */
  }
  try {
    const ta = document.createElement('textarea')
    ta.value = text
    ta.setAttribute('readonly', '')
    ta.style.position = 'fixed'
    ta.style.left = '-9999px'
    document.body.appendChild(ta)
    ta.select()
    const ok = document.execCommand('copy')
    document.body.removeChild(ta)
    return ok
  } catch {
    return false
  }
}
