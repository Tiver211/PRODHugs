import { createApp, h } from 'vue'
import { createPinia } from 'pinia'

import App from './App.vue'
import router from './router'
import { useAuthStore } from './stores/auth'
import { isTelegramLaunch, setupTelegramWebApp } from './lib/telegram'

import './assets/main.css'
import 'vue-sonner/style.css'

async function start() {
  const pinia = createPinia()
  if (isTelegramLaunch(window)) {
    // Load the bridge from our own origin before Vue Router consumes the hash.
    const telegram = await import('@twa-dev/sdk').then(
      () => window.Telegram?.WebApp,
      () => undefined,
    )
    if (telegram) setupTelegramWebApp(router, telegram)
    if (
      !telegram?.initData ||
      !(await useAuthStore(pinia).loginWithTelegramMiniApp(telegram.initData))
    ) {
      // Neither the router nor App may refresh a different account's cookie here.
      createApp({
        render: () =>
          h('main', { class: 'grid min-h-dvh place-content-center gap-2 p-6 text-center' }, [
            h('h1', { class: 'text-xl font-semibold' }, 'Не удалось войти через Telegram'),
            h(
              'p',
              { class: 'text-muted-foreground' },
              'Закрой приложение и открой его заново из бота.',
            ),
          ]),
      }).mount('#app')
      return
    }
    window.history.replaceState(window.history.state, '', location.pathname + location.search)
  }
  createApp(App).use(pinia).use(router).mount('#app')
}

void start()
