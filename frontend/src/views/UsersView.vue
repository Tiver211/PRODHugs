<script setup lang="ts">
import { ref, computed, inject, onDeactivated, onUnmounted, watch, nextTick } from 'vue'
import { ChevronRight, Loader2, Star, Send } from 'lucide-vue-next'
import { useHugsStore, type SearchUser } from '@/stores/hugs'
import { useOnlineStore } from '@/stores/online'
import { useAuthStore } from '@/stores/auth'
import { useWebSocket } from '@/composables/useWebSocket'
import { useTicker } from '@/composables/useTicker'
import { formatRemainingTime } from '@/lib/utils'
import { Button } from '@/components/ui/button'
import { Skeleton } from '@/components/ui/skeleton'
import UserCard from '@/components/UserCard.vue'
import PeopleSearch from '@/components/PeopleSearch.vue'
import PersonAvatar from '@/components/PersonAvatar.vue'
import PromotionModal from '@/components/PromotionModal.vue'
import { peoplePageKey, PAGE_SIZE } from '@/lib/peoplePage'
import { TAB_FRESH_MS } from '@/lib/tabs'
import { useTabRefresh } from '@/composables/useTabRefresh'

const peoplePage = inject(peoplePageKey)!
let refreshedAt = 0
let active = false
let vipDirty = false
const backgroundRefresh = ref(false)
const returned = ref(false)

const hugsStore = useHugsStore()
const onlineStore = useOnlineStore()
const auth = useAuthStore()
const ws = useWebSocket()
const { now } = useTicker()
const query = ref('')
const searchTerm = computed(() => query.value.trim())
const displayedTerm = ref('')
const error = ref(false)
const initialPage = ref<SearchUser[]>(peoplePage.peek() ?? [])
const users = ref<SearchUser[]>(initialPage.value.slice())
const loading = ref(false)
const loadingVips = ref(false)
const loadingMore = ref(false)
const hasMore = ref(true)
const sentinel = ref<HTMLElement | null>(null)
const resultCount = computed(() => users.value.length + (hasMore.value ? '+' : ''))
const promotionOpen = ref(false)

watch(promotionOpen, (isOpen) => {
  if (isOpen) {
    auth.fetchMe()
  }
})

// ── Sponsored users (top 3) ──
const sponsoredUsers = computed(() => {
  return hugsStore.vips.slice(0, 3)
})

// ── Main list users (excluding those shown in sponsored slots) ──
const mainListUsers = computed(() => {
  // Search results are ranked before pagination. Keep that order across pages.
  if (displayedTerm.value) return users.value
  const sponsoredIds = new Set(sponsoredUsers.value.map((u) => u.id.toLowerCase()))

  const list = users.value.filter((u) => !sponsoredIds.has(u.id.toLowerCase()))

  return list.sort((a, b) => {
    // 1. Other VIPs (if > 3)
    const aPromoted = a.promoted_until && new Date(a.promoted_until) > new Date() ? 0 : 1
    const bPromoted = b.promoted_until && new Date(b.promoted_until) > new Date() ? 0 : 1
    if (aPromoted !== bPromoted) return aPromoted - bPromoted

    // 2. Online status
    const aOnline = onlineStore.isOnline(a.id) ? 0 : 1
    const bOnline = onlineStore.isOnline(b.id) ? 0 : 1
    if (aOnline !== bOnline) return aOnline - bOnline

    // 3. Activity status
    const aActive = a.is_recently_active ? 0 : 1
    const bActive = b.is_recently_active ? 0 : 1
    if (aActive !== bActive) return aActive - bActive

    // 4. Preserve backend order (default)
    return 0
  })
})

// Limit the synchronous work on a new query without changing the API page
// size, ranking, totals or saved depth when returning to this tab.
function renderStep() {
  if (window.matchMedia('(min-width: 1024px)').matches) return PAGE_SIZE
  return Math.max(10, Math.ceil(window.innerHeight / 75) + 1)
}
const renderLimit = ref(renderStep())
const renderedUsers = computed(() => mainListUsers.value.slice(0, renderLimit.value))
const hasLocalRows = computed(() => renderLimit.value < mainListUsers.value.length)
watch(displayedTerm, () => {
  renderLimit.value = renderStep()
})

const free = computed(() =>
  Math.max(0, hugsStore.slotInfo.total_slots - hugsStore.outgoingHugs.length),
)
const isMePromoted = computed(() => {
  if (!auth.user?.promoted_until) return false
  return new Date(auth.user.promoted_until) > new Date()
})

const isMeOnCooldown = computed(() => {
  if (!auth.user?.vip_cooldown_until) return false
  return new Date(auth.user.vip_cooldown_until) > new Date()
})

