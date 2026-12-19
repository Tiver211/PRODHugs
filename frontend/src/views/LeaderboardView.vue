<script setup lang="ts">
import { computed, reactive, ref, watch, onDeactivated } from 'vue'
import { useHugUpdates } from '@/composables/useHugUpdates'
import { TAB_FRESH_MS } from '@/lib/tabs'
import { useRoute } from 'vue-router'
import { ArrowDown, ChevronDown } from 'lucide-vue-next'
import { useAuthStore } from '@/stores/auth'
import { useHugsStore, type IntimacyLeaderboardEntry, type LeaderboardEntry } from '@/stores/hugs'
import { profileLink } from '@/lib/profileLink'
import { Skeleton } from '@/components/ui/skeleton'
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs'
import PersonAvatar from '@/components/PersonAvatar.vue'
import UserTag from '@/components/UserTag.vue'
import RankBadge from '@/components/RankBadge.vue'

const auth = useAuthStore()
const hugs = useHugsStore()
const tabs = ['users', 'pairs'] as const
type Tab = (typeof tabs)[number]
const route = useRoute()
const active = ref<Tab>(route.query.tab === 'pairs' ? 'pairs' : 'users')
const returned = ref(false)
const status = reactive<Record<Tab, 'idle' | 'loading' | 'ready' | 'error'>>({
  users: 'idle',
  pairs: 'idle',
})
const pairs = ref<IntimacyLeaderboardEntry[]>([])
const expanded = ref<string>()
const pending = new Set<Tab>()
const freshUntil = { users: 0, pairs: 0 }
async function load(tab: Tab) {
  if (pending.has(tab) || Date.now() < freshUntil[tab]) return
  pending.add(tab)
  freshUntil[tab] = Date.now() + TAB_FRESH_MS
  if (status[tab] !== 'ready') status[tab] = 'loading'
  try {
    if (tab === 'users') await hugs.fetchLeaderboard(50, 0)
    else pairs.value = await hugs.getIntimacyLeaderboard(50, 0)
    status[tab] = 'ready'
  } catch {
    freshUntil[tab] = 0
    if (status[tab] !== 'ready') status[tab] = 'error'
  } finally {
    pending.delete(tab)
  }
}
watch(active, (tab) => {
  expanded.value = undefined
  void load(tab)
})
watch(
  () => route.query.tab,
  (tab) => {
    if (route.name === 'leaderboard' && (tab === 'pairs' || tab === 'users')) active.value = tab
  },
)
useHugUpdates(
  () => true,
  () => {
    freshUntil.users = freshUntil.pairs = 0
  },
  () => {
    void load(active.value)
  },
)
onDeactivated(() => {
  returned.value = true
  start = undefined
})

type Row = {
  key: string
  people: { id: string; username: string; display_name?: string | null }[]
  score: number
  user?: LeaderboardEntry
  tier?: string
}
const rows = computed<Row[]>(() =>
  active.value === 'users'
    ? hugs.leaderboard.map((u) => ({
        key: u.user_id,
        people: [{ id: u.user_id, username: u.username, display_name: u.display_name }],
        score: u.total_hugs,
        user: u,
      }))
    : pairs.value.map((p) => ({
        key: p.user_a_id + '-' + p.user_b_id,
        people: [
          { id: p.user_a_id, username: p.user_a_username, display_name: p.user_a_display_name },
          { id: p.user_b_id, username: p.user_b_username, display_name: p.user_b_display_name },
        ],
        score: p.raw_score,
        tier: p.tier_name,
      })),
)
const mine = (row: Row) => row.people.some((p) => p.id === auth.user?.id)
const place = computed(() => rows.value.findIndex(mine))
const number = new Intl.NumberFormat('ru-RU')
function jump(index: number) {
  const item = document.getElementById('place-' + index)
  item?.focus({ preventScroll: true })
  item?.scrollIntoView({
    block: 'center',
    behavior: matchMedia('(prefers-reduced-motion: reduce)').matches ? 'instant' : 'smooth',
  })
}
let start: Touch | undefined
function swipe(e: TouchEvent) {
  const from = start,
    to = e.changedTouches[0]
  start = undefined
  if (!from || !to) return
  const dx = to.clientX - from.clientX
  if (Math.abs(dx) > Math.max(50, Math.abs(to.clientY - from.clientY) * 1.5))
    active.value = dx < 0 ? 'pairs' : 'users'
}
</script>

