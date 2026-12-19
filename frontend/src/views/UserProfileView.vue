<script setup lang="ts">
import { ref, onMounted, computed, watch } from 'vue'
import { useRoute, useRouter, RouterLink } from 'vue-router'
import {
  Coins,
  Clock,
  ArrowRight,
  MoreHorizontal,
  Ban,
  ShieldCheck,
  Flame,
  StickyNote,
  ChevronDown,
  Trash2,
} from 'lucide-vue-next'
import { toast } from 'vue-sonner'
import {
  useHugsStore,
  type UserProfile,
  type CooldownInfo,
  type PairStreakResponse,
  type TopStreakEntry,
} from '@/stores/hugs'
import { type UserNoteDTO } from '@/api/client'
import { useAuthStore } from '@/stores/auth'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import { Button } from '@/components/ui/button'
import { Avatar, AvatarFallback } from '@/components/ui/avatar'
import { Skeleton } from '@/components/ui/skeleton'
import { Textarea } from '@/components/ui/textarea'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import HugButton from '@/components/HugButton.vue'
import PersonAvatar from '@/components/PersonAvatar.vue'
import LottiPair from '@/components/LottiPair.vue'
import UserTag from '@/components/UserTag.vue'
import StreakCalendar from '@/components/StreakCalendar.vue'
import StreakBadge from '@/components/StreakBadge.vue'
import { plural } from '@/lib/utils'

const route = useRoute()
const router = useRouter()
const auth = useAuthStore()
const hugsStore = useHugsStore()

const profile = ref<UserProfile | null>(null)
const cooldown = ref<CooldownInfo | null>(null)
const pairStreak = ref<PairStreakResponse | null>(null)
const topStreaks = ref<TopStreakEntry[]>([])
const loading = ref(true)
const upgrading = ref(false)
const error = ref('')

// The route can be either /user/@:username (canonical) or /user/:id (legacy
// UUID lookup that redirects to the canonical URL once the profile loads).
const routeKey = computed(() => {
  const username = route.params.username as string | undefined
  if (username) return `@${username}`
  return (route.params.id as string) ?? ''
})

// Numeric/UUID id is only known after the profile loads (when navigating by
// username) — most code paths only need the loaded profile's id.
const userId = computed(() => profile.value?.id ?? (route.params.id as string) ?? '')
const isMe = computed(() => !!auth.user && !!profile.value && auth.user.id === profile.value.id)
const isBlocked = computed(() => profile.value?.is_blocked === true)
const blocking = ref(false)

// ── Private note state ──
// Single 256-char note authored by the viewer about this profile. Visible only
// to the author. Self-notes are allowed with an "о самом себе" easter-egg
// label per product spec.
const MAX_NOTE_LEN = 256
const note = ref<UserNoteDTO | null>(null)
const noteEditorOpen = ref(false)
const noteEditorContent = ref('')
const noteEditorSaving = ref(false)
const noteDeleteConfirmOpen = ref(false)
const noteDeleting = ref(false)

// Count Unicode code points (not UTF-16 code units) so emoji and other
// supplementary-plane chars match the backend's utf8.RuneCountInString /
// Postgres char_length validation. "AB" → 2 ; "🙂" → 1 (string.length === 2).
function codePointLength(s: string): number {
  return [...s].length
}

const noteEditorLength = computed(() => codePointLength(noteEditorContent.value))
const noteRemainingChars = computed(() => MAX_NOTE_LEN - noteEditorLength.value)
const noteEditorCanSave = computed(() => {
  const trimmed = noteEditorContent.value.trim()
  const len = codePointLength(trimmed)
  return len > 0 && len <= MAX_NOTE_LEN && !noteEditorSaving.value
})

// Enforce the limit in input ourselves: the native maxlength attribute counts
// UTF-16 code units, which would block emoji that fit in the backend's
// code-point budget. Replace `noteEditorContent` with a code-point-truncated
// version whenever the user pushes past MAX_NOTE_LEN.
function onNoteEditorInput() {
  if (noteEditorLength.value <= MAX_NOTE_LEN) return
  noteEditorContent.value = [...noteEditorContent.value].slice(0, MAX_NOTE_LEN).join('')
}

function openNoteEditor() {
  noteEditorContent.value = note.value?.content ?? ''
  noteEditorOpen.value = true
}

