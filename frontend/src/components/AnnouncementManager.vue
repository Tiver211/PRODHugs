<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref, watch } from 'vue'
import { toast } from 'vue-sonner'
import { adminApi, type AdminAnnouncement } from '@/api/client'
import { useWebSocket } from '@/composables/useWebSocket'
import { useAnnouncementStore } from '@/stores/announcement'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { Button } from '@/components/ui/button'
import { Label } from '@/components/ui/label'
import { Textarea } from '@/components/ui/textarea'
import { Skeleton } from '@/components/ui/skeleton'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'

const store = useAnnouncementStore()
const ws = useWebSocket()
const items = ref<AdminAnnouncement[]>([])
const current = computed(() => items.value.find((a) => a.active))
const archive = computed(() => items.value.filter((a) => !a.active))
const editing = ref<AdminAnnouncement>()
const text = ref('')
const message = computed(() => text.value.trim())
const count = computed(() => Array.from(message.value).length)
const loading = ref(true)
const busy = ref(false)
const failed = ref(false)
const error = ref('')
const stale = computed(
  () =>
    editing.value &&
    (editing.value.id !== current.value?.id || editing.value.message !== current.value?.message),
)
const canSave = computed(
  () =>
    !busy.value &&
    !failed.value &&
    !loading.value &&
    !stale.value &&
    count.value > 0 &&
    count.value <= 500 &&
    message.value !== editing.value?.message,
)
const date = new Intl.DateTimeFormat('ru-RU', { dateStyle: 'medium', timeStyle: 'short' })
let request = 0

async function load() {
  const id = ++request
  try {
    const res = await adminApi.listAnnouncements()
    if (id === request) {
      items.value = res.data
      failed.value = false
    }
  } catch {
    if (id === request) failed.value = true
  } finally {
    if (id === request) loading.value = false
  }
}
onMounted(load)
onUnmounted(ws.on('announcement_changed', () => void load()))
watch(ws.connected, (ok) => {
  if (ok) void load()
})

function compose(item?: AdminAnnouncement) {
  editing.value = item?.active ? item : undefined
  text.value = item?.message ?? ''
  error.value = ''
  if (item) document.getElementById('announcement-message')?.focus()
}

type Action = 'delete' | 'withdraw' | 'replace'
const confirmation = ref<{ action: Action; item: AdminAnnouncement }>()
const titles = {
  delete: 'Удалить объявление навсегда?',
  withdraw: 'Снять объявление с показа?',
  replace: 'Заменить текущее объявление?',
}
const labels = { delete: 'Удалить', withdraw: 'Снять с показа', replace: 'Заменить' }
async function execute() {
  if (busy.value) return
  const pending = confirmation.value
  confirmation.value = undefined
  if (pending?.action === 'replace' && pending.item.id !== current.value?.id) {
    error.value = 'Публикация изменилась. Проверь текст и подтверди замену ещё раз.'
    return
  }
  busy.value = true
  error.value = ''
  try {
    if (pending && pending.action !== 'replace') {
      const { item, action } = pending
      if (action === 'delete') await adminApi.deleteAnnouncement(item.id)
      else await adminApi.updateAnnouncement(item.id, item.message, false)
      toast.success(action === 'delete' ? 'Объявление удалено' : 'Объявление перенесено в архив')
    } else {
      if (editing.value) await adminApi.updateAnnouncement(editing.value.id, message.value, true)
      else await adminApi.createAnnouncement(message.value)
      toast.success(editing.value ? 'Изменения сохранены' : 'Объявление опубликовано')
      compose()
    }
    await Promise.all([load(), store.fetchActive()])
  } catch {
    error.value = 'Не удалось выполнить действие. Проверь публикации и попробуй ещё раз.'
    await load()
  } finally {
    busy.value = false
  }
}
function save() {
  if (!canSave.value) return
  if (!editing.value && current.value)
    confirmation.value = { action: 'replace', item: current.value }
  else void execute()
}
</script>

