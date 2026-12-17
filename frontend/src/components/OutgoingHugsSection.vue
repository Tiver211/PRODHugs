<script setup lang="ts">
import { ref, computed } from 'vue'
import { Heart, X, Plus, Coins } from 'lucide-vue-next'
import { toast } from 'vue-sonner'
import { useHugsStore } from '@/stores/hugs'
import { useAuthStore } from '@/stores/auth'
import { suggestVerb } from '@/lib/utils'
import { profileLink } from '@/lib/profileLink'
import { Button } from '@/components/ui/button'

const hugsStore = useHugsStore()
const auth = useAuthStore()
const cancellingId = ref<string | null>(null)
const buying = ref(false)

const outgoing = computed(() => hugsStore.outgoingHugs)
const slots = computed(() => hugsStore.slotInfo)
// The backend reports next_slot_cost as null once the user is at MaxHugSlots.
// Use a loose `!= null` check so an *undefined* (e.g. while the first
// fetch is still in flight) doesn't render the button either — otherwise
// users at max briefly see "Купить слот" before the response lands.
const canBuy = computed(() => slots.value.next_slot_cost != null)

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
  if (buying.value) return
  buying.value = true
  try {
    await hugsStore.buySlot()
    toast.success('Слот куплен!')
  } catch (e: unknown) {
    const err = e as { response?: { data?: { message?: string } } }
    toast.error(err.response?.data?.message || 'Не удалось купить слот')
  } finally {
    buying.value = false
  }
}
</script>

<template>
  <section class="outgoing">
    <div class="flex flex-wrap gap-3 items-center justify-between">
      <div>
        <h2 class="font-semibold">Исходящие обнимашки</h2>
        <p class="text-sm text-muted-foreground">
          Занято слотов {{ outgoing.length }} из {{ slots.total_slots }}
        </p>
      </div>
      <Button v-if="canBuy" variant="secondary" class="gap-2" :disabled="buying" @click="buySlot">
        <Plus />{{ buying ? 'Покупаем…' : 'Купить слот' }}
        <span class="inline-flex items-center gap-1 text-primary"
          ><Coins /> {{ slots.next_slot_cost }}</span
        >
      </Button>
    </div>
    <div v-for="hug in outgoing" :key="hug.id" class="mt-3 flex items-center gap-2.5">
      <Heart class="size-3.5 shrink-0 text-prod-yellow" />
      <div class="min-w-0 flex-1 wrap-anywhere text-sm">
        <span class="text-muted-foreground">
          Ты {{ suggestVerb(auth.user?.gender) }} обняться
        </span>
        <RouterLink
          :to="profileLink(hug.receiver_username, hug.receiver_id)"
          class="font-medium hover:underline"
        >
          {{ hug.receiver_display_name || hug.receiver_username }}
        </RouterLink>
        <span class="ml-1.5 text-[10px] text-muted-foreground">
          {{ relativeTime(hug.created_at) }}
        </span>
      </div>
      <Button
        variant="ghost"
        size="sm"
        aria-label="Отменить приглашение"
        class="size-8 shrink-0 p-0"
        :disabled="cancellingId === hug.id"
        @click="cancel(hug.id)"
      >
        <X class="size-3.5" />
      </Button>
    </div>
  </section>
</template>
<style scoped>
.outgoing {
  padding-block: 4px;
}
</style>