async function saveNote() {
  if (!noteEditorCanSave.value || !profile.value) return
  noteEditorSaving.value = true
  try {
    const key = routeKey.value
    const saved = await hugsStore.upsertNote(key, noteEditorContent.value.trim())
    if (key !== routeKey.value) return
    note.value = saved
    noteEditorOpen.value = false
    toast.success('Заметка сохранена')
  } catch (e: unknown) {
    const err = e as { response?: { data?: { message?: string } } }
    toast.error(err.response?.data?.message || 'Не удалось сохранить заметку')
  } finally {
    noteEditorSaving.value = false
  }
}

async function deleteNote() {
  if (noteDeleting.value || !profile.value) return
  noteDeleting.value = true
  try {
    const key = routeKey.value
    await hugsStore.deleteNote(key)
    if (key !== routeKey.value) return
    note.value = null
    noteDeleteConfirmOpen.value = false
    toast.success('Заметка удалена')
  } catch (e: unknown) {
    const err = e as { response?: { data?: { message?: string } } }
    toast.error(err.response?.data?.message || 'Не удалось удалить заметку')
  } finally {
    noteDeleting.value = false
  }
}

// Compute whether the viewer is user_a in the canonical pair (a < b by UUID string)
const viewerIsA = computed(() => {
  if (!auth.user?.id) return true
  return auth.user.id < userId.value
})

async function load() {
  const key = routeKey.value
  loading.value = true
  error.value = ''
  profile.value = null
  cooldown.value = null
  noteEditorOpen.value = false
  noteDeleteConfirmOpen.value = false
  pairStreak.value = null
  topStreaks.value = []
  note.value = null
  try {
    // v2 profile endpoint accepts UUID or username — pass routeKey as-is.
    const loaded = await hugsStore.getUserProfile(key)
    if (key !== routeKey.value) return
    profile.value = loaded

    // If the user navigated by UUID, swap the URL to the canonical
    // /user/@username form so links can be shared and the back-stack stays
    // clean. router.replace preserves the entry instead of pushing a new one.
    if (!route.params.username && loaded.username) {
      await router.replace({
        name: 'user-profile-by-username',
        params: { username: loaded.username },
      })
      return
    }

    // Load the private note alongside streaks and cooldown, without retaining it across visits.
    const noteRequest = hugsStore.getNote(key).catch(() => null)
    const meId = auth.user?.id
    const viewingSelf = meId === loaded.id
    if (!viewingSelf && !loaded.is_blocked) {
      const [cd, streak] = await Promise.all([
        hugsStore.getCooldown(loaded.id).catch(() => null),
        hugsStore.getPairStreak(loaded.id).catch(() => null),
      ])
      if (key !== routeKey.value) return
      cooldown.value = cd
      pairStreak.value = streak
    }
    if (viewingSelf) {
      const streaks = await hugsStore.getTopStreaks().catch(() => [])
      if (key !== routeKey.value) return
      topStreaks.value = streaks
    }
    const saved = await noteRequest
    if (key === routeKey.value) note.value = saved
  } catch {
    if (key === routeKey.value) error.value = 'Не удалось загрузить профиль'
  } finally {
    if (key === routeKey.value) loading.value = false
  }
}

async function toggleBlock() {
  if (blocking.value || !profile.value) return
  const key = routeKey.value
  blocking.value = true
  try {
    if (isBlocked.value) {
      await hugsStore.unblockUser(userId.value)
      if (key !== routeKey.value) return
      toast.success('Пользователь разблокирован')
      // Reload the pair details after unblocking
      await load()
    } else {
      await hugsStore.blockUser(userId.value)
      if (key !== routeKey.value) return
      profile.value = { ...profile.value, is_blocked: true }
      cooldown.value = null
      toast.success('Пользователь заблокирован')
    }
  } catch (e: unknown) {
    const err = e as { response?: { data?: { message?: string } } }
    toast.error(err.response?.data?.message || 'Ошибка')
  } finally {
    blocking.value = false
  }
}

