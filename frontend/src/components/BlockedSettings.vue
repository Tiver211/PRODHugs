<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { toast } from 'vue-sonner'
import { useHugsStore, type BlockedUser } from '@/stores/hugs'
import { profileLink } from '@/lib/profileLink'
import PersonAvatar from '@/components/PersonAvatar.vue'
const hugsStore = useHugsStore()
const failed = ref(false)
const blockedUsers = ref<BlockedUser[]>([])
const loadingBlocked = ref(false)
const unblockingId = ref<string | null>(null)

async function fetchBlocked() {
  failed.value = false
  loadingBlocked.value = true
  try {
    blockedUsers.value = await hugsStore.getBlockedUsers()
  } catch {
    failed.value = true
  } finally {
    loadingBlocked.value = false
  }
}

async function unblock(userId: string) {
  if (unblockingId.value) return
  unblockingId.value = userId
  try {
    await hugsStore.unblockUser(userId)
    blockedUsers.value = blockedUsers.value.filter((u) => u.id !== userId)
    toast.success('Пользователь разблокирован')
  } catch {
    toast.error('Не удалось разблокировать')
  } finally {
    unblockingId.value = null
  }
}

onMounted(fetchBlocked)
</script>
<template>
  <section>
    <div>
      <h2>Блокировки</h2>
      <p class="mt-2">Здесь можно снова разрешить человеку отправлять тебе объятия.</p>
    </div>
    <p v-if="loadingBlocked" role="status">Загружаем список…</p>
    <p v-else-if="failed" role="alert">
      Не удалось загрузить список.
      <button class="text-primary" @click="fetchBlocked">Повторить</button>
    </p>
    <p v-else-if="!blockedUsers.length" class="border-t pt-6">Заблокированных пользователей нет.</p>
    <ul v-else>
      <li
        v-for="user in blockedUsers"
        :key="user.id"
        class="flex items-center justify-between gap-3 border-t py-3"
      >
        <RouterLink
          :to="profileLink(user.username, user.id)"
          class="flex min-w-0 items-center gap-2 hover:text-primary"
          ><PersonAvatar :user="user" class="size-10 text-xs" /><span class="min-w-0"
            ><span class="block truncate font-medium">{{ user.display_name || user.username }}</span
            ><span class="block truncate text-xs text-muted-foreground"
              >@{{ user.username }}</span
            ></span
          ></RouterLink
        >
        <button
          class="min-h-11 text-sm text-primary hover:underline"
          :disabled="!!unblockingId"
          @click="unblock(user.id)"
        >
          {{ unblockingId === user.id ? 'Подожди…' : 'Разблокировать' }}
        </button>
      </li>
    </ul>
  </section>
</template>
