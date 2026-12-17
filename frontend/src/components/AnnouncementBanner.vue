<script setup lang="ts">
import { useAnnouncementStore } from '@/stores/announcement'
import { X, Megaphone } from 'lucide-vue-next'
import { Button } from '@/components/ui/button'

const store = useAnnouncementStore()
</script>

<template>
  <Teleport to="body">
    <Transition name="notice">
      <aside
        v-if="store.active"
        :key="store.active.id"
        role="status"
        aria-label="Объявление"
        class="notice fixed inset-x-4 z-40 mx-auto max-w-md rounded-2xl border bg-popover p-4 text-popover-foreground shadow-lg"
      >
        <div class="flex items-center gap-2 pr-10 text-sm font-semibold">
          <Megaphone class="size-4 text-primary" aria-hidden="true" />
          Объявление
        </div>
        <Button
          variant="ghost"
          size="icon"
          class="absolute top-1 right-1 size-11"
          aria-label="Скрыть объявление"
          :disabled="store.dismissing"
          @click="store.dismiss()"
        >
          <X />
        </Button>
        <p
          class="mt-2 max-h-[35dvh] overflow-y-auto text-sm leading-relaxed whitespace-pre-wrap [overflow-wrap:anywhere]"
        >
          {{ store.active.message }}
        </p>
      </aside>
    </Transition>
  </Teleport>
</template>

<style scoped>
.notice {
  bottom: calc(5.5rem + env(safe-area-inset-bottom));
}
@media (min-width: 920px) {
  .notice {
    bottom: 1.5rem;
  }
}
@media (prefers-reduced-motion: no-preference) {
  .notice-enter-active,
  .notice-leave-active {
    transition:
      opacity 160ms ease,
      transform 160ms ease;
  }
  .notice-enter-from,
  .notice-leave-to {
    opacity: 0;
    transform: translateY(8px);
  }
}
</style>
