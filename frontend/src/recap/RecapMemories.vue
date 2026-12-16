<script setup lang="ts">
import { computed } from 'vue'
import { ArrowUpRight } from 'lucide-vue-next'
import type { Summary } from './insights'
import { plural } from '@/lib/utils'
import wave from '@/assets/recap/newwave.png'
import friend from '@/assets/recap/newfriend.png'

const props = defineProps<{
  memories: Summary['memories']
  story: 'first' | 'seasons' | 'reunion'
}>()
const emit = defineEmits<{ accent: [step: number] }>()
const quarter = defineModel<number>('quarter', { required: true })
const reunited = defineModel<boolean>('reunited', { required: true })
const { quarters, friends, leaders } = props.memories
const first = props.memories.first!
const reunion = props.memories.reunion
const leader = computed(() => leaders[quarter.value]!)
const previousCount = computed(() => leader.value.counts[quarter.value - 1] ?? 0)
const max = Math.max(...friends.flatMap((f) => f.counts))
const x = (i: number) => 28 + 104 * i
const y = (n: number) => 205 - (165 * n) / max
const date = new Intl.DateTimeFormat('ru', { day: 'numeric', month: 'long', timeZone: 'UTC' })
function selectQuarter(i: number) {
  quarter.value = i
  emit('accent', 2 + i * 2)
}
function meet() {
  reunited.value = !reunited.value
  emit('accent', reunited.value ? 10 : 2)
}
</script>
<template>
  <template v-if="story === 'first'">
    <h2>Первое объятие<br />года</h2>
    <div class="memory">
      <div class="stamp">
        <img :src="wave" alt="Лотти" />
        <div>
          {{ first.date }}<b>{{ first.time }}</b>
        </div>
      </div>
      <div class="who"><span>Ты и</span> {{ first.name }}</div>
    </div>
    <p v-if="first.together > 1">
      В тот день вы обнялись впервые за год. А потом ещё
      <strong>{{ plural(first.together - 1, 'раз', 'раза', 'раз') }}</strong>.
    </p>
    <p v-else>С этого объятия начался твой год в Проднимашках.</p>
  </template>
  <template v-else-if="story === 'seasons'">
    <h2>Кто был<br />рядом?</h2>
    <div class="chart">
      <div class="legend">
        <span v-for="(person, i) in friends" :key="person.id" :class="'line' + i"
          ><span>{{ person.name }}</span> <b>{{ person.counts[quarter] }}</b></span
        >
      </div>
      <svg viewBox="0 0 368 240" aria-hidden="true">
        <line
          v-for="i in 4"
          :key="i"
          :x1="x(i - 1)"
          :x2="x(i - 1)"
          y1="14"
          y2="226"
          stroke="white"
          :opacity="i === quarter + 1 ? 0.55 : 0.14"
          stroke-dasharray="3 5"
        />
        <g v-for="(person, i) in friends" :key="person.id" :class="'line' + i">
          <polyline
            :points="person.counts.map((n, j) => [x(j), y(n)].join(',')).join(' ')"
            fill="none"
            stroke="currentColor"
            stroke-width="5"
            stroke-linejoin="round"
          />
          <circle
            v-for="(n, j) in person.counts"
            :key="j"
            :cx="x(j)"
            :cy="y(n)"
            :r="quarter === j ? 10 : 5"
            fill="currentColor"
            stroke="#101112"
            stroke-width="2"
          />
        </g>
      </svg>
      <div class="periods">
        <button
          v-for="(label, i) in quarters"
          :key="label"
          :aria-pressed="quarter === i"
          @click="selectQuarter(i)"
        >
          {{ label }}
        </button>
      </div>
    </div>
    <p>
      <strong>{{ leader.name }}</strong> и ты обнялись
      {{ plural(leader.counts[quarter]!, 'раз', 'раза', 'раз') }}.
      <template v-if="quarter === 0"
        >Выбери другой квартал и посмотри, кто был рядом чаще всего.</template
      >
      <template v-else-if="leader.counts[quarter] !== previousCount"
        >На {{ Math.abs(leader.counts[quarter]! - previousCount) }}
        {{ leader.counts[quarter]! > previousCount ? 'больше' : 'меньше' }}, чем в прошлом
        квартале.</template
      >
      <template v-else>Столько же, сколько в прошлом квартале.</template>
    </p>
  </template>
  <template v-else-if="reunion">
    <h2>
      {{ reunited ? 'И снова' : 'Спустя' }}<br />{{
        reunited ? 'вместе' : plural(reunion.distance, 'день', 'дня', 'дней')
      }}
    </h2>
    <button class="reunion" :class="{ together: reunited }" :aria-pressed="reunited" @click="meet">
      <span class="dates"
        ><span>{{ date.format(Date.parse(reunion.before)) }}</span
        ><span>{{ date.format(Date.parse(reunion.after)) }}</span></span
      >
      <span class="trail"></span>
      <span class="meeting"><img :src="wave" alt="" /><img :src="friend" alt="" /></span>
      <span class="reveal"
        >{{ reunited ? 'Вернуться к датам' : 'Узнать, с кем' }} <ArrowUpRight :size="18"
      /></span>
    </button>
    <p v-if="!reunited">
      Между этими датами вы ни разу не обнялись. А
      {{ date.format(Date.parse(reunion.after)) }} снова нашли друг друга.
    </p>
    <p v-else>
      <strong>{{ reunion.name }}</strong>! {{ date.format(Date.parse(reunion.after)) }} вы обнялись
      после паузы.
      <template v-if="reunion.since"
        >А потом ещё {{ plural(reunion.since, 'раз', 'раза', 'раз') }}.</template
      >
    </p>
  </template>
