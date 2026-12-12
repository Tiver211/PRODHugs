<script setup lang="ts">
import { ref, computed } from 'vue'
import { useAuthStore } from '@/stores/auth'
import { validateLoginForm, parseBackendError, type FieldError } from '@/lib/validation'
import { useTelegramLogin } from '@/composables/useTelegramLogin'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import AppBrand from '@/components/AppBrand.vue'
import heart from '@/assets/chrome-heart.webp'
import { Send, Loader2, ArrowRight, Eye, EyeOff } from 'lucide-vue-next'
const visible = ref(false)

const auth = useAuthStore()
const { telegramPolling, telegramError, telegramLoading, startTelegramLogin, cancelTelegramLogin } =
  useTelegramLogin()
const username = ref('')
const password = ref('')
const serverError = ref('')
const fieldErrors = ref<FieldError[]>([])
const submitted = ref(false)

function errorFor(field: string): string | undefined {
  return fieldErrors.value.find((e) => e.field === field)?.message
}

const hasErrors = computed(() => fieldErrors.value.length > 0)

function validate() {
  fieldErrors.value = validateLoginForm(username.value, password.value)
}

async function handleLogin() {
  submitted.value = true
  serverError.value = ''
  validate()
  if (hasErrors.value) return

  try {
    await auth.login(username.value, password.value)
  } catch (e: unknown) {
    const parsed = parseBackendError(e)
    if (parsed.fieldErrors.length > 0) {
      fieldErrors.value = [...fieldErrors.value, ...parsed.fieldErrors]
    }
    if (parsed.generalError) {
      serverError.value = parsed.generalError
    }
    if (!parsed.generalError && parsed.fieldErrors.length === 0) {
      serverError.value = 'Неверное имя пользователя или пароль'
    }
  }
}
</script>

<template>
  <main class="entry">
    <header class="frame"><AppBrand /></header>
    <div class="frame split">
      <section class="welcome">
        <h1>Обними<br /><em>своих.</em></h1>
        <div class="sculpture" aria-hidden="true">
          <img :src="heart" width="800" height="660" alt="" />
          <svg viewBox="0 0 510 350">
            <path
              d="M47 229C-28 373 461 146 463 100"
              fill="none"
              stroke="currentColor"
              stroke-width="2"
            />
            <path
              d="M73 80q0 32 30 32-30 0-30 32 0-32-30-32 30 0 30-32M426 220q0 43 40 43-40 0-40 43 0-43-40-43 40 0 40-43"
              fill="currentColor"
            />
          </svg>
        </div>
      </section>
      <section class="signin" aria-labelledby="entry-heading">
        <template v-if="telegramPolling">
          <Loader2 class="size-8 text-primary animate-spin" />
          <h2 id="entry-heading">Открой Telegram</h2>
          <p role="status">
            Нажми Start в боте, чтобы войти или создать аккаунт. Эта страница обновится сама.
          </p>
          <Button class="w-full" variant="outline" @click="cancelTelegramLogin">Отменить</Button>
        </template>
        <template v-else>
          <h2 id="entry-heading">Вход</h2>
          <p>Впервые здесь? Создай аккаунт через Telegram.</p>
          <Button
            class="w-full"
            variant="outline"
            :disabled="telegramLoading"
            @click="startTelegramLogin"
            ><Send />{{ telegramLoading ? 'Открываем…' : 'Войти через Telegram' }}</Button
          >
          <p v-if="telegramError" role="alert" class="text-destructive text-sm">
            {{ telegramError }}
          </p>
          <div class="divider">или по паролю</div>
          <form @submit.prevent="handleLogin" class="grid gap-4">
            <div class="grid gap-2">
              <Label for="username">Имя пользователя</Label>
              <Input
                id="username"
                autocomplete="username"
                autocapitalize="off"
                v-model="username"
                type="text"
                placeholder="Твой ник"
                :class="{ 'border-destructive': submitted && errorFor('username') }"
                @input="submitted && validate()"
              />
              <p v-if="submitted && errorFor('username')" class="text-xs text-destructive">
                {{ errorFor('username') }}
              </p>
            </div>
            <div class="grid gap-2">
              <Label for="password">Пароль</Label>
              <div class="relative">
                <Input
                  class="pr-12"
                  autocomplete="current-password"
                  id="password"
                  v-model="password"
                  :type="visible ? 'text' : 'password'"
                  placeholder="Пароль"
                  :class="{ 'border-destructive': submitted && errorFor('password') }"
                  @input="submitted && validate()"
                />
                <button
                  type="button"
                  class="absolute inset-y-0 right-0 grid w-12 place-items-center text-muted-foreground hover:text-foreground"
                  :aria-label="visible ? 'Скрыть пароль' : 'Показать пароль'"
                  @click="visible = !visible"
                >
                  <component :is="visible ? EyeOff : Eye" :size="18" />
                </button>
              </div>
              <p v-if="submitted && errorFor('password')" class="text-xs text-destructive">
                {{ errorFor('password') }}
              </p>
            </div>
            <p v-if="serverError" role="alert" class="text-sm text-destructive text-center">
              {{ serverError }}
            </p>
            <Button type="submit" variant="yellow" class="w-full mt-2" :disabled="auth.loading">
              {{ auth.loading ? 'Входим…' : 'Войти' }} <ArrowRight />
            </Button>
          </form>
        </template>
      </section>
    </div>
  </main>
