import type { BuildInfo, CategoryFacet, Envelope, Page, TemplateDetail } from './types'

const BASE = '/v1'

export class ApiError extends Error {
  status: number
  code: string

  constructor(status: number, code: string, message: string) {
    super(message)
    this.name = 'ApiError'
    this.status = status
    this.code = code
  }
}

// The server embeds the page's first responses; each is used once so later visits refetch.
const seed: Record<string, unknown> = (() => {
  try {
    return JSON.parse(document.getElementById('seed')?.textContent ?? '{}')
  } catch {
    return {}
  }
})()

async function get<T>(path: string, params?: Record<string, string | number | undefined>, signal?: AbortSignal): Promise<T> {
  const url = new URL(BASE + path, window.location.origin)
  for (const [k, v] of Object.entries(params ?? {})) {
    if (v !== undefined && v !== '') url.searchParams.set(k, String(v))
  }
  // Sorted to match the key order of Go's url.Values.Encode.
  url.searchParams.sort()
  const key = url.pathname + url.search
  if (key in seed) {
    const data = seed[key] as T
    delete seed[key]
    return data
  }
  const res = await fetch(url, { signal, headers: { Accept: 'application/json' } })
  const body = (await res.json().catch(() => null)) as Envelope<T> | null
  if (!res.ok || !body?.success) {
    throw new ApiError(res.status, body?.error?.code ?? 'REQUEST_FAILED', body?.error?.message ?? res.statusText)
  }
  return body.data
}

export interface SearchParams {
  q?: string
  source?: string
  category?: string
  tag?: string
  sort?: string
  page?: number
  per_page?: number
}

export const api = {
  search(params: SearchParams, signal?: AbortSignal) {
    return get<Page>('/templates', { ...params }, signal)
  },
  categories(signal?: AbortSignal) {
    return get<CategoryFacet[]>('/categories', undefined, signal)
  },
  version(signal?: AbortSignal) {
    return get<BuildInfo>('/version', undefined, signal)
  },
  template(name: string, version?: string, signal?: AbortSignal) {
    return get<TemplateDetail>(`/templates/${encodeURIComponent(name)}`, { version }, signal)
  },
  // The raw manifest is served as YAML (not enveloped), with the digest as ETag.
  manifestURL(name: string, version: string) {
    return `${BASE}/templates/${encodeURIComponent(name)}/versions/${encodeURIComponent(version)}/manifest`
  },
  async manifestYAML(name: string, version: string, signal?: AbortSignal): Promise<string> {
    const res = await fetch(this.manifestURL(name, version), { signal })
    if (!res.ok) throw new ApiError(res.status, 'MANIFEST_FAILED', res.statusText)
    return res.text()
  },
}
