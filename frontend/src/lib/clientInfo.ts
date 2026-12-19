// The Mini App sets this flag before login and then clears the launch hash.
export function clientInfo(): string {
  const kind =
    globalThis.document?.documentElement.dataset.telegramMiniApp === 'true' ? 'telegram' : 'web'
  const revision = import.meta.env.VITE_BUILD_SHA
  return revision && /^[a-f0-9]{40}$/.test(revision) ? kind + '/' + revision.slice(0, 12) : kind
}

export function clientHeaders() {
  return { 'X-Prodhugs-Client': clientInfo() }
}
