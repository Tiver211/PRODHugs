<script setup lang="ts">
import { ref, onMounted, onUnmounted, computed, watch } from 'vue'
import { Heart, Clock, Loader2, Hourglass, ChevronDown, MessageSquare } from 'lucide-vue-next'
import { toast } from 'vue-sonner'
import { useAuthStore } from '@/stores/auth'
import { useHugsStore, type CooldownInfo, type IntimacyInfo, type HugType } from '@/stores/hugs'
import { suggestVerb, hugTypeLabel, plural } from '@/lib/utils'
import { Button } from '@/components/ui/button'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import { Textarea } from '@/components/ui/textarea'
import SudokuModal from '@/components/SudokuModal.vue'
import CasinoModal from '@/components/CasinoModal.vue'

const props = defineProps<{
  userId: string
  username: string
  size?: 'default' | 'sm' | 'lg'
  tone?: 'quiet' | 'lilac'
  expand?: boolean
}>()

const emit = defineEmits<{
  hugged: []
}>()

const auth = useAuthStore()
const hugsStore = useHugsStore()
const loading = ref(false)
const cooldown = ref<CooldownInfo | null>(null)
const remaining = ref(0)
const captchaRemaining = ref(0)

const intimacy = ref<IntimacyInfo | null>(null)
let timer: ReturnType<typeof setInterval> | null = null
let disposed = false

// Comment dialog state
const showCommentDialog = ref(false)
const commentText = ref('')
const commentType = ref<HugType>('standard')
const pendingHugType = ref<string | undefined>(undefined)

// Captcha state
const showSudokuModal = ref(false)
const showCasinoModal = ref(false)
const cachedComment = ref<string | undefined>(undefined)

const totalRemaining = computed(() => Math.max(remaining.value, captchaRemaining.value))

const availableHugTypes = computed<HugType[]>(() => {
  if (!intimacy.value) return ['standard']
  return intimacy.value.available_hug_types
})
const otherTypes = computed(() => availableHugTypes.value.filter((type) => type !== 'standard'))

// Comment cost based on intimacy tier bonus coins + 1 base
const commentCost = computed(() => {
  const bonus = intimacy.value?.bonus_coins ?? 0
  return 1 + bonus
})

// Pending state computeds
const allSlotsFull = computed(() => hugsStore.outgoingHugs.length >= hugsStore.slotInfo.total_slots)
const isPendingWithThisUser = computed(() =>
  hugsStore.outgoingHugs.some((h) => h.receiver_id === props.userId),
)
const incoming = computed(() => hugsStore.inbox.find((h) => h.giver_id === props.userId))
const hasIncomingPending = computed(() => !!incoming.value)

const canManage = computed(
  () =>
    !loading.value &&
    totalRemaining.value <= 0 &&
    (isPendingWithThisUser.value || (allSlotsFull.value && !hasIncomingPending.value)),
)
const isDisabled = computed(
  () =>
    loading.value ||
    totalRemaining.value > 0 ||
    allSlotsFull.value ||
    hasIncomingPending.value ||
    isPendingWithThisUser.value,
)

const buttonVariant = computed(() => {
  if (
    totalRemaining.value > 0 ||
    allSlotsFull.value ||
    hasIncomingPending.value ||
    isPendingWithThisUser.value
  )
    return 'secondary'
  return 'yellow'
})

async function loadCooldown() {
  try {
    cooldown.value = await hugsStore.getCooldown(props.userId)
    if (disposed) return
    remaining.value = cooldown.value.remaining_seconds
    updateCaptchaRemaining()
    if (totalRemaining.value > 0) startTimer()
  } catch {
    // Ignore
  }
  try {
    intimacy.value = await hugsStore.getPairIntimacy(props.userId)
  } catch {
    // Ignore — defaults to standard only
  }
}

function updateCaptchaRemaining() {
  if (!auth.user?.captcha_cooldown_until) {
    captchaRemaining.value = 0
    return
  }
  const end = new Date(auth.user.captcha_cooldown_until).getTime()
  const now = Date.now()
  captchaRemaining.value = Math.max(0, Math.floor((end - now) / 1000))
}

function startTimer() {
  if (timer) clearInterval(timer)
  timer = setInterval(() => {
    if (remaining.value > 0) remaining.value--
    updateCaptchaRemaining()

    if (remaining.value <= 0 && captchaRemaining.value <= 0) {
      remaining.value = 0
      captchaRemaining.value = 0
      if (timer) clearInterval(timer)
    }
  }, 1000)
}

let suggesting = false

function openCommentDialog() {
  commentType.value = 'standard'
  commentText.value = ''
  showCommentDialog.value = true
}

