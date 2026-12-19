<script setup lang="ts">
import { provide, onMounted, onUnmounted, type VNode } from 'vue'
import { useRoute } from 'vue-router'
import { useHugsStore } from '@/stores/hugs'
import { createPeoplePage, PAGE_SIZE, peoplePageKey } from '@/lib/peoplePage'
import { clearTabPositions, tabViews, type Tab } from '@/lib/tabs'

defineProps<{ page?: VNode }>()
const hugs = useHugsStore()
provide(
  peoplePageKey,
  createPeoplePage(() => hugs.searchUsers('', PAGE_SIZE)),
)

// Load the remaining navigation chunks one at a time during idle periods.
// No requests for user data until that tab is opened.
const route = useRoute()
let idle: number | undefined
let disposed = false
onMounted(() => {
  const connection = (
    navigator as Navigator & { connection?: { saveData?: boolean; effectiveType?: string } }
  ).connection
  if (
    connection?.saveData ||
    connection?.effectiveType?.includes('2g') ||
    !window.requestIdleCallback
  )
    return
  const queue = (Object.keys(tabViews) as Tab[]).filter((name) => name !== route.name)
  function warmNext() {
    const name = queue.shift()
    if (disposed || !name) return
    idle = window.requestIdleCallback(() => {
      void tabViews[name]()
        .catch(() => {})
        .then(warmNext)
    })
  }
  warmNext()
})
onUnmounted(() => {
  disposed = true
  if (idle !== undefined) window.cancelIdleCallback(idle)
  clearTabPositions()
})
</script>
<template>
  <KeepAlive :max="5">
    <component v-if="page" :is="page" :key="route.name" />
  </KeepAlive>
</template>
