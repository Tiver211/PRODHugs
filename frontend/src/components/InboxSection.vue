<script setup lang="ts">
import { ref, computed } from 'vue'
import { toast } from 'vue-sonner'
import { useHugsStore } from '@/stores/hugs'
import { hugSuggestionPhrase } from '@/lib/utils'
import { profileLink } from '@/lib/profileLink'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { Button } from '@/components/ui/button'
import { Badge } from '@/components/ui/badge'
import { Avatar, AvatarFallback } from '@/components/ui/avatar'
import LottiPair from '@/components/LottiPair.vue'

const hugsStore = useHugsStore()
const acceptingId = ref<string | null>(null)
const decliningId = ref<string | null>(null)

const inbox = computed(() => hugsStore.inbox)
const count = computed(() => hugsStore.inboxCount)

function relativeTime(dateStr: string): string {
  const diff = Math.floor((Date.now() - new Date(dateStr).getTime()) / 1000)
  if (diff < 60) return 'только что'
  if (diff < 3600) return `${Math.floor(diff / 60)} мин. назад`
  if (diff < 86400) return `${Math.floor(diff / 3600)} ч. назад`
  return new Date(dateStr).toLocaleDateString('ru-RU', {
    day: 'numeric',
    month: 'short',
  })
}

function initials(username: string): string {
  return username.slice(0, 2).toUpperCase()
}

async function accept(item: (typeof inbox.value)[number]) {
  if (acceptingId.value || decliningId.value) return
  acceptingId.value = item.id

  try {
    await hugsStore.acceptHug(item.id)
    toast.success(`Обнимашка с ${item.giver_display_name || item.giver_username} принята!`)
  } catch (e: unknown) {
    const err = e as { response?: { data?: { code?: string; message?: string } } }
    const code = err.response?.data?.code
    if (code === 'HUG_EXPIRED') {
      toast.error('Это объятие истекло')
    } else if (code === 'HUG_NOT_PENDING') {
      toast.error('Это объятие было отменено')
    } else {
      toast.error(err.response?.data?.message || 'Не удалось принять обнимашку')
    }
  } finally {
    acceptingId.value = null
  }
}

async function decline(item: (typeof inbox.value)[number]) {
  if (acceptingId.value || decliningId.value) return
  decliningId.value = item.id
  try {
    await hugsStore.declineHug(item.id)
    toast('Обнимашка отклонена')
  } catch (e: unknown) {
    const err = e as { response?: { data?: { message?: string } } }
    toast.error(err.response?.data?.message || 'Не удалось отклонить обнимашку')
  } finally {
    decliningId.value = null
  }
}

function beforeLeave(el: Element) {
  el.setAttribute('inert', '')
  if (acceptingId.value && el.getAttribute('data-invitation') === acceptingId.value)
    el.classList.add('accepted')
}
</script>

