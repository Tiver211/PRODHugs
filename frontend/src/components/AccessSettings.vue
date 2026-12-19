<script setup lang="ts">
import SessionSettings from './SessionSettings.vue'
import { ref, computed, onUnmounted, watch } from 'vue'
import { Send, Eye, EyeOff } from 'lucide-vue-next'
import { toast } from 'vue-sonner'
import { useAuthStore } from '@/stores/auth'
import { authApi, usersApi } from '@/api/client'
import { useTelegramTab } from '@/composables/useTelegramTab'
import { useTicker } from '@/composables/useTicker'
import { validateChangePasswordForm, parseBackendError, type FieldError } from '@/lib/validation'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import PasswordRequirements from '@/components/PasswordRequirements.vue'
const auth = useAuthStore()
const telegramLinked = computed(() => auth.user?.telegram_id != null)
const telegramLoading = ref(false)
const telegramPolling = ref(false)
const telegramError = ref('')
const confirmUnlink = ref(false)
const unlinkPassword = ref('')
const unlinkError = ref('')
function cancelUnlink() {
  confirmUnlink.value = false
  unlinkPassword.value = ''
  unlinkError.value = ''
}
const tab = useTelegramTab()
const botUrl = ref('')
const visible = ref(false)
let disposed = false
let pollTimer: ReturnType<typeof setInterval> | null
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
  tab.prepare()
  telegramError.value = ''
  telegramLoading.value = true
  try {
    const res = await usersApi.createTelegramLinkToken()
    if (disposed) return
    botUrl.value = res.data.bot_url
    tab.navigate(botUrl.value)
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
        if (telegramPolling.value && me.data.telegram_id != null) {
          auth.user = me.data
          localStorage.setItem('user', JSON.stringify(me.data))

          stopPolling()
          toast.success('Telegram привязан')
        }
      } catch {
        // ignore polling errors
      }
    }, 2000)
  } catch (e) {
    const parsed = parseBackendError(e)
    tab.closePendingTab()
    telegramError.value = parsed.generalError ?? 'Ошибка'
    telegramLoading.value = false
  }
}

async function unlinkTelegram() {
  if (!unlinkPassword.value || telegramLoading.value || savingPassword.value || sending.value)
    return
  unlinkError.value = ''
  telegramLoading.value = true
  try {
    const res = await usersApi.unlinkTelegram(unlinkPassword.value)
    auth.user = res.data
    localStorage.setItem('user', JSON.stringify(res.data))
    useCode.value = false
    resetPasswordForm()
    toast.success('Telegram отвязан')
  } catch (e) {
    const parsed = parseBackendError(e)
    unlinkError.value =
      parsed.fieldErrors[0]?.message ?? parsed.generalError ?? 'Не удалось отвязать Telegram'
  } finally {
    telegramLoading.value = false
  }
}

onUnmounted(() => {
  disposed = true
  stopPolling()
})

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
  cancelUnlink()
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
  cancelUnlink()
  visible.value = false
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

