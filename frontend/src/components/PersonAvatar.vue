<script setup lang="ts">
import { computed } from 'vue'
import { Avatar, AvatarFallback } from '@/components/ui/avatar'
import { useOnlineStore } from '@/stores/online'

const props = defineProps<{
  user: { id: string; username: string; display_name?: string | null }
}>()
const online = useOnlineStore()
// Keep each person's colour stable across search, sorting and profile navigation.
const colours = ['var(--lilac)', '#c9e6d6', '#f4d4bd', '#ccdff7']
const colour = computed(
  () =>
    colours[Array.from(props.user.id).reduce((n, c) => n + c.charCodeAt(0), 0) % colours.length],
)
const initials = computed(() =>
  Array.from(props.user.display_name?.trim() || props.user.username)
    .slice(0, 2)
    .join('')
    .toUpperCase(),
)
</script>
<template>
  <span class="relative inline-flex shrink-0">
    <Avatar class="size-full">
      <AvatarFallback
        :style="{ backgroundColor: colour, fontSize: 'inherit' }"
        aria-hidden="true"
        >{{ initials }}</AvatarFallback
      >
    </Avatar>
    <span
      v-if="online.isOnline(user.id)"
      role="img"
      aria-label="В сети"
      class="absolute bottom-0 right-0 size-3 rounded-full border-2 border-background bg-emerald-400"
    />
  </span>
</template>
