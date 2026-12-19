<script setup lang="ts">
import { ref, computed } from 'vue'
import { toast } from 'vue-sonner'
import { useHugsStore } from '@/stores/hugs'
import { hugSuggestionPhrase } from '@/lib/utils'
import { profileLink } from '@/lib/profileLink'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { Button } from '@/components/ui/button'
import PersonAvatar from '@/components/PersonAvatar.vue'
import MotionNumber from '@/components/MotionNumber.vue'
import LottiPair from '@/components/LottiPair.vue'

const emit = defineEmits<{ accepted: [id: string] }>()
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

async function accept(item: (typeof inbox.value)[number]) {
  if (acceptingId.value || decliningId.value) return
  acceptingId.value = item.id

  try {
    await hugsStore.acceptHug(item.id)
    emit('accepted', item.id)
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
        <MotionNumber v-if="count" :value="count" class="count" />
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
            <div class="invite">
              <div class="body">
                <PersonAvatar
                  class="size-10 text-sm"
                  :user="{
                    id: item.giver_id,
                    username: item.giver_username,
                    display_name: item.giver_display_name,
                  }"
                />
                <div class="message">
                  <RouterLink :to="profileLink(item.giver_username, item.giver_id)">
                    {{ item.giver_display_name || item.giver_username }}
                  </RouterLink>
                  {{ ' ' + hugSuggestionPhrase(item.hug_type) }}
                  <p v-if="item.comment">{{ item.comment }}</p>
                </div>
                <time :datetime="item.created_at">{{ relativeTime(item.created_at) }}</time>
                <div
                  class="respond"
                  :aria-busy="acceptingId === item.id || decliningId === item.id"
                >
                  <Button
                    variant="yellow"
                    size="sm"
                    class="min-h-10 rounded-xl px-4"
                    :disabled="!!acceptingId || !!decliningId"
                    @click="accept(item)"
                  >
                    Обняться
                  </Button>
                  <Button
                    variant="ghost"
                    size="sm"
                    class="min-h-10 rounded-xl"
                    :disabled="!!acceptingId || !!decliningId"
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
.count {
  font-size: 0.9em;
  color: var(--acid);
}
.body {
  display: grid;
  grid-template-columns: auto minmax(0, 1fr) auto;
  align-items: start;
  gap: 12px;
  padding: 14px 0;
}
.message {
  align-self: center;
  font-size: 15px;
  color: var(--muted-foreground);
  overflow-wrap: anywhere;
}
.message a {
  color: var(--foreground);
  font-weight: 620;
  transition: color 160ms;
}
.message a:hover,
.highlighted .message a {
  color: var(--acid);
}
.message p {
  margin-top: 8px;
  border-left: 2px solid var(--lilac);
  padding-left: 10px;
  color: var(--foreground);
  font-size: 14px;
  white-space: pre-wrap;
  max-height: 6em;
  overflow: auto;
}
time {
  font-size: 12px;
  color: var(--muted-foreground);
  padding-top: 2px;
}
.respond {
  display: flex;
  gap: 6px;
  grid-column: 2/-1;
  flex-wrap: wrap;
  align-items: center;
}
.respond button:last-child {
  color: var(--muted-foreground);
}
.slot + .slot:not(.empty) .invite {
  border-top: 1px solid var(--border);
}
.slot:first-child .body {
  padding-top: 4px;
}
.slot:last-child .body {
  padding-bottom: 2px;
}
@media (max-width: 520px) {
  .body {
    grid-template-columns: auto minmax(0, 1fr);
    gap: 9px 12px;
  }
  time {
    grid-area: 2/2;
    padding: 0;
  }
  .respond {
    grid-column: 2;
  }
}
@media (max-width: 375px) {
  .respond {
    grid-column: 1/-1;
  }
}

.clip {
  min-height: 0;
  overflow: clip;
}
.invite {
  position: relative;
  padding: 2px;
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
    transform: translateX(-8px);
  }
  .inbox-enter-active .body {
    animation: read-in 390ms var(--ease-arrive) both;
  }
  @keyframes read-in {
    from {
      transform: translateY(-8px);
    }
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
