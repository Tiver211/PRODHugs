import type { Router } from 'vue-router'

// A shared URL containing a fragment alone must not trigger login in a browser.
export function isTelegramLaunch(host: Window): boolean {
  const params = new URLSearchParams(host.location.hash.slice(1))
  const hasBridge =
    !!host.TelegramWebviewProxy ||
    !!(host.external && 'notify' in host.external) ||
    host.parent !== host
  return hasBridge && (params.has('tgWebAppData') || params.has('tgWebAppVersion'))
}

/** Set up Telegram's native viewport and navigation controls without affecting browsers. */
export function setupTelegramWebApp(router: Router, webApp: TelegramWebApp) {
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
  const goBack = () => {
    if (window.history.state?.back) router.back()
    else void router.replace('/dashboard')
  }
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
