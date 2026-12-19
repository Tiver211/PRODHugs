<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useRoute, onBeforeRouteLeave } from 'vue-router'
import { ArrowUpRight, UserRound, KeyRound, ShieldBan, Coins, Check } from 'lucide-vue-next'
import { toast } from 'vue-sonner'
import { useAuthStore, type Gender } from '@/stores/auth'
import { useHugsStore } from '@/stores/hugs'
import { usersApi } from '@/api/client'
import { parseBackendError } from '@/lib/validation'
import { profileLink } from '@/lib/profileLink'
import PersonAvatar from '@/components/PersonAvatar.vue'
import UserTag from '@/components/UserTag.vue'
import AccessSettings from '@/components/AccessSettings.vue'
import BlockedSettings from '@/components/BlockedSettings.vue'
import { Input } from '@/components/ui/input'
import { Button } from '@/components/ui/button'

const sections = [
  { id: 'profile', title: 'Профиль', icon: UserRound },
  { id: 'access', title: 'Вход', icon: KeyRound },
  { id: 'blocked', title: 'Блокировки', icon: ShieldBan },
]
const route = useRoute()
const section = computed(() => sections.find((s) => s.id === route.query.section)?.id ?? 'profile')
const auth = useAuthStore()
const hugs = useHugsStore()
const name = ref('')
const tag = ref('')
const gender = ref<Gender>()
const saving = ref(false)
const error = ref('')
const changed = computed(
  () =>
    name.value.trim() !== (auth.user?.display_name ?? '') ||
    tag.value.trim() !== (auth.user?.tag ?? '') ||
    gender.value !== (auth.user?.gender ?? undefined),
)
const costsCoins = computed(() => !!tag.value.trim() && tag.value.trim() !== auth.user?.tag)
const insufficient = computed(
  () => costsCoins.value && hugs.balance != null && hugs.balance.amount < 5,
)
function reset() {
  name.value = auth.user?.display_name ?? ''
  tag.value = auth.user?.tag ?? ''
  gender.value = auth.user?.gender ?? undefined
  error.value = ''
}
watch(
  () => auth.user,
  (user, old) => {
    if (
      !old ||
      user?.id !== old.id ||
      (name.value === (old.display_name ?? '') &&
        tag.value === (old.tag ?? '') &&
        gender.value === (old.gender ?? undefined))
    )
      reset()
  },
  { immediate: true },
)
onBeforeRouteLeave(
  (to) =>
    to.name === 'login' || !changed.value || confirm('Уйти без сохранения изменений профиля?'),
)
async function save() {
  if (!changed.value || saving.value || insufficient.value) return
  saving.value = true
  error.value = ''
  try {
    const { data } = await usersApi.updateSettings({
      display_name: name.value.trim() || null,
      tag: tag.value.trim() || null,
      gender: gender.value,
    })
    auth.user = data
    hugs.invalidateTabs()
    localStorage.setItem('user', JSON.stringify(data))
    reset()
    void hugs.fetchBalance()
    toast.success('Профиль обновлён')
  } catch (e) {
    const parsed = parseBackendError(e)
    error.value =
      parsed.generalError || parsed.fieldErrors[0]?.message || 'Не удалось сохранить профиль'
  } finally {
    saving.value = false
  }
}
</script>
<template>
  <div class="content-page settings">
    <header class="page-heading"><h1>Настройки</h1></header>
    <div v-if="auth.user" class="layout">
      <nav
        aria-label="Разделы настроек"
        :style="{
          '--selected': sections.findIndex((s) => s.id === section),
          '--count': sections.length,
        }"
      >
        <RouterLink
          v-for="s in sections"
          :key="s.id"
          replace
          :to="{ name: 'settings', query: s.id === 'profile' ? {} : { section: s.id } }"
          :aria-current="section === s.id ? 'true' : 'false'"
          :class="{ selected: section === s.id }"
        >
          <component :is="s.icon" :size="19" />{{ s.title
          }}<span v-if="s.id === 'profile' && changed" aria-label="Есть изменения">*</span>
        </RouterLink>
      </nav>
      <div class="min-w-0">
        <form
          v-show="section === 'profile'"
          class="panel"
          @submit.prevent="save"
          @input="error = ''"
        >
          <div class="preview">
            <PersonAvatar
              :user="{ ...auth.user, display_name: name.trim() }"
              class="size-16 text-xl"
            />
            <div class="min-w-0 flex-1">
              <div class="flex flex-wrap items-center gap-2">
                <h2 class="truncate">{{ name.trim() || auth.user.username }}</h2>
                <UserTag
                  class="max-w-full justify-start"
                  v-if="tag.trim()"
                  :tag="tag.trim()"
                  size="md"
                />
              </div>
              <p class="truncate">@{{ auth.user.username }}</p>
            </div>
            <RouterLink
              :to="profileLink(auth.user.username, auth.user.id)"
              aria-label="Открыть профиль"
              class="open"
              ><span class="hidden sm:inline">Мой профиль</span><ArrowUpRight :size="20"
            /></RouterLink>
          </div>
          <fieldset :disabled="saving" class="grid min-w-0 grid-cols-1 gap-6">
            <div class="field">
              <label for="settings-display-name"
                >Отображаемое имя <small>{{ name.length }} / 32</small></label
              >
              <Input
                id="settings-display-name"
                v-model="name"
                autocomplete="nickname"
                maxlength="32"
                :placeholder="auth.user.username"
              />
              <p>Оставь пустым, чтобы показывать @{{ auth.user.username }}.</p>
            </div>
            <fieldset>
              <legend>Пол</legend>
              <div class="choices">
                <label v-for="option in ['male', 'female'] as const" :key="option"
                  ><input
                    v-model="gender"
                    type="radio"
                    name="gender"
                    :value="option"
                    class="sr-only" />{{ option === 'male' ? 'Мужской' : 'Женский'
                  }}<Check v-if="gender === option" :size="16"
                /></label>
              </div>
            </fieldset>
            <div class="field">
              <label for="settings-tag"
                >Тег <small>{{ tag.length }} / 20</small></label
              >
              <Input
                id="settings-tag"
                v-model="tag"
                maxlength="20"
                placeholder="Например, обниматор"
              />
              <p>
                Виден рядом с именем в поиске и рейтинге. Новый тег стоит 5 обнимань. Удалить можно
                бесплатно.
              </p>
            </div>
          </fieldset>
          <p v-if="insufficient || error" role="alert">
            {{ insufficient ? 'Для смены тега нужно 5 обнимань.' : error }}
          </p>
          <div class="actions" :class="{ pending: changed }">
            <Button type="submit" variant="yellow" :disabled="saving || !changed || insufficient"
              >{{ saving ? 'Сохраняем…' : 'Сохранить'
              }}<template v-if="costsCoins"> за 5 <Coins :size="16" /></template
            ></Button>
            <button
              v-if="changed"
              type="button"
              class="secondary"
              :disabled="saving"
              @click="reset"
            >
              Отменить
            </button>
          </div>
        </form>
        <AccessSettings v-if="section === 'access'" class="panel" />
        <BlockedSettings v-if="section === 'blocked'" class="panel" />
      </div>
    </div>
  </div>
