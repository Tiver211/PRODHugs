<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { useTicker } from '@/composables/useTicker'
import { toast } from 'vue-sonner'
import { ShieldX, Send } from 'lucide-vue-next'
import { useAuthStore, type Gender } from '@/stores/auth'
import { useHugsStore, type BlockedUser } from '@/stores/hugs'
import { authApi, usersApi } from '@/api/client'
import { plural } from '@/lib/utils'
import { profileLink } from '@/lib/profileLink'
import { validateChangePasswordForm, parseBackendError, type FieldError } from '@/lib/validation'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Separator } from '@/components/ui/separator'
import { Avatar, AvatarFallback } from '@/components/ui/avatar'
import PasswordRequirements from '@/components/PasswordRequirements.vue'
import { RadioGroup, RadioGroupItem } from '@/components/ui/radio-group'

const open = defineModel<boolean>('open', { required: true })

const auth = useAuthStore()
const hugsStore = useHugsStore()

// ── Display name + Gender + Tag ──
const displayName = ref(auth.user?.display_name ?? '')
const gender = ref<Gender | ''>((auth.user?.gender as Gender) ?? '')
const tag = ref(auth.user?.tag ?? '')
const savingProfile = ref(false)

// ── Telegram ──
const telegramLinked = ref(auth.user?.telegram_id != null)
const telegramLoading = ref(false)
const telegramPolling = ref(false)
const telegramError = ref('')
let pollTimer: ReturnType<typeof setInterval> | null = null

// ── Blocked users ──
const blockedUsers = ref<BlockedUser[]>([])
const loadingBlocked = ref(false)
const unblockingId = ref<string | null>(null)

async function fetchBlocked() {
  loadingBlocked.value = true
  try {
    blockedUsers.value = await hugsStore.getBlockedUsers()
  } catch {
    // Ignore
  } finally {
    loadingBlocked.value = false
  }
}

async function unblock(userId: string) {
  if (unblockingId.value) return
  unblockingId.value = userId
  try {
    await hugsStore.unblockUser(userId)
    blockedUsers.value = blockedUsers.value.filter((u) => u.id !== userId)
    toast.success('Пользователь разблокирован')
  } catch {
    toast.error('Не удалось разблокировать')
  } finally {
    unblockingId.value = null
  }
}

async function saveProfile() {
  savingProfile.value = true
  try {
    const trimmed = displayName.value.trim()
    const trimmedTag = tag.value.trim()
    const payload: { gender?: string; display_name?: string | null; tag?: string | null } = {}
    if (gender.value) payload.gender = gender.value
    payload.display_name = trimmed || null
    payload.tag = trimmedTag || null
    const res = await usersApi.updateSettings(payload)
    auth.user = res.data
    localStorage.setItem('user', JSON.stringify(res.data))
    toast.success('Настройки сохранены')
  } catch (e) {
    const parsed = parseBackendError(e)
    toast.error(parsed.generalError ?? 'Ошибка сохранения')
  } finally {
    savingProfile.value = false
  }
}

function stopPolling() {
  if (pollTimer) {
    clearInterval(pollTimer)
    pollTimer = null
  }
  telegramPolling.value = false
}

function cancelLink() {
  stopPolling()
  telegramError.value = ''
}

async function linkTelegram() {
  telegramError.value = ''
  telegramLoading.value = true
  try {
    const res = await usersApi.createTelegramLinkToken()
    window.open(res.data.bot_url, '_blank')
    // Start polling for link confirmation
    telegramPolling.value = true
    telegramLoading.value = false
    let attempts = 0
    pollTimer = setInterval(async () => {
      attempts++
      if (attempts > 60) {
        stopPolling()
        telegramError.value = 'Время ожидания истекло. Попробуйте снова.'
        return
      }
      try {
        const me = await authApi.me()
        if (me.data.telegram_id != null) {
          auth.user = me.data
          localStorage.setItem('user', JSON.stringify(me.data))
          telegramLinked.value = true
          stopPolling()
          toast.success('Telegram привязан')
        }
      } catch {
        // ignore polling errors
      }
    }, 2000)
  } catch (e) {
    const parsed = parseBackendError(e)
    telegramError.value = parsed.generalError ?? 'Ошибка'
    telegramLoading.value = false
  }
}

async function unlinkTelegram() {
  telegramError.value = ''
  telegramLoading.value = true
  try {
    const res = await usersApi.unlinkTelegram()
    auth.user = res.data
    localStorage.setItem('user', JSON.stringify(res.data))
    telegramLinked.value = false
    useCode.value = false
    resetPasswordForm()
    toast.success('Telegram отвязан')
  } catch (e) {
    const parsed = parseBackendError(e)
    telegramError.value = parsed.generalError ?? 'Ошибка'
  } finally {
    telegramLoading.value = false
  }
}

