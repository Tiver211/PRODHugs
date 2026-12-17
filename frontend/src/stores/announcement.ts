import { defineStore } from 'pinia'
import { ref } from 'vue'
import { toast } from 'vue-sonner'
import { announcementsApi, type AdminAnnouncement } from '@/api/client'

export type Announcement = Omit<AdminAnnouncement, 'active'>

export const useAnnouncementStore = defineStore('announcement', () => {
  const active = ref<Announcement | null>(null)
  const dismissing = ref(false)
  let session = 0
  let revision = 0

  function reset() {
    session++
    revision++
    active.value = null
    dismissing.value = false
  }

  async function fetchActive() {
    const request = ++revision
    try {
      const res = await announcementsApi.getActive()
      if (request === revision) active.value = res.status === 204 ? null : res.data
    } catch {
      // Keep the last confirmed banner on a transient connection failure.
    }
  }

  async function dismiss() {
    const id = active.value?.id
    if (!id || dismissing.value) return
    const account = session
    dismissing.value = true
    try {
      await announcementsApi.dismiss(id)
      if (account === session && active.value?.id === id) {
        active.value = null
        await fetchActive()
      }
    } catch {
      if (account === session) toast.error('Не удалось скрыть объявление. Попробуй ещё раз.')
    } finally {
      if (account === session) dismissing.value = false
    }
  }

  return { active, dismissing, fetchActive, dismiss, reset }
})