const isMeInTop3 = computed(() => {
  if (!auth.user?.id) return false
  const myId = auth.user.id.toLowerCase()
  return sponsoredUsers.value.some((u) => u.id.toLowerCase() === myId)
})

const isMeOutbid = computed(() => {
  // Don't show "outbid" status while VIPs are loading to prevent flickering
  if (loadingVips.value) return false
  return isMePromoted.value && !isMeInTop3.value
})

// Store the timestamp when my budget was last updated
const myBudgetLastUpdatedAt = ref(Date.now())
watch(
  () => auth.user?.vip_remaining_seconds,
  () => {
    myBudgetLastUpdatedAt.value = Date.now()
  },
)

const myRemainingTime = computed(() => {
  if (!isMePromoted.value || auth.user?.vip_remaining_seconds === undefined) return ''

  let seconds = auth.user.vip_remaining_seconds
  if (isMeInTop3.value && seconds > 0) {
    const elapsedSinceUpdate = Math.floor((now.value - myBudgetLastUpdatedAt.value) / 1000)
    seconds = Math.max(0, seconds - elapsedSinceUpdate)
  }

  return formatRemainingTime(seconds)
})

const cooldownTimeText = computed(() => {
  if (!isMeOnCooldown.value || !auth.user?.vip_cooldown_until) return ''
  const diff = new Date(auth.user.vip_cooldown_until).getTime() - now.value
  const seconds = Math.max(0, Math.floor(diff / 1000))
  return formatRemainingTime(seconds)
})

let debounceTimer: ReturnType<typeof setTimeout> | null = null
// Monotonic counter to discard out-of-order search responses.
let searchGeneration = 0
let observer: IntersectionObserver | null = null

async function search(background = false) {
  const gen = ++searchGeneration
  backgroundRefresh.value = background
  loading.value = true
  loadingMore.value = false
  loadingVips.value = true
  error.value = false
  const term = searchTerm.value
  try {
    // Retain already loaded pages beyond the API's 100-row request limit.
    const deepList = background && users.value.length > 100
    const limit = background && !deepList ? Math.max(PAGE_SIZE, users.value.length) : PAGE_SIZE
    const [userList] = await Promise.all([
      !term && limit === PAGE_SIZE ? peoplePage.read() : hugsStore.searchUsers(term, limit, 0),
      term ? Promise.resolve([]) : hugsStore.fetchVIPs(),
    ])

    if (gen !== searchGeneration) return
    displayedTerm.value = term
    if (deepList && userList.length === limit) {
      const fresh = new Map(userList.map((user) => [user.id, user]))
      users.value = users.value.map((user) => fresh.get(user.id) ?? user)
    } else {
      users.value = userList
      hasMore.value = userList.length >= limit
    }
    if (!term) initialPage.value = userList.slice(0, PAGE_SIZE)
    refreshedAt = Date.now()
  } catch {
    if (gen !== searchGeneration) return
    if (!background) {
      displayedTerm.value = term
      error.value = true
      users.value = []
      hasMore.value = false
    }
  } finally {
    if (gen === searchGeneration) {
      loading.value = false
      loadingVips.value = false
    }
  }
  await nextTick()
  observeSentinel()
}

async function refreshVIPs() {
  const gen = searchGeneration
  const pageLength = users.value.length
  try {
    loadingVips.value = true
    await Promise.all([
      hugsStore.fetchVIPs(),
      auth.fetchMe(),
      // Re-fetch current search results to update stars/borders in the main list
      !loading.value && pageLength <= 100
        ? hugsStore
            .searchUsers(searchTerm.value, Math.max(PAGE_SIZE, pageLength), 0)
            .then((res) => {
              if (gen === searchGeneration && users.value.length === pageLength) users.value = res
            })
        : undefined,
    ])
  } catch {
    // Ignore
  } finally {
    if (gen === searchGeneration) loadingVips.value = false
  }
}

async function loadMore() {
  if (loadingMore.value || loading.value) return
  if (hasLocalRows.value) {
    renderLimit.value += renderStep()
    await nextTick()
    observeSentinel()
    return
  }
  if (!hasMore.value) return
  const gen = searchGeneration
  loadingMore.value = true
  try {
    const result = await hugsStore.searchUsers(searchTerm.value, PAGE_SIZE, users.value.length)
    if (gen !== searchGeneration) return
    renderLimit.value = mainListUsers.value.length + renderStep()
    users.value.push(...result)
    hasMore.value = result.length >= PAGE_SIZE
    await nextTick()
    observeSentinel()
  } finally {
    if (gen === searchGeneration) {
      loadingMore.value = false
    }
  }
}

