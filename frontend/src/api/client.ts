import { clientHeaders } from '@/lib/clientInfo'
import type { Hug as RecapHug } from '@/recap/types'
import axios, { type AxiosError, type InternalAxiosRequestConfig } from 'axios'
import router from '@/router'
import { clearAccessToken, getAccessToken, refreshAccessToken } from '@/lib/token'
import type { User } from '@/stores/auth'

const api = axios.create({
  baseURL: '/api/v1',
  headers: {
    'Content-Type': 'application/json',
  },
  withCredentials: true, // send HttpOnly cookies with every request
})

// v2 axios instance — shares cookies, JWT, and the silent-refresh interceptor
// installed below by piggybacking on the same response interceptor.
const apiV2 = axios.create({
  baseURL: '/api/v2',
  headers: {
    'Content-Type': 'application/json',
  },
  withCredentials: true,
})

for (const client of [api, apiV2]) {
  client.interceptors.request.use((config) => {
    config.headers.set(clientHeaders())
    const token = getAccessToken()
    if (token) config.headers.Authorization = `Bearer ${token}`
    return config
  })
}

// ── Response interceptor: silent refresh on 401 ──
const AUTH_PATHS = [
  '/auth/login',
  '/auth/refresh',
  '/auth/logout',
  '/auth/telegram/init',
  '/auth/telegram/poll',
  '/auth/telegram/miniapp',
]

function isAuthRequest(config: InternalAxiosRequestConfig | undefined): boolean {
  if (!config?.url) return false
  return AUTH_PATHS.some((p) => config.url!.endsWith(p))
}

// Optional callback set by the auth store to clear its reactive state on force-logout.
let onForceLogout: (() => void) | null = null

export function setForceLogoutHandler(handler: () => void) {
  onForceLogout = handler
}

function forceLogout() {
  clearAccessToken()
  localStorage.removeItem('user')
  // Clear Pinia auth store state to keep it in sync with localStorage.
  onForceLogout?.()
  router.push('/login')
}

function makeRefreshInterceptor(client: typeof api) {
  return async (error: AxiosError) => {
    const originalRequest = error.config

    if (error.response?.status !== 401 || !originalRequest || isAuthRequest(originalRequest)) {
      return Promise.reject(error)
    }

    if ((originalRequest as InternalAxiosRequestConfig & { _retried?: boolean })._retried) {
      forceLogout()
      return Promise.reject(error)
    }

    ;(originalRequest as InternalAxiosRequestConfig & { _retried?: boolean })._retried = true

    try {
      const newToken = await refreshAccessToken()
      if (!newToken) throw new Error('Refresh token unavailable')
      originalRequest.headers.Authorization = `Bearer ${newToken}`
      return client(originalRequest)
    } catch (refreshError) {
      forceLogout()
      return Promise.reject(refreshError)
    }
  }
}

api.interceptors.response.use((response) => response, makeRefreshInterceptor(api))
apiV2.interceptors.response.use((response) => response, makeRefreshInterceptor(apiV2))

export default api

// Auth
export interface AccountSession {
 id: string
 current: boolean
 started_at: string
 refreshed_at: string
 expires_at: string
 device: string
 login_method: string
}

export const authApi = {
  sessions: () => api.get<AccountSession[]>('/auth/sessions'),
  revokeSession: (id: string) => api.delete('/auth/sessions/' + encodeURIComponent(id)),
  revokeAllSessions: () => api.delete('/auth/sessions'),
  login: (username: string, password: string) => api.post('/auth/login', { username, password }),
  logout: () => api.post('/auth/logout'),
  me: () => api.get('/users/me'),
  initTelegramLogin: (signal: AbortSignal) =>
    api.post<{ bot_url: string; poll_token: string }>('/auth/telegram/init', undefined, {
      signal,
      timeout: 15000,
    }),
  pollTelegramLogin: (pollToken: string, signal: AbortSignal) =>
    api.post<{ token: string; user: User }>(
      '/auth/telegram/poll',
      { poll_token: pollToken },
      { signal, timeout: 10000 },
    ),
  loginTelegramMiniApp: (initData: string) =>
    api.post<{ token: string; user: User }>('/auth/telegram/miniapp', { init_data: initData }, { timeout: 10000 }),
}

