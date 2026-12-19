import { clientInfo } from '@/lib/clientInfo'
import { ref } from 'vue'
import { ensureAccessToken } from '@/lib/token'

const socket = ref<WebSocket | null>(null)
const connected = ref(false)
const listeners = new Map<string, Set<(data: unknown) => void>>()

// WebSocket typed message wrapper
export interface WSMessage<T = unknown> {
  type:
    | 'hug_completed'
    | 'hug_suggestion'
    | 'hug_declined'
    | 'hug_cancelled'
    | 'hug_expired'
    | 'inbox_count'
    | 'online_count'
    | 'online_users'
    | 'announcement_changed'
    | 'announcement'
    | 'announcement_removed'
    | 'vips_updated'
  data: T
}

type IncomingWSMessage = WSMessage | { type: 'ping' } | { type: 'connected' }

let reconnectTimeout: ReturnType<typeof setTimeout> | null = null
let isIntentionallyDisconnected = false
// Monotonically increasing ID to scope onclose handlers to the correct socket instance.
let connectGeneration = 0
let connecting: Promise<void> | null = null
let refreshRequired = false
let refreshFailures = 0

export function useWebSocket() {
  function scheduleReconnect() {
    if (isIntentionallyDisconnected || reconnectTimeout) return
    reconnectTimeout = setTimeout(() => {
      reconnectTimeout = null
      void connect()
    }, 3000)
  }

  async function connect() {
    // Prevent duplicate connections
    if (socket.value && socket.value.readyState !== WebSocket.CLOSED) {
      return
    }

    isIntentionallyDisconnected = false

    if (connecting) return connecting
    const gen = ++connectGeneration
    connecting = (async () => {
      const token = await ensureAccessToken(refreshRequired)
      if (gen !== connectGeneration) return
      if (!token) {
        // Refresh returns null for both outages and invalid sessions. Bound
        // retries so a revoked cookie cannot cause an endless refresh loop.
        if (++refreshFailures < 3) scheduleReconnect()
        return
      }
      refreshFailures = 0
      refreshRequired = false

      const proto = window.location.protocol === 'https:' ? 'wss:' : 'ws:'
      const url = `${proto}//${window.location.host}/api/v1/ws`

      const ws = new WebSocket(url)

      // Assign immediately to prevent duplicate connect() calls passing the null guard.
      socket.value = ws

      ws.onopen = () => {
        if (gen !== connectGeneration) return
        // An expired access token can be rejected before the first connected frame.
        refreshRequired = true
        ws.send(JSON.stringify({ type: 'auth', token, client: clientInfo() }))
        // The server sets connected only after validating and registering auth.
        connected.value = false
        if (reconnectTimeout) {
          clearTimeout(reconnectTimeout)
          reconnectTimeout = null
        }
      }

      ws.onmessage = (event) => {
        if (gen !== connectGeneration) return
        try {
          const msg = JSON.parse(event.data) as IncomingWSMessage
          if (msg.type === 'ping') {
            ws.send(JSON.stringify({ type: 'pong' }))
            return
          }
          if (msg.type === 'connected') {
            connected.value = true
            return
          }
          const handlers = listeners.get(msg.type)
          if (handlers) {
            handlers.forEach((fn) => fn(msg.data))
          }
        } catch {
          // Ignore malformed messages
        }
      }

      ws.onclose = () => {
        // Only process if this is still the current socket (prevents stale onclose
        // from an old socket clobbering a newly created connection).
        if (gen !== connectGeneration) return

        connected.value = false
        socket.value = null
        scheduleReconnect()
      }

      ws.onerror = () => ws.close()
    })()
    try {
      await connecting
    } finally {
      if (gen === connectGeneration) connecting = null
    }
  }

  function on<T = unknown>(type: WSMessage<T>['type'], handler: (data: T) => void): () => void {
    if (!listeners.has(type)) {
      listeners.set(type, new Set())
    }
    // Cast is safe: the handler will receive the correct type at runtime
    // because the backend sends typed messages matching the 'type' field
    const h = handler as (data: unknown) => void
    listeners.get(type)!.add(h)

    // Return cleanup function
    return () => {
      listeners.get(type)?.delete(h)
    }
  }

  function disconnect() {
    isIntentionallyDisconnected = true
    // Increment generation so any pending onclose from the current socket is ignored.
    connectGeneration++
    connecting = null
    refreshRequired = false
    refreshFailures = 0
    // Clear reconnect timeout
    if (reconnectTimeout) {
      clearTimeout(reconnectTimeout)
      reconnectTimeout = null
    }
    if (socket.value) {
      socket.value.close()
      socket.value = null
    }
    connected.value = false
    // Clear all listeners to prevent stale handlers leaking across auth sessions.
    listeners.clear()
  }

  return { connected, connect, disconnect, on }
}
