<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { api, enc, hm, ref as issueRef, type Report } from '../api'
import { running } from '../timer'

const props = defineProps<{ owner: string; repo: string }>()
const base = `/repos/${enc(props.owner)}/${enc(props.repo)}`
const report = ref<Report | null>(null)
const error = ref('')

// Reload whenever a timer starts or stops: the numbers change then.
watch(running, load, { immediate: true })

async function load() {
  try {
    report.value = await api<Report>(base + '/stats')
  } catch (e) {
    error.value = (e as Error).message
  }
}

const maxDay = computed(() => Math.max(1, ...(report.value?.days.map((d) => d.seconds) ?? [])))

// Report times carry the server's time-zone offset, so slicing the ISO string
// shows the server's wall-clock time.
const day = (iso: string) => iso.slice(0, 10)
const clock = (iso: string) => iso.slice(11, 16)

// --- export ---
const reportPath = ref('docs/zeitnachweis.md')
const exporting = ref(false)
const exported = ref<{ commit_url: string; file_url: string } | null>(null)

async function exportReport() {
  exporting.value = true
  exported.value = null
  error.value = ''
  try {
    exported.value = await api(base + '/report', { method: 'POST', body: JSON.stringify({ path: reportPath.value }) })
  } catch (e) {
    error.value = (e as Error).message
  } finally {
    exporting.value = false
  }
}

// --- manual correction ---
type Session = Report['sessions'][number]
const editing = ref<{ id: number; start: string; end: string; note: string } | null>(null)

// shortcut: datetime-local uses the browser's time zone; fine while browser and TZ match.
const toLocal = (iso: string) => {
  const d = new Date(iso)
  return new Date(d.getTime() - d.getTimezoneOffset() * 60000).toISOString().slice(0, 16)
}

function edit(s: Session) {
  editing.value = { id: s.id, start: toLocal(s.start), end: toLocal(s.end), note: s.note }
}

async function save() {
  const e = editing.value!
  try {
    await api(`/entries/${e.id}`, {
      method: 'PATCH',
      body: JSON.stringify({
        started_at: new Date(e.start).toISOString(),
        ended_at: new Date(e.end).toISOString(),
        note: e.note,
      }),
    })
    editing.value = null
    await load()
  } catch (err) {
    error.value = (err as Error).message
  }
}

async function remove(s: Session) {
  if (!confirm(`Session vom ${day(s.start)} ${clock(s.start)} löschen?`)) return
  try {
    await api(`/entries/${s.id}`, { method: 'DELETE' })
    await load()
  } catch (err) {
    error.value = (err as Error).message
  }
}
</script>