// Only the base duration has a five-minute floor. Intimacy applies afterwards.
function effective(base: number, discount: number) {
  return base - Math.floor((base * discount) / 100)
}
const nextDuration = computed(() =>
  cooldown.value
    ? effective(
        Math.max(300, cooldown.value.cooldown_seconds - 600),
        cooldown.value.intimacy_reduction_pct,
      )
    : 0,
)
function duration(seconds: number) {
  const remainder = seconds % 60
  return Math.floor(seconds / 60) + ' мин' + (remainder ? ' ' + remainder + ' с' : '')
}
async function upgrade() {
  const current = cooldown.value
  if (!current || current.cooldown_seconds <= 300 || upgrading.value) return
  upgrading.value = true
  try {
    const id = userId.value
    const updated = await hugsStore.upgradeCooldown(id)
    if (id !== userId.value) return
    // The upgrade response only includes the base duration.
    cooldown.value = {
      ...current,
      ...updated,
      intimacy_reduction_pct: current.intimacy_reduction_pct,
      effective_cooldown_seconds: effective(
        updated.cooldown_seconds,
        current.intimacy_reduction_pct,
      ),
    }
    hugsStore.triggerCooldownRefresh(id)
    toast.success('Пауза сокращена для вас обоих')
  } catch (e: unknown) {
    const err = e as { response?: { data?: { message?: string } } }
    toast.error(err.response?.data?.message || 'Недостаточно обнимань')
  } finally {
    upgrading.value = false
  }
}

async function onHugged() {
  // Suggesting a hug doesn't change stats — just refresh cooldown state
  if (!isMe.value) {
    try {
      const id = userId.value
      const updated = await hugsStore.getCooldown(id)
      if (id === userId.value) cooldown.value = updated
    } catch {
      // Ignore
    }
  }
}

onMounted(load)

// Re-fetch when navigating between user profiles (component is reused by Vue
// Router). Watch the routeKey so both @username and UUID transitions trigger
// a reload.
watch(routeKey, (next, prev) => {
  if (next && next !== prev) load()
})
</script>

