<script setup lang="ts">
import { computed, ref, onMounted, onUnmounted, watch, nextTick } from 'vue'
import { useEventListener, usePreferredReducedMotion } from '@vueuse/core'
import { useRouter } from 'vue-router'
import { ArrowDown, ArrowUp, RotateCcw, Volume2, VolumeX, Download, X } from 'lucide-vue-next'
import { toast } from 'vue-sonner'
import type { Summary } from '@/recap/insights'
import { plural } from '@/lib/utils'
import { makeStories, dateLabel, monthNames } from '@/recap/insights'
import StoryMoment from '@/recap/StoryMoment.vue'
import RecapMemories from '@/recap/RecapMemories.vue'
import StoryArrow from '@/recap/StoryArrow.vue'
import { drawSnow, renderCard } from '@/recap/art'
import { enterStory } from '@/recap/motion'
import { useSoundtrack } from '@/recap/useSoundtrack'
import RibbonCanvas from '@/recap/RibbonCanvas.vue'
import hug from '@/assets/recap/newhug.png'
import wave from '@/assets/recap/newwave.png'
import friend from '@/assets/recap/newfriend.png'
import face from '@/assets/recap/newface.png'

const { name, data } = defineProps<{ name: string; data: Summary }>()
const stories = makeStories(data)
const labels = stories.map((item) => item.title)
const router = useRouter()
const last = labels.length - 1
const months =
  'Январь Февраль Март Апрель Май Июнь Июль Август Сентябрь Октябрь Ноябрь Декабрь'.split(' ')
const peak = (values: number[]) => values.indexOf(Math.max(...values))
const total = data.months.reduce((sum, n) => sum + n, 0)
const pairTotal = data.friend.sent + data.friend.received
const streak = data.streak.length
const bestMonth = peak(data.months)
const streakDates =
  streak <= 14
    ? data.streak.days
    : [...data.streak.days.slice(0, 6), '…', ...data.streak.days.slice(-7)]
