<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useAuthStore } from '@/stores/auth'
import type { SearchUser } from '@/stores/hugs'
import { useTicker } from '@/composables/useTicker'
import { formatRemainingTime } from '@/lib/utils'
import { profileLink } from '@/lib/profileLink'
import PersonAvatar from './PersonAvatar.vue'
import { Send, Star, Zap, Coins as Coin, Timer as TimerIcon } from 'lucide-vue-next'
import HugButton from './HugButton.vue'
import UserTag from './UserTag.vue'
import SearchMatch from './SearchMatch.vue'

const props = defineProps<{
  user: SearchUser
  isVip?: boolean
  search?: string
}>()

const auth = useAuthStore()
const usernameTerm = computed(() => props.search?.replace(/^@\s*/, '') ?? '')
const nameTerm = computed(() => (props.search?.startsWith('@') ? '' : usernameTerm.value))

const { now } = useTicker()
const isMe = computed(() => auth.user?.id === props.user.id)

// Store the timestamp when the budget was last updated from backend
const budgetLastUpdatedAt = ref(Date.now())
watch(
  () => props.user.vip_remaining_seconds,
  () => {
    budgetLastUpdatedAt.value = Date.now()
  },
)

const remainingTimeText = computed(() => {
  if (!props.user.promoted_until || props.user.vip_remaining_seconds === undefined) return ''

  let seconds = props.user.vip_remaining_seconds

  // If user is currently in Top 3, we simulate local tick-down for smoothness
  if (props.isVip && seconds > 0) {
    const elapsedSinceUpdate = Math.floor((now.value - budgetLastUpdatedAt.value) / 1000)
    seconds = Math.max(0, seconds - elapsedSinceUpdate)
  }

  return formatRemainingTime(seconds)
})

const formatResponseTime = (seconds: number) => {
  if (seconds < 60) return `${Math.round(seconds)} с`
  if (seconds < 3600) return `${Math.round(seconds / 60)} мин`
  if (seconds < 86400) return `${Math.round(seconds / 3600)} ч`
  return `${Math.round(seconds / 86400)} дн.`
}
</script>

<template>
  <article class="contact" :class="{ promoted: isVip }">
    <RouterLink :to="profileLink(user.username, user.id)" class="identity">
      <PersonAvatar :user="user" class="size-11 text-sm sm:size-12" />
      <div class="min-w-0">
        <div class="flex items-center gap-1.5">
          <strong class="truncate font-semibold">
            <SearchMatch
              :text="user.display_name || user.username"
              :term="user.display_name ? nameTerm : usernameTerm"
            />
          </strong>
          <Send
            v-if="user.is_telegram_linked"
            class="size-3.5 shrink-0 text-muted-foreground"
            aria-label="Telegram привязан"
          />
        </div>
        <div class="meta text-muted-foreground">
          <span v-if="user.display_name" class="truncate"
            >@<SearchMatch :text="user.username" :term="usernameTerm"
          /></span>
          <span
            v-if="user.avg_response_time != null && user.avg_response_time >= 0"
            class="inline-flex items-center gap-1"
            title="Медианное время ответа"
            ><Zap :size="13" /><span class="sr-only">Медианное время ответа</span
            >{{ formatResponseTime(user.avg_response_time) }}</span
          >
          <UserTag :tag="user.tag" />
          <span v-if="user.special_tag" class="text-primary">{{ user.special_tag }}</span>
          <span v-else-if="user.role === 'admin'">Админ</span>
          <span v-if="user.promotion_bid" class="inline-flex items-center gap-1 text-primary">
            <Star v-if="isVip" :size="13" /><Coin v-else :size="13" />{{ user.promotion_bid }}
            <template v-if="remainingTimeText"
              ><TimerIcon :size="13" />{{ remainingTimeText }}</template
            >
          </span>
        </div>
      </div>
    </RouterLink>
    <HugButton
      v-if="!isMe"
      :user-id="user.id"
      :hug-state="user.hugState"
      :username="user.display_name || user.username"
      size="sm"
      tone="quiet"
    />
    <p v-if="isVip && user.promotion_message" class="col-span-full text-sm wrap-anywhere">
      {{ user.promotion_message }}
    </p>
  </article>
</template>
<style scoped>
.contact {
  display: grid;
  grid-template-columns: minmax(0, 1fr) auto;
  align-items: center;
  gap: 10px;
  padding-block: 15px;
  border-top: 1px solid var(--border);
}
.identity {
  display: flex;
  align-items: center;
  gap: 12px;
  min-width: 0;
}
.identity:hover strong {
  color: var(--acid);
}
.meta {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 4px 8px;
  font-size: 13px;
  overflow-wrap: anywhere;
}
.meta:not(:empty) {
  margin-top: 3px;
}
.meta > * {
  max-width: 100%;
}
.promoted {
  border-color: color-mix(in srgb, var(--acid) 45%, transparent);
}
@media (max-width: 370px) {
  .identity {
    gap: 7px;
  }
  .contact {
    gap: 6px;
  }
  .meta {
    font-size: 12px;
  }
}

@media (hover: hover) and (prefers-reduced-motion: no-preference) {
  .identity > span:first-child {
    transition:
      scale 300ms var(--ease-settle),
      rotate 300ms var(--ease-settle);
  }
  .identity:hover > span:first-child {
    scale: 1.06;
    rotate: -4deg;
  }
  .identity strong {
    transition: color 180ms;
  }
}
</style>