<template>
  <Tabs v-model="active" class="content-page board" :class="{ returned }">
    <header class="page-heading flex flex-wrap items-center justify-between gap-5">
      <h1>Рейтинг</h1>
      <TabsList
        variant="line"
        class="switch"
        :class="{ pairs: active === 'pairs' }"
        aria-label="Рейтинг"
      >
        <TabsTrigger value="users">Пользователи</TabsTrigger>
        <TabsTrigger value="pairs">Пары</TabsTrigger>
      </TabsList>
    </header>
    <TabsContent
      v-for="tab in tabs"
      :key="tab"
      :value="tab"
      @touchstart.passive="start = $event.touches.length === 1 ? $event.touches[0] : undefined"
      @touchcancel="start = undefined"
      @touchend.passive="swipe"
    >
      <div
        v-if="status[tab] === 'loading'"
        class="mt-6 space-y-3"
        role="status"
        aria-label="Загружаем рейтинг"
      >
        <Skeleton class="h-52 w-full" /><Skeleton v-for="n in 5" :key="n" class="h-16 w-full" />
      </div>
      <div v-else-if="status[tab] === 'error'" class="blank" role="alert">
        Не удалось загрузить рейтинг.
        <button class="text-primary underline" @click="load(tab)">Повторить</button>
      </div>
      <div v-else-if="!rows.length" class="blank">
        {{
          tab === 'users' ? 'Пока нет данных' : 'Пока нет пар. Обнимитесь, чтобы попасть в рейтинг.'
        }}
      </div>
      <div v-else class="results">
        <div class="summary">
          <span>{{ tab === 'users' ? 'По числу объятий' : 'По очкам близости' }}</span>
          <button v-if="place >= 0" @click="jump(place)">
            {{ tab === 'users' ? 'Твоё место' : 'Твоя лучшая пара' }} · {{ place + 1 }}
            <ArrowDown class="size-4" />
          </button>
        </div>
        <div v-if="rows.length >= 3" class="podium">
          <button v-for="(row, i) in rows.slice(0, 3)" :key="row.key" class="step" @click="jump(i)">
            <span class="faces"
              ><PersonAvatar v-for="p in row.people" :key="p.id" :user="p" class="face"
            /></span>
            <span class="names"
              ><span v-for="p in row.people" :key="p.id" class="block truncate">{{
                p.display_name || p.username
              }}</span></span
            >
            <span class="base"
              ><span class="position">{{ i + 1 }}<span class="sr-only"> место</span></span
              ><strong :class="{ compact: row.score >= 10000 }">{{
                number.format(row.score)
              }}</strong></span
            >
          </button>
        </div>
        <div class="labels line" :class="{ duo: tab === 'pairs' }" aria-hidden="true">
          <span>№</span><span>{{ tab === 'users' ? 'Участник' : 'Пара' }}</span>
          <template v-if="tab === 'users'"
            ><span class="extra">Отправлено</span><span class="extra">Получено</span></template
          >
          <span v-else class="extra">Близость</span>
          <span>{{ tab === 'users' ? 'Всего' : 'Очки' }}</span>
        </div>
        <ol>
          <li
            v-for="(row, i) in rows"
            :id="'place-' + i"
            :key="row.key"
            tabindex="-1"
            :class="{ mine: mine(row) }"
          >
            <div class="line" :class="{ duo: !row.user }">
              <span class="index">{{ i + 1 }}</span>
              <div class="members">
                <RouterLink
                  v-for="p in row.people"
                  :key="p.id"
                  :to="profileLink(p.username, p.id)"
                  :title="'@' + p.username"
                >
                  <PersonAvatar :user="p" class="size-10 text-xs" />
                  <span class="min-w-0">
                    <span class="block truncate font-semibold">{{
                      p.display_name || p.username
                    }}</span>
                    <span v-if="row.user" class="block truncate text-xs text-muted-foreground"
                      >@{{ p.username }}</span
                    >
                  </span>
                </RouterLink>
                <div v-if="row.user" class="extra flex min-w-0 flex-wrap justify-end gap-1">
                  <UserTag :tag="row.user.tag" /><span class="break-all text-xs text-primary">{{
                    row.user.special_tag
                  }}</span>
                  <RankBadge :rank="row.user.rank" />
                </div>
              </div>
              <template v-if="row.user">
                <span class="extra">{{ number.format(row.user.hugs_given) }}</span><span
                  class="extra"
                  >{{ number.format(row.user.hugs_received) }}</span
                >
                <button
                  class="score"
                  :aria-expanded="expanded === row.key"
                  :aria-label="'Объятия, всего ' + row.score + '. Подробности'"
                  :aria-controls="'details-' + i"
                  @click="expanded = expanded === row.key ? undefined : row.key"
                >
                  {{ number.format(row.score)
                  }}<ChevronDown
                    class="size-4 transition-transform"
                    :class="{ 'rotate-180': expanded === row.key }"
                  />
                </button>
                <strong class="desktop-score">{{ number.format(row.score) }}</strong>
              </template>
              <template v-else>
                <span class="extra">{{ row.tier }}</span><strong
                  >{{ number.format(row.score) }}<small>{{ row.tier }}</small></strong
                >
              </template>
            </div>
            <div
              v-if="row.user"
              :id="'details-' + i"
              class="details"
              :class="{ expanded: expanded === row.key }"
              :aria-hidden="expanded !== row.key"
            >
              <div>
                <div class="flex flex-wrap items-center gap-2 pb-4 pl-8 text-xs">
                  <span
                    >Отправлено <b>{{ number.format(row.user.hugs_given) }}</b></span
                  >
                  <span
                    >Получено <b>{{ number.format(row.user.hugs_received) }}</b></span
                  >
                  <RankBadge :rank="row.user.rank" /><UserTag :tag="row.user.tag" /><span
                    class="break-all text-primary"
                    >{{ row.user.special_tag }}</span
                  >
                </div>
              </div>
            </div>
          </li>
        </ol>
      </div>
    </TabsContent>
  </Tabs>
