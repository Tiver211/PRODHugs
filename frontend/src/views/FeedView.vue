<script setup lang="ts">
import { ref, computed, onDeactivated, onUnmounted, nextTick, defineComponent, h } from 'vue'
import { WifiOff, ArrowUp, MessageCircle, Loader2 } from 'lucide-vue-next'
import { useAuthStore } from '@/stores/auth'
import { useHugsStore, type HugFeedItem, type HugActivityItem } from '@/stores/hugs'
import { useWebSocket } from '@/composables/useWebSocket'
import { hugFeedPhrase, streakTierLabel, plural } from '@/lib/utils'
import { profileLink } from '@/lib/profileLink'
import PersonAvatar from '@/components/PersonAvatar.vue'
import { createFeedTimeline, mergeFeedHead } from '@/lib/feedTimeline'
import { useTabRefresh } from '@/composables/useTabRefresh'
import { TAB_FRESH_MS } from '@/lib/tabs'
import MotionNumber from '@/components/MotionNumber.vue'
import { Skeleton } from '@/components/ui/skeleton'
import HugDetailModal from '@/components/HugDetailModal.vue'
import StreakBadge from '@/components/StreakBadge.vue'
import HugActivity from '@/components/HugActivity.vue'

const PAGE_SIZE = 50

const auth = useAuthStore()
const hugsStore = useHugsStore()
const ws = useWebSocket()
const feed = ref<HugFeedItem[]>([])
const initialLoading = ref(true)
const loadingMore = ref(false)
const hasMore = ref(true)
const now = ref(Date.now())
let lastHour = Math.floor(now.value / 3600000)
let tick: ReturnType<typeof setInterval> | null = null

// Hug detail modal
const detailHugId = ref<string | null>(null)
const showDetail = ref(false)

function openHugDetail(hugId: string) {
  detailHugId.value = hugId
  showDetail.value = true
}

function canViewComment(item: HugFeedItem): boolean {
  if (!auth.user) return false
  if (auth.user.role === 'admin') return true
  return item.giver_id === auth.user.id || item.receiver_id === auth.user.id
}

let timeline = createFeedTimeline()
const returned = ref(false)
const buffer: HugFeedItem[] = []
let refreshedAt = 0
let catchingUp = false
let gap = false
let reorderPending = false
const pendingItems = ref<HugFeedItem[]>([])
const pendingCount = computed(() => pendingItems.value.length)
const stream = ref<HTMLElement>()
const showCatchup = ref(false)
let headObserver: IntersectionObserver | undefined
const failed = ref(false)
const activity = ref<HugActivityItem[]>([])
const chartLoading = ref(true)
const live = ref(false)
// Only an immediately visible socket event may animate. Pages loaded via
// HTTP, queued rows and the hidden tab's buffer are already part of history.
const incoming = new Set<string>()
const animated = ref(new Set<string>())
const moveRows = ref(false)
let pulseTimer: ReturnType<typeof setTimeout> | undefined

function timeAgo(dateStr: string): string {
  const diff = Math.floor((now.value - new Date(dateStr).getTime()) / 1000)
  if (diff < 5) return 'только что'
  if (diff < 60) return `${diff} сек. назад`
  if (diff < 3600) return `${Math.floor(diff / 60)} мин. назад`
  if (diff < 86400) return `${Math.floor(diff / 3600)} ч. назад`
  return new Date(dateStr).toLocaleDateString('ru-RU', { day: 'numeric', month: 'short' })
}

// Keep clock updates out of TransitionGroup so Vue does not remeasure
// every row to update the relative time labels.
const FeedTime = defineComponent({
  props: { date: { type: String, required: true } },
  setup(props) {
    return () => h('time', { datetime: props.date }, timeAgo(props.date))
  },
})

function receive(item: HugFeedItem) {
  if (!visible()) {
    // Don't render a hidden stream, or let its queue grow without bound.
    if (buffer.length === PAGE_SIZE) {
      buffer.shift()
      refreshedAt = 0
    }
    buffer.push(item)
    return
  }
  if (!timeline.take(item)) return
  now.value = Date.now()
  if (!showCatchup.value) incoming.add(item.id)
  pendingItems.value.unshift(item)
  checkPending()
  bumpActivityBucket(item.created_at)
  live.value = true
  clearTimeout(pulseTimer)
  pulseTimer = setTimeout(() => {
    live.value = false
  }, 700)
}

function stopWatchingHead() {
  headObserver?.disconnect()
  headObserver = undefined
  showCatchup.value = false
}

