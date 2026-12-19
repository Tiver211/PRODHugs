<script setup lang="ts">
import { ref, computed, inject, onDeactivated, onUnmounted, watch } from 'vue'
import { peoplePageKey } from '@/lib/peoplePage'
import { TAB_FRESH_MS } from '@/lib/tabs'
import { useTabRefresh } from '@/composables/useTabRefresh'
import MotionNumber from '@/components/MotionNumber.vue'
import { useWebSocket } from '@/composables/useWebSocket'
import { useTicker } from '@/composables/useTicker'
import {
  ArrowDownLeft,
  ArrowUpRight,
  ArrowRight,
  Gift,
  Coins,
  Search,
  Zap,
  ChevronLeft,
  ChevronRight,
  MessageCircle,
  Check,
} from 'lucide-vue-next'
import RecapBanner from '@/recap/RecapBanner.vue'
import { useRoute } from 'vue-router'
import PersonAvatar from '@/components/PersonAvatar.vue'
import HugButton from '@/components/HugButton.vue'
import wave from '@/assets/recap/newhug.png'
import face from '@/assets/recap/newface.png'
import { toast } from 'vue-sonner'
import { RouterLink } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import {
  useHugsStore,
  type HugFeedItem,
  type DailyRewardResponse,
  type DailyRewardStatus,
  type UserProfile,
  type SearchUser,
  type TopStreakEntry,
} from '@/stores/hugs'
import { formatRemainingTime } from '@/lib/utils'
import { profileLink } from '@/lib/profileLink'
import { plural, hugFeedPhrase } from '@/lib/utils'
import InboxSection from '@/components/InboxSection.vue'
import HugDetailModal from '@/components/HugDetailModal.vue'

const auth = useAuthStore()
const hugs = useHugsStore()
const ws = useWebSocket()
const peoplePage = inject(peoplePageKey)!
const returned = ref(false)
let refreshedAt = 0
let refreshing = false

const profile = ref<UserProfile | null>(null)
const personalHistory = computed(() => {
  const id = auth.user?.id
  return hugs.history.filter((item) => item.giver_id === id || item.receiver_id === id)
})
const topStreaks = ref<TopStreakEntry[]>([])
const dailyResult = ref<DailyRewardResponse | null>(null)
const dailyStatus = ref<DailyRewardStatus | null>(null)
const claimingDaily = ref(false)
const loading = ref(true)
let unmounted = false

const { now: tickerNow } = useTicker()

// A successful claim locks the button immediately, even if refreshing status fails.
const nextClaimAt = ref(0)
const dailyAlreadyClaimed = computed(() => nextClaimAt.value > tickerNow.value)
const dailyNextClaimText = computed(() =>
  formatRemainingTime(Math.ceil((nextClaimAt.value - tickerNow.value) / 1000)),
)

const dailyStreakDays = computed(() => {
  return dailyResult.value?.streak_days ?? dailyStatus.value?.streak_days ?? 0
})

async function refreshDailyStatus() {
  try {
    dailyStatus.value = await hugs.getDailyRewardStatus()
    if (!dailyStatus.value.can_claim)
      nextClaimAt.value = Date.parse(dailyStatus.value.next_claim_at)
  } catch {
    // Non-fatal: the claim button stays in its default state if status fails.
  }
}

// Hug detail modal
const detailHugId = ref<string | null>(null)
const showDetail = ref(false)

function openHugDetail(hugId: string) {
  detailHugId.value = hugId
  showDetail.value = true
}

const rankThresholds = [
  { name: 'Новичок', min: 0 },
  { name: 'Обнимашка', min: 10 },
  { name: 'Дружелюбный', min: 50 },
  { name: 'Мастер обнимашек', min: 200 },
  { name: 'Легенда', min: 500 },
  { name: 'Тактильный маньяк', min: 1000 },
]

function getRankProgress(totalHugs: number) {
  const currentIdx = rankThresholds.findLastIndex(
    (r: { name: string; min: number }) => totalHugs >= r.min,
  )
  const nextIdx = currentIdx + 1
  if (nextIdx >= rankThresholds.length) return { progress: 100, nextRank: null, needed: 0 }
  const current = rankThresholds[currentIdx]!
  const next = rankThresholds[nextIdx]!
  const progress = ((totalHugs - current.min) / (next.min - current.min)) * 100
  return { progress: Math.min(progress, 100), nextRank: next.name, needed: next.min - totalHugs }
}

