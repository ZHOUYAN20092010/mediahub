import { INGRESS_PREFIX } from '@/utils/base'

const BASE = (import.meta.env.VITE_API_BASE ?? INGRESS_PREFIX).replace(/\/$/, '')

export class ApiError extends Error {
  readonly status: number

  constructor(message: string, status: number) {
    super(message)
    this.name = 'ApiError'
    this.status = status
  }
}

interface RequestOptions extends Omit<RequestInit, 'body'> {
  body?: unknown
  retries?: number
}

const RETRYABLE = new Set([502, 503, 504])

export function getApiToken(): string {
  try {
    return localStorage.getItem('mediahub:token') || ''
  } catch {
    return ''
  }
}

async function request<T>(path: string, options: RequestOptions = {}): Promise<T> {
  const { body, retries = 2, headers, ...rest } = options
  const token = getApiToken()

  for (let attempt = 0; attempt <= retries; attempt++) {
    try {
      const res = await fetch(`${BASE}${path}`, {
        ...rest,
        headers: {
          Accept: 'application/json',
          ...(body !== undefined ? { 'Content-Type': 'application/json' } : {}),
          ...(token ? { Authorization: `Bearer ${token}` } : {}),
          ...headers,
        },
        body: body !== undefined ? JSON.stringify(body) : undefined,
      })

      if (res.ok) {
        if (res.status === 204) return undefined as T
        return (await res.json()) as T
      }

      if (!RETRYABLE.has(res.status) || attempt === retries) {
        throw new ApiError(await readError(res), res.status)
      }
    } catch (err) {
      if (err instanceof ApiError) throw err
      if (attempt === retries) {
        throw new ApiError('网络连接失败，请检查后端是否已启动', 0)
      }
    }
    await new Promise((r) => setTimeout(r, 300 * 2 ** attempt))
  }
  throw new ApiError('请求失败', 0)
}

async function readError(res: Response): Promise<string> {
  try {
    const data = (await res.json()) as { error?: string; message?: string }
    return data.error || data.message || `请求失败 (${res.status})`
  } catch {
    return `请求失败 (${res.status})`
  }
}

export const api = {
  get: <T>(path: string) => request<T>(path),
  post: <T>(path: string, body?: unknown) => request<T>(path, { method: 'POST', body }),
  put: <T>(path: string, body?: unknown) => request<T>(path, { method: 'PUT', body }),
  patch: <T>(path: string, body?: unknown) => request<T>(path, { method: 'PATCH', body }),
  del: <T>(path: string) => request<T>(path, { method: 'DELETE' }),
}
