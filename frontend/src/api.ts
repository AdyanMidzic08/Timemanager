export interface Repo {
  name: string
  full_name: string
  description: string | null
  open_issues_count: number
  private: boolean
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

export const enc = encodeURIComponent
