<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { useTicker } from '@/composables/useTicker'
import {
  ArrowDownLeft,
  ArrowUpRight,
  ArrowRight,
  Gift,
  Heart,
  History,
  Search,
  Zap,
  ChevronLeft,
  ChevronRight,
  MessageCircle,
  Check,
} from 'lucide-vue-next'
import { gsap } from 'gsap'
import { useOnlineStore } from '@/stores/online'
import heart from '@/assets/chrome-heart.webp'
import { musicStats } from '@/recap/demo'
import { primeCover } from '@/recap/coverAudio'
import lotti from '@/assets/recap/newhug.png'
import { toast } from 'vue-sonner'
import { RouterLink } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import {
  useHugsStore,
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
const showRecap = import.meta.env.MODE === 'recap-demo'

const profile = ref<UserProfile | null>(null)
const topStreaks = ref<TopStreakEntry[]>([])
const dailyResult = ref<DailyRewardResponse | null>(null)
const dailyStatus = ref<DailyRewardStatus | null>(null)
const claimingDaily = ref(false)
const loading = ref(true)
let unmounted = false

const { now: tickerNow } = useTicker()

// Disable the claim button when the backend reports the reward has already
// been claimed today (returned via /api/v2/daily-reward/status).
const dailyAlreadyClaimed = computed(() => {
  if (dailyResult.value?.already_claimed) return true
  return dailyStatus.value ? !dailyStatus.value.can_claim : false
})

// Live countdown to the next claim window (next UTC midnight after the last
// claim). Updates via the global ticker.
const dailyNextClaimText = computed(() => {
  if (!dailyAlreadyClaimed.value) return ''
  const iso = dailyStatus.value?.next_claim_at
  if (!iso) return ''
  const diffMs = new Date(iso).getTime() - tickerNow.value
  const seconds = Math.max(0, Math.floor(diffMs / 1000))
  return formatRemainingTime(seconds)
})

const dailyStreakDays = computed(() => {
  return dailyResult.value?.streak_days ?? dailyStatus.value?.streak_days ?? 0
})

async function refreshDailyStatus() {
  try {
    dailyStatus.value = await hugs.getDailyRewardStatus()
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

onMounted(async () => {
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
    toast.error('Не удалось загрузить часть данных. Обнови страницу.')
  }

  hugs
    .getTopStreaks()
    .catch(() => [] as TopStreakEntry[])
    .then((data) => {
      if (!unmounted) topStreaks.value = data
    })

  loading.value = false
})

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
    if (dailyResult.value.already_claimed) {
      toast.info('Вы уже получили награду сегодня')
    } else {
      toast.success(
        `Получено +${plural(dailyResult.value.amount, 'обниманя', 'обнимани', 'обнимань')}!`,
      )
    }
    // Pull a fresh status so the button locks and the countdown begins.
    refreshDailyStatus()
  } catch (e: unknown) {
    const err = e as { response?: { data?: { message?: string } } }
    toast.error(err.response?.data?.message || 'Ошибка')
  } finally {
    claimingDaily.value = false
  }
}

const rank = computed(() => getRankProgress(profile.value?.total_hugs ?? 0))
const online = useOnlineStore()

