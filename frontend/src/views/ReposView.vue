<script setup lang="ts">
import { ref } from 'vue'
import { api, enc, type Repo } from '../api'
import { go } from '../router'

const props = defineProps<{ user: string }>()
const repos = ref<Repo[] | null>(null)
const error = ref('')

api<Repo[]>(`/users/${enc(props.user)}/repos`)
  .then((r) => (repos.value = r))
  .catch((e) => (error.value = e.message))
</script>

<template>
  <h2 class="mb-4 text-xl font-semibold">Repos von {{ user }}</h2>
  <p v-if="error" class="text-red-600">{{ error }}</p>
  <p v-else-if="!repos">Lade…</p>
  <p v-else-if="!repos.length">Keine Repos gefunden.</p>
  <ul v-else class="divide-y rounded border border-slate-200 bg-white">
    <li v-for="r in repos" :key="r.full_name">
      <button class="w-full px-4 py-3 text-left hover:bg-slate-50" @click="go('r', r.owner.login, r.name)">
        <span class="font-medium">{{ r.name }}</span>
        <span v-if="r.private" class="ml-2 rounded bg-slate-200 px-1.5 text-xs">privat</span>
        <span class="float-right text-sm text-slate-500">{{ r.open_issues_count }} offen</span>
        <p v-if="r.description" class="text-sm text-slate-600">{{ r.description }}</p>
      </button>
    </li>
  </ul>
</template>
