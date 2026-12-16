<script setup lang="ts">
import { onMounted, onUnmounted, ref, shallowRef } from 'vue'
import { useRoute } from 'vue-router'
import { usersApiV2 } from '@/api/client'
import { useAuthStore } from '@/stores/auth'
import { summarize, type Summary } from '@/recap/insights'
import { releaseCover } from '@/recap/coverAudio'
import RecapStory from '@/recap/RecapStory.vue'

const auth = useAuthStore()
const route = useRoute()
const data = shallowRef<Summary>()
const name = ref('')
const failed = ref(false)
const controller = new AbortController()
async function load() {
  failed.value = false
  try {
    if (import.meta.env.MODE === 'recap-demo') {
      const { profileFor } = await import('@/recap/demo')
      const profile = profileFor(route.query.profile)
      name.value = profile.name
      data.value = summarize(profile.hugs)
      return
    }
    const result = await usersApiV2.recap2026(controller.signal)
    if (controller.signal.aborted) return
    name.value = auth.user?.display_name || auth.user?.username || 'друг'
    data.value = summarize(result.data.hugs)
  } catch {
    if (controller.signal.aborted) return
    releaseCover()
    failed.value = true
  }
}
onMounted(load)
onUnmounted(() => {
  controller.abort()
  releaseCover()
})
</script>
<template>
  <RecapStory v-if="data" :data="data" :name="name" />
  <main v-else class="status" role="status">
    <img src="/mark.svg?v=lotti" width="72" alt="Лотти" />
    <template v-if="failed">
      <h1>Не удалось загрузить итоги</h1>
      <button @click="load">Попробовать снова</button>
    </template>
    <h1 v-else>Собираем твой год объятий…</h1>
    <RouterLink to="/dashboard">На главную</RouterLink>
  </main>
</template>
<style scoped>
.status {
  display: grid;
  place-items: center;
  place-content: center;
  min-height: 100dvh;
  gap: 24px;
  padding: 24px;
  text-align: center;
}
h1 {
  font-size: clamp(22px, 6vw, 38px);
  font-weight: 800;
  letter-spacing: -0.03em;
}
button {
  color: #101112;
  background: var(--acid);
  padding: 14px 22px;
  font-weight: 720;
  border-radius: 20px;
  cursor: pointer;
}
a {
  color: #dcd3ff;
}
</style>
