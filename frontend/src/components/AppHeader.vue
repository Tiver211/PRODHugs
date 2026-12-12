<script setup lang="ts">
import { computed, ref, onMounted } from 'vue'
import {
  ExternalLink,
  Bell,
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
import SettingsDialog from '@/components/SettingsDialog.vue'
import {
  DropdownMenu,
  DropdownMenuTrigger,
  DropdownMenuContent,
  DropdownMenuItem,
} from '@/components/ui/dropdown-menu'
const auth = useAuthStore()
const hugs = useHugsStore()
const settings = ref(false)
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

onMounted(() => hugs.fetchBalance())
</script>
<template>
  <header>
    <div class="frame bar">
      <AppBrand />
      <nav aria-label="Разделы">
        <RouterLink v-for="link in links" :key="link.to" :to="link.to"
          ><component :is="link.icon" :size="19" />{{ link.label }}</RouterLink
        >
      </nav>
      <div class="tools">
        <span class="wallet" title="Баланс"
          ><Coins :size="17" />{{ hugs.balance?.amount ?? 0 }}</span
        >
        <RouterLink
          class="bell"
          to="/dashboard#inbox"
          :aria-label="'Предложения обняться, ' + hugs.inboxCount"
          ><Bell :size="21" /><i v-if="hugs.inboxCount"
        /></RouterLink>
        <DropdownMenu>
          <DropdownMenuTrigger class="avatar" aria-label="Меню профиля">{{
            userName.slice(0, 2).toUpperCase()
          }}</DropdownMenuTrigger>
          <DropdownMenuContent align="end">
            <DropdownMenuItem @select="settings = true"><Settings />Настройки</DropdownMenuItem>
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
  <SettingsDialog v-model:open="settings" />
</template>
<style scoped>
header {
  border-bottom: 1px solid #ffffff14;
}
.bar {
  height: 82px;
  justify-content: space-between;
}

nav {
  gap: clamp(20px, 2.4vw, 36px);
  font-size: 15px;
  color: #b1b2b7;
  font-weight: 540;
}
nav a {
  position: relative;
  padding: 12px 0;
}
nav svg {
  display: none;
}
nav .router-link-active,
nav a:hover,
.tools a:hover {
  color: var(--acid);
}
nav .router-link-active:after {
  content: '';
  position: absolute;
  bottom: 2px;
  left: 40%;
  width: 20%;
  height: 2px;
  background: var(--acid);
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
  background: #dfd7ff;
  color: #131316;
  font-size: 15px;
  font-weight: 700;
}
.bell {
  position: relative;
}
.avatar i,
.bell i {
  width: 8px;
  height: 8px;
  border-radius: 50%;
  background: var(--acid);
  box-shadow: 0 0 11px #dfff3759;
}
.bell i,
.avatar i {
  position: absolute;
  top: 0;
  right: 0;
  outline: 2px solid #101112;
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
    height: 64px;
    min-height: 64px;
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
  nav .router-link-active:after {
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
@media (max-width: 919px) {
  nav {
    z-index: 40;
  }
}
</style>
