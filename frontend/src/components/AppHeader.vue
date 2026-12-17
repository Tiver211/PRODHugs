<script setup lang="ts">
import { computed, defineAsyncComponent, ref, onMounted, watch } from 'vue'
import { useResizeObserver } from '@vueuse/core'
import { useRoute } from 'vue-router'
import {
  ExternalLink,
  Coins,
  Settings,
  UserRound,
  ShieldCheck,
  LogOut,
  LayoutDashboard,
  Users,
  Radio,
  Trophy,
  Link2,
} from 'lucide-vue-next'
import { useAuthStore } from '@/stores/auth'
import { useHugsStore } from '@/stores/hugs'
import { profileLink } from '@/lib/profileLink'
import AppBrand from './AppBrand.vue'
import {
  DropdownMenu,
  DropdownMenuTrigger,
  DropdownMenuContent,
  DropdownMenuItem,
} from '@/components/ui/dropdown-menu'
const OutgoingHugsSection = defineAsyncComponent(() => import('./OutgoingHugsSection.vue'))
const auth = useAuthStore()
const hugs = useHugsStore()
const classicUrl = import.meta.env.DEV
  ? `http://${window.location.hostname}:3002/`
  : 'https://old.xn--80ahmbjkfgik8g.xn--p1ai/'
const userName = computed(() => auth.user?.display_name || auth.user?.username || '')
const links = [
  { to: '/dashboard', label: 'Главная', icon: LayoutDashboard },
  { to: '/users', label: 'Люди', icon: Users },
  { to: '/feed', label: 'Лента', icon: Radio },
  { to: '/connections', label: 'Связи', icon: Link2 },
  { to: '/leaderboard', label: 'Рейтинг', icon: Trophy },
]

const route = useRoute()
const navigation = ref<HTMLElement>()
const indicatorCenter = ref<number | null>(null)

function alignIndicator() {
  const active = navigation.value?.querySelector<HTMLElement>('.router-link-active')
  indicatorCenter.value = active ? active.offsetLeft + active.offsetWidth / 2 : null
}

watch([navigation, () => route.path], alignIndicator, { flush: 'post' })
useResizeObserver(navigation, alignIndicator)
onMounted(() => hugs.fetchBalance())
</script>
<template>
  <header>
    <div class="frame bar">
      <AppBrand />
      <nav ref="navigation" aria-label="Разделы">
        <RouterLink v-for="link in links" :key="link.to" :to="link.to"
          ><component :is="link.icon" :size="19" />{{ link.label }}</RouterLink
        >
        <span
          v-if="indicatorCenter !== null"
          class="indicator"
          aria-hidden="true"
          :style="{ transform: `translateX(${indicatorCenter}px) translateX(-50%)` }"
        />
      </nav>
      <div class="tools">
        <span class="wallet" title="Баланс"
          ><Coins :size="17" /><span :key="hugs.balance?.amount">{{
            hugs.balance?.amount ?? 0
          }}</span></span
        >
        <DropdownMenu>
          <DropdownMenuTrigger
            class="avatar"
            :aria-label="`Меню профиля, ${userName.slice(0, 2).toUpperCase()}`"
            >{{ userName.slice(0, 2).toUpperCase() }}</DropdownMenuTrigger
          >
          <DropdownMenuContent align="end">
            <DropdownMenuItem as-child
              ><RouterLink to="/settings"><Settings />Настройки</RouterLink></DropdownMenuItem
            >
            <DropdownMenuItem v-if="auth.user" as-child
              ><RouterLink :to="profileLink(auth.user.username, auth.user.id)">
                <UserRound />Мой профиль</RouterLink
              ></DropdownMenuItem
            >
            <DropdownMenuItem v-if="auth.user?.role === 'admin'" as-child
              ><RouterLink to="/admin"><ShieldCheck />Админ-панель</RouterLink></DropdownMenuItem
            >
            <DropdownMenuItem as-child>
              <a :href="classicUrl" target="_blank" rel="noopener noreferrer">
                <ExternalLink />Старый дизайн
              </a>
            </DropdownMenuItem>
            <DropdownMenuItem @select="auth.logout"><LogOut />Выйти</DropdownMenuItem>
          </DropdownMenuContent>
        </DropdownMenu>
      </div>
    </div>
  </header>
  <OutgoingHugsSection v-if="hugs.outgoingOpen" />
