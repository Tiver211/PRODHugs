import type { Router } from 'vue-router'

export function getTelegramWebApp(): TelegramWebApp | null {
  if (typeof window === 'undefined') return null
  return window.Telegram?.WebApp ?? null
}

export function isTelegramMiniApp(): boolean {
  return Boolean(getTelegramWebApp()?.initData)
}

/** Set up Telegram's native viewport and navigation controls without affecting browsers. */
export function setupTelegramWebApp(router: Router) {
  const webApp = getTelegramWebApp()
  if (!webApp) return

  webApp.ready()
  webApp.expand()

  const root = document.documentElement
  root.dataset.telegramMiniApp = 'true'
  root.style.setProperty('--tg-color-scheme', webApp.colorScheme)
  for (const [name, value] of Object.entries(webApp.themeParams)) {
    if (value) root.style.setProperty(`--tg-${name.replaceAll('_', '-')}`, value)
  }

  const updateBackButton = () => {
    if (!webApp.BackButton) return
    if (router.currentRoute.value.meta.back) webApp.BackButton.show()
    else webApp.BackButton.hide()
  }
  const goBack = () => router.back()
  webApp.BackButton?.onClick(goBack)
  updateBackButton()
  const removeAfterEach = router.afterEach(updateBackButton)

  // Keep the returned cleanup available for tests and hot module replacement.
  return () => {
    removeAfterEach()
    webApp.BackButton?.offClick(goBack)
    delete root.dataset.telegramMiniApp
  }
}
