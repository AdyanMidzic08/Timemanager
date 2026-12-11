<script setup lang="ts">
import { onMounted, ref } from 'vue'

const status = ref('…')

onMounted(async () => {
  const res = await fetch('/api/health')
  status.value = (await res.json()).message ?? 'Backend nicht erreichbar'
})
</script>

<template>
  <main class="mx-auto max-w-3xl p-8">
    <h1 class="text-3xl font-bold">issuetime</h1>
    <p class="mt-2 text-slate-600">{{ status }}</p>
  </main>
</template>