<template>
  <div class="content-page profile-page">
    <div v-if="loading" class="space-y-4">
      <Skeleton class="h-40 w-full rounded-lg sm:h-32" />
      <div class="grid grid-cols-3 gap-2 sm:gap-4">
        <Skeleton class="h-16 rounded-lg sm:h-20" />
        <Skeleton class="h-16 rounded-lg sm:h-20" />
        <Skeleton class="h-16 rounded-lg sm:h-20" />
      </div>
    </div>

    <div v-else-if="error" class="blank">
      {{ error }}
      <button class="block mx-auto mt-3 text-primary" @click="load">Попробовать снова</button>
    </div>

    <template v-else-if="profile">
      <section class="identity">
        <PersonAvatar :user="profile" class="size-16 text-xl sm:size-20 sm:text-2xl" />
        <div class="min-w-0 wrap-anywhere">
          <h1 class="text-3xl font-bold tracking-tight sm:text-4xl">
            {{ profile.display_name || profile.username }}
          </h1>
          <div
            class="flex flex-wrap gap-x-2 gap-y-1 items-center text-sm text-muted-foreground mt-1"
          >
            <span v-if="profile.display_name">@{{ profile.username }}</span>
            <span class="text-primary">{{ profile.rank }}</span>
            <UserTag :tag="profile.tag" size="md" />
            <span v-if="profile.special_tag">{{ profile.special_tag }}</span>
            <span v-else-if="profile.role === 'admin'">Администратор</span>
          </div>
        </div>
        <DropdownMenu v-if="!isMe">
          <DropdownMenuTrigger as-child>
            <Button variant="ghost" size="icon" class="size-11" aria-label="Действия с профилем">
              <MoreHorizontal class="size-4" />
            </Button>
          </DropdownMenuTrigger>
          <DropdownMenuContent align="end" class="w-48">
            <DropdownMenuItem @click="toggleBlock" :disabled="blocking">
              <template v-if="isBlocked">
                <ShieldCheck class="size-4" />
                Разблокировать
              </template>
              <template v-else>
                <Ban class="size-4" />
                Заблокировать
              </template>
            </DropdownMenuItem>
          </DropdownMenuContent>
        </DropdownMenu>
      </section>
      <div class="profile-actions" :class="{ single: isMe || isBlocked }">
        <HugButton
          v-if="!isMe && !isBlocked"
          :key="userId"
          :user-id="userId"
          :username="profile.display_name || profile.username"
          :initial-cooldown="cooldown"
          :initial-intimacy="profile.intimacy"
          size="lg"
          expand
          @hugged="onHugged"
        />
        <Button variant="secondary" class="h-11 rounded-xl" @click="openNoteEditor">
          <StickyNote />{{ note ? 'Править' : 'Заметка' }}
        </Button>
      </div>
      <section v-if="!isMe && !isBlocked && cooldown" class="pause">
        <div>
          <h2 class="flex items-center gap-2 font-semibold">
            <Clock :size="17" class="text-muted-foreground" />Пауза между объятиями
          </h2>
          <div class="mt-1 flex items-center gap-2 text-sm tabular-nums">
            <span>{{ duration(cooldown.effective_cooldown_seconds) }}</span>
            <template v-if="cooldown.cooldown_seconds > 300"
              ><ArrowRight :size="15" class="text-muted-foreground" /><span class="text-primary"
                >{{ duration(nextDuration) }} после улучшения</span
              ></template
            >
            <span v-else class="text-muted-foreground">Минимум</span>
          </div>
          <p v-if="cooldown.intimacy_reduction_pct" class="mt-1 text-xs text-muted-foreground">
            Уже учтена близость −{{ cooldown.intimacy_reduction_pct }}%
          </p>
        </div>
        <Button
          v-if="cooldown.cooldown_seconds > 300"
          @click="upgrade"
          :disabled="upgrading || (hugsStore.balance?.amount ?? 5) < 5"
          variant="secondary"
          class="min-h-11 rounded-xl"
        >
          {{ upgrading ? 'Улучшаем…' : 'Сократить за' }}
          <span v-if="!upgrading" class="flex items-center gap-1 text-primary">5 <Coins /></span>
        </Button>
        <p
          v-if="cooldown.cooldown_seconds > 300 && (hugsStore.balance?.amount ?? 5) < 5"
          class="text-sm text-muted-foreground"
        >
          Нужно 5 обнимань
        </p>
      </section>
      <section v-if="note" class="note bg-card">
        <div class="flex items-center justify-between text-sm text-muted-foreground">
          <h2>Заметка видна только тебе</h2>
          <Button
            variant="ghost"
            size="icon"
            aria-label="Удалить заметку"
            @click="noteDeleteConfirmOpen = true"
            ><Trash2
          /></Button>
        </div>
        <p class="whitespace-pre-wrap wrap-anywhere">{{ note.content }}</p>
      </section>
      <section class="pairing" v-if="!isMe && !isBlocked && profile.mutual_total != null">
        <LottiPair class="art" />
        <template v-if="profile.mutual_total">
          <h2>Вы обнялись</h2>
          <strong :class="{ long: profile.mutual_total >= 1000 }">{{
            plural(profile.mutual_total, 'раз', 'раза', 'раз')
          }}</strong>
          <p v-if="profile.mutual_received != null && profile.mutual_given != null">
            От тебя {{ profile.mutual_received }} · Тебе {{ profile.mutual_given }}
          </p>
        </template>
        <h2 v-else class="text-xl">Вы ещё не обнимались</h2>
      </section>
      <section v-if="!isMe && !isBlocked && profile.intimacy" class="space-y-2">
        <div class="flex flex-wrap items-center justify-between gap-2">
          <h2 class="font-semibold text-lg">Близость</h2>
          <span class="text-primary">{{ profile.intimacy.tier_name }}</span>
        </div>
        <div class="flex flex-wrap gap-1 justify-between text-sm text-muted-foreground">
          <span>Уровень {{ profile.intimacy.tier }}</span>
          <span v-if="profile.intimacy.next_tier_at"
            >{{ profile.intimacy.raw_score }} из
            {{ plural(profile.intimacy.next_tier_at, 'очка', 'очков', 'очков') }}</span
          >
          <span v-else>Максимальный уровень</span>
        </div>
        <progress
          v-if="profile.intimacy.next_tier_at"
          aria-label="Близость до следующего уровня"
          :value="profile.intimacy.raw_score"
          :max="profile.intimacy.next_tier_at"
        />
        <p
          v-if="profile.intimacy.cooldown_reduction_pct || profile.intimacy.bonus_coins"
          class="text-sm text-muted-foreground"
        >
          <template v-if="profile.intimacy.cooldown_reduction_pct"
            >Пауза короче на {{ profile.intimacy.cooldown_reduction_pct }}%.
          </template>
          <template v-if="profile.intimacy.bonus_coins"
            >За объятие ещё
            {{
              plural(profile.intimacy.bonus_coins, 'обниманя', 'обнимани', 'обнимань')
            }}.</template
          >
        </p>
      </section>
      <details :open="isMe" class="all-stats">
        <summary>
          Все объятия <b>{{ profile.total_hugs }}</b><ChevronDown :size="18" />
        </summary>
        <dl class="flex flex-wrap gap-5 pt-2 pb-4">
          <div>
            <dt>Отправлено</dt>
            <dd>{{ profile.hugs_given }}</dd>
          </div>
          <div>
            <dt>Принято</dt>
            <dd>{{ profile.hugs_received }}</dd>
          </div>
        </dl>
      </details>

      <!-- Pair streak section (viewing another user) -->
      <Card v-if="!isMe && !isBlocked && pairStreak">
        <CardHeader>
          <CardTitle class="flex items-center gap-2 text-base">
            <Flame class="size-4" />
            Серия обнимашек
          </CardTitle>
          <CardDescription>
            Обнимайте друг друга каждый день, чтобы продлить серию
          </CardDescription>
        </CardHeader>
        <CardContent>
          <StreakCalendar
            :streak="pairStreak.streak"
            :calendar="pairStreak.calendar"
            :viewer-is-a="viewerIsA"
          />
        </CardContent>
      </Card>

      <!-- Top streaks section (viewing own profile) -->
      <Card v-if="isMe && topStreaks.length > 0">
        <CardHeader>
          <CardTitle class="flex items-center gap-2 text-base">
            <Flame class="size-4" />
            Активные серии
          </CardTitle>
          <CardDescription>С кем ты обнимаешься каждый день</CardDescription>
        </CardHeader>
        <CardContent class="space-y-3">
          <RouterLink
            v-for="entry in topStreaks"
            :key="entry.user_id"
            :to="'/user/' + entry.user_id"
            class="flex items-center gap-3 rounded-lg border p-3 transition-colors hover:bg-muted/50"
          >
            <Avatar class="size-8">
              <AvatarFallback class="text-xs">
                {{ (entry.display_name || entry.username).slice(0, 2).toUpperCase() }}
              </AvatarFallback>
            </Avatar>
            <div class="flex-1 min-w-0">
              <p class="truncate text-sm font-medium">
                {{ entry.display_name || entry.username }}
              </p>
              <p class="text-xs text-muted-foreground">@{{ entry.username }}</p>
            </div>
            <div class="flex items-center gap-2">
              <StreakBadge
                v-if="entry.tier_key"
                :tier-key="entry.tier_key"
                :tier-name="entry.tier_name"
                :streak-days="entry.current_streak"
              />
              <span v-else class="text-sm font-semibold tabular-nums">{{
                plural(entry.current_streak, 'день', 'дня', 'дней')
              }}</span>
            </div>
          </RouterLink>
        </CardContent>
      </Card>

      <!-- Blocked notice -->
      <div
        v-if="isBlocked"
        class="rounded-lg border border-destructive/30 bg-destructive/5 px-4 py-3 text-center text-sm text-muted-foreground"
      >
        Пользователь заблокирован
      </div>
    </template>

    <!-- Note editor (add or edit). Dialog lives outside the v-if so it can
         animate out cleanly when closed. -->
    <Dialog v-model:open="noteEditorOpen">
      <DialogContent class="sm:max-w-md">
        <DialogHeader>
          <DialogTitle>{{ note ? 'Изменить заметку' : 'Новая заметка' }}</DialogTitle>
          <DialogDescription>
            Заметку видишь только ты. До {{ MAX_NOTE_LEN }} символов.
          </DialogDescription>
        </DialogHeader>
        <Textarea
          v-model="noteEditorContent"
          @input="onNoteEditorInput"
          rows="4"
          aria-label="Текст заметки"
          placeholder="Что хочешь запомнить?"
        />
        <div class="flex items-center justify-between text-xs text-muted-foreground">
          <span>Осталось {{ plural(noteRemainingChars, 'символ', 'символа', 'символов') }}</span>
        </div>
        <DialogFooter class="gap-2 sm:gap-3">
          <Button variant="outline" @click="noteEditorOpen = false" :disabled="noteEditorSaving">
            Отмена
          </Button>
          <Button variant="yellow" :disabled="!noteEditorCanSave" @click="saveNote">
            {{ noteEditorSaving ? 'Сохранение...' : 'Сохранить' }}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>

    <!-- Delete confirmation -->
    <Dialog v-model:open="noteDeleteConfirmOpen">
      <DialogContent class="sm:max-w-sm">
        <DialogHeader>
          <DialogTitle>Удалить заметку?</DialogTitle>
          <DialogDescription> Заметку нельзя будет восстановить. </DialogDescription>
        </DialogHeader>
        <DialogFooter class="gap-2 sm:gap-3">
          <Button variant="outline" @click="noteDeleteConfirmOpen = false" :disabled="noteDeleting">
            Отмена
          </Button>
          <Button variant="destructive" @click="deleteNote" :disabled="noteDeleting">
            {{ noteDeleting ? 'Удаление...' : 'Удалить' }}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  </div>
