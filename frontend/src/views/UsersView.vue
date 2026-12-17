<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted, watch, nextTick } from 'vue'
import { ChevronRight, Search, Loader2, Star, Zap, Send } from 'lucide-vue-next'
import { useHugsStore, type SearchUser } from '@/stores/hugs'
import { useOnlineStore } from '@/stores/online'
import { useAuthStore } from '@/stores/auth'
import { useWebSocket } from '@/composables/useWebSocket'
import { useTicker } from '@/composables/useTicker'
import { formatRemainingTime } from '@/lib/utils'
import { Button } from '@/components/ui/button'
import { Skeleton } from '@/components/ui/skeleton'
import UserCard from '@/components/UserCard.vue'
import PersonAvatar from '@/components/PersonAvatar.vue'
import PromotionModal from '@/components/PromotionModal.vue'

const PAGE_SIZE = 30

const hugsStore = useHugsStore()
const onlineStore = useOnlineStore()
const auth = useAuthStore()
const ws = useWebSocket()
const { now } = useTicker()
const query = ref('')
const sortBySpeed = ref(false)
const users = ref<SearchUser[]>([])
const loading = ref(false)
const loadingVips = ref(false)
const loadingMore = ref(false)
const hasMore = ref(true)
const sentinel = ref<HTMLElement | null>(null)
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
  const sponsoredIds = new Set(
    query.value ? [] : sponsoredUsers.value.map((u) => u.id.toLowerCase()),
  )

  const list = users.value.filter((u) => !sponsoredIds.has(u.id.toLowerCase()))

  if (sortBySpeed.value) {
    return [...list].sort((a, b) => {
      // 1. VIPs always first
      const aPromoted = a.promoted_until && new Date(a.promoted_until) > new Date() ? 0 : 1
      const bPromoted = b.promoted_until && new Date(b.promoted_until) > new Date() ? 0 : 1
      if (aPromoted !== bPromoted) return aPromoted - bPromoted

      // 2. Sort by response speed (fastest first)
      // Treat null/undefined/negative as very slow (Infinity)
      const aSpeed =
        a.avg_response_time != null && a.avg_response_time >= 0 ? a.avg_response_time : Infinity
      const bSpeed =
        b.avg_response_time != null && b.avg_response_time >= 0 ? b.avg_response_time : Infinity

      if (aSpeed !== bSpeed) return aSpeed - bSpeed

      // 3. Activity status
      const aActive = a.is_recently_active ? 0 : 1
      const bActive = b.is_recently_active ? 0 : 1
      if (aActive !== bActive) return aActive - bActive

      return 0
    })
  }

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

