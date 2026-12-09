// Pembungkus fetch: semua request membawa header X-AITodo (perlindungan CSRF
// yang diwajibkan server) dan cookie sesi HttpOnly.

export class ApiError extends Error {
  constructor(status, message) {
    super(message)
    this.status = status
  }
}

// fn(path): path /admin/... = sesi admin habis; lainnya = sesi pengguna habis.
// Keduanya terpisah, jadi sesi admin yang habis tidak mengeluarkan mode pengguna.
let onUnauthorized = () => {}
export function setUnauthorizedHandler(fn) {
  onUnauthorized = fn
}

export async function api(method, path, body, { signal } = {}) {
  const headers = { 'X-AITodo': '1' }
  if (body !== undefined) headers['Content-Type'] = 'application/json'
  let res
  try {
    res = await fetch('/api' + path, {
      method,
      headers,
      credentials: 'same-origin',
      body: body !== undefined ? JSON.stringify(body) : undefined,
      signal,
    })
  } catch (e) {
    if (e.name === 'AbortError') throw e
    throw new ApiError(0, 'Tidak bisa terhubung ke server. Periksa koneksi internet.')
  }
  let data = null
  try {
    data = await res.json()
  } catch {
    data = null
  }
  if (res.status === 401 && path !== '/login' && path !== '/admin/login') onUnauthorized(path)
  // 502/503/504 tanpa JSON = dijawab proxy (nginx / Cloudflare), bukan server AI Todo.
  const gateway = [502, 503, 504].includes(res.status) ? ' — server tidak menjawab lewat proxy, coba lagi sebentar' : ''
  if (!res.ok) throw new ApiError(res.status, (data && data.error) || `HTTP ${res.status}${gateway}`)
  return data
}

export const get = (p, opts) => api('GET', p, undefined, opts)
export const post = (p, b) => api('POST', p, b ?? {})
export const put = (p, b) => api('PUT', p, b ?? {})
export const del = (p) => api('DELETE', p)