</template>
<style scoped>
.entry {
  min-height: 100svh;
  display: flex;
  flex-direction: column;
  overflow-x: clip;
}
header {
  height: 82px;
  display: flex;
  align-items: center;
}
.split {
  display: grid;
  grid-template-columns: 1fr minmax(365px, 440px);
  gap: 7%;
  align-items: center;
  padding: 35px 0 80px;
  flex: 1;
}
.welcome {
  position: relative;
  display: grid;
  min-width: 0;
  isolation: isolate;
}
.welcome:before {
  content: '';
  position: absolute;
  inset: -10%;
  background:
    linear-gradient(90deg, #ffffff10 1px, transparent 1px) center/46px 46px,
    linear-gradient(#ffffff10 1px, transparent 1px) center/46px 46px,
    radial-gradient(closest-side, #dcff3712, transparent);
  mask-image: radial-gradient(ellipse, #000 30%, transparent 73%);
  z-index: -1;
}
h1 {
  font-size: clamp(72px, 8.7vw, 133px);
  font-weight: 790;
  letter-spacing: -0.065em;
  line-height: 0.95;
  position: relative;
  z-index: 1;
}
em {
  font-style: normal;
  color: var(--acid);
}
.sculpture {
  width: 85%;
  margin: 0 0 0 auto;
  position: relative;
  display: grid;
  place-items: center;
  aspect-ratio: 510/350;
  color: var(--acid);
}
.sculpture img {
  width: 66%;
  height: auto;
  rotate: 12deg;
  transition: scale 0.55s;
}
.sculpture:hover img {
  scale: 1.04;
}
.sculpture svg {
  position: absolute;
  width: 100%;
}
.sculpture:before {
  content: '';
  position: absolute;
  width: 88%;
  aspect-ratio: 4;
  transform: rotate(-20deg);
  border: 1px solid #e0ff3799;
  border-radius: 100%;
  z-index: -1;
}
.signin {
  padding: clamp(24px, 3vw, 40px);
  display: grid;
  gap: 18px;
  border: 1px solid var(--border);
  border-radius: 26px;
  background: var(--card);
  min-width: 0;
}
.signin h2 {
  font-size: clamp(32px, 3vw, 44px);
  line-height: 1.05;
  font-weight: 720;
  letter-spacing: -0.045em;
}
.signin h2 + p {
  margin-top: -6px;
  color: var(--muted-foreground);
  font-size: 15px;
}
.signin :deep([data-slot='input']),
.signin :deep([data-slot='button']) {
  height: 48px;
  font-size: 16px;
  border-radius: 13px;
}
.signin :deep([data-slot='input']) {
  background: var(--background);
}
.divider {
  display: flex;
  align-items: center;
  gap: 14px;
  color: var(--muted-foreground);
  font-size: 14px;
}
.divider:before,
.divider:after {
  content: '';
  height: 1px;
  flex: 1;
  background: var(--border);
}
@media (max-width: 800px) {
  header {
    height: 65px;
  }
  .split {
    display: block;
    max-width: 455px;
    padding: 12px 0 36px;
  }
  .welcome {
    display: flex;
    align-items: center;
    padding-bottom: 22px;
  }
  .sculpture {
    margin: 0;
    width: 46%;
  }
  h1 {
    font-size: clamp(45px, 11vw, 62px);
  }
  .signin {
    gap: 15px;
    padding: 22px;
  }
}
@media (prefers-reduced-motion: no-preference) {
  .sculpture img {
    animation: float-heart 4.5s ease-in-out infinite alternate;
  }
  @keyframes float-heart {
    to {
      translate: 0 -9px;
      rotate: 17deg;
    }
  }
}
</style>
