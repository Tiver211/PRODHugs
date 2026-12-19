import type { HugFeedItem } from '@/stores/hugs'

// The API pages by offset while events can arrive over the socket during a request.
// Both visible and queued items occupy positions in the next page.
export function createFeedTimeline() {
  const known = new Set<string>()
  const take = (item: HugFeedItem) => {
    if (known.has(item.id)) return false
    known.add(item.id)
    return true
  }
  return {
    take,
    page: (items: HugFeedItem[]) => items.filter(take),
    get offset() {
      return known.size
    },
  }
}

// A reconnect may cover more than one page. Never splice two disjoint
// pages together: in that case pagination must restart at the new head.
export function mergeFeedHead(current: HugFeedItem[], page: HugFeedItem[], limit: number) {
  const ids = new Set(current.map((item) => item.id))
  const fresh = page.filter((item) => !ids.has(item.id))
  const gap = page.length === limit && fresh.length === limit && current.length > 0
  return { fresh, gap }
}