</template>
<style scoped>
header {
  border-bottom: 1px solid #ffffff14;
}
.bar {
  height: 72px;
  justify-content: space-between;
}

nav {
  position: relative;
  gap: clamp(20px, 2.4vw, 36px);
  font-size: 15px;
  color: #b1b2b7;
  font-weight: 540;
}
nav a {
  position: relative;
  transition: color 130ms ease-out;
  -webkit-tap-highlight-color: transparent;
  padding: 12px 0;
}
nav svg {
  display: none;
}
nav .router-link-active,
nav a:active {
  color: var(--acid);
}
@media (hover: hover) {
  nav a:hover {
    color: var(--acid);
  }
}
.indicator {
  position: absolute;
  bottom: 2px;
  left: 0;
  width: 16px;
  height: 2px;
  background: var(--acid);
  pointer-events: none;
}
@media (prefers-reduced-motion: no-preference) {
  .indicator {
    transition: transform 330ms var(--ease-arrive);
  }
  .avatar {
    transition: background-color 180ms;
  }
  .avatar[aria-expanded='true'] {
    background-color: var(--acid);
  }
  .wallet span {
    animation: balance 340ms var(--ease-arrive);
  }
  @keyframes balance {
    from {
      opacity: 0.25;
      translate: 0 4px;
    }
  }
}
.tools {
  gap: 22px;
}
.wallet {
  gap: 7px;
  color: var(--acid);
  font-weight: 630;
  font-size: 17px;
}
.avatar {
  position: relative;
  display: grid;
  place-items: center;
  flex: none;
  width: 39px;
  height: 39px;
  border-radius: 50%;
  background: var(--lilac);
  color: #131316;
  font-size: 15px;
  font-weight: 700;
}
@media (max-width: 1050px) {
  .tools {
    gap: 14px;
  }
  .bar {
    height: 72px;
  }
  nav {
    gap: 15px;
    font-size: 14px;
  }
}
@media (max-width: 919px) {
  .bar {
    height: 65px;
  }

  nav {
    position: fixed;
    bottom: 0;
    left: 0;
    right: 0;
    height: calc(64px + env(safe-area-inset-bottom));
    padding: 0 2vw;
    padding-bottom: env(safe-area-inset-bottom);
    background: #17181acc;
    -webkit-backdrop-filter: blur(18px) saturate(125%);
    backdrop-filter: blur(18px) saturate(125%);
    border-top: 1px solid #ffffff1c;
    box-shadow: 0 -12px 32px #00000026;
    transform: translate3d(0, 0, 0);
    contain: layout paint;
    will-change: transform;
    touch-action: manipulation;
    z-index: 40;
    justify-content: space-evenly;
    gap: 2px;
    font-size: 11px;
  }
  nav a {
    display: grid;
    justify-items: center;
    gap: 5px;
    flex: 1;
  }
  nav svg {
    display: block;
  }
  .indicator {
    display: none;
  }
}
@media (max-width: 630px) {
  .tools {
    gap: 11px;
  }
  .wallet {
    font-size: 14px;
  }
  .avatar {
    width: 33px;
    height: 33px;
    font-size: 12px;
  }
}
@media (max-width: 400px) {
  .tools {
    gap: 9px;
  }
}
.bar,
nav,
.tools,
.wallet {
  display: flex;
  align-items: center;
}
@media (prefers-reduced-transparency: reduce) and (max-width: 919px) {
  nav {
    background: var(--card);
    backdrop-filter: none;
    -webkit-backdrop-filter: none;
  }
}
</style>
