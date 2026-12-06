export type Category = 'history' | 'tech' | 'science' | 'engineering'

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
  subcategory: string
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

export interface User {
  id: string
  email: string
  first_name: string
  last_name: string
  username: string | null
  avatar_url?: string | null
  is_admin: boolean
  created_at: string
  updated_at: string
}

export interface Quiz {
  id: string
  name: string
  slug: string
  category: string
  description: string
  attachments: string[]
  enabled: boolean
  created_at: string
  updated_at: string
}

export interface PlayQuestion {
  id: string
  quiz_id: string
  prompt: string
  option_a: string
  option_b: string
  option_c: string
  option_d: string
  sort_order: number
}

export interface AdminQuestion extends PlayQuestion {
  correct_index: number
  question_type: string
  difficulty: 'easy' | 'medium' | 'hard' | string
  created_at?: string
  updated_at?: string
}

export interface Score {
  id: string
  user_id?: string
  kind: 'cs' | 'geo_flag' | 'geo_map' | string
  quiz_id?: string
  quiz_slug?: string
  correct: number
  total: number
  created_at: string
}

export interface ScoreBoardEntry {
  id: string
  username: string
  kind: string
  quiz_slug?: string
  quiz_type: 'flag' | 'map' | string
  correct: number
  total: number
  created_at: string
}

export interface PublicProfile {
  username: string
  first_name?: string
  last_name?: string
  avatar_url?: string | null
  scores: Score[]
}

export interface Country {
  id: number
  name: string
  iso: string
}

export interface CountryFeature {
  type: 'Feature'
  id?: number
  properties: {
    id: number
    name: string
    iso: string
    color?: string
  }
  geometry: unknown
}

export interface CountryGeoJSON {
  type: 'FeatureCollection'
  features: CountryFeature[]
}

export interface AuthResponse {
  token: string
  user: User
}

export type QuestionPayload = {
  prompt: string
  option_a: string
  option_b: string
  option_c: string
  option_d: string
  correct_index: number
  question_type?: string
  difficulty?: string
  sort_order?: number
}

export type SimilarQuestion = AdminQuestion & { similarity: number }

const TOKEN_KEY = 'kc-token'
const USER_KEY = 'kc-user'

const baseUrl = (import.meta.env.VITE_API_BASE_URL as string | undefined)?.replace(/\/$/, '') ?? ''

export function getToken(): string | null {
  return localStorage.getItem(TOKEN_KEY)
}

export function getStoredUser(): User | null {
  const raw = localStorage.getItem(USER_KEY)
  if (!raw) return null
  try {
    return JSON.parse(raw) as User
  } catch {
    return null
  }
}

export function setSession(token: string, user: User): void {
  localStorage.setItem(TOKEN_KEY, token)
  localStorage.setItem(USER_KEY, JSON.stringify(user))
}

export function clearSession(): void {
  localStorage.removeItem(TOKEN_KEY)
  localStorage.removeItem(USER_KEY)
}

export function isLoggedIn(): boolean {
  return Boolean(getToken())
}