async function search() {
  const gen = ++searchGeneration
  loading.value = true
  loadingMore.value = false
  loadingVips.value = true
  hasMore.value = true
  try {
    const [userList] = await Promise.all([
      hugsStore.searchUsers(query.value, PAGE_SIZE, 0),
      query.value ? Promise.resolve([]) : hugsStore.fetchVIPs(),
    ])

    if (gen !== searchGeneration) return
    users.value = userList
    hasMore.value = userList.length >= PAGE_SIZE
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
  try {
    loadingVips.value = true
    await Promise.all([
      hugsStore.fetchVIPs(),
      auth.fetchMe(),
      // Re-fetch current search results to update stars/borders in the main list
      hugsStore.searchUsers(query.value, Math.max(PAGE_SIZE, users.value.length), 0).then((res) => {
        users.value = res
      }),
    ])
  } catch {
    // Ignore
  } finally {
    loadingVips.value = false
  }
}

async function loadMore() {
  if (loadingMore.value || !hasMore.value || loading.value) return
  const gen = searchGeneration
  loadingMore.value = true
  try {
    const result = await hugsStore.searchUsers(query.value, PAGE_SIZE, users.value.length)
    if (gen !== searchGeneration) return
    users.value.push(...result)
    hasMore.value = result.length >= PAGE_SIZE
  } finally {
    if (gen === searchGeneration) {
      loadingMore.value = false
    }
  }
}

function observeSentinel() {
  observer?.disconnect()
  if (!sentinel.value) return
  observer = new IntersectionObserver(
    (entries) => {
      if (entries[0]?.isIntersecting) {
        loadMore()
      }
    },
    { rootMargin: '200px' },
  )
  observer.observe(sentinel.value)
}

watch(query, () => {
  if (debounceTimer) clearTimeout(debounceTimer)
  debounceTimer = setTimeout(search, 300)
})

let wsCleanup: (() => void) | null = null

onMounted(() => {
  search()
  wsCleanup = ws.on('vips_updated', () => {
    refreshVIPs()
  })
})

onUnmounted(() => {
  if (debounceTimer) {
    clearTimeout(debounceTimer)
    debounceTimer = null
  }
  observer?.disconnect()
  wsCleanup?.()
  // Increment generation so any in-flight search response is discarded.
  searchGeneration++
})
</script>

<template>
  <div class="content-page wide space-y-6">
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

    <div class="flex items-center gap-2">
      <div
        class="flex items-center gap-2 min-w-0 rounded-2xl border bg-card px-4 focus-within:ring-2 focus-within:ring-ring focus-within:ring-offset-2 flex-1"
      >
        <Search class="size-4 shrink-0 text-muted-foreground" />
        <input
          v-model="query"
          type="text"
          class="flex h-13 w-full min-w-0 bg-transparent py-1 text-base outline-none placeholder:text-muted-foreground disabled:cursor-not-allowed disabled:opacity-50"
          placeholder="Имя или @ник"
          aria-label="Поиск людей"
          maxlength="64"
        />
      </div>
      <Button
        variant="outline"
        size="sm"
        class="h-13 shrink-0 gap-2 rounded-2xl px-4"
        aria-label="Быстрые ответы"
        :aria-pressed="sortBySpeed"
        :class="
          sortBySpeed
            ? 'bg-emerald-500/10 text-emerald-500 border-emerald-500/50 hover:bg-emerald-500/20'
            : ''
        "
        @click="sortBySpeed = !sortBySpeed"
      >
        <Zap class="size-3.5" :class="sortBySpeed ? 'fill-emerald-500' : ''" />
        <span class="hidden sm:inline">{{ sortBySpeed ? 'По скорости' : 'Самые быстрые' }}</span>
      </Button>
    </div>

    <button class="outbox" aria-haspopup="dialog" @click="hugsStore.outgoingOpen = true">
      <span class="flex items-center gap-3">
        <span v-if="hugsStore.outgoingHugs.length" class="flex -space-x-2">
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
          free ? 'Свободно ' + free + ' из ' + hugsStore.slotInfo.total_slots : 'Все места заняты'
        }}
        <ChevronRight :size="17" />
      </span>
    </button>
    <p v-if="isMeOutbid || isMeOnCooldown" class="text-sm text-muted-foreground">
      {{
        isMeOutbid
          ? 'Твою VIP-ставку перебили. Подними ставку, чтобы вернуться в начало списка.'
          : 'Лимит продвижения исчерпан. Следующая ставка через ' + cooldownTimeText + '.'
      }}
    </p>
    <!-- ── VIP Slots (Top 3) ── -->
    <div v-if="!query && !loading && sponsoredUsers.length" class="space-y-2">
      <p class="text-sm font-semibold text-primary">VIP-места</p>
      <div class="grid gap-x-10 lg:grid-cols-2 motion-list">
        <!-- Real promoted users -->
        <UserCard v-for="user in sponsoredUsers" :key="user.id" :user="user" is-vip />
      </div>
    </div>

    <div v-if="loading && users.length === 0" class="space-y-3">
      <Skeleton v-for="i in 5" :key="i" class="h-16 w-full rounded-lg" />
    </div>

    <div v-else-if="users.length === 0" class="blank">Никого не нашли. Попробуй другой ник.</div>

    <div v-else class="space-y-2">
      <TransitionGroup name="user-list" tag="div" class="grid gap-x-10 lg:grid-cols-2 motion-list">
        <UserCard v-for="user in mainListUsers" :key="user.id" :user="user" :is-vip="false" />
      </TransitionGroup>

      <div v-if="hasMore" ref="sentinel" class="flex justify-center py-4">
        <Loader2 v-if="loadingMore" class="size-5 animate-spin text-muted-foreground" />
      </div>
    </div>

    <PromotionModal v-model:open="promotionOpen" @success="search" />
  </div>
</template>

<style scoped>
.outbox {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  flex-wrap: wrap;
  width: 100%;
  margin-top: -8px;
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
  .outbox > span:first-child > span:first-child {
    display: none;
  }
}
.user-list-move {
  transition: transform 320ms var(--ease-arrive);
}
</style>