const root = ref<HTMLElement>()
const people = ref<SearchUser[]>([])
const index = ref(0)
const person = computed(() => people.value[index.value])
const userName = computed(() => auth.user?.display_name || auth.user?.username || '')
function next(step: number) {
  index.value = (index.value + step + people.value.length) % people.value.length
}
let motion: ReturnType<typeof gsap.matchMedia>
onMounted(() => {
  hugs
    .searchUsers('', 20)
    .then(async (list: SearchUser[]) => {
      const candidates = list.filter((p) => p.id !== auth.user?.id)
      const eligible = await Promise.all(
        candidates.map(async (candidate) => {
          try {
            const cooldown = await hugs.getCooldown(candidate.id)
            return cooldown.can_hug ? candidate : null
          } catch {
            // Keep the recommendation if availability cannot be checked.
            return candidate
          }
        }),
      )
      people.value = eligible.filter((candidate): candidate is SearchUser => candidate !== null)
    })
    .catch(() => {
      people.value = []
    })
  motion = gsap.matchMedia()
  motion.add(
    '(prefers-reduced-motion: no-preference)',
    () => {
      gsap.from('.metal', {
        opacity: 0,
        scale: 0.75,
        rotate: -22,
        duration: 0.85,
        ease: 'back.out(1.45)',
      })
      gsap.from('.tile', { y: 15, opacity: 0, stagger: 0.065, duration: 0.45, ease: 'power2.out' })
      gsap.to('.metal img', {
        y: -10,
        rotate: 4,
        repeat: -1,
        yoyo: true,
        ease: 'sine.inOut',
        duration: 3.3,
      })
    },
    root.value,
  )
})
onUnmounted(() => motion?.revert())
</script>
<template>
  <div ref="root" class="frame dashboard">
    <RouterLink
      v-if="showRecap"
      class="recap"
      to="/year/2026"
      @click="primeCover($event, musicStats)"
    >
      <img :src="lotti" alt="" />
      <strong>Твой год объятий <em>2026</em></strong>
      <span>Смотреть итоги</span>
      <ArrowRight :size="23" />
    </RouterLink>
    <section class="lead">
      <div class="intro">
        <p class="hello">
          Привет, <b>{{ userName }}</b>
        </p>
        <h1 class="max-w-5xl">Кого сегодня<br /><em>обнимем?</em></h1>
        <div class="actions">
          <RouterLink class="primary" to="/users"><Search :size="19" />Найти человека</RouterLink>
          <RouterLink class="secondary" to="/feed">В ленту<ArrowUpRight :size="18" /></RouterLink>
        </div>
      </div>
      <div class="art" aria-hidden="true">
        <div class="orbit" />
        <div class="metal"><img :src="heart" alt="" width="800" height="660" /></div>
        <svg viewBox="0 0 510 350" class="lines">
          <path
            d="M42 232C-22 360 391 205 465 125"
            fill="none"
            stroke="currentColor"
            stroke-width="2"
          />
          <path
            d="M77 81q0 32 30 32-30 0-30 32 0-32-30-32 30 0 30-32M426 224q0 43 40 43-40 0-40 43 0-43-40-43 40 0 40-43M458 203q0 16 15 16-15 0-15 16 0-16-15-16 15 0 15-16"
            fill="currentColor"
          />
        </svg>
      </div>
    </section>
    <section class="tiles grid grid-flow-dense">
      <article class="tile numbers">
        <div class="title">
          <h2>Твои обнимашки</h2>
          <Heart :size="21" fill="currentColor" />
        </div>
        <div class="totals">
          <div>
            <strong>{{ profile?.total_hugs ?? '–' }}</strong>Всего
          </div>
          <div>
            <strong>{{ profile?.hugs_given ?? '–' }}<ArrowUpRight /></strong>Отправлено
          </div>
          <div>
            <strong>{{ profile?.hugs_received ?? '–' }}<ArrowDownLeft /></strong>Принято
          </div>
        </div>
      </article>
      <article class="tile rank">
        <div class="title">
          <h2>Твой ранг</h2>
          <Zap :size="21" />
        </div>
        <strong>{{ profile?.rank || '—' }}</strong>
        <progress v-if="profile" :value="rank.progress" max="100" aria-label="Прогресс ранга" />
        <small v-if="profile && rank.nextRank">До «{{ rank.nextRank }}» ещё {{ rank.needed }}</small
        ><small v-else-if="profile">Максимальный ранг</small>
      </article>
      <article class="tile reward">
        <div class="title">
          <h2>Бонус дня</h2>
          <Gift :size="22" />
        </div>
        <p>
          {{
            dailyAlreadyClaimed
              ? 'Следующий через ' + (dailyNextClaimText || '…')
              : dailyStreakDays
                ? 'Серия — ' + plural(dailyStreakDays, 'день', 'дня', 'дней')
                : 'Начни серию сегодня'
          }}
        </p>
        <button :disabled="dailyAlreadyClaimed || claimingDaily" @click="claimDaily">
          <Check v-if="dailyAlreadyClaimed" :size="18" />{{
            dailyAlreadyClaimed ? 'Получено' : claimingDaily ? 'Загрузка…' : 'Забрать бонус'
          }}<ArrowRight v-if="!dailyAlreadyClaimed" :size="18" />
        </button>
      </article>
    </section>
    <div class="activity grid grid-flow-dense">
      <div class="column">
        <section id="inbox" class="incoming">
          <InboxSection />
          <article v-if="person" class="tile meet">
            <div class="title">
              <h2>Кого ещё обнять</h2>
              <div v-if="people.length > 1" class="arrows">
                <button aria-label="Назад" @click="next(-1)"><ChevronLeft /></button>
                <button aria-label="Дальше" @click="next(1)"><ChevronRight /></button>
              </div>
            </div>
            <RouterLink
              :key="person.id"
              :to="profileLink(person.username, person.id)"
              class="candidate"
            >
              <span class="avatar"
                >{{ person.username.slice(0, 2).toUpperCase()
                }}<i v-if="online.isOnline(person.id)"
              /></span>
              <b>{{ person.display_name || person.username }}</b><ArrowUpRight :size="20"
            /></RouterLink>
          </article>
        </section>
      </div>
      <section class="tile records">
        <div class="title">
          <h2>История обнимашек</h2>
          <History :size="21" />
        </div>
        <div v-if="!hugs.history.length" class="empty">
          <img :src="heart" width="65" alt="" />
          <p>{{ loading ? 'Загружаем…' : 'Здесь появятся твои объятия' }}</p>
          <RouterLink to="/users">Найти друзей <ArrowUpRight :size="16" /></RouterLink>
        </div>
        <div v-else class="history-list">
          <div v-for="hug in hugs.history" :key="hug.id" class="row">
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
        </div>
      </section>
    </div>
    <div v-if="topStreaks.length" class="streaks" aria-label="Активные серии">
      <strong>Серии</strong>
      <RouterLink
        v-for="entry in topStreaks"
        :key="entry.user_id"
        :to="profileLink(entry.username, entry.user_id)"
        ><Zap :size="16" />{{ entry.display_name || entry.username }} ·
        {{ entry.current_streak }} дн.</RouterLink
      >
    </div>
  </div>
  <HugDetailModal v-model:open="showDetail" :hug-id="detailHugId" />