const month = ref(bestMonth)
const selected = computed(() => data.months[month.value]!)
const delta = computed(() => selected.value - (data.months[month.value - 1] ?? selected.value))
const scene = ref(0)
const current = computed(() => stories[scene.value]!)
const preset = computed(() => current.value.preset)
const quarter = ref(0)
const reunited = ref(false)
const weekend = ref(false)
const hours = computed(() => (weekend.value ? data.weekends : data.weekdays))
const hour = computed(() => peak(hours.value))
const peakCount = computed(() => hours.value[hour.value] ?? 0)
const sound = useSoundtrack(data.musicStats, preset)
const { enabled, drift } = sound
const reduced = usePreferredReducedMotion()
const sky = ref<HTMLCanvasElement>()
const page = ref<HTMLElement>()
const count = ref(total)
let frame = 0
let stopEntrance: (() => void) | undefined
let stopSnow: (() => void) | undefined
onMounted(() => {
  if (reduced.value !== 'reduce') stopEntrance = enterStory(page.value!, true)
  stopSnow = drawSnow(sky.value!, reduced.value === 'reduce')
})
onUnmounted(() => {
  stopEntrance?.()
  stopSnow?.()
  cancelAnimationFrame(frame)
})
function show(index: number) {
  if (index < 0 || index >= labels.length || index === scene.value) return
  const forward = index > scene.value
  scene.value = index
  sound.transition(forward)
}
watch(reduced, () => {
  stopSnow?.()
  if (sky.value) stopSnow = drawSnow(sky.value, reduced.value === 'reduce')
  if (reduced.value === 'reduce') {
    stopEntrance?.()
    cancelAnimationFrame(frame)
    count.value = total
  }
})
watch(scene, (index, previous) => {
  stopEntrance?.()
  cancelAnimationFrame(frame)
  count.value = total
  if (reduced.value === 'reduce') return
  if (current.value.id === 'count') {
    count.value = 0
    const start = performance.now()
    function tick(now: number) {
      const t = Math.max(0, Math.min(1, (now - start) / 840))
      count.value = Math.round(total * (1 - (1 - t) ** 3))
      if (t < 1) frame = requestAnimationFrame(tick)
    }
    frame = requestAnimationFrame(tick)
  }
  nextTick(() => {
    if (index !== scene.value || !page.value || reduced.value === 'reduce') return
    stopEntrance = enterStory(page.value, index > previous)
  })
})
function restart() {
  quarter.value = 0
  reunited.value = false
  weekend.value = false
  month.value = bestMonth
  show(0)
}
function bounce(e: MouseEvent) {
  drift(7)
  if (reduced.value !== 'reduce')
    (e.currentTarget as HTMLElement).animate(
      [{ scale: '1' }, { scale: '1.09 .92' }, { scale: '.98 1.04' }, { scale: '1' }],
      { duration: 480 },
    )
}
const cardUrl = ref('')
const failed = ref(false)
let disposed = false
let preparing = false
async function prepareCard() {
  if (cardUrl.value || preparing) return
  preparing = true
  failed.value = false
  try {
    const canvas = await renderCard(data)
    const blob = await new Promise<Blob>((resolve, reject) =>
      canvas.toBlob((value) => (value ? resolve(value) : reject(new Error('PNG encoding failed')))),
    )
    if (disposed) return
    // The production img-src policy allows data: but blocks blob: previews.
    const url = await new Promise<string>((resolve, reject) => {
      const reader = new FileReader()
      reader.onload = () => resolve(reader.result as string)
      reader.onerror = () => reject(reader.error)
      reader.readAsDataURL(blob)
    })
    if (!disposed) cardUrl.value = url
  } catch {
    failed.value = true
    if (!disposed && scene.value === last) toast.error('Не удалось подготовить карточку')
  } finally {
    preparing = false
  }
}
watch(scene, (index) => {
  if (total && index >= last - 1) void prepareCard()
})
onUnmounted(() => {
  disposed = true
})
function changeDay(value: boolean) {
  if (weekend.value === value) return
  weekend.value = value
  drift(value ? 7 : 3)
}
useEventListener(window, 'keydown', (e) => {
  if (e.ctrlKey || e.metaKey || e.altKey) return
  if (e.key === 'Escape') void router.push('/dashboard')
  if (['ArrowRight', 'ArrowDown', 'ArrowUp', 'ArrowLeft'].includes(e.key)) {
    e.preventDefault()
    show(scene.value + (['ArrowRight', 'ArrowDown'].includes(e.key) ? 1 : -1))
  }
})
let start: Touch | undefined
function beginSwipe(event: TouchEvent) {
  cancelSwipe()
  if (event.touches.length === 1) start = event.touches[0]
}
function drag(event: TouchEvent) {
  const finger = event.touches[0]
  if (!start || !finger || !page.value || reduced.value === 'reduce') return
  const dy = finger.clientY - start.clientY
  if (Math.abs(dy) < 8 || Math.abs(dy) <= Math.abs(finger.clientX - start.clientX)) return
  const edge = (scene.value === 0 && dy > 0) || (scene.value === last && dy < 0)
  const distance = (edge ? 16 : 90) * Math.tanh(dy / 155)
  page.value.style.transform = `translateY(${distance}px)`
}
function cancelSwipe() {
  start = undefined
  const el = page.value
  if (!el?.style.transform) return
  const from = el.style.transform
  el.style.removeProperty('transform')
  if (reduced.value !== 'reduce')
    el.animate([{ transform: from }, { transform: 'none' }], { duration: 180, easing: 'ease-out' })
}
function swipe(e: TouchEvent) {
  const end = e.changedTouches[0]
  if (!start || !end || start.identifier !== end.identifier) return cancelSwipe()
  const dy = end.clientY - start.clientY
  const direction = Math.sign(dy)
  const next = scene.value - direction
  if (
    Math.abs(dy) <= 44 ||
    Math.abs(dy) <= Math.abs(end.clientX - start.clientX) * 1.25 ||
    next < 0 ||
    next > last
  )
    return cancelSwipe()
  start = undefined
  page.value?.style.removeProperty('transform')
  show(next)
}
</script>
<template>
  <main class="recap">
    <StoryArrow direction="prev" :disabled="scene === 0" @click="show(scene - 1)" />
    <div
      id="film"
      :data-scene="scene"
      :data-preset="preset"
      @touchstart.passive="beginSwipe"
      @touchmove.passive="drag"
      @touchcancel.passive="cancelSwipe"
      @touchend.passive="swipe"
    >
      <RibbonCanvas :scene="preset" />
      <canvas class="snow" ref="sky" width="720" height="1350" aria-hidden="true" />
      <div class="progress">
        <button
          v-for="(title, i) in labels"
          :key="title"
          :aria-label="title"
          :aria-current="i === scene ? 'step' : undefined"
          @click="show(i)"
        />
      </div>
      <nav>
        <RouterLink to="/dashboard" class="brand"
          ><img src="/mark.svg?v=lotti" alt="" /><b>PROD</b>нимашки</RouterLink
        >
        <div class="tools">
          <button aria-label="Сначала" @click="restart"><RotateCcw /></button>
          <button aria-label="Музыка" :aria-pressed="enabled" @click="sound.toggle">
            <Volume2 v-if="enabled" /><VolumeX v-else />
          </button>
          <RouterLink to="/dashboard" aria-label="Закрыть итоги"><X :size="22" /></RouterLink>
        </div>
      </nav>
      <div ref="page" class="story-page" aria-live="polite">
        <section v-if="current.id === 'cover'" class="cover">
          <img class="mascot" alt="Лотти раскрывает лапки для объятий" :src="hug" @click="bounce" />
          <div class="intro">
            <p>{{ name }}, твой</p>
            <h1>Год<br />объятий</h1>
            <div class="year">{{ data.year }}</div>
          </div>
        </section>
        <section v-else-if="current.id === 'empty'" class="cover">
          <h2>Всё ещё впереди</h2>
          <p>За этот год пока нет объятий. Лотти уже ждёт тебя!</p>
          <img class="mascot" :src="hug" alt="Лотти" />
        </section>
        <section v-else-if="current.moment" :key="current.id">
          <StoryMoment :moment="current.moment" @accent="drift" />
        </section>
        <section v-else-if="current.id === 'count'" class="count">
          <div
            class="num"
            :style="{ fontSize: Math.min(45, 135 / String(total).length) + 'cqw' }"
            :aria-label="String(total)"
          >
            {{ count }}
          </div>
          <img class="metal" alt="" :src="face" /><img class="metal small" alt="" :src="face" />
          <div class="caption">
            <h2>{{ plural(total, 'объятие', 'объятия', 'объятий').split(' ')[1] }}<br />за год</h2>
            <p>
              По твоей инициативе — {{ data.invited }}. По приглашению друзей —
              {{ total - data.invited }}.
            </p>
          </div>
        </section>
        <section
          v-else-if="current.id === 'first' || current.id === 'seasons' || current.id === 'reunion'"
          :key="current.id"
        >
          <RecapMemories
            :story="current.id"
            :memories="data.memories"
            v-model:quarter="quarter"
            v-model:reunited="reunited"
            @accent="drift"
          />
        </section>
        <section v-else-if="current.id === 'duo'" class="duo">
          <h2>
            Ты и<br /><span class="person">{{ data.friend.name }}</span>
          </h2>
          <div class="pair">
            <img class="mascot" alt="" :src="wave" @click="bounce" />
            <img class="mascot" alt="" :src="friend" @click="bounce" />
            <span
              ><b>{{ data.friend.sent }}</b> от тебя</span
            >
            <span
              ><b>{{ data.friend.received }}</b> для тебя</span
            >
          </div>
          <p>
            Вы обнялись <strong>{{ plural(pairTotal, 'раз', 'раза', 'раз') }}</strong>.
            {{
              pairTotal === total
                ? 'Все твои объятия в этом году были с одним человеком.'
                : 'Это ' + Math.round((pairTotal / total) * 100) + '% всех твоих объятий за год!'
            }}
          </p>
        </section>
        <section v-else-if="current.id === 'friends'" class="insight friends">
          <h2>Твой круг<br />объятий</h2>
          <div class="people" aria-hidden="true">
            <img
              v-for="i in data.people"
              :key="i"
              :src="face"
              alt=""
              :class="{ once: i > data.repeated }"
            />
          </div>
          <p>
            Всего в твоём круге
            <strong>{{ plural(data.people, 'человек', 'человека', 'человек') }}</strong>.
            {{
              data.repeated === data.people
                ? 'С каждым вы обнялись больше одного раза.'
                : 'Повторных встреч — с ' +
                  data.repeated +
                  '. Только одно объятие — с ' +
                  (data.people - data.repeated) +
                  '.'
            }}
          </p>
        </section>
        <section v-else-if="current.id === 'month'" class="month">
          <h2>Теплее всего<br />было в {{ monthNames[bestMonth] }}</h2>
          <div class="bars">
            <button
              v-for="(v, i) in data.months"
              :key="i"
              :aria-label="months[i] + ', ' + v"
              :aria-pressed="i === month"
              @click="
                () => {
                  month = i
                  drift(Math.round((data.months[i]! / data.months[bestMonth]!) * 10))
                }
              "
            >
              <i :style="{ height: (v / data.months[bestMonth]!) * 82 + '%' }" />{{
                months[i]?.[0]
              }}
            </button>
          </div>
          <p>
            {{ months[month] }}, {{ plural(selected, 'объятие', 'объятия', 'объятий') }}.
            <template v-if="month === data.bestDay.month"
              >{{ data.bestDay.date }} вы обнялись
              {{ plural(data.bestDay.count, 'раз', 'раза', 'раз') }}. Это твой рекорд за
              день!</template
            >
            <template v-else-if="delta"
              >На {{ Math.abs(delta) }} {{ delta > 0 ? 'больше' : 'меньше' }}, чем месяцем
              раньше.</template
            >
            <template v-else>{{
              month === 0 ? 'Первый месяц года.' : 'Столько же, сколько месяцем раньше.'
            }}</template>
          </p>
        </section>
        <section v-else-if="current.id === 'clock'" class="insight clock">
          <h2>
            {{
              hour < 5
                ? 'Глубокой ночью'
                : hour < 11
                  ? 'С утра'
                  : hour < 17
                    ? 'После обеда'
                    : hour < 21
                      ? 'Под вечер'
                      : 'Перед сном'
            }}
          </h2>
          <button
            class="circle"
            :aria-label="weekend ? 'Показать будни' : 'Показать выходные'"
            @click="changeDay(!weekend)"
          >
            <svg viewBox="-150 -150 300 300" aria-hidden="true">
              <path
                v-for="(v, i) in hours"
                :key="i"
                d="M0 -139v39"
                stroke-dasharray="39 39"
                :stroke-dashoffset="33 * (1 - v / Math.max(1, peakCount))"
                :stroke="i === hour ? 'var(--lime)' : i % 6 ? 'var(--lilac)' : '#fff'"
                stroke-width="12"
                stroke-linecap="round"
                :transform="`rotate(${i * 15})`"
              />
              <text class="clock-time" text-anchor="middle" y="9">
                {{ String(hour).padStart(2, '0') }}:00
              </text>
              <text class="clock-zone" text-anchor="middle" y="36">по Москве</text>
            </svg>
          </button>
          <div class="day-caption">
            <div class="days" role="group" aria-label="Дни недели">
              <button :aria-pressed="!weekend" @click="changeDay(false)">Будни</button>
              <button :aria-pressed="weekend" @click="changeDay(true)">Выходные</button>
            </div>
            <p>
              Больше всего объятий было
              <strong>с {{ hour }}:00 до {{ (hour + 1) % 24 }}:00</strong>. На этот час пришлось
              {{ plural(peakCount, 'объятие', 'объятия', 'объятий') }}.
            </p>
          </div>
        </section>
        <section v-else-if="current.id === 'streak'" class="insight streak">
          <h2>{{ plural(streak, 'день', 'дня', 'дней') }}<br />подряд</h2>
          <div class="run">
            <span v-for="day in streakDates" :key="day">{{
              day === '…' ? day : Number(day.slice(-2))
            }}</span><img :src="face" alt="" />
          </div>
          <p>
            С {{ dateLabel(data.streak.days[0]!) }} по {{ dateLabel(data.streak.days.at(-1)!) }} вы
            обнимались <strong>каждый день</strong>. За это время у тебя
            {{ plural(data.streak.count, 'объятие', 'объятия', 'объятий') }}.
          </p>
        </section>
        <section v-else class="final">
          <h2>
            С Новым годом,<br /><span class="person">{{ name }}!</span>
          </h2>
          <img
            v-if="cardUrl"
            class="postcard"
            :src="cardUrl"
            :alt="`Итоги ${data.year}. ${total} объятий, ${data.people} человек, рекорд за день — ${data.bestDay.count}.`"
          />
          <button v-else-if="failed" @click="prepareCard">Попробовать снова</button>
          <p v-else>Собираем карточку…</p>
          <div class="card-actions">
            <button class="step" aria-label="Назад" @click="show(scene - 1)">
              <ArrowUp :size="22" />
            </button>
            <a v-if="cardUrl" class="go" :download="`prodhugs-${data.year}.png`" :href="cardUrl"
              >Скачать карточку<Download :size="20"
            /></a>
          </div>
        </section>
      </div>
      <footer v-if="scene < last || !total">
        <button v-if="scene > 0" class="step" aria-label="Назад" @click="show(scene - 1)">
          <ArrowUp :size="22" />
        </button>
        <button
          v-if="scene < last"
          class="step forward"
          aria-label="Дальше"
          @click="show(scene + 1)"
        >
          <span v-if="scene === 0">Дальше</span><ArrowDown :size="22" />
        </button>
      </footer>
    </div>
    <StoryArrow direction="next" :disabled="scene === last" @click="show(scene + 1)" />
  </main>
</template>
<style scoped src="./story.css"></style>