// The socket and the local reply can confirm the same invitation in either order.
const counted = new Set<string>()
function countCompletion(id: string, side: 'hugs_received' | 'hugs_given') {
  const p = profile.value
  if (!p || counted.has(id)) return
  counted.add(id)
  p.total_hugs++
  p[side]++
  const promoted = rankThresholds.find((r) => r.min === p.total_hugs)
  if (promoted) p.rank = promoted.name
}
const stopCompleted = ws.on<HugFeedItem>('hug_completed', (item) => {
  const id = auth.user?.id
  if (!id || (item.giver_id !== id && item.receiver_id !== id)) return
  if (hugs.history.some((hug) => hug.id === item.id)) return
  hugs.history.unshift(item)
  countCompletion(item.id, item.giver_id === id ? 'hugs_given' : 'hugs_received')
})
onUnmounted(stopCompleted)

useTabRefresh((force) => {
  if (refreshing || (!force && Date.now() - refreshedAt < TAB_FRESH_MS)) return
  refreshing = true
  if (force) peoplePage.invalidate()
  void Promise.all([loadDashboard(), loadCandidates()]).finally(() => {
    refreshing = false
  })
})

onDeactivated(() => {
  returned.value = true
  showDetail.value = false
})

async function loadDashboard() {
  const inboxPromise = hugs.fetchInbox()
  const outgoingPromise = hugs.fetchOutgoing()
  // Daily-reward status is fire-and-forget — it updates the button label and
  // countdown when it lands, but the rest of the dashboard doesn't depend
  // on it.
  refreshDailyStatus()

  let profilePromise: Promise<UserProfile> | undefined
  let historyPromise: ReturnType<typeof hugs.getHugHistory> | undefined

  if (auth.user) {
    profilePromise = hugs.getUserProfile(auth.user.id)
    historyPromise = hugs.getHugHistory()
  }

  const results = await Promise.allSettled([
    profilePromise,
    historyPromise,
    inboxPromise,
    outgoingPromise,
  ])
  if (unmounted) return
  if (results[0].status === 'fulfilled' && results[0].value) profile.value = results[0].value
  if (results.some((result) => result.status === 'rejected')) {
    if (loading.value) toast.error('Не удалось загрузить часть данных. Обнови страницу.')
  } else refreshedAt = Date.now()

  hugs
    .getTopStreaks()
    .catch(() => [] as TopStreakEntry[])
    .then((data) => {
      if (!unmounted) topStreaks.value = data
    })

  loading.value = false
}

onUnmounted(() => {
  unmounted = true
})

function formatDate(dateStr: string): string {
  const date = new Date(dateStr)
  const now = new Date()
  const isToday =
    date.getDate() === now.getDate() &&
    date.getMonth() === now.getMonth() &&
    date.getFullYear() === now.getFullYear()

  if (isToday) {
    return date.toLocaleString('ru-RU', { hour: '2-digit', minute: '2-digit' })
  }

  return date.toLocaleString('ru-RU', {
    day: 'numeric',
    month: 'short',
    hour: '2-digit',
    minute: '2-digit',
  })
}

async function claimDaily() {
  if (dailyAlreadyClaimed.value || claimingDaily.value) return
  claimingDaily.value = true
  try {
    dailyResult.value = await hugs.claimDailyReward()
    const midnight = new Date()
    nextClaimAt.value = midnight.setUTCHours(24, 0, 0, 0)
    void refreshDailyStatus()
  } catch (e: unknown) {
    const err = e as { response?: { data?: { message?: string } } }
    toast.error(err.response?.data?.message || 'Ошибка')
  } finally {
    claimingDaily.value = false
  }
}

