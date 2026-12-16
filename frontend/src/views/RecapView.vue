<script setup lang="ts">
import { computed, ref, onMounted, onUnmounted, watch, nextTick } from 'vue'
import { useEventListener, usePreferredReducedMotion } from '@vueuse/core'
import { useRouter } from 'vue-router'
import { ArrowDown, ArrowUp, RotateCcw, Volume2, VolumeX, Download, X } from 'lucide-vue-next'
import { toast } from 'vue-sonner'
import { useAuthStore } from '@/stores/auth'
import { plural } from '@/lib/utils'
import { recap as data, musicStats } from '@/recap/demo'
import StoryArrow from '@/recap/StoryArrow.vue'
import { drawSnow, renderCard } from '@/recap/art'
import { useSoundtrack } from '@/recap/useSoundtrack'
import RibbonCanvas from '@/recap/RibbonCanvas.vue'
import hug from '@/assets/recap/newhug.png'
import wave from '@/assets/recap/newwave.png'
import friend from '@/assets/recap/newfriend.png'
import face from '@/assets/recap/newface.png'

const labels = [
  'Обложка',
  'Объятия',
  'Друзья',
  'Твой круг объятий',
  'Месяцы',
  'Время суток',
  'Серия',
  'Открытка',
]
const router = useRouter()
const last = labels.length - 1
const months =
  'Январь Февраль Март Апрель Май Июнь Июль Август Сентябрь Октябрь Ноябрь Декабрь'.split(' ')