</template>
<style scoped>
h2 {
  font-size: min(9.8cqw, 5.6cqh);
  font-weight: 860;
  line-height: 1;
  letter-spacing: -0.03em;
}
p {
  overflow-wrap: anywhere;
  position: absolute;
  inset: auto 0 2%;
  font-size: min(4.5cqw, 2.65cqh);
  line-height: 1.28;
  letter-spacing: -0.025em;
  text-shadow: 0 1px 5px #101112;
}
strong {
  color: var(--lime);
}
button {
  cursor: pointer;
}
button:focus-visible {
  outline: 2px solid var(--lime);
}
img {
  image-rendering: pixelated;
}
.memory,
.chart,
.reunion {
  position: absolute;
  inset: 19% 0 21%;
  width: 100%;
  display: flex;
  flex-direction: column;
  justify-content: center;
}
.memory {
  gap: 5cqh;
  align-items: center;
}
.stamp {
  position: relative;
  overflow: hidden;
  display: flex;
  align-items: center;
  justify-content: space-evenly;
  width: 96%;
  padding: 2.4cqh 0;
  background: linear-gradient(125deg, #dad5ff22, #15171b80 65%);
  backdrop-filter: blur(16px) saturate(135%);
  -webkit-backdrop-filter: blur(16px) saturate(135%);
  border: 1px solid #f1edff40;
  box-shadow:
    inset 0 1px #ffffff18,
    0 12px 32px #0003;
  border-radius: 5cqw;
  rotate: -4deg;
  color: var(--lilac);
  font-size: 5cqw;
  font-weight: 650;
  line-height: 1.15;
}
.stamp b {
  display: block;
  color: var(--lime);
  font-size: min(15cqw, 8cqh);
  font-weight: 900;
  letter-spacing: -0.05em;
}
.stamp img {
  height: min(32cqw, 17cqh);
  rotate: 10deg;
}
.who {
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
  font-size: min(12cqw, 7cqh);
  font-weight: 850;
  letter-spacing: -0.04em;
  line-height: 1.08;
  overflow-wrap: anywhere;
  text-align: center;
  text-shadow: 0 2px 12px #101112;
}
.who span {
  color: var(--lilac);
}
.chart {
  inset: 21% 0 25%;
  justify-content: center;
}
.chart svg {
  width: 100%;
  max-height: 34cqh;
}
.line0 {
  color: var(--lime);
}
.line1 {
  color: var(--lilac);
}
.line2 {
  color: #ffaf95;
}
.line3 {
  color: #85e7f9;
}
.legend > span {
  display: flex;
  gap: 1cqw;
  min-width: 0;
}
.legend span span {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.legend {
  display: flex;
  gap: 2cqw;
  justify-content: space-between;
  font-size: 4.2cqw;
  letter-spacing: -0.04em;
}
.legend b {
  font-variant-numeric: tabular-nums;
}
.periods {
  position: absolute;
  inset: 0 -6% 0;
  display: grid;
  grid-template-columns: repeat(4, 1fr);
}
.periods button {
  display: flex;
  justify-content: center;
  align-items: end;
  white-space: nowrap;
  font-size: 3.5cqw;
  color: #c6c2d5;
}
.periods [aria-pressed='true'] {
  color: var(--lime);
  font-weight: 750;
}
.reunion {
  justify-content: space-evenly;
}
.dates {
  display: flex;
  justify-content: space-between;
  font-size: 4.8cqw;
  font-weight: 720;
  color: var(--lilac);
}
.trail {
  border-top: 2px dashed #ded4ff90;
  position: absolute;
  top: 50%;
  width: 100%;
}
.meeting {
  display: flex;
  align-items: center;
  position: relative;
}
.meeting img {
  width: 48%;
  rotate: -15deg;
  transition:
    translate 0.68s cubic-bezier(0.16, 1.3, 0.3, 1),
    rotate 0.68s;
}
.meeting img + img {
  rotate: 15deg;
  margin-left: auto;
}
.together .meeting img:first-child {
  translate: 21% 0;
  rotate: 9deg;
}
.together .meeting img + img {
  translate: -21% 0;
  rotate: -9deg;
}
.reveal {
  display: flex;
  justify-content: center;
  align-items: center;
  gap: 6px;
  color: var(--lime);
  text-shadow:
    0 1px 5px #101112,
    0 0 10px #101112;
  font-size: 4.5cqw;
  font-weight: 700;
}
@media (prefers-reduced-motion: no-preference) {
  circle {
    transform-box: fill-box;
    transform-origin: center;
    transition: r 0.3s;
  }
  polyline {
    stroke-dasharray: 650;
    animation: draw 0.63s cubic-bezier(0.28, 0.65, 0.25, 1) backwards;
  }
}
@keyframes draw {
  from {
    stroke-dashoffset: 650;
  }
}
@media (prefers-reduced-motion: reduce) {
  .meeting img {
    transition: none;
  }
}
</style>
