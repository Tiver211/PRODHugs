import { afterEach, beforeEach, expect, jest, mock, test } from 'bun:test'
import { useWebSocket } from '../src/composables/useWebSocket'
import { clearAccessToken, setAccessToken } from '../src/lib/token'

const client = useWebSocket()
const originals = { WebSocket, fetch, window: globalThis.window }
const sockets = []

class TestSocket {
  sent = []
  readyState = 1

  constructor() {
    sockets.push(this)
  }

  send(payload) {
    this.sent.push(JSON.parse(payload))
  }

  receive(type) {
    this.onmessage({ data: JSON.stringify({ type }) })
  }

  close() {
    this.onclose()
  }
}

beforeEach(() => {
  jest.useFakeTimers()
  globalThis.WebSocket = TestSocket
  globalThis.window = { location: new URL('http://localhost') }
  globalThis.fetch = mock(async () => new Response(null, { status: 503 }))
  setAccessToken('initial')
})

afterEach(() => {
  client.disconnect()
  clearAccessToken()
  sockets.length = 0
  Object.assign(globalThis, originals)
  jest.useRealTimers()
})

function retry() {
  jest.advanceTimersByTime(3000)
}

test('connected requires server acknowledgement and JSON pings get pongs', async () => {
  await client.connect()
  const [ws] = sockets
  ws.onopen()
  expect(client.connected.value).toBe(false)
  ws.receive('connected')
  expect(client.connected.value).toBe(true)
  ws.receive('ping')
  expect(ws.sent).toEqual([{ type: 'auth', token: 'initial', client: 'web' }, { type: 'pong' }])
  ws.close()
  client.disconnect()
  jest.advanceTimersByTime(3000)
  expect(fetch).not.toHaveBeenCalled()
  expect(client.connected.value).toBe(false)
})

test('rejected initial auth refreshes and retries after a temporary failure', async () => {
  await client.connect()
  sockets[0].onopen()
  sockets[0].close()
  retry()
  expect(fetch).toHaveBeenCalledTimes(1)
  expect(sockets).toHaveLength(1)
  fetch.mockResolvedValueOnce(Response.json({ token: 'fresh' }))
  retry()
  sockets[1].onopen()
  expect(sockets[1].sent).toEqual([{ type: 'auth', token: 'fresh', client: 'web' }])
})

test('persistent refresh failure stops after three attempts', async () => {
  await client.connect()
  sockets[0].onopen()
  sockets[0].receive('connected')
  sockets[0].close()
  for (let i = 0; i < 3; i++) retry()
  jest.advanceTimersByTime(3000)
  expect(fetch).toHaveBeenCalledTimes(3)
  expect(sockets).toHaveLength(1)
})

test('Mini App identifies itself consistently at handshake and refresh', async () => {
  const previous = globalThis.document
  try {
    globalThis.document = { documentElement: { dataset: { telegramMiniApp: 'true' } } }
    await client.connect()
    sockets[0].onopen()
    expect(sockets[0].sent[0].client).toBe('telegram')
    sockets[0].close()
    retry()
    expect(fetch.mock.calls[0][1].headers['X-Prodhugs-Client']).toBe('telegram')
  } finally {
    globalThis.document = previous
  }
})