async function suggest(hugType?: string, comment?: string, captchaToken?: string) {
  if (suggesting || isDisabled.value) return

  if (auth.user?.captcha_type !== 'none' && !captchaToken) {
    pendingHugType.value = hugType
    cachedComment.value = comment
    if (auth.user?.captcha_type === 'sudoku') {
      showSudokuModal.value = true
    } else if (auth.user?.captcha_type === 'casino') {
      showCasinoModal.value = true
    }
    return
  }

  suggesting = true
  loading.value = true
  showCommentDialog.value = false
  try {
    await hugsStore.suggestHug(props.userId, hugType, comment, captchaToken)
    toast.success(`Ты ${suggestVerb(auth.user?.gender)} обнимашку ${props.username}!`)
    emit('hugged')
  } catch (e: unknown) {
    const err = e as { response?: { data?: { message?: string; code?: string } } }
    if (err.response?.data?.code === 'CAPTCHA_REQUIRED') {
      pendingHugType.value = hugType
      cachedComment.value = comment
      if (auth.user?.captcha_type === 'sudoku') {
        showSudokuModal.value = true
      } else if (auth.user?.captcha_type === 'casino') {
        showCasinoModal.value = true
      }
      return
    }
    toast.error(err.response?.data?.message || `Не удалось предложить обнимашку ${props.username}`)
  } finally {
    loading.value = false
    suggesting = false
  }
}

function sendWithComment() {
  const comment = commentText.value.trim()
  if (comment) void suggest(commentType.value, comment)
}

function handleCaptchaSuccess(token: string) {
  suggest(pendingHugType.value, cachedComment.value, token)
}

async function handleCaptchaFailed() {
  // Cooldown is set by backend, we should refresh auth user
  await auth.fetchMe()
  updateCaptchaRemaining()
  startTimer()
}

function formatTime(seconds: number): string {
  const m = Math.floor(seconds / 60)
  const s = seconds % 60
  return `${m}:${s.toString().padStart(2, '0')}`
}

watch(
  () => auth.user?.captcha_cooldown_until,
  () => {
    updateCaptchaRemaining()
    if (captchaRemaining.value > 0) {
      startTimer()
    }
  },
)

onMounted(loadCooldown)
onUnmounted(() => {
  disposed = true
  if (timer) clearInterval(timer)
})

watch(
  () => hugsStore.cooldownRefreshes[props.userId],
  (newVal, oldVal) => {
    if (newVal && newVal !== oldVal) {
      loadCooldown()
    }
  },
)
</script>