// The router restores scroll after activation. Measure the first actual row
// after layout, independent of how much of the chart has scrolled away.
function checkPending() {
  if (!pendingCount.value || !visible() || headObserver) return
  const first = stream.value?.querySelector('.event')
  if (!first) {
    applyPending()
    return
  }
  headObserver = new IntersectionObserver((entries, current) => {
    if (current !== headObserver || !visible()) return
    const entry = entries.at(-1)
    if (!entry) return
    if (entry.boundingClientRect.bottom < (entry.rootBounds?.top ?? 0)) {
      incoming.clear()
      showCatchup.value = true
    } else {
      applyPending()
    }
  })
  headObserver.observe(first)
}

function applyPending() {
  stopWatchingHead()
  const items = pendingItems.value.splice(0)
  moveRows.value = items.length > 0 && items.every((item) => incoming.has(item.id))
  animated.value = new Set(incoming)
  incoming.clear()
  if (gap) {
    restart(items)
    void nextTick(observe)
  } else {
    feed.value.unshift(...items)
    // The socket may have delivered a later event before catch-up finished.
    if (reorderPending)
      feed.value.sort((a, b) => Date.parse(b.created_at) - Date.parse(a.created_at))
  }
  reorderPending = false
}

async function jumpToNew() {
  applyPending()
  await nextTick()
  const reduced = window.matchMedia('(prefers-reduced-motion: reduce)').matches
  stream.value?.scrollIntoView({ block: 'start', behavior: reduced ? 'instant' : 'smooth' })
}

function bumpActivityBucket(createdAt: string) {
  const at = Date.parse(createdAt)
  const bucket = activity.value.find((b) => {
    const delta = at - Date.parse(b.timestamp)
    return delta >= 0 && delta < 3600000
  })
  if (bucket) {
    bucket.count++
  }
}

// Infinite scroll
const sentinel = ref<HTMLElement | null>(null)
let observer: IntersectionObserver | null = null

async function loadPage() {
  if (!visible() || loadingMore.value || catchingUp || !hasMore.value) return
  loadingMore.value = true
  failed.value = false
  try {
    const requested = timeline
    const result = await hugsStore.fetchFeedPage(PAGE_SIZE, requested.offset)
    if (isUnmounted || requested !== timeline) return
    if (initialLoading.value) refreshedAt = Date.now()
    feed.value.push(...timeline.page(result))
    hasMore.value = result.length >= PAGE_SIZE
  } catch {
    failed.value = true
  } finally {
    loadingMore.value = false
    initialLoading.value = false
  }
  await nextTick()
  observe()
}

function observe() {
  observer?.disconnect()
  if (isUnmounted || !visible() || !sentinel.value) return
  observer = new IntersectionObserver(
    ([entry]) => {
      if (entry?.isIntersecting && !failed.value) void loadPage()
    },
    { rootMargin: '200px' },
  )
  observer.observe(sentinel.value)
}

let isUnmounted = false
function restart(items: HugFeedItem[]) {
  gap = false
  timeline = createFeedTimeline()
  feed.value = timeline.page(items)
  hasMore.value = true
}

async function catchUp(previous: HugFeedItem[]) {
  if (catchingUp) return
  catchingUp = true
  try {
    const page = await hugsStore.fetchFeedPage(PAGE_SIZE, 0)
    if (isUnmounted) return
    const result = mergeFeedHead(previous, page, PAGE_SIZE)
    if (result.gap) {
      const newer = [...pendingItems.value, ...feed.value].filter(
        (item) => Date.parse(item.created_at) > Date.parse(page[0]!.created_at),
      )
      pendingItems.value = [...newer, ...page]
      timeline.page(page)
      gap = true
    } else {
      const newRows = timeline.page(result.fresh)
      if (newRows.length) {
        pendingItems.value.unshift(...newRows)
        reorderPending = true
      }
    }
    checkPending()
    refreshedAt = Date.now()
  } catch {
    // Retry on the next visit while keeping the current list available.
    refreshedAt = 0
  } finally {
    catchingUp = false
    await nextTick()
    observe()
  }
}

const visible = useTabRefresh((force) => {
  incoming.clear()
  animated.value.clear()
  moveRows.value = false
  live.value = false
  now.value = Date.now()
  const hour = Math.floor(now.value / 3600000)
  const stale = force || now.value - refreshedAt >= TAB_FRESH_MS
  const previous = stale ? [...pendingItems.value, ...feed.value] : []
  const items = timeline.page(buffer.splice(0).reverse())
  if (items.length) {
    pendingItems.value.unshift(...items)
    for (const item of items) bumpActivityBucket(item.created_at)
  }
  checkPending()
  if (initialLoading.value || (failed.value && !feed.value.length)) void loadPage()
  else if (stale) void catchUp(previous)
  else void nextTick(observe)
  if (stale || hour !== lastHour) refreshActivity()
  lastHour = hour
  if (tick) return
  tick = setInterval(() => {
    now.value = Date.now()
    const hour = Math.floor(now.value / 3600000)
    if (hour !== lastHour) {
      lastHour = hour
      refreshActivity()
    }
  }, 5000)
})
const cleanup = ws.on<HugFeedItem>('hug_completed', receive)
onDeactivated(() => {
  incoming.clear()
  animated.value.clear()
  moveRows.value = false
  live.value = false
  stopWatchingHead()
  returned.value = true
  showDetail.value = false
  if (tick) clearInterval(tick)
  tick = null
  observer?.disconnect()
})

