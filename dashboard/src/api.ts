export type Team = { id: string; name: string; description: string; score: number }
export type Check = {
  id: string
  name: string
  description: string
  timeout_seconds: number
  scoring?: { value?: number; points?: number }
  latest_result?: { state: string; timestamp: string; score: number }
}
export type Group = {
  id: string
  name: string
  description: string
  groups: Group[]
  checks: Check[]
  schedule?: { interval?: string; cron?: string }
}
export type User = { username: string; full_name: string; grader: boolean; teams: string[] }
export type Inject = {
  id: string
  name: string
  description: string
  available?: boolean
  allow_multiple_attempts?: boolean
  attempt_number?: number
  availability?: { from?: string; due?: string }
  instructions?: { text?: string; document_url?: string }
  quiz?: { time_limit_seconds?: number; started_at?: string; questions: QuizQuestion[] }
  document_upload?: { points: number; allowed_file_types?: string[]; max_file_size_bytes?: number }
  external_grading?: { points: number }
}
export type QuizQuestion = {
  id: number
  question: string
  multiple_choice?: { points: number; choices: { id: number; text: string; is_correct?: boolean }[] }
  multiple_select?: { points_for_correct: number; points_for_incorrect: number; minimum_points_for_question: number; choices: { id: number; text: string; is_correct?: boolean }[] }
  true_false?: { points: number; correct_answer?: boolean }
  number_input?: { points: number; kind: string; correct_answers?: number[]; margin_of_error?: { above: number; below: number } }
  text_input?: { points: number; kind: string }
  matching?: { points_for_correct?: number; points_for_incorrect?: number; minimum_points_for_question?: number; pairs?: { id: number; left: string; right: string }[] }
  ordering?: { points_for_correct?: number; points_for_incorrect?: number; minimum_points_for_question?: number; items: { id: number; text: string }[] }
}
export type Submission = {
  submitted: boolean
  attempt_number?: number
  attempts?: { attempt_number: number; submitted_at: string; response?: string; file_name?: string; score?: number; graded?: boolean; published?: boolean; feedback?: string }[]
  submitted_by?: string
  submitted_at?: string
  response?: string
  file_name?: string
  file_url?: string
  score?: number
  graded?: boolean
  published?: boolean
  feedback?: string
  manual_scores?: Record<string, number>
}
export type CheckEvent = { event_id: number; check_id: string; state: string; timestamp: string; score: number }

export function normalizeApiUrl(value: string) {
  const url = new URL(value.trim())
  url.pathname = url.pathname.replace(/\/$/, "").replace(/\/api\/v1$/, "")
  url.search = ""
  url.hash = ""
  return url.toString().replace(/\/$/, "")
}

export class ApiError extends Error {
  readonly status: number

  constructor(message: string, status: number) {
    super(message)
    this.name = "ApiError"
    this.status = status
  }
}

async function responseError(response: Response): Promise<ApiError> {
  const body = await response.text().catch(() => "")
  let message = `Engine returned ${response.status} ${response.statusText}`
  if (body) {
    try {
      const payload = JSON.parse(body) as { error?: string; message?: string }
      message = payload.error || payload.message || body
    } catch {
      message = body
    }
  }

  return new ApiError(message, response.status)
}

export class ApiClient {
  readonly baseUrl: string
  readonly token?: string

  constructor(baseUrl: string, token?: string) { this.baseUrl = baseUrl; this.token = token }

  async requestFile(path: string): Promise<{ blob: Blob; contentType: string; filename?: string }> {
    const headers = new Headers()
    if (this.token) headers.set("Authorization", `Bearer ${this.token}`)
    const apiPath = path.startsWith("/api/v1/") ? path : `/api/v1${path}`
    let response: Response
    try {
      response = await fetch(`${this.baseUrl}${apiPath}`, { headers })
    } catch {
      throw new Error("Could not reach this engine. Check the API URL and network access.")
    }
    if (!response.ok) {
      throw await responseError(response)
    }
    const disposition = response.headers.get("Content-Disposition") ?? ""
    const encodedName = /filename\*=UTF-8''([^;]+)/i.exec(disposition)?.[1]
    const plainName = /filename="?([^";]+)"?/i.exec(disposition)?.[1]
    let filename = encodedName ? decodeURIComponent(encodedName) : plainName
    if (filename) filename = filename.replace(/^.*[\/]/, "")
    return { blob: await response.blob(), contentType: response.headers.get("Content-Type") ?? "", filename }
  }

  async request<T>(path: string, options: RequestInit = {}): Promise<T> {
    const headers = new Headers(options.headers)
    if (this.token) headers.set("Authorization", `Bearer ${this.token}`)
    if (options.body && !(options.body instanceof FormData) && !headers.has("Content-Type")) {
      headers.set("Content-Type", "application/json")
    }
    let response: Response
    try {
      response = await fetch(`${this.baseUrl}/api/v1${path}`, { ...options, headers })
    } catch {
      throw new Error("Could not reach this engine. Check the API URL and network access.")
    }
    if (!response.ok) {
      throw await responseError(response)
    }
    if (response.status === 204) return undefined as T
    return response.json() as Promise<T>
  }
}

export async function fetchTeams(api: ApiClient): Promise<Team[]> {
  const rows = await api.request<Array<Team | { ID: string; Name: string; Description: string; Score: number }>>("/teams")
  return rows.map(row => {
    const legacy = row as Team & { ID?: string; Name?: string; Description?: string; Score?: number }
    return {
      id: legacy.id ?? legacy.ID ?? "",
      name: legacy.name ?? legacy.Name ?? "",
      description: legacy.description ?? legacy.Description ?? "",
      score: legacy.score ?? legacy.Score ?? 0,
    }
  }).filter(team => team.id !== "")
}
export const fetchGroups = (api: ApiClient) => api.request<Group[]>("/groups")
export const fetchChecks = (api: ApiClient) => api.request<Check[]>("/checks")
export const fetchTeamChecks = (api: ApiClient, team: string) => api.request<Check[]>(`/teams/${encodeURIComponent(team)}/checks`)
export const fetchCheckHistory = (api: ApiClient, team: string, duration: string) => api.request<CheckEvent[]>(`/teams/${encodeURIComponent(team)}/checks/history?duration=${encodeURIComponent(duration)}`)
export const fetchTeamGroups = (api: ApiClient, team: string) => api.request<Group[]>(`/teams/${encodeURIComponent(team)}/groups`)
export const fetchInjects = (api: ApiClient, team: string) => api.request<Inject[]>(`/teams/${encodeURIComponent(team)}/injects`)
export const fetchInject = (api: ApiClient, team: string, id: string) => api.request<Inject>(`/teams/${encodeURIComponent(team)}/injects/${encodeURIComponent(id)}`)
export const fetchSubmission = (api: ApiClient, team: string, id: string) => api.request<Submission>(`/teams/${encodeURIComponent(team)}/injects/${encodeURIComponent(id)}/submissions`)
