import { TAB_FRESH_MS } from './tabs'
import type { InjectionKey } from 'vue'
import type { SearchUser } from '@/stores/hugs'

export const PAGE_SIZE = 30

// One unfiltered page shared only by the dashboard and people tabs. Search text,
// additional pages and other accounts never go into this cache.
export function createPeoplePage(fetchPage: () => Promise<SearchUser[]>, now = Date.now) {
  let snapshot: SearchUser[] | undefined
  let expires = 0
  let pending: Promise<SearchUser[]> | undefined
  function read() {
    if (snapshot && now() < expires) return Promise.resolve(snapshot.slice())
    if (!pending) {
      pending = fetchPage()
        .then((rows) => {
          snapshot = rows.slice()
          expires = now() + TAB_FRESH_MS
          return snapshot
        })
        .finally(() => {
          pending = undefined
        })
    }
    return pending.then((rows) => rows.slice())
  }
  return {
    read,
    peek: () => snapshot?.slice(),
    invalidate: () => {
      expires = 0
    },
  }
}

export const peoplePageKey: InjectionKey<ReturnType<typeof createPeoplePage>> =
  Symbol('people-page')