function observeSentinel() {
  observer?.disconnect()
  if (!active || !sentinel.value) return
  observer = new IntersectionObserver(
    (entries, source) => {
      if (active && source === observer && entries[0]?.isIntersecting) {
        loadMore()
      }
    },
    { rootMargin: '200px' },
  )
  observer.observe(sentinel.value)
}

const grid = ref<{ $el: HTMLElement }>()
const moves = new WeakMap<HTMLElement, Animation>()
type Exit = { row: HTMLElement; box: DOMRect; done: () => void }
let batch: { previous: Map<HTMLElement, DOMRect>; exits: Exit[] } | undefined

function visibleRows(list: HTMLElement) {
  const result = new Map<HTMLElement, DOMRect>()
  const top = window.visualViewport?.offsetTop ?? 0
  const bottom = top + (window.visualViewport?.height ?? window.innerHeight)
  for (const row of list.children) {
    if (!(row instanceof HTMLElement) || row.inert) continue
    const box = row.getBoundingClientRect()
    if (box.top >= bottom) break
    if (box.bottom > top) result.set(row, box)
  }
  return result
}

// Vue's CSS leave transition forces a separate layout for every removed row.
// Read positions in batches and animate only what fits above the keyboard.
watch(mainListUsers, async () => {
  const list = grid.value?.$el
  batch = undefined
  if (!active || !list || !window.matchMedia('(prefers-reduced-motion: no-preference)').matches)
    return
  const previous = visibleRows(list)
  const exits: Exit[] = []
  batch = { previous, exits }
  await nextTick()
  if (!active || !list.isConnected || previous !== batch?.previous) {
    for (const { done } of exits) done()
    return
  }
  batch = undefined
  const current = visibleRows(list)
  // Removing the VIP section also changes the grid's origin.
  const offset = list.getBoundingClientRect()
  for (const { row, box, done } of exits) {
    Object.assign(row.style, {
      left: box.left - offset.left + 'px',
      top: box.top - offset.top + 'px',
      width: box.width + 'px',
    })
    const exit = row.animate([{ opacity: 1 }, { opacity: 0, transform: 'translateY(-4px)' }], {
      duration: 105,
      easing: 'ease-out',
    })
    exit.onfinish = exit.oncancel = done
  }
  let stagger = 0
  for (const [row, box] of current) {
    const old = previous.get(row)
    const dy = old ? old.top - box.top : 0
    if (old && old.left === box.left && Math.abs(dy) < 1) continue
    const nearby = old && old.left === box.left && Math.abs(dy) <= 180
    const from = nearby ? dy : Math.sign(dy || 1) * 11
    moves.get(row)?.cancel()
    moves.set(
      row,
      row.animate(
        [
          { transform: 'translateY(' + from + 'px)', opacity: nearby ? 1 : 0 },
          { transform: 'translateY(0)', opacity: 1 },
        ],
        {
          duration: nearby ? 285 : 230,
          delay: nearby ? 20 : 32 + Math.min(stagger++, 5) * 12,
          easing: 'cubic-bezier(.22,.8,.18,1)',
          fill: 'backwards',
        },
      ),
    )
  }
})

function leaveRow(el: Element, done: () => void) {
  if (!(el instanceof HTMLElement) || !batch) return done()
  const box = batch.previous.get(el)
  if (!box) return done()
  el.inert = true
  moves.get(el)?.cancel()
  el.style.position = 'absolute'
  batch.exits.push({ row: el, box, done })
}

watch(searchTerm, (term) => {
  // Invalidate outstanding page and VIP requests during the debounce window.
  searchGeneration++
  backgroundRefresh.value = false
  loading.value = true
  loadingMore.value = false
  error.value = false
  if (debounceTimer) clearTimeout(debounceTimer)
  if (!term) {
    if (displayedTerm.value || !users.value.length) {
      displayedTerm.value = ''
      users.value = initialPage.value.slice()
      hasMore.value = users.value.length >= PAGE_SIZE
    }
    if (!users.value.length) {
      void search()
      return
    }
  }
  debounceTimer = setTimeout(search, 190)
})

const wsCleanup = ws.on('vips_updated', () => {
  if (active) void refreshVIPs()
  else vipDirty = true
})

useTabRefresh((force) => {
  active = true
  if (force) peoplePage.invalidate()
  observeSentinel()
  if (vipDirty) {
    vipDirty = false
    void refreshVIPs()
    return
  }
  if (loading.value || loadingMore.value) return
  if (!refreshedAt || error.value) void search(users.value.length > 0)
  else if (force || Date.now() - refreshedAt >= TAB_FRESH_MS) {
    void search(true)
  }
})

