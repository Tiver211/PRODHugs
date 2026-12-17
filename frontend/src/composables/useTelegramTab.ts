import { onUnmounted } from 'vue'

// Safari may block window.open after an API round trip. Open only during the
// click, then navigate the detached tab when the one-time link is ready.
export function useTelegramTab() {
  let tab: Window | null = null
  function closePendingTab() {
    tab?.close()
    tab = null
  }
  onUnmounted(closePendingTab)
  function prepare() {
    try {
      tab = window.open('about:blank', '_blank')
      if (!tab) return
      tab.opener = null
      tab.document.title = 'Открываем Telegram…'
      tab.document.documentElement.lang = 'ru'
      tab.document.documentElement.style.colorScheme = 'dark'
      tab.document.body.textContent = tab.document.title
    } catch {
      closePendingTab()
    }
  }
  function navigate(url: string) {
    if (!url || tab?.closed) {
      closePendingTab()
      return
    }
    try {
      tab?.location.replace(url)
      tab = null
    } catch {
      // Embedded browsers can deny navigation. The original page keeps a link.
      closePendingTab()
    }
  }
  return { prepare, navigate, closePendingTab }
}