</template>
<style scoped>
.hello,
.actions,
.actions a,
.title,
.totals,
.totals strong,
.reward button,
.candidate,
.arrows,
.row,
.streaks,
.empty a,
.streaks a {
  display: flex;
  align-items: center;
}
.row a:hover,
.secondary:hover,
.arrows button:hover {
  color: var(--acid);
}
.avatar {
  position: relative;
  display: grid;
  place-items: center;
  flex: none;
  width: 39px;
  height: 39px;
  border-radius: 50%;
  background: #dfd7ff;
  color: #131316;
  font-size: 15px;
  font-weight: 700;
}
.avatar i {
  width: 8px;
  height: 8px;
  border-radius: 50%;
  background: var(--acid);
  box-shadow: 0 0 11px #dfff3759;
}
.avatar i {
  position: absolute;
  top: 0;
  right: 0;
  outline: 2px solid #101112;
}
.recap {
  display: flex;
  align-items: center;
  gap: clamp(10px, 1.5vw, 22px);
  margin-top: clamp(16px, 2vw, 30px);
  padding: 0 clamp(16px, 2vw, 30px);
  overflow: hidden;
  border: 1px solid #dcd3ff38;
  border-radius: 20px;
  background: radial-gradient(ellipse 180px 100px at 5% 90%, #dcd3ff45, transparent), #1c1c23;
  -webkit-tap-highlight-color: transparent;
}
.recap img {
  width: clamp(64px, 9vw, 104px);
  margin-block: 6px -6px;
  transform: rotate(-10deg);
  image-rendering: pixelated;
}
.recap strong {
  font-size: clamp(18px, 2.2vw, 30px);
  line-height: 1.05;
  letter-spacing: -0.045em;
  padding-block: 14px;
  margin-right: auto;
}
.recap span {
  color: #dcd3ff;
  font-weight: 600;
}
.recap svg {
  color: var(--acid);
  flex: none;
}
.recap:is(:hover, :focus-visible) {
  border-color: var(--acid);
}
@media (prefers-reduced-motion: no-preference) {
  .recap {
    transition:
      border-color 280ms,
      background-color 280ms;
  }
  .recap img {
    transform-origin: 50% 75%;
    transition: transform 480ms cubic-bezier(0.22, 1.65, 0.35, 1);
  }
  .recap svg,
  .recap span {
    transition:
      transform 320ms cubic-bezier(0.22, 1, 0.36, 1),
      color 250ms;
  }
  .recap:is(:focus-visible, :active) img {
    transform: translateY(-4px) rotate(6deg);
  }
  @media (hover: hover) {
    .recap:hover {
      background-color: #24242e;
    }
    .recap:hover img {
      transform: translate(4px, -4px) rotate(6deg);
    }
    .recap:hover svg {
      transform: translateX(7px);
    }
    .recap:hover span {
      color: white;
      transform: translateX(3px);
    }
  }
}
@media (max-width: 630px) {
  .recap span {
    display: none;
  }
  .recap em {
    display: block;
  }
}
.lead {
  display: grid;
  grid-template-columns: 55% 45%;
  position: relative;
  align-items: center;
  padding: clamp(36px, 4.6vw, 72px) 0;
}
.intro {
  z-index: 1;
  min-width: 0;
}
.hello {
  gap: 5px;
  font-size: 17px;
  color: #b5b7bc;
  line-height: 1.3;
}
.hello b {
  color: #fff;
  font-weight: 560;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  max-width: 65%;
}
.hello i {
  margin-right: 6px;
  flex-shrink: 0;
}
h1 {
  font-size: clamp(60px, 6.65vw, 92px);
  font-weight: 770;
  line-height: 0.98;
  letter-spacing: -0.055em;
  margin: 23px 0 32px;
}
em {
  color: var(--acid);
  font-style: normal;
}
.actions {
  gap: 26px;
  font-size: 16px;
  font-weight: 620;
}
.actions a,
.reward button,
.empty a {
  gap: 10px;
  justify-content: center;
  transition:
    transform 0.24s,
    color 0.24s,
    background 0.24s;
}
.primary {
  border-radius: 14px;
  background: var(--acid);
  color: #101112;
  padding: 16px 23px;
}
.primary:hover,
.reward button:not(:disabled):hover {
  transform: translateY(-3px);
  background: #f7ffd1;
  color: #141414;
}
.art {
  position: absolute;
  right: 0;
  width: 45%;
  height: 100%;
  isolation: isolate;
  display: grid;
  place-items: center;
  color: var(--acid);
}
.art:before {
  content: '';
  position: absolute;
  inset: 0 -17%;
  z-index: -1;
  background:
    linear-gradient(90deg, #ffffff12 1px, transparent 1px) center/43px 43px,
    linear-gradient(#ffffff12 1px, transparent 1px) center/43px 43px,
    radial-gradient(closest-side, #d3fc3522, transparent);
  mask-image: radial-gradient(ellipse, #000 38%, transparent 73%);
}
.lines,
.orbit,
.metal {
  position: absolute;
  width: 100%;
  aspect-ratio: 510/350;
}
.orbit {
  width: 91%;
  aspect-ratio: 4.3;
  transform: rotate(-20deg);
  border: 1.5px solid #e0ff3799;
  border-radius: 100%;
}
.metal {
  width: 65%;
  aspect-ratio: auto;
  transform: rotate(12deg);
  filter: drop-shadow(6px 21px 20px #0008);
}
.metal img {
  width: 100%;
  height: auto;
  transition: scale 0.55s;
}
.art:hover img {
  scale: 1.055;
}
.tiles,
.activity {
  grid-template-columns: repeat(12, minmax(0, 1fr));
  gap: 16px;
}
.tile,
.incoming :deep([data-slot='card']) {
  display: flex;
  flex-direction: column;
  background: var(--card);
  border: 1px solid var(--border);
  border-radius: 23px;
  padding: clamp(19px, 2vw, 30px);
  box-shadow: none;
  min-width: 0;
  transition: border-color 0.25s;
}
.tile:hover {
  border-color: #494a4d;
}
.tiles .tile {
  min-height: 194px;
  grid-column: span 3;
}
.tiles .numbers,
.column,
.records {
  grid-column: span 6;
}
.title {
  justify-content: space-between;
  gap: 8px;
}
.title > svg,
.row > svg,
.streaks svg {
  color: var(--acid);
  flex-shrink: 0;
}
h2,
.incoming :deep([data-slot='card-title']) {
  font-size: clamp(17px, 1.42vw, 21px);
  line-height: 1.2;
  font-weight: 620;
  letter-spacing: -0.022em;
}
.totals {
  margin-top: auto;
  gap: 14px;
  justify-content: space-between;
}
.totals > div {
  min-width: 0;
  flex: 1;
  container-type: inline-size;
  color: #adaeb4;
  font-size: 14px;
}
.totals strong {
  color: white;
  font-size: clamp(22px, 31cqw, 56px);
  letter-spacing: -0.055em;
  line-height: 1.15;
  gap: 5px;
  margin-bottom: 6px;
  font-weight: 600;
}
.totals svg {
  width: 18px;
  color: #aaabb1;
}
.totals > div:first-child strong {
  color: var(--acid);
}
.rank strong {
  margin-top: auto;
  padding-top: 20px;
  letter-spacing: -0.022em;
  font-size: clamp(20px, 1.85vw, 26px);
  font-weight: 620;
  line-height: 1.08;
  overflow-wrap: anywhere;
}
progress {
  width: 100%;
  appearance: none;
  border: 0;
  height: 6px;
  margin: 17px 0 10px;
  border-radius: 9px;
  overflow: hidden;
  background: #393b3e;
  color: var(--acid);
}
progress::-webkit-progress-bar {
  background: #393b3e;
}
progress::-webkit-progress-value {
  background: var(--acid);
}
progress::-moz-progress-bar {
  background: var(--acid);
}
small,
.reward p,
.row,
.empty,
.streaks {
  font-size: 14px;
  color: #b0b1b7;
}
.reward {
  background: var(--acid);
  color: #101112;
  border-color: transparent;
}
.reward svg,
.reward p {
  color: inherit;
}
.reward p {
  margin: 10px 0 17px;
}
.reward button {
  margin-top: auto;
  color: white;
  background: #121314;
  border-radius: 11px;
  width: 100%;
  min-height: 44px;
  font-weight: 580;
  font-size: 15px;
}
.reward button:disabled {
  background: #1113;
  color: #121314;
}
.activity {
  margin-top: 16px;
  align-items: stretch;
}
.column {
  display: flex;
  flex-direction: column;
  gap: 16px;
  min-width: 0;
}
.incoming {
  display: grid;
  flex: 1;
  gap: 16px;
  scroll-margin-top: 16px;
  min-width: 0;
}
.incoming :deep([data-slot='card-header']),
.incoming :deep([data-slot='card-content']) {
  padding: 0;
}
.incoming :deep([data-slot='card-content'] > .text-center) {
  text-align: left;
  padding: 0.6rem 0;
}
.candidate {
  gap: 12px;
  margin-top: 22px;
}
.candidate b {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.candidate svg {
  margin-left: auto;
}
.candidate:hover {
  color: var(--acid);
}
.arrows {
  gap: 12px;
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
  margin-top: 8px;
  padding-right: 10px;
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
  transform: rotate(-12deg);
}
.empty a {
  color: var(--acid);
  margin-top: 8px;
}
.row {
  padding: 16px 0;
  border-bottom: 1px solid var(--border);
  gap: 10px;
}
.row span {
  flex: 1;
  overflow-wrap: anywhere;
}
.row a {
  font-weight: 600;
  color: white;
}
.streaks {
  gap: 24px;
  overflow: auto;
  padding: 20px 0;
  white-space: nowrap;
}
.streaks a {
  gap: 7px;
}
@media (max-width: 1050px) {
  .tiles,
  .activity {
    gap: 10px;
  }
  .totals {
    gap: 8px;
  }
  .tile {
    padding: 18px;
  }
  .reward button {
    font-size: 14px;
  }
}
@media (max-width: 919px) {
  h1 {
    font-size: 7vw;
  }
  .actions {
    font-size: 14px;
    gap: 16px;
  }
  .primary {
    padding: 13px 15px;
  }
  .tiles .tile {
    grid-column: span 6;
    min-height: 164px;
  }
  .tiles .numbers,
  .incoming,
  .records {
    grid-column: span 12;
  }
  .activity {
    margin-top: 10px;
  }
  .column {
    display: contents;
  }
  .incoming {
    gap: 10px;
    position: relative;
  }
  .records {
    position: relative;
    min-height: 290px;
    max-height: 520px;
    height: auto;
  }
}
@media (max-width: 630px) {
  .avatar {
    width: 33px;
    height: 33px;
    font-size: 12px;
  }
  .lead {
    display: block;
    padding: 36px 0 25px;
  }
  .intro {
    position: relative;
  }
  .art {
    width: 43%;
    top: 12px;
    height: 168px;
    right: -5%;
  }
  h1 {
    font-size: 8.6vw;
    margin: 19px 0 27px;
  }
  .hello {
    font-size: 14px;
    max-width: 58%;
  }
  .actions {
    gap: 21px;
  }
  .primary {
    flex: 1;
  }
  .secondary {
    padding: 11px;
  }
  .tile,
  .incoming :deep([data-slot='card']) {
    padding: 16px;
    border-radius: 18px;
  }
  .totals > div,
  small,
  .reward p {
    font-size: 12px;
  }
  .totals strong {
    font-size: clamp(20px, 31cqw, 31px);
  }
  .totals svg {
    width: 15px;
  }
  .tiles .numbers {
    min-height: 143px;
  }
  .tiles .tile:not(.numbers) {
    min-height: 152px;
  }
  .title > svg {
    width: 18px;
  }
  .rank strong {
    font-size: 18px;
  }
  .reward button {
    font-size: 13px;
    gap: 4px;
    min-height: 39px;
  }
  .reward button svg {
    width: 15px;
  }
}
@media (max-width: 400px) {
  .totals svg {
    display: none;
  }
  .totals > div {
    font-size: 11px;
  }
  .art {
    width: 40%;
  }
  h2 {
    font-size: 15px;
  }
  .tile {
    padding: 13px;
  }
  .reward button svg {
    display: none;
  }
  .totals {
    gap: 5px;
  }
  .actions {
    gap: 10px;
  }
  .secondary {
    padding: 8px;
  }
  .rank .title svg {
    display: none;
  }
}
@media (prefers-reduced-motion: reduce) {
  .dashboard * {
    transition: none !important;
  }
}
</style>