onDeactivated(() => {
  active = false
  returned.value = true
  promotionOpen.value = false
  observer?.disconnect()
})

onUnmounted(() => {
  if (debounceTimer) {
    clearTimeout(debounceTimer)
    debounceTimer = null
  }
  observer?.disconnect()
  wsCleanup()
  // Increment generation so any in-flight search response is discarded.
  searchGeneration++
})
</script>

<template>
  <div class="content-page wide people-page">
    <div class="page-heading flex flex-wrap items-center justify-between gap-2">
      <h1>Люди</h1>
      <Button
        variant="ghost"
        class="min-h-11 text-sm"
        :disabled="isMeOnCooldown"
        @click="promotionOpen = true"
        ><Star class="text-primary" />{{
          isMeOnCooldown
            ? 'VIP через ' + cooldownTimeText
            : isMeOutbid
              ? 'Вернуть VIP'
              : isMeInTop3
                ? 'VIP · ' + myRemainingTime
                : 'VIP-продвижение'
        }}</Button
      >
    </div>

    <PeopleSearch v-model="query" :busy="loading && !backgroundRefresh && !!searchTerm" />

    <div class="people-tools">
      <div class="result-label" role="status" aria-live="polite">
        <span v-if="displayedTerm && !error">
          {{ displayedTerm.startsWith('@') ? 'По нику' : 'Найдено' }}
          <Transition name="digit">
            <b :key="resultCount">{{ resultCount }}</b>
          </Transition>
        </span>
      </div>
      <button
        class="quick-outbox"
        v-if="displayedTerm"
        aria-haspopup="dialog"
        @click="hugsStore.outgoingOpen = true"
      >
        <Send :size="16" />Исходящие
      </button>
      <Transition name="fold">
        <button
          v-if="!displayedTerm"
          class="outbox"
          aria-haspopup="dialog"
          @click="hugsStore.outgoingOpen = true"
        >
          <span class="flex items-center gap-3">
            <span v-if="hugsStore.outgoingHugs.length" class="avatars flex -space-x-2">
              <PersonAvatar
                v-for="h in hugsStore.outgoingHugs.slice(0, 3)"
                :key="h.id"
                :user="{
                  id: h.receiver_id,
                  username: h.receiver_username,
                  display_name: h.receiver_display_name,
                }"
                class="size-8 rounded-full text-[10px] ring-2 ring-card"
              />
            </span>
            <Send v-else :size="19" class="text-muted-foreground" />
            <span class="font-semibold">Исходящие</span>
          </span>
          <span
            class="flex items-center gap-2 text-sm"
            :class="free ? 'text-muted-foreground' : 'text-primary'"
          >
            {{
              free
                ? 'Свободно ' + free + ' из ' + hugsStore.slotInfo.total_slots
                : 'Все места заняты'
            }}
            <ChevronRight :size="17" />
          </span>
        </button>
      </Transition>
    </div>
    <p
      v-if="!displayedTerm && (isMeOutbid || isMeOnCooldown)"
      class="text-sm text-muted-foreground"
    >
      {{
        isMeOutbid
          ? 'Твою VIP-ставку перебили. Подними ставку, чтобы вернуться в начало списка.'
          : 'Лимит продвижения исчерпан. Следующая ставка через ' + cooldownTimeText + '.'
      }}
    </p>
    <!-- ── VIP Slots (Top 3) ── -->
    <div v-if="!displayedTerm && sponsoredUsers.length" class="space-y-2">
      <p class="text-sm font-semibold text-primary">VIP-места</p>
      <div class="grid gap-x-10 lg:grid-cols-2" :class="{ 'motion-list': !returned }">
        <!-- Real promoted users -->
        <UserCard v-for="user in sponsoredUsers" :key="user.id" :user="user" is-vip />
      </div>
    </div>

    <section id="people-results" :aria-busy="loading" class="people-results">
      <div v-if="loading && users.length === 0 && !displayedTerm" class="space-y-3">
        <Skeleton v-for="i in 5" :key="i" class="h-16 w-full rounded-lg" />
      </div>
      <TransitionGroup
        ref="grid"
        v-memo="[renderedUsers, displayedTerm]"
        :css="false"
        tag="div"
        class="people-grid grid gap-x-10 lg:grid-cols-2"
        @leave="leaveRow"
      >
        <UserCard
          v-for="user in renderedUsers"
          :key="user.id"
          :user="user"
          :search="displayedTerm"
        />
      </TransitionGroup>
      <Transition name="empty">
        <div v-if="!users.length && (!loading || displayedTerm) && !error" class="no-people">
          <div class="lookout" aria-hidden="true">
            <img src="/mark.svg" width="56" height="42" alt="" />
          </div>
          <h2>Никого не нашли</h2>
          <p>
            {{
              displayedTerm.startsWith('@')
                ? 'Убери @, чтобы искать и по имени.'
                : 'Попробуй часть имени или ника.'
            }}
          </p>
        </div>
        <div v-else-if="error" class="no-people" role="alert">
          <p>Не удалось загрузить список.</p>
          <button type="button" class="text-primary py-2" @click="search()">Повторить поиск</button>
        </div>
      </Transition>
      <div
        v-if="(hasLocalRows || hasMore) && users.length"
        ref="sentinel"
        class="flex justify-center py-4"
      >
        <Loader2 v-if="loadingMore" class="size-5 animate-spin text-muted-foreground" />
      </div>
    </section>

    <PromotionModal v-model:open="promotionOpen" @success="refreshVIPs" />
  </div>
