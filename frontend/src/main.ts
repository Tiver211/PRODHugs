import { createApp } from 'vue'
import { createPinia } from 'pinia'

import App from './App.vue'
import router from './router'
import { useAuthStore } from './stores/auth'
import { getTelegramWebApp, setupTelegramWebApp } from './lib/telegram'

import './assets/main.css'
import 'vue-sonner/style.css'

const app = createApp(App)
const pinia = createPinia()

// Telegram's signed initData is exchanged for the same JWT used by the browser
// site before the router starts its auth guards. Regular browsers skip this.
const telegram = getTelegramWebApp()
if (telegram?.initData) {
  const auth = useAuthStore(pinia)
  await auth.loginWithTelegramMiniApp(telegram.initData)
}

app.use(pinia)
app.use(router)
setupTelegramWebApp(router)

app.mount('#app')
