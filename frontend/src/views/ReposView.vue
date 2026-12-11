<script setup lang="ts">
import { computed, ref } from 'vue'
import { api, enc, type Repo } from '../api'
import { go } from '../router'

// A user's repos, an organization's repos, or a GitHub-wide search.
const props = defineProps<{ user?: string; org?: string; search?: string }>()
const repos = ref<Repo[] | null>(null)
const error = ref('')
const q = ref('')
const shown = computed(() => {
  const t = q.value.trim().toLowerCase()
  return repos.value?.filter((r) => (r.name + ' ' + (r.description ?? '')).toLowerCase().includes(t)) ?? []
})

api<Repo[]>(
  props.search ? `/search/repos?q=${enc(props.search)}`
  : props.org ? `/orgs/${enc(props.org)}/repos`
  : `/users/${enc(props.user!)}/repos`,
)
  .then((r) => (repos.value = r))
  .catch((e) => (error.value = e.message))

// Organizations of the token owner, shown on the user's own list.
const orgs = ref<string[]>([])
if (props.user) api<string[]>('/orgs').then((o) => (orgs.value = o)).catch(() => {})
</script>

<template>
  <h2 class="mb-4 text-xl font-semibold">{{ search ? `Suche: ${search}` : org ? `Organisation ${org}` : `Repos von ${user}` }}</h2>
  <nav v-if="orgs.length" class="mb-4 flex flex-wrap items-center gap-2 text-sm">
    <span class="text-slate-500">Organisationen:</span>
    <a v-for="o in orgs" :key="o" :href="`#/o/${enc(o)}`"
      class="rounded border border-slate-300 bg-white px-3 py-1 hover:bg-slate-100">{{ o }}</a>
  </nav>
  <p v-if="error" class="text-red-600">{{ error }}</p>
  <p v-else-if="!repos">Lade…</p>
  <p v-else-if="!repos.length">Keine Repos gefunden.</p>
  <template v-else>
  <label class="sr-only" for="q">Repos durchsuchen</label>
  <input id="q" v-model="q" type="search" placeholder="Repos durchsuchen…" autofocus
    class="mb-4 w-full rounded border border-slate-300 px-3 py-2" />
  <p v-if="!shown.length">Kein Repo passt zu „{{ q }}“.</p>
  <ul v-else class="divide-y rounded border border-slate-200 bg-white">
    <li v-for="r in shown" :key="r.full_name">
      <button class="w-full px-4 py-3 text-left hover:bg-slate-50" @click="go('r', r.owner.login, r.name)">
        <span class="font-medium">{{ search ? r.full_name : r.name }}</span>
        <span v-if="r.private" class="ml-2 rounded bg-slate-200 px-1.5 text-xs">privat</span>
        <span v-if="r.fork" class="ml-2 rounded bg-amber-100 px-1.5 text-xs">Fork</span>
        <span class="float-right text-sm text-slate-500">{{ r.open_issues_count }} offen</span>
        <p v-if="r.description" class="text-sm text-slate-600">{{ r.description }}</p>
      </button>
    </li>
  </ul>
  </template>
</template>