// Hugs
export const hugsApi = {
  suggest: (userId: string, hugType?: string, comment?: string, captchaToken?: string) =>
    api.post(
      `/hugs/${userId}`,
      hugType || comment || captchaToken
        ? {
            ...(hugType ? { hug_type: hugType } : {}),
            ...(comment ? { comment } : {}),
            ...(captchaToken ? { captcha_token: captchaToken } : {}),
          }
        : undefined,
    ),
  accept: (hugId: string) => api.post(`/hugs/${hugId}/accept`),
  decline: (hugId: string) => api.post(`/hugs/${hugId}/decline`),
  cancel: (hugId: string) => api.post(`/hugs/${hugId}/cancel`),
  getDetail: (hugId: string) => api.get(`/hugs/detail/${hugId}`),
  getInbox: () => api.get('/hugs/inbox'),
  getOutgoing: () => api.get('/hugs/outgoing'),
  getInboxCount: () => api.get('/hugs/inbox/count'),
  getCooldown: (userId: string) => api.get(`/hugs/cooldown/${userId}`),
  upgradeCooldown: (userId: string) => api.post(`/hugs/cooldown/${userId}/upgrade`),
  getHistory: () => api.get('/hugs/history'),
  getFeed: (limit = 50, offset = 0) => api.get('/hugs/feed', { params: { limit, offset } }),
  getActivity: () => api.get('/hugs/activity'),
  buySlot: () => api.post('/hugs/slots/buy'),
}

// Intimacy
export const intimacyApi = {
  getPairIntimacy: (userId: string) => api.get(`/intimacy/${userId}`),
  getConnections: (limit = 20, offset = 0) =>
    api.get('/intimacy/connections', { params: { limit, offset } }),
  getLeaderboard: (limit = 20, offset = 0) =>
    api.get('/intimacy/leaderboard', { params: { limit, offset } }),
}

// Streaks
export const streaksApi = {
  getPairStreak: (userId: string) => api.get(`/streaks/${userId}`),
  getTopStreaks: () => api.get('/streaks/top'),
}

// Balance
export const balanceApi = {
  get: () => api.get('/balance'),
  claimDaily: () => api.post('/daily-reward'),
}

// Users
export const usersApi = {
  search: (q = '', limit = 20, offset = 0) =>
    api.get('/users/search', { params: { q, limit, offset } }),
  getVIPs: () => api.get('/users/vips'),
  getProfile: (userId: string) => api.get(`/users/${userId}/profile`),
  updateSettings: (data: { gender?: string; display_name?: string | null; tag?: string | null }) =>
    api.put('/users/me/settings', data),
  createTelegramLinkToken: () =>
    api.post<{ token: string; bot_url: string }>('/users/me/telegram/link-token', undefined, {
      timeout: 15000,
    }),
  unlinkTelegram: (password: string) => api.delete('/users/me/telegram', { data: { password } }),
  requestPasswordCode: () => api.post('/users/me/password/code'),
  setPasswordWithCode: (code: string, password: string) =>
    api.put('/users/me/password', { telegram_code: code, new_password: password }),
  changePassword: (oldPassword: string, newPassword: string) =>
    api.put('/users/me/password', { old_password: oldPassword, new_password: newPassword }),
  blockUser: (userId: string) => api.post(`/users/${userId}/block`),
  unblockUser: (userId: string) => api.delete(`/users/${userId}/block`),
  getBlockedUsers: () => api.get('/users/me/blocked'),
  promote: (bid: number, message?: string) => api.post('/users/promote', { bid, message }),
}

// Leaderboard
export const leaderboardApi = {
  get: (limit = 20, offset = 0) => api.get('/leaderboard', { params: { limit, offset } }),
}

export interface AdminAnnouncement {
  id: string
  message: string
  created_at: string
  active: boolean
}

// Announcements
export const announcementsApi = {
  getActive: () => api.get('/announcements/active'),
  dismiss: (id: string) => api.post(`/announcements/${id}/dismiss`),
}

