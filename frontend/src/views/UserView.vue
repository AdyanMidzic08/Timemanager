<script setup lang="ts">
import { ref } from 'vue'
import { go } from '../router'

const user = ref(localStorage.getItem('user') ?? '')
const q = ref('')

function submit() {
  const u = user.value.trim()
  if (!u) return
  localStorage.setItem('user', u)
  go('u', u)
}
</script>

<template>
  <form class="flex gap-2" @submit.prevent="submit">
    <label class="sr-only" for="user">GitHub-Username</label>
    <input id="user" v-model="user" placeholder="GitHub-Username" autofocus
      class="flex-1 rounded border border-slate-300 px-3 py-2" />
    <button class="rounded bg-slate-900 px-4 py-2 text-white">Repos anzeigen</button>
  </form>
  <form class="mt-4 flex gap-2" @submit.prevent="q.trim() && go('s', q.trim())">
    <label class="sr-only" for="search">Alle GitHub-Repos durchsuchen</label>
    <input id="search" v-model="q" type="search" placeholder="Alle GitHub-Repos durchsuchen, z. B. vue timer"
      class="flex-1 rounded border border-slate-300 px-3 py-2" />
    <button class="rounded bg-slate-900 px-4 py-2 text-white">Suchen</button>
  </form>
</template>
