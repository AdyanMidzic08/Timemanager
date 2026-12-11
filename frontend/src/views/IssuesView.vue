<script setup lang="ts">
import { ref, watch } from 'vue'
import { api, enc, type Issue } from '../api'
import { running, startTimer, stopTimer } from '../timer'

const props = defineProps<{ owner: string; repo: string }>()
const state = ref<'open' | 'closed' | 'all'>('open')
const issues = ref<Issue[] | null>(null)
const error = ref('')

watch(state, load, { immediate: true })

const isRunning = (i: Issue) =>
  running.value?.owner === props.owner && running.value.repo === props.repo && running.value.issue_number === i.number

async function load() {
  issues.value = null
  error.value = ''
  try {
    issues.value = await api<Issue[]>(`/repos/${enc(props.owner)}/${enc(props.repo)}/issues?state=${state.value}`)
  } catch (e) {
    error.value = (e as Error).message
  }
}
</script>

<template>
  <div class="mb-4 flex flex-wrap items-center gap-3">
    <h2 class="text-xl font-semibold">{{ owner }}/{{ repo }}</h2>
    <a :href="`#/r/${owner}/${repo}/stats`" class="ml-auto rounded border border-slate-300 px-3 py-1 hover:bg-slate-100">Übersicht &amp; Export</a>
    <select v-model="state" aria-label="Status-Filter" class="rounded border border-slate-300 px-2 py-1">
      <option value="open">Offen</option>
      <option value="closed">Geschlossen</option>
      <option value="all">Alle</option>
    </select>
  </div>
  <p v-if="error" class="text-red-600">{{ error }}</p>
  <p v-else-if="!issues">Lade…</p>
  <p v-else-if="!issues.length">Keine Issues.</p>
  <ul v-else class="divide-y rounded border border-slate-200 bg-white">
    <li v-for="i in issues" :key="i.number" class="flex items-center gap-3 px-4 py-3">
      <div class="flex-1">
        <a :href="i.html_url" target="_blank" class="font-medium hover:underline">
          <span class="text-slate-500">#{{ i.number }}</span> {{ i.title }}
        </a>
        <span v-if="i.state === 'closed'" class="ml-2 rounded bg-purple-100 px-1.5 text-xs text-purple-800">geschlossen</span>
        <div class="mt-1 flex flex-wrap gap-1 text-xs">
          <span v-for="l in i.labels" :key="l.name" class="rounded px-1.5"
            :style="{ background: '#' + l.color + '33', border: '1px solid #' + l.color }">{{ l.name }}</span>
          <span v-if="i.assignee" class="text-slate-500">→ {{ i.assignee.login }}</span>
        </div>
      </div>
      <button v-if="isRunning(i)" class="rounded bg-red-600 px-3 py-1 text-white" @click="stopTimer('')">Stopp</button>
      <button v-else class="rounded bg-emerald-600 px-3 py-1 text-white"
        @click="startTimer(owner, repo, i.number, i.title)">Start</button>
    </li>
  </ul>
</template>