<template>
  <div class="mb-4 flex flex-wrap items-center gap-3">
    <h2 class="text-xl font-semibold">Übersicht {{ owner }}/{{ repo }}</h2>
    <a :href="`#/r/${owner}/${repo}`" class="ml-auto text-sm hover:underline">← Issues</a>
  </div>
  <p v-if="error" class="mb-4 text-red-600">{{ error }}</p>
  <p v-if="!report">Lade…</p>
  <template v-else>
    <p class="mb-6 text-3xl font-bold tabular-nums">{{ hm(report.seconds) }} h
      <span class="text-base font-normal text-slate-500">gesamt, {{ report.sessions.length }} Sessions</span>
    </p>

    <section class="mb-8 rounded border border-slate-200 bg-white p-4">
      <h3 class="mb-2 font-semibold">Zeitnachweis</h3>
      <form class="flex flex-wrap items-center gap-2" @submit.prevent="exportReport">
        <label for="path" class="text-sm">Pfad im Repo</label>
        <input id="path" v-model="reportPath" class="flex-1 rounded border border-slate-300 px-2 py-1 font-mono text-sm" />
        <button :disabled="exporting" class="rounded bg-slate-900 px-3 py-1 text-white disabled:opacity-50">
          {{ exporting ? 'Committe…' : 'Zeitnachweis ins Repo schreiben' }}
        </button>
        <a :href="'/api' + base + '/report.pdf'" class="rounded border border-slate-300 px-3 py-1 hover:bg-slate-100">PDF herunterladen</a>
      </form>
      <p v-if="exported" class="mt-2 text-sm text-emerald-700">
        Committet: <a :href="exported.file_url" target="_blank" class="underline">Datei ansehen</a> ·
        <a :href="exported.commit_url" target="_blank" class="underline">Commit</a>
      </p>
    </section>

    <section class="mb-8">
      <h3 class="mb-2 font-semibold">Pro Issue/PR</h3>
      <table class="w-full rounded border border-slate-200 bg-white text-sm">
        <thead class="bg-slate-100 text-left"><tr>
          <th class="p-2">Nr.</th><th class="p-2">Titel</th><th class="p-2">Status</th>
          <th class="p-2 text-right">Sessions</th><th class="p-2 text-right">Zeit</th>
        </tr></thead>
        <tbody>
          <tr v-for="i in report.issues" :key="i.number" class="border-t">
            <td class="whitespace-nowrap p-2">{{ issueRef(i.number, i.pr) }}</td>
            <td class="p-2"><a :href="i.url" target="_blank" class="hover:underline">{{ i.title }}</a></td>
            <td class="p-2">{{ i.state }}</td>
            <td class="p-2 text-right">{{ i.sessions }}</td>
            <td class="p-2 text-right tabular-nums">{{ hm(i.seconds) }}</td>
          </tr>
        </tbody>
      </table>
    </section>

    <section class="mb-8">
      <h3 class="mb-2 font-semibold">Pro Tag</h3>
      <ul class="space-y-1 text-sm">
        <li v-for="d in report.days" :key="d.date" class="flex items-center gap-3">
          <span class="w-24 tabular-nums">{{ d.date }}</span>
          <span class="h-3 rounded bg-emerald-500" :style="{ width: (d.seconds / maxDay) * 60 + '%' }"></span>
          <span class="tabular-nums">{{ hm(d.seconds) }}</span>
        </li>
      </ul>
    </section>

    <section>
      <h3 class="mb-2 font-semibold">Sessions</h3>
      <table class="w-full rounded border border-slate-200 bg-white text-sm">
        <thead class="bg-slate-100 text-left"><tr>
          <th class="p-2">Datum</th><th class="p-2">Start</th><th class="p-2">Ende</th>
          <th class="p-2 text-right">Dauer</th><th class="p-2">Issue/PR</th><th class="p-2">Notiz</th><th></th>
        </tr></thead>
        <tbody>
          <template v-for="s in report.sessions" :key="s.id">
            <tr v-if="editing?.id === s.id" class="border-t bg-amber-50">
              <td colspan="7" class="p-2">
                <form class="flex flex-wrap items-center gap-2" @submit.prevent="save">
                  <label>Start <input v-model="editing.start" type="datetime-local" required class="rounded border px-1" /></label>
                  <label>Ende <input v-model="editing.end" type="datetime-local" required class="rounded border px-1" /></label>
                  <input v-model="editing.note" placeholder="Notiz" aria-label="Notiz" class="flex-1 rounded border px-1" />
                  <button class="rounded bg-slate-900 px-2 py-0.5 text-white">Speichern</button>
                  <button type="button" class="px-2" @click="editing = null">Abbrechen</button>
                </form>
              </td>
            </tr>
            <tr v-else class="border-t">
              <td class="p-2 tabular-nums">{{ day(s.start) }}</td>
              <td class="p-2 tabular-nums">{{ clock(s.start) }}</td>
              <td class="p-2 tabular-nums">{{ clock(s.end) }}</td>
              <td class="p-2 text-right tabular-nums">{{ hm(s.seconds) }}</td>
              <td class="whitespace-nowrap p-2">{{ issueRef(s.issue_number, s.pr) }}</td>
              <td class="p-2">{{ s.note }}</td>
              <td class="whitespace-nowrap p-2 text-right">
                <button class="text-slate-600 hover:underline" @click="edit(s)">Bearbeiten</button>
                <button class="ml-2 text-red-600 hover:underline" @click="remove(s)">Löschen</button>
              </td>
            </tr>
          </template>
        </tbody>
      </table>
    </section>
  </template>
</template>