function refreshActivity() {
  hugsStore
    .getHugActivity()
    .then((data) => {
      activity.value = data
    })
    .catch(() => {
      // Preserve the last chart on a transient refresh failure.
    })
    .finally(() => {
      chartLoading.value = false
    })
}

onUnmounted(() => {
  stopWatchingHead()
  isUnmounted = true
  cleanup()
  if (tick) clearInterval(tick)
  clearTimeout(pulseTimer)
  observer?.disconnect()
})
</script>

<template>
  <div class="content-page space-y-5 sm:space-y-7" :class="{ returned }">
    <div class="page-heading flex items-center justify-between gap-2">
      <h1>Лента</h1>
      <span class="connection" role="status" :class="{ live }">
        <template v-if="ws.connected.value"><i />В эфире</template>
        <template v-else><WifiOff :size="16" />Нет связи</template>
      </span>
    </div>

    <Skeleton v-if="chartLoading" class="h-64 w-full rounded-2xl sm:h-80" />
    <HugActivity v-else :activity="activity" :live="live" />

    <div v-if="initialLoading" class="space-y-3">
      <Skeleton v-for="i in 6" :key="i" class="h-14 w-full" />
    </div>
    <div v-else-if="!feed.length && !failed" class="blank">
      <p>Пока нет обнимашек</p>
      <RouterLink to="/users">Выбрать человека</RouterLink>
    </div>
    <section v-else ref="stream" class="stream" aria-label="Последние объятия">
      <div class="catchup">
        <Transition name="indicator" :css="live">
          <button v-if="showCatchup && pendingCount" @click="jumpToNew" aria-live="polite">
            <ArrowUp :size="16" />
            <MotionNumber :value="pendingCount" :animate="live" />
            {{
              plural(pendingCount, 'новая обнимашка', 'новые обнимашки', 'новых обнимашек')
                .split(' ')
                .slice(1)
                .join(' ')
            }}
          </button>
        </Transition>
      </div>
      <TransitionGroup
        name="feed"
        tag="div"
        class="timeline"
        :css="animated.size > 0"
        :move-class="moveRows ? 'feed-move' : 'feed-static'"
      >
        <article
          v-for="item in feed"
          :key="item.id"
          class="event"
          :class="{
            readable: item.has_comment && canViewComment(item),
            arrival: animated.has(item.id),
          }"
          @click="item.has_comment && canViewComment(item) && openHugDetail(item.id)"
        >
          <div class="pair" aria-hidden="true">
            <PersonAvatar
              :user="{
                id: item.giver_id,
                username: item.giver_username,
                display_name: item.giver_display_name,
              }"
              class="face"
            />
            <PersonAvatar
              :user="{
                id: item.receiver_id,
                username: item.receiver_username,
                display_name: item.receiver_display_name,
              }"
              class="face"
            />
          </div>
          <div class="story">
            <RouterLink :to="profileLink(item.giver_username, item.giver_id)" @click.stop>{{
              item.giver_display_name || item.giver_username
            }}</RouterLink>
            {{ ' ' + hugFeedPhrase(item.giver_gender, item.hug_type) + ' ' }}
            <RouterLink :to="profileLink(item.receiver_username, item.receiver_id)" @click.stop>{{
              item.receiver_display_name || item.receiver_username
            }}</RouterLink>
            <StreakBadge
              v-if="item.streak_tier"
              :tier-key="item.streak_tier"
              :tier-name="streakTierLabel(item.streak_tier)"
              class="ml-1 inline-flex scale-90"
            />
          </div>
          <button
            v-if="item.has_comment && canViewComment(item)"
            aria-label="Прочитать комментарий"
            class="comment"
            @click.stop="openHugDetail(item.id)"
          >
            <MessageCircle :size="18" />
          </button>
          <FeedTime :date="item.created_at" />
        </article>
      </TransitionGroup>
      <div v-if="failed" class="py-5 text-center" role="alert">
        Не удалось загрузить ленту.
        <button class="p-2 text-primary" @click="loadPage">Повторить</button>
      </div>
      <div v-else-if="hasMore" ref="sentinel" class="flex justify-center py-4">
        <Loader2 v-if="loadingMore" class="size-5 animate-spin text-muted-foreground" />
      </div>
      <p v-else class="py-5 text-center text-sm text-muted-foreground">Вся лента загружена</p>
    </section>
    <HugDetailModal v-model:open="showDetail" :hug-id="detailHugId" />
  </div>