<template>
  <Card>
    <CardHeader>
      <CardTitle class="flex items-center gap-2 text-base">
        Предложения обняться
        <Badge
          v-if="count > 0"
          variant="secondary"
          class="bg-prod-yellow/15 text-prod-yellow border-prod-yellow/20"
        >
          {{ count }}
        </Badge>
      </CardTitle>
    </CardHeader>
    <CardContent>
      <TransitionGroup name="inbox" @before-leave="beforeLeave">
        <div
          v-for="item in inbox"
          :key="item.id"
          class="slot"
          :id="'invite-' + item.id"
          :class="{ highlighted: $route.hash === '#invite-' + item.id }"
          :data-invitation="item.id"
        >
          <div class="clip">
            <div class="invite rounded-2xl border">
              <div class="body flex flex-wrap items-center gap-3 p-3">
                <Avatar class="size-9 shrink-0">
                  <AvatarFallback class="text-xs">
                    {{ initials(item.giver_display_name || item.giver_username) }}
                  </AvatarFallback>
                </Avatar>
                <div class="min-w-0 flex-1 basis-32 wrap-anywhere">
                  <div class="text-sm">
                    <RouterLink
                      :to="profileLink(item.giver_username, item.giver_id)"
                      class="font-medium hover:underline"
                    >
                      {{ item.giver_display_name || item.giver_username }}
                    </RouterLink>
                    <span class="text-muted-foreground">
                      {{ ' ' + hugSuggestionPhrase(item.hug_type) }}
                    </span>
                  </div>
                  <p
                    v-if="item.comment"
                    class="mt-1 max-h-20 overflow-y-auto rounded bg-muted/50 px-2 py-1 text-xs leading-relaxed text-muted-foreground whitespace-pre-wrap [overflow-wrap:anywhere]"
                  >
                    {{ item.comment }}
                  </p>
                  <span class="text-[10px] text-muted-foreground">
                    {{ relativeTime(item.created_at) }}
                  </span>
                </div>
                <div class="ml-auto flex shrink-0 gap-1.5">
                  <Button
                    variant="yellow"
                    size="sm"
                    class="min-h-9 rounded-xl"
                    :disabled="acceptingId === item.id"
                    @click="accept(item)"
                  >
                    Обняться
                  </Button>
                  <Button
                    variant="ghost"
                    size="sm"
                    class="min-h-9 rounded-xl"
                    :disabled="decliningId === item.id"
                    @click="decline(item)"
                  >
                    Отклонить
                  </Button>
                </div>
              </div>
              <div class="celebrate" aria-hidden="true"><LottiPair /></div>
            </div>
          </div>
        </div>
        <div v-if="!inbox.length" key="empty" class="slot empty">
          <div class="clip">
            <div class="text-center text-sm text-muted-foreground">Пока нет новых приглашений</div>
          </div>
        </div>
      </TransitionGroup>
    </CardContent>
  </Card>
</template>

<style scoped>
.slot {
  display: grid;
  grid-template-rows: 1fr;
  min-width: 0;
}
.slot.highlighted .invite {
  border-color: var(--lilac);
}
.clip {
  min-height: 0;
  overflow: clip;
}
.invite {
  position: relative;
  margin: 4px 0;
  overflow: hidden;
}
.celebrate {
  display: none;
}
@media (prefers-reduced-motion: no-preference) {
  /* The outgoing row stays in flow. Its height and the empty state's height
     interpolate together, even when the comment wraps onto several lines. */
  .inbox-enter-active,
  .inbox-leave-active {
    transition:
      grid-template-rows 360ms cubic-bezier(0.4, 0, 0.15, 1),
      opacity 210ms ease;
  }
  .inbox-enter-from,
  .inbox-leave-to {
    grid-template-rows: 0fr;
    opacity: 0;
  }
  .inbox-enter-active {
    transition-delay: 0ms, 100ms;
  }
  .inbox-leave-active:not(.accepted) .invite {
    transition: transform 300ms var(--ease-arrive);
  }
  .inbox-leave-to:not(.accepted) .invite {
    transform: translateX(-12px) rotate(-1deg);
  }
  .accepted.inbox-leave-active {
    transition-delay: 580ms, 560ms;
  }
  [data-slot='card-content']:has(.accepted.inbox-leave-active) .empty.inbox-enter-active {
    transition-delay: 580ms, 680ms;
  }
  .accepted .body {
    animation: release 180ms ease-in forwards;
  }
  .accepted .celebrate {
    display: block;
    position: absolute;
    inset: 0;
    color: var(--acid);
    background: var(--card);
    animation: reveal 180ms var(--ease-arrive) both;
  }
  .celebrate .duet {
    position: absolute;
    left: 50%;
    top: 50%;
    translate: -50% -50%;
    height: min(72%, 82px);
    width: auto;
  }
}
@keyframes release {
  to {
    opacity: 0;
    translate: 0 -6px;
  }
}
@keyframes reveal {
  from {
    opacity: 0;
  }
}
</style>