const rank = computed(() => getRankProgress(profile.value?.total_hugs ?? 0))
const route = useRoute()
const demo = import.meta.env.MODE === 'recap-demo'
const showRecap = computed(() =>
  demo ? route.query.recap !== 'off' : import.meta.env.VITE_RECAP_ENABLED !== 'false',
)
const candidates = ref<SearchUser[]>([])
const availableAt = ref<Record<string, number>>({})
const checking = ref(true)
const people = computed(() => {
  const pending = new Set([
    ...hugs.inbox.map((h) => h.giver_id),
    ...hugs.outgoingHugs.map((h) => h.receiver_id),
  ])
  return candidates.value.filter(
    (p) => !pending.has(p.id) && (availableAt.value[p.id] ?? Infinity) <= tickerNow.value,
  )
})
const index = ref(0)
const person = computed(() =>
  people.value.length ? people.value[index.value % people.value.length] : undefined,
)
const userName = computed(() => auth.user?.display_name || auth.user?.username || '')
const direction = ref(1)
function next(step: number) {
  direction.value = step
  if (people.value.length)
    index.value = (index.value + step + people.value.length) % people.value.length
}
const firstStreak = computed(() => topStreaks.value.find((entry) => entry.current_streak > 0))
const featurePerson = computed(() =>
  !loading.value && !checking.value && hugs.outgoingHugs.length < hugs.slotInfo.total_slots
    ? person.value
    : undefined,
)
const otherStreaks = computed(() =>
  showRecap.value || featurePerson.value
    ? topStreaks.value
    : topStreaks.value.filter((entry) => entry !== firstStreak.value),
)
async function checkAvailability(id: string) {
  const revision = hugs.cooldownRefreshes[id]
  delete availableAt.value[id]
  try {
    const cd = await hugs.getCooldown(id)
    if (unmounted || revision !== hugs.cooldownRefreshes[id]) return
    if (cd.can_hug) availableAt.value[id] = 0
    else if (cd.remaining_seconds > 0)
      availableAt.value[id] = Date.now() + cd.remaining_seconds * 1000
  } catch {
    // Do not suggest someone until their availability is known.
  }
}
watch(
  () => ({ ...hugs.cooldownRefreshes }),
  (current, previous) => {
    for (const { id } of candidates.value) {
      if (current[id] !== previous[id]) void checkAvailability(id)
    }
  },
)
async function loadCandidates() {
  try {
    const list = (await peoplePage.read()).slice(0, 20)
    if (unmounted) return
    candidates.value = list.filter((p) => p.id !== auth.user?.id)
    await Promise.all(
      candidates.value.map(({ id, hugState }) => {
        if (hugState && hugState.requestedAt > (hugs.cooldownRefreshes[id] ?? 0)) {
          availableAt.value[id] = hugState.availableAt
          return
        }
        return checkAvailability(id)
      }),
    )
  } catch {
    // A background refresh must not blank existing recommendations.
  } finally {
    checking.value = false
  }
}
</script>
<template>
  <div
    class="frame dashboard"
    :class="{ returned }"
    :style="{ '--swap-from': direction * 18 + 'px' }"
  >
    <section class="lead">
      <div class="intro">
        <p class="hello">
          Привет, <b>{{ userName }}</b>
        </p>
        <h1><span>Кого сегодня</span> <span>обнимем?</span></h1>
        <div class="actions">
          <RouterLink class="primary" to="/users"><Search :size="19" />Найти человека</RouterLink>
          <RouterLink v-if="showRecap || featurePerson || firstStreak" class="secondary" to="/feed"
            >В ленту<ArrowUpRight :size="18"
          /></RouterLink>
        </div>
      </div>
      <RecapBanner v-if="showRecap" />
      <article v-else class="suggestion">
        <img :src="wave" alt="" />
        <div
          v-if="checking || loading"
          class="placeholder h-12"
          role="status"
          aria-label="Ищем, кого обнять"
        />
        <template v-else-if="featurePerson">
          <p>Можно обнять</p>
          <div class="suggestions">
            <Transition name="swap">
              <RouterLink
                class="suggested"
                :key="featurePerson.id"
                :to="profileLink(featurePerson.username, featurePerson.id)"
              >
                <span>{{ featurePerson.display_name || featurePerson.username }}</span>
                <ArrowUpRight :size="22" />
              </RouterLink>
            </Transition>
          </div>
          <div class="flex flex-wrap items-center gap-x-4">
            <HugButton
              :key="featurePerson.id"
              :user-id="featurePerson.id"
              :hug-state="featurePerson.hugState"
              :username="featurePerson.display_name || featurePerson.username"
              tone="lilac"
            />
            <button v-if="people.length > 1" @click="next(1)" aria-label="Ещё один человек">
              Ещё <ArrowRight :size="16" />
            </button>
          </div>
        </template>
        <template v-else-if="firstStreak">
          <p>Ваша серия</p>
          <RouterLink class="suggested" :to="profileLink(firstStreak.username, firstStreak.user_id)"
            ><span>{{ firstStreak.display_name || firstStreak.username }}</span
            ><ArrowUpRight :size="22"
          /></RouterLink>
          <p>{{ plural(firstStreak.current_streak, 'день', 'дня', 'дней') }} подряд</p>
        </template>
        <template v-else>
          <p>Последние объятия</p>
          <RouterLink class="suggested" to="/feed"
            ><span>В ленту</span><ArrowUpRight :size="22"
          /></RouterLink>
        </template>
      </article>
      <RouterLink
        v-if="demo"
        class="demo-toggle"
        :to="{ query: { ...route.query, recap: showRecap ? 'off' : 'on' } }"
        >{{ showRecap ? 'Показать без итогов' : 'Показать с итогами' }}</RouterLink
      >
    </section>
    <section class="summary" aria-label="Твои обнимашки" :aria-busy="loading">
      <dl class="totals">
        <div
          v-for="item in [
            { label: 'Всего объятий', value: profile?.total_hugs },
            { label: 'Отправлено', value: profile?.hugs_given },
            { label: 'Принято', value: profile?.hugs_received },
          ]"
          :key="item.label"
        >
          <dt>{{ item.label }}</dt>
          <dd :class="{ placeholder: loading }">
            <MotionNumber v-if="item.value != null" :value="item.value" />
            <small v-else-if="!loading">Нет данных</small>
          </dd>
        </div>
      </dl>
      <div class="rank">
        <strong :class="{ placeholder: loading }">{{
          profile?.rank || (loading ? '' : 'Ранг недоступен')
        }}</strong>
        <div
          v-if="profile"
          class="progress"
          role="progressbar"
          aria-label="Прогресс ранга"
          :aria-valuenow="Math.round(rank.progress)"
        >
          <i :style="{ transform: 'scaleX(' + rank.progress / 100 + ')' }" />
        </div>
        <small v-if="profile && rank.nextRank"
          >До «{{ rank.nextRank }}» ещё
          {{ plural(rank.needed, 'объятие', 'объятия', 'объятий') }}</small
        >
        <small v-else-if="profile">Максимальный ранг</small>
      </div>
      <div class="reward" :class="{ claimed: dailyResult && !dailyResult.already_claimed }">
        <h2>
          <span class="present"
            ><Gift :size="18" /><Coins
              v-if="dailyResult && !dailyResult.already_claimed"
              class="prize"
              :size="17"
              aria-hidden="true" /></span
          >Бонус дня
        </h2>
        <p>
          {{
            dailyAlreadyClaimed
              ? 'Следующий через ' + (dailyNextClaimText || '…')
              : dailyStreakDays
                ? plural(dailyStreakDays, 'день', 'дня', 'дней') + ' подряд'
                : 'Начни серию сегодня'
          }}
        </p>
        <button
          aria-live="polite"
          :disabled="dailyAlreadyClaimed || claimingDaily"
          @click="claimDaily"
        >
          <Check v-if="dailyAlreadyClaimed" :size="16" />{{
            dailyAlreadyClaimed && dailyResult && !dailyResult.already_claimed
              ? '+' + plural(dailyResult.amount, 'обниманя', 'обнимани', 'обнимань')
              : dailyAlreadyClaimed
                ? 'Получено'
                : claimingDaily
                  ? 'Получаем…'
                  : 'Забрать'
          }}<ArrowRight v-if="!dailyAlreadyClaimed" :size="16" />
        </button>
      </div>
    </section>
    <div class="activity" :class="{ evergreen: !showRecap }">
      <section id="inbox" class="incoming">
        <InboxSection @accepted="countCompletion($event, 'hugs_received')" />
        <article v-if="showRecap && person" class="tile meet">
          <div class="title">
            <h2>Кого ещё обнять</h2>
            <div v-if="people.length > 1" class="arrows">
              <button aria-label="Назад" @click="next(-1)"><ChevronLeft /></button>
              <button aria-label="Дальше" @click="next(1)"><ChevronRight /></button>
            </div>
          </div>
          <div class="carousel">
            <Transition name="swap">
              <RouterLink
                :key="person.id"
                :to="profileLink(person.username, person.id)"
                class="candidate"
              >
                <PersonAvatar :user="person" class="size-10 text-sm" />
                <b>{{ person.display_name || person.username }}</b>
              </RouterLink>
            </Transition>
            <ArrowUpRight :size="20" />
          </div>
        </article>
      </section>
      <section class="tile records">
        <div class="title">
          <h2>История обнимашек</h2>
        </div>
        <div v-if="loading && !personalHistory.length" role="status" aria-label="Загружаем историю">
          <div v-for="i in 3" :key="i" class="placeholder my-5 h-5 w-3/4"></div>
        </div>
        <div v-else-if="!personalHistory.length" class="empty">
          <img :src="face" width="65" alt="" />
          <p>Здесь появятся твои объятия</p>
          <RouterLink to="/users">Найти друзей <ArrowUpRight :size="16" /></RouterLink>
        </div>
        <TransitionGroup v-else class="history-list" name="record" tag="div">
          <div v-for="hug in personalHistory" :key="hug.id" class="row">
            <template v-if="hug.giver_id === auth.user?.id"
              ><ArrowUpRight />
              <span
                >Ты {{ hugFeedPhrase(auth.user?.gender, hug.hug_type) }}
                <RouterLink :to="profileLink(hug.receiver_username, hug.receiver_id)">{{
                  hug.receiver_display_name || hug.receiver_username
                }}</RouterLink></span
              ></template
            >
            <template v-else
              ><ArrowDownLeft /><span
                ><RouterLink :to="profileLink(hug.giver_username, hug.giver_id)">{{
                  hug.giver_display_name || hug.giver_username
                }}</RouterLink>
                {{ hugFeedPhrase(hug.giver_gender, hug.hug_type) }} тебя</span
              ></template
            >
            <button
              v-if="hug.has_comment"
              aria-label="Прочитать комментарий"
              @click="openHugDetail(hug.id)"
            >
              <MessageCircle :size="18" /></button
            ><small>{{ formatDate(hug.created_at) }}</small>
          </div>
        </TransitionGroup>
      </section>
      <div v-if="otherStreaks.length" class="streaks" aria-label="Активные серии">
        <strong>Серии</strong>
        <RouterLink
          v-for="entry in otherStreaks"
          :key="entry.user_id"
          :to="profileLink(entry.username, entry.user_id)"
          ><Zap :size="16" />{{ entry.display_name || entry.username }}
          {{ plural(entry.current_streak, 'день', 'дня', 'дней') }}</RouterLink
        >
      </div>
    </div>
  </div>
  <HugDetailModal v-model:open="showDetail" :hug-id="detailHugId" />