</template>

<style scoped>
.connection {
  display: flex;
  align-items: center;
  gap: 10px;
  font-size: 14px;
  color: var(--muted-foreground);
}
.connection i {
  position: relative;
  width: 8px;
  height: 8px;
  border-radius: 50%;
  background: var(--acid);
}
.stream {
  scroll-margin-top: 16px;
  overflow-anchor: none;
}
.catchup {
  position: sticky;
  top: 14px;
  z-index: 5;
  height: 0;
  display: flex;
  justify-content: center;
  align-items: flex-start;
}
.catchup button {
  display: flex;
  align-items: center;
  gap: 6px;
  min-height: 44px;
  background: var(--acid);
  color: var(--background);
  padding: 10px 18px;
  font-size: 14px;
  line-height: 1.3;
  font-weight: 650;
  border-radius: 30px;
  box-shadow: 0 6px 24px #0005;
}
.catchup .indicator-leave-active {
  display: none;
}
.event {
  display: flex;
  align-items: center;
  gap: 16px;
  padding: 17px 4px;
  position: relative;
}
.event + .event {
  border-top: 1px solid var(--border);
}
.pair {
  display: flex;
  flex: none;
  align-items: center;
}
.face {
  width: 38px;
  height: 38px;
  font-size: 12px;
  border-radius: 50%;
  box-shadow: 0 0 0 3px var(--background);
}
.face + .face {
  margin-left: -9px;
  margin-top: 8px;
}
.pair :deep([role='img']) {
  display: none;
}
.story {
  flex: 1;
  min-width: 0;
  color: var(--muted-foreground);
  overflow-wrap: anywhere;
  line-height: 1.45;
}
.story a {
  font-weight: 620;
  color: var(--foreground);
  transition: color 160ms;
}
time {
  color: var(--muted-foreground);
  font-size: 13px;
  font-variant-numeric: tabular-nums;
  text-align: right;
}
.readable {
  cursor: pointer;
}
.comment {
  display: grid;
  place-items: center;
  min-width: 40px;
  height: 40px;
  border-radius: 12px;
  color: var(--lilac);
  transition:
    background-color 170ms,
    color 170ms;
}
@media (hover: hover) {
  .story a:hover {
    color: var(--acid);
  }
  .readable:hover .comment {
    color: var(--acid);
    background: var(--secondary);
  }
}
@media (max-width: 620px) {
  .event {
    display: grid;
    grid-template-columns: auto minmax(0, 1fr) auto;
    gap: 4px 12px;
    padding: 14px 0;
  }
  .pair {
    grid-row: 1/3;
  }
  .face {
    width: 32px;
    height: 32px;
    font-size: 11px;
  }
  .face + .face {
    margin-left: -10px;
  }
  .story {
    font-size: 15px;
    grid-column: 2;
  }
  .comment {
    grid-column: 3;
    grid-row: 1/3;
  }
  time {
    font-size: 12px;
    text-align: left;
    grid-column: 2;
  }
}
@media (prefers-reduced-motion: no-preference) {
  .content-page:not(.returned) > .page-heading {
    animation: open-feed 320ms var(--ease-arrive) backwards;
  }
  @keyframes open-feed {
    from {
      opacity: 0;
      transform: translateY(7px);
    }
  }
  .live i::before {
    content: '';
    position: absolute;
    inset: 0;
    border-radius: 50%;
    border: 1px solid var(--acid);
    animation: signal 640ms ease-out both;
  }
  @keyframes signal {
    to {
      transform: scale(3.2);
      opacity: 0;
    }
  }
  .arrival.feed-enter-active {
    transition:
      opacity 210ms ease-out,
      transform 370ms var(--ease-arrive);
  }
  .arrival.feed-enter-from {
    opacity: 0;
    transform: translateY(-9px);
  }
  .feed-move {
    transition: transform 370ms cubic-bezier(0.22, 0.76, 0.17, 1);
  }
  .arrival.feed-enter-active:first-child .face {
    animation: close-in 425ms var(--ease-arrive) both;
  }
  .arrival.feed-enter-active:first-child .face + .face {
    --from: 11px;
  }
  @keyframes close-in {
    from {
      translate: var(--from, -8px) 0;
    }
    68% {
      translate: 0 0;
    }
  }
  .indicator-enter-active {
    transition:
      opacity 190ms,
      transform 300ms var(--ease-arrive);
  }
  .indicator-enter-from {
    opacity: 0;
    transform: translateY(-12px);
  }
}
</style>