<template>
  <Card class="min-w-0">
    <CardHeader><CardTitle class="text-xl">Объявления</CardTitle></CardHeader>
    <CardContent class="space-y-5">
      <Skeleton v-if="loading" class="h-24" />
      <div v-else-if="failed" role="alert">
        Не удалось загрузить объявления.
        <Button variant="link" @click="load">Повторить</Button>
      </div>
      <template v-else>
        <section v-if="current" class="space-y-2">
          <p class="text-sm text-muted-foreground">
            На сайте с {{ date.format(new Date(current.created_at)) }}
          </p>
          <p class="whitespace-pre-wrap [overflow-wrap:anywhere]">{{ current.message }}</p>
          <div class="flex flex-wrap gap-2" v-if="!editing">
            <Button variant="secondary" :disabled="busy || !!text" @click="compose(current)"
              >Изменить</Button
            >
            <Button
              variant="outline"
              :disabled="busy"
              @click="confirmation = { action: 'withdraw', item: current }"
              >Снять с показа</Button
            >
            <Button
              variant="destructive"
              :disabled="busy"
              @click="confirmation = { action: 'delete', item: current }"
              >Удалить</Button
            >
          </div>
        </section>
        <p v-else class="text-sm text-muted-foreground">Сейчас на сайте нет объявлений.</p>
      </template>
      <form class="space-y-3" @submit.prevent="save">
        <div class="flex justify-between gap-2">
          <Label for="announcement-message">{{
            editing ? 'Правка объявления' : 'Новое объявление'
          }}</Label>
          <span
            class="text-sm tabular-nums"
            :class="count > 500 ? 'text-red-400' : 'text-muted-foreground'"
            >{{ count }} / 500</span
          >
        </div>
        <Textarea
          id="announcement-message"
          v-model="text"
          class="min-h-24"
          :disabled="busy"
          aria-describedby="announcement-help"
          :aria-invalid="count > 500"
        />
        <p id="announcement-help" class="text-sm text-muted-foreground">
          {{
            editing
              ? 'Кто уже закрыл объявление, не увидит правку. Дата публикации сохранится.'
              : 'Увидят только те, кто зарегистрировался к моменту публикации. Предыдущее объявление уйдёт в архив.'
          }}
        </p>
        <p v-if="stale" role="alert">Объявление изменилось. Отмени правку и открой его заново.</p>
        <p v-if="count > 500" role="alert">Сократи текст до 500 символов.</p>
        <p v-if="error" role="alert">{{ error }}</p>
        <div class="flex flex-wrap gap-2">
          <Button type="submit" :disabled="!canSave">{{
            busy ? 'Сохраняем…' : editing ? 'Сохранить' : 'Опубликовать'
          }}</Button>
          <Button
            v-if="editing || text"
            type="button"
            variant="ghost"
            :disabled="busy"
            @click="compose()"
            >{{ editing ? 'Отменить' : 'Очистить' }}</Button
          >
        </div>
      </form>
      <details v-if="archive.length && !failed">
        <summary class="cursor-pointer py-2 font-medium">Архив ({{ archive.length }})</summary>
        <div class="max-h-96 space-y-5 overflow-y-auto py-2">
          <article v-for="item in archive" :key="item.id" class="space-y-2">
            <time :datetime="item.created_at" class="text-sm text-muted-foreground">{{
              date.format(new Date(item.created_at))
            }}</time>
            <p class="whitespace-pre-wrap [overflow-wrap:anywhere]">{{ item.message }}</p>
            <div class="flex flex-wrap gap-2">
              <Button
                variant="secondary"
                :disabled="busy || !!text || !!editing"
                @click="compose(item)"
                >Взять за основу</Button
              >
              <Button
                variant="destructive"
                :disabled="busy"
                @click="confirmation = { action: 'delete', item }"
                >Удалить</Button
              >
            </div>
          </article>
        </div>
      </details>
      <Dialog
        :open="!!confirmation"
        @update:open="
          (open) => {
            if (!open) confirmation = undefined
          }
        "
      >
        <DialogContent v-if="confirmation">
          <DialogHeader>
            <DialogTitle>{{ titles[confirmation.action] }}</DialogTitle>
            <DialogDescription>{{
              confirmation.action === 'delete'
                ? 'Восстановить текст будет нельзя.'
                : 'Это объявление останется в архиве.'
            }}</DialogDescription>
          </DialogHeader>
          <p class="max-h-[35dvh] overflow-y-auto whitespace-pre-wrap [overflow-wrap:anywhere]">
            {{ confirmation.item.message }}
          </p>
          <DialogFooter>
            <Button variant="outline" @click="confirmation = undefined">Отмена</Button>
            <Button
              :variant="confirmation.action === 'delete' ? 'destructive' : 'default'"
              @click="execute"
              >{{ labels[confirmation.action] }}</Button
            >
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </CardContent>
  </Card>
</template>
