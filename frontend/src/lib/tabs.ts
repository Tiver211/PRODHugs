export const TAB_FRESH_MS = 15_000
export const tabViews = {
  dashboard: () => import('@/views/DashboardView.vue'),
  users: () => import('@/views/UsersView.vue'),
  feed: () => import('@/views/FeedView.vue'),
  connections: () => import('@/views/ConnectionsView.vue'),
  leaderboard: () => import('@/views/LeaderboardView.vue'),
}
export type Tab = keyof typeof tabViews

export function isTab(name: unknown): name is Tab {
  return typeof name === 'string' && Object.hasOwn(tabViews, name)
}

// Only the five primary screens have independent scroll positions.
const positions = new Map<Tab, number>()
export function rememberTab(name: unknown, top: number) {
  if (isTab(name)) positions.set(name, Math.max(0, top))
}
export function tabPosition(name: unknown) {
  return isTab(name) ? (positions.get(name) ?? 0) : 0
}
export function clearTabPositions() {
  positions.clear()
}