const auth = useAuthStore()
const name = computed(() => auth.user?.display_name || auth.user?.username)
const peak = (values: number[]) => values.indexOf(Math.max(...values))
const total = data.months.reduce((sum, n) => sum + n, 0)
const pairTotal = data.friend.sent + data.friend.received
const streak = data.streak.end - data.streak.start + 1
const bestMonth = peak(data.months)
const month = ref(bestMonth)
const selected = computed(() => data.months[month.value]!)
const delta = computed(() => selected.value - (data.months[month.value - 1] ?? selected.value))
const scene = ref(0)
const weekend = ref(false)
const hours = computed(() => (weekend.value ? data.weekends : data.weekdays))
const hour = computed(() => peak(hours.value))
const peakCount = computed(() => hours.value[hour.value] ?? 0)
const sound = useSoundtrack(musicStats, scene)
const { enabled, drift } = sound
const reduced = usePreferredReducedMotion()
const sky = ref<HTMLCanvasElement>()
const page = ref<HTMLElement>()
const count = ref(total)
let frame = 0
let stopSnow: (() => void) | undefined
onMounted(() => {
  stopSnow = drawSnow(sky.value!, reduced.value === 'reduce')
})
onUnmounted(() => {
  stopSnow?.()
  cancelAnimationFrame(frame)
})
function show(index: number) {
  if (index < 0 || index >= labels.length || index === scene.value) return
  const forward = index > scene.value
  scene.value = index
  sound.transition(forward)
}
watch(scene, (index, previous) => {
  cancelAnimationFrame(frame)
  count.value = total
  if (reduced.value === 'reduce') return
  if (index === 1) {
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
    if (index !== scene.value) return
    page.value
      ?.querySelectorAll(
        'h1,h2,p,.num,.year,img:not(.postcard),.bars i,.circle,.days,.pair span,.run span',
      )
      .forEach((el, i) => {
        const art = el.tagName === 'IMG',
          bar = el.tagName === 'I'
        const from = bar
          ? 'scaleY(.04)'
          : art
            ? `translateY(${index > previous ? 25 : -25}%) scale(.78)`
            : 'translateY(' + (index > previous ? 42 : -42) + 'px)'
        el.animate(
          [
            { transform: from, opacity: 0 },
            { transform: getComputedStyle(el).transform, opacity: 1 },
          ],
          {
            duration: art ? 710 : 510,
            delay: i * (index === 3 ? 10 : 26),
            fill: 'backwards',
            easing: art ? 'cubic-bezier(.16,1.45,.42,1)' : 'cubic-bezier(.16,1,.3,1)',
          },
        )
      })
  })
})
function restart() {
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
    const canvas = await renderCard(data.year, total, data.people)
    const blob = await new Promise<Blob>((resolve, reject) =>
      canvas.toBlob((value) => (value ? resolve(value) : reject(new Error('PNG encoding failed')))),
    )
    if (!disposed) cardUrl.value = URL.createObjectURL(blob)
  } catch {
    failed.value = true
    if (!disposed && scene.value === last) toast.error('Не удалось подготовить открытку')
  } finally {
    preparing = false
  }
}
watch(scene, (index) => {
  if (index >= last - 1) void prepareCard()
})
onUnmounted(() => {
  disposed = true
  if (cardUrl.value) URL.revokeObjectURL(cardUrl.value)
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
      @touchstart.passive="beginSwipe"
      @touchmove.passive="drag"
      @touchcancel.passive="cancelSwipe"
      @touchend.passive="swipe"
    >
      <RibbonCanvas :scene="scene" />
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
        <section v-if="scene === 0" class="cover">
          <img class="mascot" alt="Лотти раскрывает лапки для объятий" :src="hug" @click="bounce" />
          <div class="intro">
            <p>{{ name }}, твой</p>
            <h1>Год<br />объятий</h1>
            <div class="year">{{ data.year }}</div>
          </div>
        </section>
        <section v-else-if="scene === 1" class="count">
          <div class="num" :aria-label="String(total)">{{ count }}</div>
          <img class="metal" alt="" :src="face" /><img class="metal small" alt="" :src="face" />
          <div class="caption">
            <h2>объятий<br />за год</h2>
            <p>
              {{ data.invited }} раз ты позвал обняться. Ещё {{ total - data.invited }} раз позвали
              тебя.
            </p>
          </div>
        </section>
        <section v-else-if="scene === 2" class="duo">
          <h2>Чаще всего<br />с {{ data.friend.instrumental }}</h2>
          <div class="pair">
            <img class="mascot" alt="" :src="wave" @click="bounce" />
            <img class="mascot" alt="" :src="friend" @click="bounce" />
            <span
              ><b>{{ data.friend.sent }}</b> раз позвал ты</span
            >
            <span
              ><b>{{ data.friend.received }}</b> раз {{ data.friend.name }}</span
            >
          </div>
          <p>
            Вы с {{ data.friend.instrumental }} обнялись <strong>{{ pairTotal }} раз</strong>. Это
            каждое пятое твоё объятие за год!
          </p>
        </section>
        <section v-else-if="scene === 3" class="insight friends">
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
            Ты обнялся с {{ data.people }} людьми. С <strong>{{ data.repeated }} из них</strong> вы
            обнялись ещё хотя бы раз, а с <b>{{ data.people - data.repeated }}</b> пока только
            однажды.
          </p>
        </section>
        <section v-else-if="scene === 4" class="month">
          <h2>Теплее всего<br />было в марте</h2>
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
              >{{ data.bestDay.date }} ты обнялся {{ data.bestDay.count }} раз. Это твой рекорд за
              день!</template
            >
            <template v-else-if="delta"
              >На {{ Math.abs(delta) }} {{ delta > 0 ? 'больше' : 'меньше' }}, чем месяцем
              раньше.</template
            >
            <template v-else>С этого всё началось.</template>
          </p>
        </section>
        <section v-else-if="scene === 5" class="insight clock">
          <h2 v-if="weekend">После<br />обеда</h2>
          <h2 v-else>Перед<br />сном</h2>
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
              Чаще всего ты обнимался <strong>с {{ hour }}:00 до {{ hour + 1 }}:00</strong>. На этот
              час пришлось {{ plural(peakCount, 'объятие', 'объятия', 'объятий') }}.
            </p>
          </div>
        </section>
        <section v-else-if="scene === 6" class="insight streak">
          <h2>Две недели<br />без пропусков</h2>
          <div class="run">
            <span v-for="i in streak" :key="i">{{ data.streak.start + i - 1 }}</span><img
              :src="face"
              alt=""
            />
          </div>
          <p>
            С {{ data.streak.start }} по {{ data.streak.end }} {{ data.streak.month }} ты обнимался
            <strong>каждый день</strong>. За эти две недели набралось
            {{ data.streak.count }} объятий с {{ data.streak.people }} людьми.
          </p>
        </section>
        <section v-else class="final">
          <h2>С Новым годом,<br />{{ name }}!</h2>
          <img
            v-if="cardUrl"
            class="postcard"
            :src="cardUrl"
            :alt="`Итоги ${data.year}. ${total} объятий, ${data.people} человек, рекорд за день — ${data.bestDay.count}.`"
          />
          <button v-else-if="failed" @click="prepareCard">Попробовать снова</button>
          <p v-else>Собираем открытку…</p>
        </section>
      </div>
      <footer>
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
        <a v-else-if="cardUrl" class="go" :download="`prodhugs-${data.year}.png`" :href="cardUrl"
          >Скачать открытку<Download :size="20"
        /></a>
      </footer>
    </div>
    <StoryArrow direction="next" :disabled="scene === last" @click="show(scene + 1)" />
  </main>
</template>
<style scoped src="../recap/story.css"></style>
