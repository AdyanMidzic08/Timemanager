import { ref } from 'vue'
import { api, type Entry } from './api'

// The running timer lives in the database; this is only the shared view of it.
export const running = ref<Entry | null>(null)
export const timerError = ref('')

async function call(fn: () => Promise<Entry | null>) {
  timerError.value = ''
  try {
    running.value = await fn()
  } catch (e) {
    timerError.value = (e as Error).message
  }
}

export const loadTimer = () => call(() => api<Entry | null>('/timer'))

export const startTimer = (owner: string, repo: string, issue_number: number, issue_title: string) =>
  call(() => api<Entry>('/timer/start', {
    method: 'POST',
    body: JSON.stringify({ owner, repo, issue_number, issue_title }),
  }))

export const stopTimer = (note: string) =>
  call(async () => {
    await api<Entry | null>('/timer/stop', { method: 'POST', body: JSON.stringify({ note }) })
    return null
  })
