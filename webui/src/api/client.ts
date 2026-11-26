export type Category = 'history' | 'tech' | 'science' | 'engineering'
export type ImportStatus = 'pending' | 'running' | 'success' | 'failed'

export interface TopicCount {
  key: Category
  label: string
  description: string
  count: number
}

export interface EntrySummary {
  id: string
  import_id: string
  category: Category
  url: string
  title: string
  text: string
  created_at: string
}

export interface EntryDetail extends EntrySummary {
  html: string
}

export interface EntryList {
  items: EntrySummary[]
  total: number
  limit: number
  offset: number
}

export interface ImportItem {
  id: string
  url: string
  host: string
  category: Category
  status: ImportStatus
  error_message: string
  created_at: string
  updated_at: string
  scraped_at?: string | null
}

export interface ImportDetail extends ImportItem {
  entries: EntrySummary[]
}

export interface ScrapeProfile {
  id: string
  host: string
  title_selector: string
  content_selector: string
  link_selector: string
  exclude_selector: string
  created_at: string
  updated_at: string
}

export type ProfileInput = {
  host: string
  title_selector: string
  content_selector: string
  link_selector: string
  exclude_selector: string
}

const baseUrl = (import.meta.env.VITE_API_BASE_URL as string | undefined)?.replace(/\/$/, '') ?? ''

async function request<T>(path: string, init?: RequestInit): Promise<T> {
  const response = await fetch(`${baseUrl}${path}`, {
    headers: {
      'Content-Type': 'application/json',
      ...(init?.headers ?? {}),
    },
    ...init,
  })

  if (response.status === 204) {
    return undefined as T
  }

  const text = await response.text()
  let data: unknown = null
  if (text) {
    try {
      data = JSON.parse(text)
    } catch {
      throw new Error(text.trim() || `Request failed (${response.status})`)
    }
  }

  if (!response.ok) {
    const message =
      typeof data === 'object' && data && 'error' in data
        ? String((data as { error: string }).error)
        : `Request failed (${response.status})`
    throw new Error(message)
  }

  return data as T
}

export function getTopics() {
  return request<TopicCount[]>('/api/topics')
}

export function listEntries(params: {
  category?: Category
  q?: string
  limit?: number
  offset?: number
} = {}) {
  const query = new URLSearchParams()
  if (params.category) query.set('category', params.category)
  if (params.q?.trim()) query.set('q', params.q.trim())
  if (params.limit) query.set('limit', String(params.limit))
  if (params.offset) query.set('offset', String(params.offset))
  const suffix = query.toString() ? `?${query.toString()}` : ''
  return request<EntryList>(`/api/entries${suffix}`)
}

export function getEntry(id: string) {
  return request<EntryDetail>(`/api/entries/${id}`)
}

export function listImports() {
  return request<ImportItem[]>('/api/imports')
}

export function createImport(url: string, category: Category) {
  return request<ImportItem>('/api/imports', {
    method: 'POST',
    body: JSON.stringify({ url, category }),
  })
}

export function getImport(id: string) {
  return request<ImportDetail>(`/api/imports/${id}`)
}

export function deleteImport(id: string) {
  return request<void>(`/api/imports/${id}`, { method: 'DELETE' })
}

export function listProfiles() {
  return request<ScrapeProfile[]>('/api/scrape-profiles')
}

export function createProfile(input: ProfileInput) {
  return request<ScrapeProfile>('/api/scrape-profiles', {
    method: 'POST',
    body: JSON.stringify(input),
  })
}

export function updateProfile(id: string, input: ProfileInput) {
  return request<ScrapeProfile>(`/api/scrape-profiles/${id}`, {
    method: 'PUT',
    body: JSON.stringify(input),
  })
}

export function deleteProfile(id: string) {
  return request<void>(`/api/scrape-profiles/${id}`, { method: 'DELETE' })
}

export function health() {
  return request<{ status: string }>('/api/health')
}