watch([oldPassword, newPassword, newPasswordConfirm, code], () => {
  if (passwordSubmitted.value) validatePasswordForm()
})
</script>
<template>
  <section>
    <div class="flex items-center gap-3">
      <Send class="size-6 text-primary" />
      <div class="flex-1">
        <h2>Telegram</h2>
        <p>{{ telegramLinked ? 'Аккаунт привязан' : 'Вход и уведомления об объятиях' }}</p>
      </div>
    </div>
    <div v-if="!telegramLinked">
      <div v-if="telegramPolling">
        <p>Нажми «Запустить», затем «Привязать Telegram» в чате с ботом.</p>
        <a
          v-if="botUrl"
          class="mr-5 text-primary"
          :href="botUrl"
          target="_blank"
          rel="noopener noreferrer"
          >Открыть бота</a
        ><button class="secondary" @click="cancelLink">Отмена</button>
      </div>
      <Button v-else variant="secondary" :disabled="telegramLoading" @click="linkTelegram"
        >Привязать Telegram</Button
      >
    </div>
    <p v-if="telegramError" role="alert">{{ telegramError }}</p>
    <form class="grid min-w-0 gap-5 border-t pt-6" @submit.prevent="savePassword">
      <div>
        <h2>{{ useCode ? 'Установить пароль' : 'Сменить пароль' }}</h2>
        <button
          v-if="telegramLinked"
          type="button"
          class="min-h-11 text-left text-sm text-primary hover:underline"
          :disabled="savingPassword || sending"
          @click="toggleMethod"
        >
          {{ useCode ? 'Я знаю текущий пароль' : 'Нет пароля или не помню его' }}
        </button>
        <p v-if="demo" class="mt-1">
          Демо. Текущий пароль — Demo-1234. Используй выдуманный новый пароль, он не сохранится.
        </p>
      </div>
      <div v-if="useCode" class="field motion-in">
        <label for="password-code">Код из Telegram</label>
        <div class="flex flex-wrap gap-2">
          <Input
            id="password-code"
            v-model="code"
            class="flex-1 basis-32 tracking-widest"
            inputmode="numeric"
            autocomplete="one-time-code"
            maxlength="6"
            placeholder="6 цифр"
          />
          <Button
            type="button"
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
                    : 'Получить код'
            }}</Button
          >
        </div>
        <p role="status">
          {{
            sent
              ? demo
                ? 'Демо-код 482601'
                : 'Код отправлен в Telegram'
              : 'Бот пришлёт код в привязанный Telegram'
          }}. Код действует 5 минут.
        </p>
        <p v-if="passwordErrorFor('code')" role="alert">{{ passwordErrorFor('code') }}</p>
      </div>
      <div v-else class="field">
        <label for="old-password">Текущий пароль</label>
        <Input
          id="old-password"
          v-model="oldPassword"
          type="password"
          autocomplete="current-password"
        />
        <p v-if="passwordErrorFor('oldPassword')" role="alert">
          {{ passwordErrorFor('oldPassword') }}
        </p>
      </div>
      <div class="field">
        <label for="new-password">Новый пароль</label>
        <div class="relative">
          <Input
            id="new-password"
            v-model="newPassword"
            :type="visible ? 'text' : 'password'"
            autocomplete="new-password"
            maxlength="128"
            style="padding-right: 48px"
          />
          <button
            type="button"
            class="absolute inset-y-0 right-0 grid w-12 place-items-center text-muted-foreground"
            :aria-label="visible ? 'Скрыть новый пароль' : 'Показать новый пароль'"
            @click="visible = !visible"
          >
            <component :is="visible ? EyeOff : Eye" :size="19" />
          </button>
        </div>
        <p v-if="passwordErrorFor('newPassword')" role="alert">
          {{ passwordErrorFor('newPassword') }}
        </p>
        <PasswordRequirements v-if="newPassword" :password="newPassword" />
        <p v-else>От 8 символов, включая латинскую букву, цифру и спецсимвол.</p>
      </div>
      <div class="field">
        <label for="new-password-confirm">Повтори новый пароль</label>
        <Input
          id="new-password-confirm"
          v-model="newPasswordConfirm"
          type="password"
          autocomplete="new-password"
          maxlength="128"
        />
        <p v-if="passwordErrorFor('newPasswordConfirm')" role="alert">
          {{ passwordErrorFor('newPasswordConfirm') }}
        </p>
      </div>
      <p v-if="passwordServerError" role="alert">{{ passwordServerError }}</p>
      <Button
        type="submit"
        class="sm:justify-self-start"
        variant="yellow"
        :disabled="savingPassword || sending || telegramLoading"
        >{{
          savingPassword ? 'Сохраняем…' : useCode ? 'Установить пароль' : 'Сменить пароль'
        }}</Button
      >
    </form>
    <SessionSettings />
    <div v-if="telegramLinked" class="grid border-t pt-4">
      <button
        v-if="!confirmUnlink"
        class="min-h-11 justify-self-start text-sm font-medium text-destructive hover:underline"
        :disabled="savingPassword || sending"
        @click="confirmUnlink = true"
      >
        Отвязать Telegram
      </button>
      <form v-else class="motion-in grid gap-3" @submit.prevent="unlinkTelegram">
        <p>
          После отвязки бот перестанет присылать уведомления. Войти можно будет только по паролю.
        </p>
        <div class="field">
          <label for="unlink-password">Подтверди текущий пароль</label>
          <Input
            id="unlink-password"
            v-model="unlinkPassword"
            autocomplete="current-password"
            type="password"
            required
            maxlength="128"
            :disabled="telegramLoading"
            @input="unlinkError = ''"
          />
          <p v-if="unlinkError" role="alert">{{ unlinkError }}</p>
          <p>Если пароля нет или ты его не помнишь, сначала установи новый через Telegram выше.</p>
        </div>
        <div class="flex flex-wrap items-center gap-5">
          <Button
            type="submit"
            variant="destructive"
            :disabled="!unlinkPassword || telegramLoading || savingPassword || sending"
            >{{ telegramLoading ? 'Отвязываем…' : 'Подтвердить отвязку' }}</Button
          >
          <button type="button" class="secondary" :disabled="telegramLoading" @click="cancelUnlink">
            Отмена
          </button>
        </div>
      </form>
    </div>
  </section>
</template>