// Admin
export const adminApi = {
  getStats: () => api.get('/admin/stats'),
  getUsers: (limit = 20, offset = 0, q?: string) =>
    api.get('/admin/users', { params: { limit, offset, ...(q ? { q } : {}) } }),
  banUser: (userId: string) => api.put(`/admin/users/${userId}/ban`),
  unbanUser: (userId: string) => api.delete(`/admin/users/${userId}/ban`),
  updateUsername: (userId: string, username: string) =>
    api.put(`/admin/users/${userId}/username`, { username }),
  updateGender: (userId: string, gender: string | null) =>
    api.put(`/admin/users/${userId}/gender`, { gender }),
  updateDisplayName: (userId: string, displayName: string | null) =>
    api.put(`/admin/users/${userId}/display-name`, { display_name: displayName }),
  updateTag: (userId: string, tag: string | null) => api.put(`/admin/users/${userId}/tag`, { tag }),
  updateSpecialTag: (userId: string, specialTag: string | null) =>
    api.put(`/admin/users/${userId}/special-tag`, { special_tag: specialTag }),
  updatePassword: (userId: string, password: string) =>
    api.put(`/admin/users/${userId}/password`, { password }),
  updateBalance: (userId: string, amount: number) =>
    api.put(`/admin/users/${userId}/balance`, { amount }),
  updateCaptchaType: (userId: string, captchaType: string) =>
    api.put(`/admin/users/${userId}/captcha-type`, { captcha_type: captchaType }),
  clearPromotion: (userId: string) => api.delete(`/admin/users/${userId}/promotion`),
  deleteUser: (userId: string) => api.delete(`/admin/users/${userId}`),
  listAnnouncements: () => api.get<AdminAnnouncement[]>('/admin/announcements'),
  updateAnnouncement: (id: string, message: string, active: boolean) =>
    api.put(`/admin/announcements/${id}`, { message, active }),
  createAnnouncement: (message: string) => api.post('/admin/announcements', { message }),
  deleteAnnouncement: (id: string) => api.delete(`/admin/announcements/${id}`),
}

// ── v2 API (spec at backend/api/openapi-v2.yaml) ──
// v2 endpoints currently power: profile lookup by username, "@username"
// search, and read-only daily-reward status. v1 endpoints stay available as
// legacy.

export const usersApiV2 = {
  recap2026: (signal: AbortSignal) =>
    apiV2.get<{ hugs: RecapHug[] }>('/users/me/recap/2026', { signal, timeout: 15000 }),
  // q can include a leading "@" to filter by username substring only.
  search: (q = '', limit = 20, offset = 0) =>
    apiV2.get('/users/search', { params: { q, limit, offset } }),
  // usernameOrId may be a UUID, a bare username, or "@username".
  getProfile: (usernameOrId: string) =>
    apiV2.get(`/users/${encodeURIComponent(usernameOrId)}/profile`),
}

export const balanceApiV2 = {
  getDailyRewardStatus: () =>
    apiV2.get<{
      can_claim: boolean
      next_claim_at: string
      streak_days: number
      last_claimed_at?: string | null
    }>('/daily-reward/status'),
}

export interface UserNoteDTO {
  target_id: string
  target_username?: string
  target_display_name?: string | null
  content: string
  updated_at: string
}

export const notesApiV2 = {
  // usernameOrId may be a UUID, a bare username, or "@username".
  get: (usernameOrId: string) =>
    apiV2.get<UserNoteDTO>(`/users/${encodeURIComponent(usernameOrId)}/note`),
  upsert: (usernameOrId: string, content: string) =>
    apiV2.put<UserNoteDTO>(`/users/${encodeURIComponent(usernameOrId)}/note`, {
      content,
    }),
  remove: (usernameOrId: string) =>
    apiV2.delete<void>(`/users/${encodeURIComponent(usernameOrId)}/note`),
  list: (limit = 50, offset = 0) =>
    apiV2.get<UserNoteDTO[]>('/notes', { params: { limit, offset } }),
}

// Captcha
export const captchaApi = {
  getSudoku: (targetId: string) =>
    api.get<{ id: string; puzzle: number[][] }>('/captcha/sudoku', {
      params: { target_id: targetId },
    }),
  verifyCell: (id: string, row: number, col: number, value: number) =>
    api.post<{ correct: boolean; errors: number; failed: boolean }>(
      `/captcha/sudoku/${id}/verify-cell`,
      {
        row,
        col,
        value,
      },
    ),
  completeSudoku: (id: string) =>
    api.post<{ captcha_token: string }>(`/captcha/sudoku/${id}/complete`),
  getCasino: () => api.get<{ id: string; expires_at: string }>('/captcha/casino'),
  spinCasino: (id: string) =>
    api.post<{ win: boolean; captcha_token?: string; cooldown_until?: string }>(
      `/captcha/casino/${id}/spin`,
    ),
}
