import { ref, computed, onUnmounted } from 'vue'
import { type AxiosError } from 'axios'
import { authApi } from '@/api/client'
import { setAccessToken } from '@/lib/token'
import { useAuthStore } from '@/stores/auth'
import router from '@/router'
import { useTelegramTab } from './useTelegramTab'

export function useTelegramLogin() {
  const auth = useAuthStore()
  const tab = useTelegramTab()
  const botUrl = ref('')
  const telegramPolling = computed(() => !!botUrl.value)
  const telegramError = ref<string | null>(null)
  const telegramLoading = ref(false)
  let session: AbortController | undefined
  let timer: ReturnType<typeof setTimeout> | undefined
  let poll: (() => Promise<void>) | undefined

  function stop(message: string | null = null) {
    session?.abort()
    session = undefined
    poll = undefined
    clearTimeout(timer)
    document.removeEventListener('visibilitychange', resume)
    window.removeEventListener('pageshow', resume)
    tab.closePendingTab()
    telegramLoading.value = false
    botUrl.value = ''
    telegramError.value = message
  }

  function resume() {
    if (!document.hidden && telegramPolling.value) void poll?.()
  }

  async function startTelegramLogin() {
    if (session) return
    telegramError.value = null
    telegramLoading.value = true
    session = new AbortController()
    const { signal } = session
    tab.prepare()
    try {
      const { data } = await authApi.initTelegramLogin(signal)
      if (signal.aborted) return
      if (!data.bot_url || !data.poll_token) throw new Error('Missing Telegram login data')
      botUrl.value = data.bot_url
      telegramLoading.value = false
      tab.navigate(data.bot_url)

      // A successful poll consumes the session. Never overlap it with a
      // second request when iOS resumes timers on return from Telegram.
      const expiresAt = Date.now() + 5 * 60_000
      let pending = false
      const check = async () => {
        if (signal.aborted || pending) return
        clearTimeout(timer)
        if (Date.now() >= expiresAt) return stop('Время ожидания истекло. Попробуй снова.')
        pending = true
        try {
          const result = await authApi.pollTelegramLogin(data.poll_token, signal)
          if (signal.aborted) return
          if (result.status === 200) {
            stop()
            auth.user = result.data.user
            setAccessToken(result.data.token)
            try {
              localStorage.setItem('user', JSON.stringify(result.data.user))
            } catch {
              // Some embedded browsers disable storage. Keep the in-memory session.
            }
            await router.push('/dashboard')
          }
        } catch (error) {
          if (signal.aborted) return
          const { response } = error as AxiosError<{ message?: string }>
          if (response?.status === 403) return stop(response.data.message || 'Аккаунт заблокирован')
          if (response?.status === 404) return stop('Сессия истекла. Попробуй снова.')
        } finally {
          pending = false
        }
        if (!signal.aborted) timer = setTimeout(check, 2000)
      }
      poll = check
      document.addEventListener('visibilitychange', resume)
      window.addEventListener('pageshow', resume)
      timer = setTimeout(poll, 2000)
    } catch (error) {
      if (signal.aborted) return
      stop(
        (error as AxiosError).response?.status === 503
          ? 'Вход через Telegram недоступен'
          : 'Не удалось начать вход через Telegram',
      )
    }
  }

  onUnmounted(() => stop())
  return {
    botUrl,
    telegramPolling,
    telegramError,
    telegramLoading,
    startTelegramLogin,
    cancelTelegramLogin: () => stop(),
  }
}