<template>
  <div class="hug-control relative inline-flex" :class="[tone, { expand }]">
    <Button
      v-if="incoming && !loading"
      as-child
      :size="size ?? 'default'"
      variant="secondary"
      class="min-h-10 rounded-xl text-primary"
      :class="{ 'w-full': expand }"
    >
      <RouterLink :to="'/dashboard#invite-' + incoming.id">Ответить</RouterLink>
    </Button>
    <Button
      v-else-if="isDisabled"
      :disabled="!canManage"
      :aria-haspopup="canManage ? 'dialog' : undefined"
      @click="hugsStore.outgoingOpen = true"
      :size="size ?? 'default'"
      :variant="buttonVariant"
      class="status min-h-10 rounded-xl"
    >
      <Loader2 v-if="loading" class="size-4 animate-spin" />
      <Clock v-else-if="totalRemaining > 0" class="size-4" />
      <Hourglass v-else-if="allSlotsFull || hasIncomingPending" class="size-4" />
      <Heart v-else class="size-4" />
      <span v-if="totalRemaining > 0">{{ formatTime(totalRemaining) }}</span>
      <span v-else-if="isPendingWithThisUser">Отправлено</span>
      <span v-else-if="allSlotsFull">Нет мест</span>
      <span v-else>Обняться</span>
    </Button>

    <!-- Active state: split button — main sends standard, dropdown has types + comment -->
    <div v-else class="inline-flex w-full">
      <Button
        @click="suggest()"
        :size="size ?? 'default'"
        :variant="buttonVariant"
        class="send min-h-10 rounded-l-xl rounded-r-none"
        :aria-label="`Обняться с ${username}`"
      >
        <Heart class="size-4" />
        <span>Обняться</span>
      </Button>
      <Button
        v-if="intimacy && !otherTypes.length"
        :size="size ?? 'default'"
        :variant="buttonVariant"
        class="options rounded-l-none rounded-r-xl border-l border-background/20 min-h-10 min-w-10 px-1.5"
        aria-label="Добавить комментарий"
        @click="openCommentDialog"
        ><MessageSquare class="size-4"
      /></Button>
      <DropdownMenu v-else>
        <DropdownMenuTrigger as-child>
          <Button
            :size="size ?? 'default'"
            :variant="buttonVariant"
            aria-label="Выбрать вид объятия или добавить комментарий"
            class="options rounded-l-none rounded-r-xl border-l border-background/20 min-h-10 min-w-10 px-1.5"
          >
            <ChevronDown class="size-3.5" />
          </Button>
        </DropdownMenuTrigger>
        <DropdownMenuContent align="end" class="w-56">
          <DropdownMenuItem
            v-for="type in otherTypes"
            :key="type"
            class="min-h-11"
            @select="suggest(type)"
          >
            {{ hugTypeLabel(type) }}
          </DropdownMenuItem>
          <DropdownMenuSeparator v-if="otherTypes.length" />
          <DropdownMenuItem class="min-h-11" @select="openCommentDialog">
            <MessageSquare class="size-4" />
            С комментарием
          </DropdownMenuItem>
        </DropdownMenuContent>
      </DropdownMenu>
    </div>

    <!-- Comment dialog -->
    <Dialog v-model:open="showCommentDialog">
      <DialogContent class="sm:max-w-md">
        <DialogHeader>
          <DialogTitle>Объятие с комментарием</DialogTitle>
          <DialogDescription>
            Текст увидите только вы вдвоём. Стоимость комментария при принятии приглашения составит
            {{ plural(commentCost, 'обниманя', 'обнимани', 'обнимань') }}.
          </DialogDescription>
        </DialogHeader>
        <fieldset v-if="otherTypes.length" class="min-w-0">
          <legend class="mb-2 font-medium">Вид объятия</legend>
          <div class="flex flex-wrap gap-2">
            <label v-for="type in availableHugTypes" :key="type" class="cursor-pointer">
              <input
                v-model="commentType"
                type="radio"
                name="comment-hug-type"
                :value="type"
                class="peer sr-only"
              />
              <span
                class="inline-flex min-h-10 items-center rounded-xl border border-input px-3 text-sm transition-colors peer-checked:bg-primary peer-checked:text-primary-foreground peer-checked:border-primary peer-focus-visible:outline-2 peer-focus-visible:outline-offset-2 peer-focus-visible:outline-ring"
                >{{ hugTypeLabel(type) }}</span
              >
            </label>
          </div>
        </fieldset>
        <label class="grid gap-2">
          <span class="flex items-center justify-between font-medium"
            >Комментарий
            <span class="text-xs text-muted-foreground tabular-nums"
              >{{ commentText.length }}/140</span
            ></span
          >
          <Textarea
            v-model="commentText"
            placeholder="Напиши что-нибудь приятное..."
            :maxlength="140"
            class="resize-none"
            rows="3"
          />
        </label>
        <DialogFooter>
          <Button
            variant="yellow"
            class="w-full rounded-xl min-h-11"
            :disabled="!commentText.trim() || isDisabled"
            @click="sendWithComment"
          >
            <MessageSquare class="size-4" />
            Отправить
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>

    <SudokuModal
      v-model:open="showSudokuModal"
      :target-id="props.userId"
      @success="handleCaptchaSuccess"
      @failed="handleCaptchaFailed"
    />

    <CasinoModal
      v-model:open="showCasinoModal"
      @success="handleCaptchaSuccess"
      @failed="handleCaptchaFailed"
    />
  </div>
</template>

<style scoped>
.hug-control.expand,
.expand .status {
  width: 100%;
}
.hug-control .status:enabled {
  color: var(--lilac);
}
.hug-control .status:enabled:hover {
  background: var(--secondary);
  color: var(--foreground);
}
.expand .send {
  flex: 1;
}
.expand .options {
  min-width: 44px;
}
.hug-control .status {
  opacity: 1;
  color: var(--muted-foreground);
}
.quiet .status {
  background: transparent;
  padding-inline: 4px;
}
.quiet .send,
.quiet .options {
  background: var(--secondary);
  color: var(--acid);
}
.lilac .send,
.lilac .options {
  background: var(--lilac);
  color: var(--background);
}
.quiet .send:hover,
.quiet .options:hover,
.lilac .send:hover,
.lilac .options:hover {
  background: var(--acid);
  color: var(--background);
}
@media (max-width: 355px) {
  .quiet .send :deep(svg) {
    display: none;
  }
  .quiet .status {
    font-size: 12px;
  }
}

@media (prefers-reduced-motion: no-preference) {
  .options :deep(svg) {
    transition: rotate 250ms var(--ease-arrive);
  }
  .options[aria-expanded='true'] :deep(svg) {
    rotate: 180deg;
  }
  .send :deep(svg) {
    transition:
      scale 320ms var(--ease-settle),
      fill 180ms;
    fill: transparent;
  }
  .status :deep(.lucide-hourglass) {
    animation: turn 440ms var(--ease-settle);
  }
}
@media (hover: hover) and (prefers-reduced-motion: no-preference) {
  .send:hover :deep(svg) {
    scale: 1.19;
    fill: currentColor;
  }
}
@keyframes turn {
  from {
    rotate: -80deg;
    opacity: 0;
  }
}
</style>