onUnmounted(() => stopPolling())

// ── Password ──
const { now } = useTicker()
const demo = import.meta.env.MODE === 'recap-demo'
const useCode = ref(false)
const sending = ref(false)
const sent = ref(false)
const resendAt = ref(0)
const seconds = computed(() =>
  Math.min(60, Math.max(0, Math.ceil((resendAt.value - now.value) / 1000))),
)
const code = ref('')
async function requestCode() {
  if (sending.value || seconds.value) return
  sending.value = true
  passwordServerError.value = ''
  try {
    await usersApi.requestPasswordCode()
    sent.value = true
    resendAt.value = Date.now() + 60000
    code.value = ''
    passwordErrors.value = []
    passwordSubmitted.value = false
  } catch (e) {
    passwordServerError.value = parseBackendError(e).generalError || 'Не удалось отправить код'
  } finally {
    sending.value = false
  }
}
function toggleMethod() {
  useCode.value = !useCode.value
  oldPassword.value = ''
  code.value = ''
  passwordErrors.value = []
  passwordServerError.value = ''
  passwordSubmitted.value = false
}
const oldPassword = ref('')
const newPassword = ref('')
const newPasswordConfirm = ref('')
const passwordErrors = ref<FieldError[]>([])
const passwordServerError = ref('')
const savingPassword = ref(false)
const passwordSubmitted = ref(false)

function resetPasswordForm() {
  code.value = ''
  sent.value = false
  oldPassword.value = ''
  newPassword.value = ''
  newPasswordConfirm.value = ''
  passwordErrors.value = []
  passwordServerError.value = ''
  passwordSubmitted.value = false
}

function passwordErrorFor(field: string): string | undefined {
  return passwordErrors.value.find((e) => e.field === field)?.message
}

function validatePasswordForm() {
  passwordServerError.value = ''
  passwordErrors.value = validateChangePasswordForm(
    useCode.value ? null : oldPassword.value,
    newPassword.value,
    newPasswordConfirm.value,
  )
  if (useCode.value && !/^[0-9]{6}$/.test(code.value))
    passwordErrors.value.push({ field: 'code', message: 'Введи 6 цифр из сообщения бота' })
}

async function savePassword() {
  if (savingPassword.value || sending.value) return
  passwordSubmitted.value = true
  passwordServerError.value = ''
  validatePasswordForm()
  if (passwordErrors.value.length > 0) return

  savingPassword.value = true
  try {
    if (useCode.value) await usersApi.setPasswordWithCode(code.value, newPassword.value)
    else await usersApi.changePassword(oldPassword.value, newPassword.value)
    toast.success(demo ? 'Демо: проверка прошла, пароль не сохранялся' : 'Пароль сохранён')
    useCode.value = false
    resetPasswordForm()
  } catch (e) {
    const parsed = parseBackendError(e)
    if (parsed.fieldErrors.length > 0) {
      passwordErrors.value = parsed.fieldErrors.map(({ field, message }) => ({
        field:
          field === 'password' || field === 'new_password'
            ? 'newPassword'
            : field === 'telegram_code'
              ? 'code'
              : field === 'old_password'
                ? 'oldPassword'
                : field,
        message,
      }))
    }
    if (parsed.generalError) {
      passwordServerError.value = parsed.generalError
    }
  } finally {
    savingPassword.value = false
  }
}

onMounted(fetchBlocked)
</script>