</template>

<style scoped>
.board {
  font-variant-numeric: tabular-nums;
  gap: 0;
}
.board .switch {
  position: relative;
  display: grid;
  grid-template-columns: 1fr 1fr;
  width: 294px;
  height: 46px;
  gap: 0;
  padding: 4px;
  background: var(--card);
  border-radius: 15px;
}
.switch:before {
  content: '';
  position: absolute;
  inset: 4px 50% 4px 4px;
  border-radius: 11px;
  background: var(--acid);
  transition: transform 0.32s cubic-bezier(0.2, 0.8, 0.2, 1);
}
.switch.pairs:before {
  transform: translateX(100%);
}
.switch [data-slot='tabs-trigger'][data-state='active'] {
  color: #161713;
  font-weight: 650;
}
.switch [data-slot='tabs-trigger']:after {
  display: none;
}
.summary,
.summary button {
  display: flex;
  align-items: center;
}
.summary {
  min-height: 44px;
  justify-content: space-between;
  color: var(--muted-foreground);
  margin: 10px 0 16px;
}
.summary button {
  gap: 5px;
  color: var(--acid);
  min-height: 44px;
}
.summary svg {
  transition: transform 0.22s;
}
.summary button:hover svg {
  transform: translateY(3px);
}
.podium {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  align-items: end;
  gap: 5px;
  margin-bottom: 26px;
}
.step {
  min-width: 0;
  display: grid;
  grid-template-columns: minmax(0, 1fr);
  justify-items: center;
  gap: 10px;
  --height: 84px;
  --tone: #26272b;
}
.step:first-child {
  order: 2;
  --height: 120px;
  --tone: var(--acid);
}
.step:nth-child(2) {
  order: 1;
  --height: 96px;
  --tone: #35323f;
}
.step:last-child {
  order: 3;
}
.faces {
  display: flex;
  justify-content: center;
  transition: transform 0.32s cubic-bezier(0.2, 0.85, 0.25, 1.3);
}
.face {
  width: 54px;
  height: 54px;
  font-size: 16px;
  border-radius: 50%;
  box-shadow: 0 0 0 3px var(--background);
}
.face + .face {
  margin-left: -13px;
}
.names {
  width: 100%;
  font-size: 16px;
  font-weight: 620;
  line-height: 1.22;
}
.base {
  width: 100%;
  height: var(--height);
  background: var(--tone);
  border-radius: 20px 20px 6px 6px;
  position: relative;
  display: grid;
  place-items: center;
  overflow: hidden;
}
.position {
  position: absolute;
  font-size: 126px;
  font-weight: 850;
  left: -4px;
  bottom: 0;
  line-height: 0.75;
  opacity: 0.085;
  letter-spacing: -0.08em;
}
.base strong {
  font-size: clamp(28px, 4vw, 48px);
  letter-spacing: -0.045em;
}
.step:first-child .base {
  color: #161713;
}
.step:nth-child(2) .base {
  color: var(--lilac);
}
.line {
  display: grid;
  grid-template-columns: 30px minmax(0, 1fr) repeat(2, 106px) 90px;
  align-items: center;
  text-align: right;
  gap: 12px;
  padding: 12px 16px;
}
.duo {
  grid-template-columns: 30px minmax(0, 1fr) 150px 90px;
}
.line > :nth-child(2) {
  text-align: left;
}
.line > :first-child {
  text-align: center;
}
.labels,
.index,
.extra,
small {
  color: var(--muted-foreground);
}
.labels {
  font-size: 13px;
  border-bottom: 1px solid var(--border);
}
li {
  border-bottom: 1px solid var(--border);
  background-clip: padding-box;
  transition: background 0.22s;
}
.mine {
  background-color: color-mix(in srgb, var(--acid) 7%, transparent);
}
.mine .index,
.mine strong,
.mine .score {
  color: var(--acid);
}
li:focus-visible {
  outline: 2px solid var(--acid);
  outline-offset: -2px;
}
.members,
.members a {
  display: flex;
  align-items: center;
  gap: 12px;
  min-width: 0;
}
.members {
  justify-content: space-between;
}
.members a {
  font-size: 15px;
  transition: color 0.18s;
}
.duo .members a {
  flex: 1;
}
.line strong,
.score {
  font-size: 19px;
  letter-spacing: -0.02em;
}
.score,
.details,
small {
  display: none;
}
@media (hover: hover) {
  .step:hover .faces {
    transform: translateY(-5px) scale(1.05);
  }
  .members a:hover {
    color: var(--acid);
  }
  li:not(.mine):hover {
    background-color: var(--card);
  }
}
@media (max-width: 767px) {
  .board .switch {
    width: 100%;
  }
  .summary {
    font-size: 12px;
    margin: 6px 0 10px;
  }
  .podium {
    gap: 3px;
    margin-bottom: 12px;
  }
  .face {
    width: 36px;
    height: 36px;
    font-size: 11px;
  }
  .face + .face {
    margin-left: -8px;
  }
  .names {
    font-size: 13px;
  }
  .base {
    height: calc(var(--height) - 26px);
    border-radius: 14px 14px 5px 5px;
    align-items: end;
    padding-bottom: 7px;
  }
  .base strong.compact {
    font-size: clamp(15px, 4.6vw, 27px);
  }
  .position {
    font-size: 14px;
    opacity: 0.8;
    left: 9px;
    top: 8px;
    line-height: 1;
  }
  .line {
    grid-template-columns: 20px minmax(0, 1fr) auto;
    gap: 8px;
    padding: 10px 7px;
  }
  .extra,
  .desktop-score {
    display: none;
  }
  .members a {
    gap: 8px;
    font-size: 14px;
  }
  .duo .members {
    display: grid;
    grid-template-columns: minmax(0, 1fr);
    gap: 0;
  }
  .duo .members a {
    min-height: 40px;
  }
  .duo .members a > span:first-child {
    width: 30px;
    height: 30px;
    font-size: 10px;
  }
  .score {
    display: flex;
    align-items: center;
    gap: 3px;
    font-weight: 700;
    min-height: 44px;
  }
  .labels:not(.duo) > :last-child {
    padding-right: 19px;
  }
  small {
    display: block;
    font-weight: 450;
    letter-spacing: 0;
    font-size: 11px;
  }
  .details {
    display: grid;
    grid-template-rows: 0fr;
    transition: grid-template-rows 0.26s ease;
  }
  .details > div {
    overflow: hidden;
  }
  .details.expanded {
    grid-template-rows: 1fr;
  }
}
@media (prefers-reduced-motion: no-preference) {
  /* The podium builds from one baseline. Keep the labels and faces still. */
  .step {
    --delay: 0ms;
  }
  .step:nth-child(2) {
    --delay: 52ms;
  }
  .step:first-child {
    --delay: 104ms;
  }
  .board:not(.returned) .base {
    animation: build-step 460ms cubic-bezier(0.16, 0.76, 0.19, 1) var(--delay) backwards;
  }
  .board:not(.returned) .base strong {
    animation: score 420ms var(--ease-arrive) var(--delay) backwards;
  }
}
@keyframes build-step {
  from {
    clip-path: inset(84% 0 0 round 5px);
  }
  to {
    clip-path: inset(0 round 5px);
  }
}
@keyframes score {
  from {
    translate: 0 62%;
    opacity: 0;
  }
  40% {
    opacity: 1;
  }
}
@media (prefers-reduced-motion: reduce) {
  .board *,
  .switch:before {
    transition: none !important;
  }
}
</style>
