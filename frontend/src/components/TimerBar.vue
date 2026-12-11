<script setup lang="ts">
import { onUnmounted, ref, watch } from 'vue'
import { hm } from '../api'
import { running, stopTimer, timerError } from '../timer'

const now = ref(Date.now())
const tick = setInterval(() => (now.value = Date.now()), 1000)
onUnmounted(() => clearInterval(tick))

const note = ref('')
watch(running, () => (note.value = ''))
</script>

<template>
  <div v-if="running" class="sticky top-0 z-10 border-b border-emerald-300 bg-emerald-50" role="status">
    <form class="mx-auto flex max-w-4xl flex-wrap items-center gap-3 px-6 py-2" @submit.prevent="stopTimer(note)">
      <span class="font-mono text-lg tabular-nums">{{ hm((now - Date.parse(running.started_at)) / 1000, true) }}</span>
      <a :href="`#/r/${running.owner}/${running.repo}`" class="flex-1 truncate hover:underline">
        {{ running.repo }} <b>#{{ running.issue_number }}</b> {{ running.issue_title }}
      </a>
      <input v-model="note" placeholder="Notiz: was hast du gemacht?" aria-label="Notiz"
        class="w-64 rounded border border-emerald-300 px-2 py-1" />
      <button class="rounded bg-red-600 px-3 py-1 text-white">Stopp</button>
    </form>
  </div>
  <p v-if="timerError" class="bg-red-50 px-6 py-2 text-center text-red-700">{{ timerError }}</p>
</template>
