export interface Repo {
  name: string
  full_name: string
  description: string | null
  open_issues_count: number
  private: boolean
  fork: boolean
  html_url: string
  owner: { login: string }
}

export interface Issue {
  number: number
  title: string
  state: 'open' | 'closed'
  html_url: string
  labels: { name: string; color: string }[]
  assignee: { login: string } | null
  is_pr: boolean
}

export async function api<T>(path: string, init?: RequestInit): Promise<T> {
  const res = await fetch('/api' + path, {
    ...init,
    headers: init?.body ? { 'Content-Type': 'application/json' } : undefined,
  })
  const data = res.status === 204 ? null : await res.json()
  if (!res.ok) throw new Error(data?.error ?? res.statusText)
  return data as T
}

/** "#12" for an issue, "PR #12" for a pull request. */
export const ref = (n: number, pr: boolean) => (pr ? `PR #${n}` : `#${n}`)

export const enc = encodeURIComponent

export interface Entry {
  id: number
  owner: string
  repo: string
  issue_number: number
  issue_title: string
  started_at: string
  ended_at: string | null
  note: string
}

/** Seconds → "h:mm" (or "h:mm:ss" with seconds=true). */
export function hm(totalSeconds: number, seconds = false): string {
  const s = Math.max(0, Math.round(totalSeconds))
  const h = Math.floor(s / 3600)
  const m = String(Math.floor((s % 3600) / 60)).padStart(2, '0')
  return seconds ? `${h}:${m}:${String(s % 60).padStart(2, '0')}` : `${h}:${m}`
}

export interface Report {
  owner: string
  repo: string
  from: string
  to: string
  seconds: number
  issues: { number: number; pr: boolean; title: string; state: string; url: string; sessions: number; seconds: number }[]
  days: { date: string; seconds: number }[]
  sessions: { id: number; issue_number: number; pr: boolean; issue_title: string; start: string; end: string; seconds: number; note: string }[]
}