</template>

<style scoped>
.people-page {
  display: flex;
  flex-direction: column;
  gap: var(--panel-gap);
}
.page-heading {
  margin-bottom: 8px;
}
.outbox {
  position: relative;
  z-index: 1;
  min-height: 56px;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  flex-wrap: wrap;
  width: 100%;
  min-width: 0;
  overflow: hidden;
  white-space: nowrap;
  background: var(--card);
  border-radius: 16px;
  padding: 14px 18px;
  font-size: 15px;
  transition: background-color 0.18s;
}
.outbox:hover {
  background: var(--muted);
}
@media (max-width: 540px) {
  .outbox {
    padding: 12px 14px;
    font-size: 14px;
  }
  .outbox .avatars {
    display: none;
  }
}
.people-tools {
  display: grid;
  min-height: 56px;
  align-items: center;
}
.people-tools > * {
  grid-area: 1 / 1;
}
.quick-outbox {
  display: flex;
  justify-self: end;
  align-items: center;
  gap: 7px;
  min-height: 44px;
  padding-left: 12px;
  color: var(--muted-foreground);
  font-size: 14px;
}
.quick-outbox:hover {
  color: var(--foreground);
}
.result-label {
  justify-self: start;
}
.result-label > span {
  display: flex;
  align-items: center;
  gap: 9px;
  color: var(--muted-foreground);
  font-size: 14px;
}
.result-label b {
  font-size: 15px;
  font-variant-numeric: tabular-nums;
  color: var(--foreground);
  font-weight: 610;
}
.people-grid {
  position: relative;
}
.people-results {
  position: relative;
}
.no-people {
  padding: 36px 0;
  text-align: center;
  border-top: 1px solid var(--border);
}
.no-people h2 {
  font-size: 21px;
  font-weight: 670;
  letter-spacing: -0.025em;
}
.no-people p {
  font-size: 14px;
  color: var(--muted-foreground);
  margin-top: 4px;
}
.lookout {
  display: grid;
  justify-content: center;
  margin-bottom: 16px;
}
@media (prefers-reduced-motion: no-preference) {
  .fold-enter-active,
  .fold-leave-active {
    transition:
      clip-path 270ms var(--ease-arrive),
      opacity 180ms;
  }
  .fold-enter-from,
  .fold-leave-to {
    clip-path: inset(0 0 0 85% round 16px);
    opacity: 0;
  }
  .fold-enter-to,
  .fold-leave-from {
    clip-path: inset(0 round 16px);
  }
  .fold-leave-active {
    pointer-events: none;
  }
  .result-label > span,
  .quick-outbox {
    animation: reveal-tools 290ms var(--ease-arrive) 65ms backwards;
  }
  @keyframes reveal-tools {
    from {
      opacity: 0;
      transform: translateX(8px);
    }
  }
  .digit-leave-active {
    display: none;
  }
  .digit-enter-active {
    transition:
      transform 250ms var(--ease-arrive),
      opacity 150ms;
  }
  .digit-enter-from {
    opacity: 0;
    transform: translateY(60%);
  }
  .empty-enter-active {
    transition:
      opacity 230ms 70ms,
      transform 310ms var(--ease-arrive) 70ms;
  }
  .empty-enter-from {
    transform: translateY(9px);
    opacity: 0;
  }
  .empty-enter-active img {
    animation: peek 530ms var(--ease-arrive) 80ms both;
  }
  @keyframes peek {
    from {
      transform: translateY(5px) rotate(0);
    }
    50% {
      transform: rotate(-9deg);
    }
    to {
      transform: rotate(0);
    }
  }
}
</style>
