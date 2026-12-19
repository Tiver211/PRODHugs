import { clientHeaders } from './clientInfo'
import { ref } from 'vue'

export const accessToken = ref<string | null>(null)

let refreshPromise: Promise<string | null> | null = null

export function getAccessToken(): string | null {
  return accessToken.value
}

export function setAccessToken(token: string | null) {
  accessToken.value = token
}

export function clearAccessToken() {
  accessToken.value = null
}

/** Refresh at most once for the whole application, including axios clients. */
export async function refreshAccessToken(): Promise<string | null> {
  if (refreshPromise) return refreshPromise

  refreshPromise = fetch('/api/v1/auth/refresh', {
    method: 'POST',
    headers: clientHeaders(),
    credentials: 'include',
  })
    .then(async (res) => {
      if (!res.ok) return null
      const data = (await res.json()) as { token?: unknown }
      if (typeof data.token === 'string' && data.token.length > 0) {
        accessToken.value = data.token
        return data.token
      }
      return null
    })
    .catch(() => null)
    .finally(() => {
      refreshPromise = null
    })

  return refreshPromise
}

export async function ensureAccessToken(forceRefresh = false): Promise<string | null> {
  if (!forceRefresh && accessToken.value) return accessToken.value
  return refreshAccessToken()
}
