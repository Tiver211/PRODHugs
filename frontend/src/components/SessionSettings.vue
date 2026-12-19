<script setup lang="ts">
import { onMounted, onUnmounted, ref } from 'vue'
import { Monitor, Smartphone, RefreshCw, LogOut } from 'lucide-vue-next'
import { toast } from 'vue-sonner'
import { authApi, type AccountSession } from '@/api/client'
import { useAuthStore } from '@/stores/auth'
import { Button } from '@/components/ui/button'

const auth = useAuthStore()
const sessions = ref<AccountSession[]>([])
const pending = ref<AccountSession | 'all' | null>(null)
const busy = ref(false)
const failed = ref(false)
const loaded = ref(false)
const format = new Intl.DateTimeFormat('ru-RU', {
  day: 'numeric',
  month: 'short',
  hour: '2-digit',
  minute: '2-digit',
})
function label(s: AccountSession) {
  return s.login_method === 'miniapp' ? 'Telegram Mini App' : s.device || 'Неизвестное устройство'
}
function method(s: AccountSession) {
  if (s.login_method === 'telegram') return 'Через бота'
  if (s.login_method === 'password') return 'По паролю'
  return s.login_method === 'miniapp' ? s.device : ''
}
async function load() {
  if (busy.value || pending.value) return
  busy.value = true
  try {
    const { data } = await authApi.sessions()
    sessions.value = data.sort((a, b) => Number(b.current) - Number(a.current))
    failed.value = false
    loaded.value = true
  } catch {
    failed.value = true
  } finally {
    busy.value = false
  }
}
async function revoke() {
  const target = pending.value
  if (!target || busy.value) return
  busy.value = true
  try {
    if (target === 'all') {
      await authApi.revokeAllSessions()
      await auth.logout()
      return
    }
    await authApi.revokeSession(target.id)
    sessions.value = sessions.value.filter((s) => s.id !== target.id)
    toast.success('Сеанс завершён')
  } catch {
    toast.error('Не удалось завершить сеанс. Попробуй снова.')
  } finally {
    pending.value = null
    busy.value = false
  }
}
onMounted(() => {
  void load()
  window.addEventListener('focus', load)
})
onUnmounted(() => window.removeEventListener('focus', load))
</script>
<template>
  <div class="grid gap-3 border-t pt-4">
    <div class="flex items-center justify-between">
      <h2>Активные сеансы</h2>
      <Button
        variant="ghost"
        size="icon"
        aria-label="Обновить список сеансов"
        :disabled="busy || !!pending"
        @click="load"
        ><RefreshCw class="size-4" :class="{ 'animate-spin': busy }"
      /></Button>
    </div>
    <p v-if="failed" role="alert">Не удалось обновить список. Попробуй ещё раз.</p>
    <p v-else-if="!loaded" role="status">Загружаем сеансы…</p>
    <ul class="divide-y">
      <li v-for="s in sessions" :key="s.id" class="py-3">
        <div class="flex items-center gap-3">
          <component
            :is="/Android|iPhone|iPad/.test(s.device) ? Smartphone : Monitor"
            class="size-5 shrink-0 text-muted-foreground"
            aria-hidden="true"
          />
          <div class="min-w-0 flex-1">
            <div class="flex flex-wrap items-baseline gap-x-2 font-medium">
              {{ label(s) }}<span v-if="s.current" class="text-xs text-primary">Этот сеанс</span>
            </div>
            <div class="text-xs leading-5 text-muted-foreground">
              {{ method(s) }}{{ method(s) ? ' · ' : '' }}Вход
              {{ format.format(new Date(s.started_at)) }}
            </div>
            <div v-if="s.refreshed_at !== s.started_at" class="text-xs text-muted-foreground">
              Обновлён {{ format.format(new Date(s.refreshed_at)) }}
            </div>
          </div>
          <Button
            v-if="!s.current"
            variant="ghost"
            size="icon"
            :aria-label="'Завершить сеанс ' + label(s)"
            :disabled="busy || !!pending"
            @click="pending = s"
            ><LogOut class="size-4"
          /></Button>
        </div>
        <div
          v-if="pending !== null && pending !== 'all' && pending.id === s.id"
          class="mt-3 flex flex-wrap gap-2"
        >
          <Button variant="destructive" :disabled="busy" @click="revoke">Завершить сеанс</Button>
          <Button variant="secondary" :disabled="busy" @click="pending = null">Отмена</Button>
        </div>
      </li>
    </ul>
    <div v-if="pending === 'all'" class="grid gap-3" role="group" aria-label="Подтверждение выхода">
      <p>Выйдешь на всех устройствах, включая это. Для доступа потребуется войти заново.</p>
      <div class="flex flex-wrap gap-2">
        <Button variant="destructive" :disabled="busy" @click="revoke"
          >Выйти на всех устройствах</Button
        >
        <Button variant="secondary" :disabled="busy" @click="pending = null">Отмена</Button>
      </div>
    </div>
    <Button
      v-else
      variant="secondary"
      class="justify-self-start"
      :disabled="busy || !!pending"
      @click="pending = 'all'"
      >Выйти везде</Button
    >
  </div>
</template>