</template>
<style scoped>
.layout {
  display: grid;
  grid-template-columns: minmax(190px, 26%) minmax(0, 1fr);
  gap: clamp(28px, 6vw, 80px);
  margin-top: 36px;
}
nav {
  position: relative;
  display: flex;
  flex-direction: column;
  align-self: start;
}
nav::after {
  content: '';
  position: absolute;
  top: 0;
  left: 0;
  width: 2px;
  height: calc(100% / var(--count));
  background: var(--acid);
  transform: translateY(calc(var(--selected) * 100%));
  transition: transform 300ms var(--ease-arrive);
  pointer-events: none;
}
nav a,
.open,
.actions,
.preview,
.choices label {
  display: flex;
  align-items: center;
}
nav a {
  gap: 12px;
  color: var(--muted-foreground);
  font-weight: 550;
  padding: 15px 12px;
  border-left: 2px solid var(--border);
  transition:
    color 0.2s,
    border-color 0.2s;
}
nav a:hover,
.open:hover {
  color: var(--foreground);
}
nav .selected {
  color: var(--acid);
}
.panel {
  grid-template-columns: minmax(0, 1fr);
  display: grid;
  gap: 26px;
  min-width: 0;
}
.preview {
  gap: 16px;
  border-bottom: 1px solid var(--border);
  padding-bottom: 24px;
}
.open {
  gap: 5px;
  color: var(--muted-foreground);
  font-size: 14px;
  min-height: 44px;
  justify-content: center;
  min-width: 44px;
}
.settings :deep(h2) {
  font-size: clamp(21px, 2.1vw, 26px);
  font-weight: 680;
  letter-spacing: -0.03em;
  line-height: 1.24;
}
.settings :deep(p) {
  color: var(--muted-foreground);
  font-size: 14px;
  line-height: 1.5;
  overflow-wrap: anywhere;
}
.settings :deep([role='alert']) {
  color: var(--destructive);
}
.settings :deep(.field) {
  grid-template-columns: minmax(0, 1fr);
  display: grid;
  gap: 8px;
  min-width: 0;
}
.settings :deep(label),
legend {
  font-size: 15px;
  font-weight: 550;
}
.field label {
  display: flex;
  align-items: center;
  justify-content: space-between;
}
small {
  font-size: 12px;
  font-weight: 450;
  color: var(--muted-foreground);
  font-variant-numeric: tabular-nums;
}
.settings :deep([data-slot='input']) {
  height: 48px;
  font-size: 16px;
  padding-inline: 14px;
  border-radius: 12px;
  background: var(--card);
  border-color: transparent;
}
.settings :deep([data-slot='input']:focus-visible) {
  border-color: var(--acid);
  box-shadow: none;
}
.choices {
  display: flex;
  gap: 8px;
  margin-top: 8px;
}
.choices label {
  cursor: pointer;
  gap: 8px;
  justify-content: center;
  flex: 1;
  min-height: 46px;
  color: var(--muted-foreground);
  border-radius: 12px;
  background: var(--card);
  transition: background 0.2s;
}
.choices label:has(:checked) {
  color: var(--lilac);
  background: #dcd3ff17;
}
.choices label:focus-within {
  outline: 2px solid var(--acid);
}
.actions {
  gap: 18px;
}
.settings :deep([data-slot='button']),
.settings :deep(.secondary) {
  min-height: 44px;
  border-radius: 12px;
  font-weight: 600;
}
.settings :deep(.secondary) {
  color: var(--muted-foreground);
  font-size: 14px;
}
.settings :deep(.secondary:hover) {
  color: var(--foreground);
}
@media (max-width: 919px) and (min-height: 520px) {
  .actions.pending {
    position: sticky;
    bottom: calc(64px + env(safe-area-inset-bottom));
    padding-block: 12px;
    background: var(--background);
    border-top: 1px solid var(--border);
  }
  .settings :deep(input) {
    scroll-margin-bottom: calc(150px + env(safe-area-inset-bottom));
  }
}
@media (max-width: 720px) {
  .layout {
    display: block;
    margin-top: 14px;
  }
  nav {
    flex-direction: row;
    justify-content: space-between;
    margin-bottom: 24px;
  }
  nav::after {
    top: auto;
    bottom: 0;
    height: 2px;
    width: calc(100% / var(--count));
    transform: translateX(calc(var(--selected) * 100%));
  }
  nav a {
    flex: 1;
    justify-content: center;
    padding: 13px 3px;
    border-left: 0;
    border-bottom: 2px solid var(--border);
    font-size: 14px;
    gap: 5px;
  }
  nav svg {
    display: none;
  }
  .preview {
    gap: 12px;
    padding-bottom: 18px;
  }
  .panel {
    gap: 20px;
  }
  .actions [type='submit'] {
    flex: 1;
  }
}
@media (prefers-reduced-motion: no-preference) {
  .panel {
    animation: arrive 280ms var(--ease-arrive);
  }
}
</style>