<template>
  <Dialog v-model:open="open">
    <DialogContent class="sm:max-w-lg max-h-[calc(100dvh-2rem)] flex flex-col overflow-hidden">
      <DialogHeader>
        <DialogTitle>Настройки</DialogTitle>
        <DialogDescription>Профиль, Telegram и безопасность</DialogDescription>
      </DialogHeader>

      <div class="-mx-4 flex-1 space-y-7 overflow-y-auto overscroll-contain px-4 pb-1">
        <!-- Profile section -->
        <div class="space-y-3">
          <Label class="text-base font-semibold text-primary">Профиль</Label>
          <div class="grid gap-1.5">
            <Label for="settings-display-name" class="text-xs text-muted-foreground"
              >Отображаемое имя</Label
            >
            <Input
              id="settings-display-name"
              v-model="displayName"
              maxlength="32"
              placeholder="Как тебя называть"
            />
            <p class="text-[11px] text-muted-foreground">
              Оставь пустым, чтобы использовать имя пользователя.
            </p>
          </div>
          <div class="grid gap-1.5">
            <Label class="text-xs text-muted-foreground">Пол</Label>
            <RadioGroup v-model="gender" class="flex gap-4">
              <div class="flex items-center gap-2">
                <RadioGroupItem id="gender-male" value="male" />
                <Label for="gender-male" class="font-normal cursor-pointer">Мужской</Label>
              </div>
              <div class="flex items-center gap-2">
                <RadioGroupItem id="gender-female" value="female" />
                <Label for="gender-female" class="font-normal cursor-pointer">Женский</Label>
              </div>
            </RadioGroup>
          </div>
          <div class="grid gap-1.5">
            <Label for="settings-tag" class="text-xs text-muted-foreground">Тег</Label>
            <Input id="settings-tag" v-model="tag" maxlength="20" placeholder="Мой тег" />
            <p class="text-[11px] text-muted-foreground">
              Будет виден в рейтинге и на странице пользователей. Смена тега стоит
              {{ plural(5, 'обниманя', 'обнимани', 'обнимань') }}.
            </p>
          </div>
          <Button
            variant="yellow"
            size="sm"
            class="rounded-[21px]"
            :disabled="savingProfile"
            @click="saveProfile"
          >
            {{ savingProfile ? 'Сохранение...' : 'Сохранить' }}
          </Button>
        </div>

        <Separator />

        <!-- Telegram section -->
        <div class="space-y-3">
          <Label class="text-base font-semibold text-primary">Уведомления в Telegram</Label>

          <!-- Linked state -->
          <div v-if="telegramLinked" class="space-y-2">
            <p class="text-sm text-muted-foreground">
              Перед отвязкой убедись, что знаешь пароль для входа.
            </p>
            <div
              class="flex items-center gap-2 rounded-md border border-primary/20 bg-primary/5 px-3 py-2 text-sm"
            >
              <Send class="size-4 text-primary" />
              <span>Telegram привязан</span>
            </div>
            <Button
              variant="outline"
              size="sm"
              class="rounded-[21px]"
              :disabled="telegramLoading"
              @click="unlinkTelegram"
            >
              {{ telegramLoading ? 'Отвязка...' : 'Отвязать Telegram' }}
            </Button>
          </div>

          <!-- Not linked — polling state -->
          <div v-else-if="telegramPolling" class="space-y-2">
            <p class="text-sm text-muted-foreground">
              Нажмите <strong>Start</strong> в открывшемся боте...
            </p>
            <div class="flex items-center gap-2 text-xs text-muted-foreground">
              <span
                class="inline-block size-3 animate-spin rounded-full border-2 border-current border-t-transparent"
              />
              Ожидание привязки
            </div>
            <button
              type="button"
              class="text-xs text-muted-foreground underline underline-offset-2 hover:text-foreground"
              @click="cancelLink"
            >
              Отмена
            </button>
          </div>

          <!-- Not linked — idle state -->
          <div v-else class="space-y-2">
            <p class="text-[11px] text-muted-foreground">
              Привяжите Telegram, чтобы получать уведомления об объятиях.
            </p>
            <Button
              variant="yellow"
              size="sm"
              class="rounded-[21px]"
              :disabled="telegramLoading"
              @click="linkTelegram"
            >
              {{ telegramLoading ? 'Загрузка...' : 'Привязать Telegram' }}
            </Button>
          </div>

          <p v-if="telegramError" class="text-xs text-destructive">
            {{ telegramError }}
          </p>
        </div>

        <Separator />

        <!-- Password section -->
        <div class="space-y-3">
          <h3 class="text-base font-semibold text-primary">Пароль для входа</h3>
          <p v-if="demo" class="text-xs text-muted-foreground">
            Демо. Текущий пароль — Demo-1234. Используй выдуманный новый пароль, он не сохранится.
          </p>
          <button
            v-if="telegramLinked"
            type="button"
            class="text-left text-sm text-primary hover:underline min-h-9"
            :disabled="savingPassword || sending"
            @click="toggleMethod"
          >
            {{ useCode ? 'Я знаю текущий пароль' : 'Нет пароля или не помню его' }}
          </button>
          <div class="grid gap-3">
            <div v-if="useCode" class="grid gap-2">
              <p class="text-sm text-muted-foreground">
                Бот пришлёт код в привязанный Telegram. Код действует 5 минут.
              </p>
              <Button
                variant="secondary"
                :disabled="!!seconds || sending || savingPassword"
                @click="requestCode"
                >{{
                  sending
                    ? 'Отправляем…'
                    : seconds
                      ? 'Повторить через ' + seconds + ' с'
                      : sent
                        ? 'Отправить ещё раз'
                        : 'Получить код в Telegram'
                }}</Button
              >
              <p v-if="sent" role="status" class="text-sm text-primary">
                {{ demo ? 'Демо-код 482601' : 'Код отправлен в Telegram' }}
              </p>
              <Label for="password-code">Код из Telegram</Label>
              <Input
                id="password-code"
                v-model="code"
                inputmode="numeric"
                autocomplete="one-time-code"
                maxlength="6"
                placeholder="6 цифр"
                @input="passwordSubmitted && validatePasswordForm()"
              />
              <p v-if="passwordErrorFor('code')" class="text-xs text-destructive">
                {{ passwordErrorFor('code') }}
              </p>
            </div>
            <div v-else class="grid gap-1.5">
              <Label for="old-password" class="text-xs text-muted-foreground">Текущий пароль</Label>
              <Input
                id="old-password"
                autocomplete="current-password"
                v-model="oldPassword"
                type="password"
                placeholder="********"
                :class="{
                  'border-destructive': passwordSubmitted && passwordErrorFor('oldPassword'),
                }"
                @input="passwordSubmitted && validatePasswordForm()"
              />
              <p
                v-if="passwordSubmitted && passwordErrorFor('oldPassword')"
                class="text-xs text-destructive"
              >
                {{ passwordErrorFor('oldPassword') }}
              </p>
            </div>
            <div class="grid gap-1.5">
              <Label for="new-password" class="text-xs text-muted-foreground">Новый пароль</Label>
              <Input
                id="new-password"
                autocomplete="new-password"
                v-model="newPassword"
                type="password"
                placeholder="********"
                :class="{
                  'border-destructive': passwordSubmitted && passwordErrorFor('newPassword'),
                }"
                @input="passwordSubmitted && validatePasswordForm()"
              />
              <p
                v-if="passwordSubmitted && passwordErrorFor('newPassword')"
                class="text-xs text-destructive"
              >
                {{ passwordErrorFor('newPassword') }}
              </p>
              <PasswordRequirements :password="newPassword" />
            </div>
            <div class="grid gap-1.5">
              <Label for="new-password-confirm" class="text-xs text-muted-foreground"
                >Подтвердите новый пароль</Label
              >
              <Input
                id="new-password-confirm"
                autocomplete="new-password"
                v-model="newPasswordConfirm"
                type="password"
                placeholder="********"
                :class="{
                  'border-destructive': passwordSubmitted && passwordErrorFor('newPasswordConfirm'),
                }"
                @input="passwordSubmitted && validatePasswordForm()"
              />
              <p
                v-if="passwordSubmitted && passwordErrorFor('newPasswordConfirm')"
                class="text-xs text-destructive"
              >
                {{ passwordErrorFor('newPasswordConfirm') }}
              </p>
            </div>
          </div>
          <p role="alert" v-if="passwordServerError" class="text-sm text-destructive">
            {{ passwordServerError }}
          </p>
          <Button
            variant="yellow"
            size="sm"
            class="min-h-11 w-full rounded-xl"
            :disabled="savingPassword || sending"
            @click="savePassword"
          >
            {{ savingPassword ? 'Сохраняем…' : useCode ? 'Установить пароль' : 'Сменить пароль' }}
          </Button>
        </div>

        <Separator />

        <!-- Blocked users section -->
        <div class="space-y-3">
          <Label class="text-base font-semibold text-primary">Заблокированные пользователи</Label>
          <div v-if="loadingBlocked" class="py-4 text-center text-sm text-muted-foreground">
            Загрузка...
          </div>
          <div
            v-else-if="blockedUsers.length === 0"
            class="py-4 text-center text-sm text-muted-foreground"
          >
            Нет заблокированных пользователей
          </div>
          <div v-else class="space-y-2">
            <div
              v-for="user in blockedUsers"
              :key="user.id"
              class="flex items-center gap-3 rounded-md border px-3 py-2"
            >
              <Avatar class="size-7 shrink-0">
                <AvatarFallback class="text-[10px]">
                  {{ (user.display_name || user.username).slice(0, 2).toUpperCase() }}
                </AvatarFallback>
              </Avatar>
              <RouterLink
                :to="profileLink(user.username, user.id)"
                class="min-w-0 flex-1 truncate text-sm font-medium hover:underline"
                @click="open = false"
              >
                {{ user.display_name || user.username }}
              </RouterLink>
              <Button
                variant="ghost"
                size="sm"
                class="shrink-0 gap-1 text-xs"
                :disabled="unblockingId === user.id"
                @click="unblock(user.id)"
              >
                <ShieldX class="size-3.5" />
                Разблокировать
              </Button>
            </div>
          </div>
        </div>
      </div>
    </DialogContent>
  </Dialog>
</template>