</template>
<style scoped>
.hello,
.actions,
.actions a,
.title,
.candidate,
.arrows,
.row,
.streaks,
.empty a,
.streaks a,
.reward h2,
.reward button {
  display: flex;
  align-items: center;
}
.lead,
.summary,
.activity {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: clamp(18px, 3vw, 48px);
}
.lead {
  padding: clamp(30px, 3.8vw, 56px) 0;
}
.intro {
  align-self: center;
  min-width: 0;
}
.hello {
  gap: 5px;
  font-size: 17px;
  color: var(--muted-foreground);
}
.hello b,
.candidate b {
  color: var(--foreground);
  font-weight: 600;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}
h1 {
  font-size: clamp(48px, 5.75vw, 80px);
  font-weight: 740;
  line-height: 1;
  letter-spacing: -0.05em;
  margin: 15px 0 28px;
}
h1 span {
  display: block;
}
.actions {
  gap: 24px;
  font-weight: 600;
}
.actions a,
.reward button,
.empty a {
  gap: 9px;
  min-height: 44px;
  justify-content: center;
  white-space: nowrap;
}
.primary,
.reward button {
  border-radius: 12px;
  padding: 13px 20px;
  background: var(--acid);
  color: var(--background);
}
.secondary,
.row,
.empty,
.streaks,
small,
.reward p,
dt {
  color: var(--muted-foreground);
  font-size: 14px;
}
.secondary {
  font-size: 16px;
}
.summary {
  align-items: center;
  grid-template-columns: 1.55fr 1fr 1fr;
  border-block: 1px solid var(--border);
  padding: 26px 0;
  margin-bottom: var(--panel-gap);
}
.totals {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 8px;
}
.totals > div {
  display: flex;
  flex-direction: column-reverse;
  gap: 6px;
  container-type: inline-size;
}
dd {
  font-size: clamp(24px, 32cqw, 48px);
  font-weight: 640;
  line-height: 1.1;
  letter-spacing: -0.045em;
  font-variant-numeric: tabular-nums;
}
.totals > div:first-child dd,
.reward h2 svg,
.streaks svg {
  color: var(--acid);
}
.placeholder {
  background: var(--muted);
  border-radius: 6px;
  min-height: 1em;
  max-width: 70%;
}
.rank {
  display: grid;
  gap: 9px;
}
.rank strong {
  font-size: clamp(17px, 1.58vw, 22px);
  font-weight: 620;
  letter-spacing: -0.025em;
  line-height: 1.1;
}
.progress {
  height: 5px;
  overflow: hidden;
  border-radius: 6px;
  background: var(--border);
}
.progress i {
  display: block;
  height: 100%;
  transform-origin: left;
  background: var(--lilac);
  border-radius: inherit;
}
.reward {
  display: grid;
  grid-template-columns: 1fr auto;
  align-items: center;
  gap: 6px 12px;
}
.reward h2 {
  gap: 7px;
}
.reward button {
  grid-area: 1/2/3/3;
  padding: 10px 14px;
  font-size: 14px;
  font-weight: 600;
  background: var(--secondary);
  color: var(--acid);
}
.reward button:disabled {
  background: transparent;
  color: var(--muted-foreground);
  padding-inline: 0;
}
h2,
.incoming :deep([data-slot='card-title']) {
  font-size: clamp(17px, 1.48vw, 21px);
  line-height: 1.2;
  font-weight: 620;
  letter-spacing: -0.022em;
}
.title h2,
.incoming :deep([data-slot='card-title']) {
  line-height: max(24px, 1.2em);
}
.title {
  justify-content: space-between;
  gap: 8px;
}
.demo-toggle {
  grid-column: 1/-1;
  color: var(--lilac);
  font-size: 14px;
  width: fit-content;
}
.suggestion {
  position: relative;
  background: var(--card);
  border-radius: 20px;
  overflow: hidden;
  isolation: isolate;
  display: grid;
  grid-template-columns: minmax(0, 1fr);
  align-content: center;
  padding: clamp(20px, 3vw, 40px);
  min-height: 220px;
}
.suggestion img {
  position: absolute;
  right: 2%;
  bottom: 3%;
  width: 40%;
  max-height: 92%;
  object-fit: contain;
  z-index: -1;
  image-rendering: pixelated;
  rotate: -7deg;
}
.suggestion p {
  color: var(--muted-foreground);
}
.suggested,
.suggestion button {
  display: flex;
  align-items: center;
  gap: 5px;
}
.suggested {
  font-size: clamp(28px, 4.6vw, 65px);
  font-weight: 710;
  letter-spacing: -0.045em;
  line-height: 1.25;
  margin: 4px 0 18px;
  max-width: 62%;
}
.suggested span {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.suggested svg {
  flex: none;
}
.suggestion button {
  font-size: 14px;
  min-height: 44px;
}
.suggestion button:hover,
.suggested:hover {
  color: var(--acid);
}
@media (min-width: 920px) {
  .evergreen .records {
    min-height: 265px;
  }
  .evergreen:has(.streaks) .records {
    grid-column: 2;
    grid-row: 1 / 3;
  }
  .evergreen .streaks {
    grid-column: 1;
    flex-wrap: wrap;
    gap: 12px 24px;
    background: var(--card);
    border-radius: 18px;
    padding: var(--panel-inset);
    white-space: normal;
    overflow-wrap: anywhere;
  }
  .evergreen .streaks strong {
    width: 100%;
    font-size: clamp(17px, 1.48vw, 21px);
    font-weight: 620;
    color: var(--foreground);
  }
  .evergreen .streaks a {
    min-width: 0;
  }
  .evergreen .streaks a:hover {
    color: var(--acid);
  }
  .activity:not(:has(.streaks))
    .incoming:not(:has(.meet))
    :deep([data-slot='card-content']):has(.empty:only-child) {
    display: grid;
    place-items: center;
    flex: 1;
  }
  .activity:not(:has(.streaks)) .incoming:not(:has(.meet)) :deep(.text-center)::before {
    content: '';
    display: block;
    margin: 0 auto 12px;
    width: 64px;
    aspect-ratio: 387 / 248;
    background: url('@/assets/recap/newface.png') center / contain no-repeat;
    image-rendering: pixelated;
  }
}
@media (max-width: 1100px) {
  .suggestion img {
    width: 32%;
    bottom: 22%;
  }
}
@media (max-width: 700px) {
  .suggestion {
    min-height: 158px;
  }
  .suggestion img {
    width: 29%;
    max-width: 120px;
    max-height: 74%;
    bottom: 20%;
  }
  .suggested {
    margin-bottom: 12px;
  }
}
@media (max-width: 390px) {
  .suggestion img {
    bottom: 30%;
    max-height: 64%;
  }
}
.tile,
.incoming :deep([data-slot='card']) {
  display: flex;
  gap: var(--panel-content-gap);
  flex-direction: column;
  min-width: 0;
  background: var(--card);
  border-radius: 18px;
  padding: var(--panel-inset);
  box-shadow: none;
}
.arrows button,
.row button {
  display: grid;
  place-items: center;
  width: 40px;
  min-height: 40px;
  border-radius: 12px;
  color: var(--muted-foreground);
}
.row button {
  color: var(--lilac);
}
.row > svg {
  flex: none;
  width: 18px;
}
.row small {
  font-size: 13px;
  font-variant-numeric: tabular-nums;
  text-align: right;
}
.row a:hover,
.secondary:hover,
.arrows button:hover,
.row button:hover,
.candidate:hover b {
  color: var(--acid);
}
.arrows button:hover,
.row button:hover {
  background: var(--secondary);
}
.primary:hover {
  background: #efff91;
}
.reward button:enabled:hover {
  background: var(--acid);
  color: var(--background);
}
.actions a,
.reward button,
.arrows button,
.row button {
  transition:
    background-color 0.2s,
    color 0.2s,
    filter 0.14s;
}
.actions a:active,
.reward button:enabled:active,
.arrows button:active,
.row button:active {
  filter: brightness(0.86);
}
.activity {
  gap: var(--panel-gap);
  align-items: stretch;
}
.incoming {
  display: grid;
  grid-template-columns: minmax(0, 1fr);
  gap: var(--panel-gap);
  scroll-margin-top: 16px;
  min-width: 0;
}
.incoming :deep([data-slot='card-header']),
.incoming :deep([data-slot='card-content']) {
  padding: 0;
}
.incoming :deep([data-slot='card-content'] .text-center) {
  text-align: left;
  padding: 0;
}
.carousel,
.suggestions {
  display: grid;
  grid-template-columns: minmax(0, 1fr);
  align-items: center;
}
.carousel > svg {
  grid-area: 1/1;
  justify-self: end;
  pointer-events: none;
}
.candidate,
.suggestions .suggested {
  grid-area: 1/1;
  min-width: 0;
}
.candidate {
  gap: 12px;
  padding-right: 28px;
}
.candidate > :first-child {
  flex-shrink: 0;
}
.swap-leave-active {
  pointer-events: none;
}
.carousel:hover > svg {
  color: var(--acid);
}
.row + .row {
  border-top: 1px solid var(--border);
}
.candidate:hover {
  color: var(--acid);
}
.arrows {
  /* Keep the tap targets at 40px without making this heading taller. */
  margin-block: -8px;
  margin-right: -10px;
  gap: 2px;
}
.arrows svg {
  width: 19px;
}
.records {
  min-height: 220px;
  overflow: hidden;
}
.history-list {
  flex: 1;
  min-height: 0;
  overflow-y: auto;
  scrollbar-width: thin;
  scrollbar-color: #55575d transparent;
}
@media (min-width: 920px) {
  .history-list {
    /* Let invitations and recommendations set the height of the shared grid row. */
    contain: size;
  }
}
.empty {
  margin: auto;
  text-align: center;
  padding: 24px 0;
}
.empty img {
  margin: 0 auto 15px;
  image-rendering: pixelated;
}
.empty a {
  color: var(--acid);
  margin-top: 8px;
}
.row {
  padding: 8px 0;
  min-height: 56px;
  gap: 10px;
}
.row:first-child {
  min-height: 48px;
  padding-top: 0;
}
.row span {
  flex: 1;
  overflow-wrap: anywhere;
}
.row a {
  font-weight: 600;
  color: var(--foreground);
}
.streaks {
  grid-column: 1 / -1;
  min-width: 0;
  gap: 24px;
  overflow: auto;
  padding: 4px 0;
  white-space: nowrap;
}
.streaks a {
  gap: 7px;
}

@media (max-width: 1190px) {
  .summary {
    grid-template-columns: 1.5fr 1fr 0.75fr;
    gap: 24px;
  }
  .reward {
    grid-template-columns: auto;
  }
  .reward button {
    grid-area: auto;
    justify-self: start;
  }
}
@media (max-width: 919px) {
  .lead {
    grid-template-columns: 1.1fr 1fr;
  }
  .actions {
    gap: 15px;
  }
  .actions a {
    font-size: 14px;
  }
  .primary {
    padding: 12px;
  }
  h1 {
    font-size: 5.9vw;
  }
  .summary {
    grid-template-columns: 1fr 1fr;
    gap: 24px;
  }
  .totals {
    grid-column: 1/-1;
  }
  .reward {
    grid-template-columns: 1fr auto;
  }
  .reward button {
    grid-area: 1/2/3/3;
  }
  .activity {
    grid-template-columns: minmax(0, 1fr);
  }
  .records {
    max-height: 440px;
    min-height: 265px;
  }
}
@media (max-width: 700px) {
  .lead {
    grid-template-columns: minmax(0, 1fr);
    gap: 24px;
    padding: 26px 0;
  }
  h1 {
    font-size: clamp(40px, 11.3vw, 58px);
    margin: 10px 0 20px;
  }
  .hello {
    font-size: 15px;
  }
  .actions {
    gap: 20px;
  }
  .primary {
    padding: 13px 16px;
  }
  .summary {
    padding: 20px 0;
    gap: 20px 14px;
  }
  dt,
  small,
  .reward p {
    font-size: 13px;
  }
  .totals dd {
    font-size: clamp(24px, 32cqw, 40px);
  }
  .totals {
    gap: 4px;
  }
  .totals > div {
    gap: 3px;
  }
  .rank {
    align-self: start;
    gap: 10px;
  }
  .reward {
    grid-template-columns: auto;
    gap: 5px;
    border-left: 1px solid var(--border);
    padding-left: 16px;
  }
  .reward button {
    grid-area: auto;
    justify-self: stretch;
    min-height: 40px;
    padding: 7px;
  }
  .row {
    gap: 6px;
    padding: 8px 0;
    min-height: 52px;
  }
  .row:first-child {
    min-height: 44px;
  }
  .row small {
    font-size: 12px;
    flex: 0 0 58px;
  }
}
@media (max-width: 360px) {
  dt {
    font-size: 12px;
  }
  .actions {
    gap: 12px;
  }
  .primary {
    padding-inline: 11px;
  }
}

@media (prefers-reduced-motion: no-preference) {
  .dashboard:not(.returned) .hello b,
  .dashboard:not(.returned) .intro h1 span,
  .dashboard:not(.returned) .actions,
  .dashboard:not(.returned) .activity > section {
    animation: settle 370ms cubic-bezier(0.18, 0.8, 0.24, 1) backwards;
  }
  .intro h1 span:nth-child(2) {
    animation-delay: 45ms;
  }
  .actions {
    animation-delay: 75ms;
    --rise: 4px;
  }
  .activity > section {
    animation-delay: 105ms;
    --rise: 6px;
  }
  .activity > .records {
    animation-delay: 130ms;
  }
  @keyframes settle {
    from {
      opacity: 0;
      transform: translateY(var(--rise, 9px));
    }
  }
  .dashboard:not(.returned) .progress i {
    animation: fill-rank 640ms var(--ease-arrive) backwards;
  }
  .progress i {
    transition: transform 420ms var(--ease-arrive);
  }
  @keyframes fill-rank {
    from {
      transform: scaleX(0);
    }
  }
  .swap-enter-active {
    transition:
      opacity 195ms ease-out 60ms,
      transform 350ms var(--ease-arrive) 40ms;
  }
  .swap-enter-from {
    opacity: 0;
    transform: translateX(var(--swap-from));
  }
  .swap-leave-active {
    transition:
      opacity 115ms ease-in,
      transform 165ms ease-in;
  }
  .swap-leave-to {
    opacity: 0;
    transform: translateX(calc(-0.65 * var(--swap-from)));
  }
  .swap-enter-active b {
    animation: follow 380ms var(--ease-arrive) 65ms backwards;
  }
  @keyframes follow {
    from {
      opacity: 0;
      translate: var(--swap-from) 0;
    }
  }
  .record-enter-active {
    transition:
      opacity 240ms 55ms,
      transform 380ms var(--ease-arrive) 55ms;
  }
  .record-enter-from {
    opacity: 0;
    transform: translateY(-9px);
  }
  .record-move {
    transition: transform 350ms var(--ease-arrive);
  }
  .record-enter-active > svg {
    animation: receive 580ms var(--ease-arrive) both;
  }
  @keyframes receive {
    from {
      color: var(--acid);
      translate: 4px -4px;
    }
    50% {
      color: var(--acid);
      translate: 0 0;
    }
  }
  .primary svg {
    transition: rotate 330ms var(--ease-arrive);
    transform-origin: 42% 42%;
  }
  .claimed .prize {
    display: block;
    position: absolute;
    inset: 0;
    animation: collect 790ms 130ms cubic-bezier(0.22, 0.62, 0.31, 1) both;
  }
  .claimed .present > svg:first-child {
    animation: gift 540ms var(--ease-arrive);
  }
  .claimed button svg {
    animation: check-in 380ms var(--ease-settle);
  }
  .secondary svg,
  .carousel > svg,
  .arrows svg,
  .reward button svg {
    transition: translate 230ms var(--ease-arrive);
  }
}
@media (hover: hover) and (prefers-reduced-motion: no-preference) {
  .primary:hover svg {
    rotate: -19deg;
  }
  .secondary:hover svg,
  .carousel:hover > svg {
    translate: 3px -3px;
  }
  .arrows button:first-child:hover svg {
    translate: -2px 0;
  }
  .arrows button:last-child:hover svg,
  .reward button:enabled:hover svg {
    translate: 2px 0;
  }
}
.present {
  position: relative;
}
.prize {
  display: none;
}
@keyframes collect {
  0% {
    opacity: 0;
    transform: translateY(-2px) scale(0.5);
  }
  25% {
    opacity: 1;
  }
  55% {
    opacity: 1;
    transform: translateY(-25px) rotateY(360deg);
  }
  100% {
    opacity: 0;
    transform: translateY(-30px) scale(0.78);
  }
}
@keyframes gift {
  30% {
    translate: 0 -4px;
    rotate: -13deg;
  }
  62% {
    rotate: 9deg;
  }
}
@keyframes check-in {
  from {
    scale: 0.35;
    rotate: -25deg;
  }
}
</style>
