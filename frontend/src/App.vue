<script setup lang="ts">
import { route } from './router'
import UserView from './views/UserView.vue'
import ReposView from './views/ReposView.vue'
import IssuesView from './views/IssuesView.vue'
import StatsView from './views/StatsView.vue'
import TimerBar from './components/TimerBar.vue'
import { loadTimer } from './timer'

loadTimer()
</script>

<template>
  <TimerBar />
  <main class="mx-auto max-w-4xl p-6">
    <h1 class="mb-6 text-2xl font-bold"><a href="#/">issuetime</a></h1>
    <ReposView v-if="route[0] === 'u' && route[1]" :user="route[1]" :key="route[1]" />
    <ReposView v-else-if="route[0] === 'o' && route[1]" :org="route[1]" :key="'o' + route[1]" />
    <ReposView v-else-if="route[0] === 's' && route[1]" :search="route[1]" :key="'q' + route[1]" />
    <StatsView
      v-else-if="route[0] === 'r' && route[2] && route[3] === 'stats'"
      :owner="route[1]!"
      :repo="route[2]"
      :key="'s' + route[1] + '/' + route[2]"
    />
    <IssuesView
      v-else-if="route[0] === 'r' && route[2]"
      :owner="route[1]!"
      :repo="route[2]"
      :key="route[1] + '/' + route[2]"
    />
    <UserView v-else />
  </main>
</template>
