import { onActivated, onDeactivated, onUnmounted, watch } from 'vue'
import { useWebSocket } from '@/composables/useWebSocket'

// Refresh the visible screen on return. A broken socket invalidates the
// freshness window because events may have been lost during the disconnect.
export function useTabRefresh(refresh: (force: boolean) => void) {
  const ws = useWebSocket()
  let active = false
  let missed = false
  function resume() {
    if (!active || document.hidden) return
    const force = missed
    if (ws.connected.value) missed = false
    refresh(force)
  }
  watch(ws.connected, (connected) => {
    if (!connected) missed = true
    else if (missed) resume()
  })
  onActivated(() => {
    active = true
    document.addEventListener('visibilitychange', resume)
    resume()
  })
  function pause() {
    active = false
    document.removeEventListener('visibilitychange', resume)
  }
  onDeactivated(pause)
  onUnmounted(pause)
  return () => active && !document.hidden
}