</template>

<style scoped>
.profile-page {
  max-width: 740px;
  display: flex;
  flex-direction: column;
  gap: var(--panel-gap);
}
.note,
.profile-page > :deep([data-slot='card']) {
  border-radius: 18px;
  padding: var(--panel-inset);
  gap: var(--panel-content-gap);
}
.profile-page > :deep([data-slot='card'] > [data-slot='card-header']),
.profile-page > :deep([data-slot='card'] > [data-slot='card-content']) {
  padding-inline: 0;
}
.note > div {
  margin-block: -8px 4px;
  margin-right: -8px;
}
.identity {
  display: grid;
  grid-template-columns: auto minmax(0, 1fr) auto;
  align-items: center;
  gap: 14px;
}
.profile-actions {
  display: grid;
  grid-template-columns: 1.55fr 1fr;
  gap: 12px;
}
.pause {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  flex-wrap: wrap;
  border-block: 1px solid var(--border);
  padding-block: 16px;
}
@media (max-width: 540px) {
  .pause button {
    width: 100%;
  }
}
.profile-actions.single {
  grid-template-columns: auto;
  justify-content: start;
}
.pairing {
  position: relative;
  overflow: hidden;
  padding: var(--panel-inset);
  isolation: isolate;
  background: var(--lilac);
  color: #191623;
  border-radius: 18px;
  container-type: inline-size;
  display: grid;
  align-content: center;
  min-height: clamp(128px, 28vw, 184px);
}
.pairing h2 {
  font-weight: 620;
  max-width: 58%;
}
.pairing strong {
  display: block;
  font-size: clamp(34px, 14cqw, 70px);
  letter-spacing: -0.05em;
  line-height: 1.1;
  margin: 4px 0 18px;
  font-weight: 780;
  max-width: 60%;
  overflow-wrap: anywhere;
}
.pairing strong.long {
  font-size: min(10cqw, 56px);
}
.pairing p {
  font-size: 14px;
  max-width: 61%;
}
.art {
  position: absolute;
  display: flex;
  right: 2%;
  top: 50%;
  transform: translateY(-50%);
  width: 38%;
  max-width: 204px;
  z-index: -1;
}
progress {
  display: block;
  width: 100%;
  height: 6px;
  appearance: none;
  border: 0;
  border-radius: 4px;
  overflow: hidden;
  background: var(--border);
}
progress::-webkit-progress-bar {
  background: var(--border);
}
progress::-webkit-progress-value {
  background: var(--acid);
}
progress::-moz-progress-bar {
  background: var(--acid);
}
.all-stats {
  border-block: 1px solid var(--border);
}
summary {
  display: flex;
  align-items: center;
  gap: 10px;
  padding-block: 16px;
  cursor: pointer;
}
summary:focus-visible {
  outline: 2px solid var(--ring);
}
summary::-webkit-details-marker {
  display: none;
}
summary b {
  margin-left: auto;
}
details[open] summary svg {
  transform: rotate(180deg);
}
dt {
  font-size: 14px;
  color: var(--muted-foreground);
}
dd {
  font-size: 22px;
  font-weight: 600;
}
@media (max-width: 370px) {
  .profile-actions {
    grid-template-columns: minmax(0, 1fr);
    gap: 8px;
  }
  .identity {
    gap: 9px;
  }
  .pairing p {
    font-size: 13px;
  }
}

.art {
  color: #302647;
}
@media (prefers-reduced-motion: no-preference) {
  .pairing strong {
    animation: ink 460ms var(--ease-arrive) 140ms backwards;
  }
}
@keyframes ink {
  from {
    clip-path: inset(0 100% 0 0);
  }
}
</style>