async function request<T>(path: string, init: RequestInit = {}, auth = false): Promise<T> {
  const headers = new Headers(init.headers)
  if (!(init.body instanceof FormData) && !headers.has('Content-Type')) {
    headers.set('Content-Type', 'application/json')
  }
  if (auth) {
    const token = getToken()
    if (!token) throw new Error('Not authenticated')
    headers.set('Authorization', `Bearer ${token}`)
  }

  const response = await fetch(`${baseUrl}${path}`, { ...init, headers })

  if (response.status === 204) {
    return undefined as T
  }

  const text = await response.text()
  let data: unknown = null
  if (text) {
    try {
      data = JSON.parse(text)
    } catch {
      if (!response.ok) throw new Error(text.trim() || `Request failed (${response.status})`)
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

export function listEntries(
  params: {
    category?: Category
    q?: string
    limit?: number
    offset?: number
  } = {},
) {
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

export function register(body: {
  first_name: string
  last_name: string
  username?: string
  email: string
  password: string
  invite_code: string
}): Promise<AuthResponse> {
  return request<AuthResponse>('/api/auth/register', {
    method: 'POST',
    body: JSON.stringify(body),
  })
}

export function login(body: { username: string; password: string }): Promise<AuthResponse> {
  return request<AuthResponse>('/api/auth/login', {
    method: 'POST',
    body: JSON.stringify(body),
  })
}

export function fetchMe(): Promise<User> {
  return request<User>('/api/auth/me', {}, true)
}

export function updateAccount(body: {
  first_name?: string
  last_name?: string
  username?: string
}): Promise<User> {
  return request<User>('/api/account', { method: 'PATCH', body: JSON.stringify(body) }, true)
}

export function uploadAvatar(file: File): Promise<User> {
  const form = new FormData()
  form.append('avatar', file)
  return request<User>('/api/account/avatar', { method: 'POST', body: form }, true)
}

export function changePassword(body: {
  current_password: string
  new_password: string
}): Promise<{ status: string }> {
  return request<{ status: string }>(
    '/api/account/password',
    { method: 'POST', body: JSON.stringify(body) },
    true,
  )
}

export function deleteAccount(): Promise<{ status: string }> {
  return request<{ status: string }>('/api/account', { method: 'DELETE' }, true)
}

export function fetchProfile(username: string): Promise<PublicProfile> {
  return request<PublicProfile>(`/api/profiles/${encodeURIComponent(username)}`)
}

export function fetchQuizzes(): Promise<Quiz[]> {
  return request<Quiz[]>('/api/quizzes')
}

export function fetchQuiz(slug: string): Promise<Quiz> {
  return request<Quiz>(`/api/quizzes/${encodeURIComponent(slug)}`)
}

export function playQuiz(slug: string): Promise<{ quiz: Quiz; questions: PlayQuestion[] }> {
  return request<{ quiz: Quiz; questions: PlayQuestion[] }>(
    `/api/quizzes/${encodeURIComponent(slug)}/play`,
    {},
    true,
  )
}

export function submitQuiz(
  slug: string,
  answers: Array<{ question_id: string; selected_index: number }>,
): Promise<{ id: string; quiz_id: string; quiz_slug: string; kind: string; correct: number; total: number }> {
  return request(
    `/api/quizzes/${encodeURIComponent(slug)}/submit`,
    { method: 'POST', body: JSON.stringify({ answers }) },
    true,
  )
}

export function fetchCountries(): Promise<Country[]> {
  return request<Country[]>('/api/geo/countries')
}

export function fetchCountriesGeoJSON(): Promise<CountryGeoJSON> {
  return request<CountryGeoJSON>('/api/geo/countries/geojson')
}

export function fetchCountryNeighbors(id: number): Promise<Country[]> {
  return request<Country[]>(`/api/geo/countries/${id}/neighbors`)
}

export function submitScore(body: {
  quiz_type: 'flag' | 'map'
  correct: number
  total: number
}): Promise<Score> {
  return request<Score>('/api/scores', { method: 'POST', body: JSON.stringify(body) }, true)
}

export function fetchScores(quizType?: 'flag' | 'map', limit = 100): Promise<ScoreBoardEntry[]> {
  const params = new URLSearchParams()
  if (quizType) params.set('quiz_type', quizType)
  if (limit > 0) params.set('limit', String(limit))
  const query = params.toString()
  return request<ScoreBoardEntry[]>(`/api/scores${query ? `?${query}` : ''}`)
}

export function adminListQuizzes(): Promise<Quiz[]> {
  return request<Quiz[]>('/api/admin/quizzes', {}, true)
}

export function adminCreateQuiz(body: {
  name: string
  slug?: string
  category?: string
  description?: string
  attachments?: string[]
}): Promise<Quiz> {
  return request<Quiz>('/api/admin/quizzes', { method: 'POST', body: JSON.stringify(body) }, true)
}

export function adminUpdateQuiz(
  slug: string,
  body: {
    name?: string
    slug?: string
    category?: string
    description?: string
    attachments?: string[]
    enabled?: boolean
  },
): Promise<Quiz> {
  return request<Quiz>(
    `/api/admin/quizzes/${encodeURIComponent(slug)}`,
    { method: 'PATCH', body: JSON.stringify(body) },
    true,
  )
}

export function adminDeleteQuiz(slug: string): Promise<{ status: string }> {
  return request<{ status: string }>(
    `/api/admin/quizzes/${encodeURIComponent(slug)}`,
    { method: 'DELETE' },
    true,
  )
}

export function adminListQuestions(slug: string): Promise<AdminQuestion[]> {
  return request<AdminQuestion[]>(
    `/api/admin/quizzes/${encodeURIComponent(slug)}/questions`,
    {},
    true,
  )
}

export function adminCreateQuestion(slug: string, body: QuestionPayload): Promise<AdminQuestion> {
  return request<AdminQuestion>(
    `/api/admin/quizzes/${encodeURIComponent(slug)}/questions`,
    { method: 'POST', body: JSON.stringify(body) },
    true,
  )
}

export function adminFindSimilarQuestions(slug: string, prompt: string): Promise<SimilarQuestion[]> {
  return request<SimilarQuestion[]>(
    `/api/admin/quizzes/${encodeURIComponent(slug)}/questions/similar?prompt=${encodeURIComponent(prompt)}`,
    {},
    true,
  )
}

export function adminUpdateQuestion(
  slug: string,
  id: string,
  body: Partial<QuestionPayload>,
): Promise<AdminQuestion> {
  return request<AdminQuestion>(
    `/api/admin/quizzes/${encodeURIComponent(slug)}/questions/${encodeURIComponent(id)}`,
    { method: 'PATCH', body: JSON.stringify(body) },
    true,
  )
}

export function adminDeleteQuestion(slug: string, id: string): Promise<{ status: string }> {
  return request<{ status: string }>(
    `/api/admin/quizzes/${encodeURIComponent(slug)}/questions/${encodeURIComponent(id)}`,
    { method: 'DELETE' },
    true,
  )
}

export function fetchInviteCode(): Promise<{ invite_code: string }> {
  return request<{ invite_code: string }>('/api/admin/invite-code', {}, true)
}

export function updateInviteCode(invite_code: string): Promise<{ invite_code: string }> {
  return request<{ invite_code: string }>(
    '/api/admin/invite-code',
    { method: 'PUT', body: JSON.stringify({ invite_code }) },
    true,
  )
}

export function flagUrl(iso: string, width = 320): string {
  return `https://flagcdn.com/w${width}/${iso.toLowerCase()}.png`
}

export function resolveAssetUrl(path: string | null | undefined): string | null {
  if (!path) return null
  if (path.startsWith('http')) return path
  return `${baseUrl}${path.startsWith('/') ? path : `/${path}`}`
}
