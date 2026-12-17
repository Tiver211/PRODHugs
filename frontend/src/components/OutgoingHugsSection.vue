<script setup lang="ts">
import { ref, computed } from 'vue'
import { Coins, ArrowRight } from 'lucide-vue-next'
import { toast } from 'vue-sonner'
import { useHugsStore } from '@/stores/hugs'
import PersonAvatar from './PersonAvatar.vue'
import {
  Dialog,
  DialogContent,
  DialogTitle,
  DialogDescription,
  DialogHeader,
} from '@/components/ui/dialog'
import { plural } from '@/lib/utils'
import { profileLink } from '@/lib/profileLink'
import { Button } from '@/components/ui/button'

const hugsStore = useHugsStore()
const cancellingId = ref<string | null>(null)
const buying = ref(false)

const outgoing = computed(() => hugsStore.outgoingHugs)
const slots = computed(() => hugsStore.slotInfo)
const free = computed(() => Math.max(0, slots.value.total_slots - outgoing.value.length))
const cost = computed(() => slots.value.next_slot_cost)
const affordable = computed(
  () => cost.value != null && (hugsStore.balance?.amount ?? 0) >= cost.value,
)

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

async function cancel(hugId: string) {
  if (cancellingId.value) return
  cancellingId.value = hugId
  try {
    await hugsStore.cancelOutgoing(hugId)
    toast('Предложение отменено')
  } catch (e: unknown) {
    const err = e as { response?: { data?: { message?: string } } }
    toast.error(err.response?.data?.message || 'Не удалось отменить')
  } finally {
    cancellingId.value = null
  }
}

async function buySlot() {
  if (buying.value || !affordable.value) return
  buying.value = true
  try {
    await hugsStore.buySlot()
    toast.success('Теперь можно отправить ещё одно приглашение')
  } catch (e: unknown) {
    const err = e as { response?: { data?: { message?: string } } }
    toast.error(err.response?.data?.message || 'Не удалось купить место')
  } finally {
    buying.value = false
  }
}
</script>

<template>
  <Dialog v-model:open="hugsStore.outgoingOpen">
    <DialogContent class="outgoing sm:max-w-lg">
      <DialogHeader class="text-left">
        <DialogTitle>Исходящие приглашения</DialogTitle>
        <DialogDescription
          >Каждое приглашение занимает одно место до ответа, отмены или истечения
          срока.</DialogDescription
        >
      </DialogHeader>
      <div aria-live="polite">
        <div class="flex items-center justify-between gap-2 text-sm">
          <b>Без ответа · {{ outgoing.length }}</b
          ><span :class="free ? 'text-muted-foreground' : 'text-primary'"
            >Свободно {{ free }} из {{ slots.total_slots }}</span
          >
        </div>
        <div class="flex gap-1.5 mt-3" aria-hidden="true">
          <span
            v-for="i in slots.total_slots"
            :key="i"
            class="h-1.5 rounded-full flex-1 transition-colors"
            :class="i <= outgoing.length ? 'bg-primary' : 'bg-white/15'"
          />
        </div>
      </div>
      <div v-if="outgoing.length">
        <p v-if="!free" class="text-sm text-muted-foreground mb-2">
          Чтобы освободить место, дождись ответа или отмени приглашение.
        </p>
        <ul class="divide-y">
          <li
            v-for="hug in outgoing"
            :key="hug.id"
            class="flex gap-2 items-center justify-between py-2"
          >
            <RouterLink
              @click="hugsStore.outgoingOpen = false"
              class="flex items-center min-w-0 gap-3 hover:text-primary"
              :to="profileLink(hug.receiver_username, hug.receiver_id)"
            >
              <PersonAvatar
                class="size-10 text-xs"
                :user="{
                  id: hug.receiver_id,
                  username: hug.receiver_username,
                  display_name: hug.receiver_display_name,
                }"
              />
              <span class="min-w-0"
                ><span class="block truncate font-semibold">{{
                  hug.receiver_display_name || hug.receiver_username
                }}</span>
                <span class="block text-xs text-muted-foreground">{{
                  relativeTime(hug.created_at)
                }}</span></span
              >
            </RouterLink>
            <button
              class="min-h-11 text-sm text-muted-foreground hover:text-destructive"
              :aria-label="'Отменить приглашение для @' + hug.receiver_username"
              :disabled="!!cancellingId"
              @click="cancel(hug.id)"
            >
              {{ cancellingId === hug.id ? 'Отменяем…' : 'Отменить' }}
            </button>
          </li>
        </ul>
      </div>
      <p v-else class="text-sm text-muted-foreground">Все места свободны. Выбери, кого обнять.</p>
      <div class="border-t pt-4 grid gap-2">
        <template v-if="cost != null">
          <div class="flex gap-2 items-center justify-between flex-wrap">
            <strong class="flex gap-2 items-center text-sm"
              >Лимит {{ slots.total_slots }} <ArrowRight :size="15" />
              {{ plural(slots.total_slots + 1, 'место', 'места', 'мест') }}</strong
            >
            <Button
              variant="secondary"
              class="min-h-11 w-full rounded-xl sm:w-auto"
              :disabled="buying || !affordable"
              @click="buySlot"
            >
              {{ buying ? 'Покупаем…' : 'Купить место за ' + cost }}
              <Coins class="text-primary" />
            </Button>
          </div>
          <p class="text-sm text-muted-foreground">
            Дополнительное место останется у тебя навсегда.
          </p>
          <p v-if="!affordable && hugsStore.balance" class="text-sm text-destructive">
            Не хватает
            {{ plural(cost - hugsStore.balance.amount, 'обнимани', 'обнимань', 'обнимань') }}
          </p>
        </template>
        <p v-else class="text-sm text-muted-foreground">
          У тебя максимум мест — {{ slots.total_slots }}.
        </p>
      </div>
    </DialogContent>
  </Dialog>
</template>
<style scoped>
.outgoing {
  max-height: calc(100dvh - 2rem);
  overflow-y: auto;
  overscroll-behavior: contain;
}
</style>
