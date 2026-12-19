import { onDeactivated, onUnmounted } from 'vue'
import { useWebSocket } from '@/composables/useWebSocket'
import { useTabRefresh } from '@/composables/useTabRefresh'
import type { HugFeedItem } from '@/stores/hugs'

// Coalesce a busy stream into occasional refreshes of the visible table.
// Hidden tables only remember that something changed.
export function useHugUpdates(
  applies: (hug: HugFeedItem) => boolean,
  invalidate: () => void,
  load: () => void,
) {
  let timer: ReturnType<typeof setTimeout> | undefined
  function cancel() {
    clearTimeout(timer)
    timer = undefined
  }
  const visible = useTabRefresh((force) => {
    if (force) invalidate()
    load()
  })
  const unsubscribe = useWebSocket().on<HugFeedItem>('hug_completed', (item) => {
    if (!applies(item)) return
    invalidate()
    if (!visible() || timer) return
    timer = setTimeout(() => {
      timer = undefined
      if (visible()) load()
    }, 5000)
  })
  onDeactivated(cancel)
  onUnmounted(() => {
    cancel()
    unsubscribe()
  })
}
