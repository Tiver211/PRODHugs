<script setup lang="ts">
import { ref, watch } from 'vue'
import { ArrowDownRight, ArrowUpLeft } from 'lucide-vue-next'
import face from '@/assets/recap/newface.png'
import wave from '@/assets/recap/newwave.png'
import friend from '@/assets/recap/newfriend.png'

const props = defineProps<{
  moment: {
    title: string
    value: string
    unit: string
    body: string
    art: 'orbit' | 'echo' | 'calendar' | 'pair' | 'spark'
    detail?: string
  }
}>()
const emit = defineEmits<{ accent: [step: number] }>()
const open = ref(false)
watch(
  () => props.moment,
  () => {
    open.value = false
  },
)
function reveal() {
  open.value = !open.value
  emit('accent', open.value ? 9 : 3)
}
</script>

<template>
  <div class="moment" :class="moment.art" :key="moment.title">
    <h2>{{ moment.title }}</h2>
    <div class="stage">
      <div class="illustration" aria-hidden="true">
        <template v-if="moment.art === 'orbit'">
          <div class="ellipse"><img :src="face" alt="" /></div>
          <div class="ellipse second"><img :src="face" alt="" /></div>
        </template>
        <template v-else-if="moment.art === 'pair'">
          <img :src="wave" alt="" />
          <img :src="friend" alt="" />
        </template>
        <template v-else-if="moment.art === 'calendar'">
          <div class="leaf"><img :src="face" alt="" /></div>
        </template>
        <template v-else-if="moment.art === 'spark'">
          <svg viewBox="-150 -150 300 300" fill="currentColor">
            <path
              v-for="i in 20"
              :key="i"
              :transform="`rotate(${i * 18})`"
              :d="i % 2 ? 'M-7 -147L0 -106L7 -147Z' : 'M-5 -130L0 -104L5 -130Z'"
            />
          </svg>
          <img :src="face" alt="" />
        </template>
        <img v-else :src="face" alt="" />
      </div>
      <div class="stat" :style="{ '--digits': Math.max(3, moment.value.length) }">
        <b :data-value="moment.value">{{ moment.value }}</b>
        <span>{{ moment.unit }}</span>
      </div>
    </div>
    <button v-if="moment.detail" class="more" :aria-expanded="open" @click="reveal">
      {{ open ? 'Назад к истории' : 'Подробнее' }}
      <ArrowUpLeft v-if="open" :size="18" /><ArrowDownRight v-else :size="18" />
    </button>
    <p :key="Number(open)">{{ open ? moment.detail : moment.body }}</p>
  </div>
</template>

<style scoped>
.moment {
  position: absolute;
  inset: 0 0 2%;
  display: grid;
  grid-template-columns: minmax(0, 1fr);
  grid-template-rows: auto minmax(0, 1fr) auto auto;
  isolation: isolate;
}
h2 {
  font:
    870 min(9.8cqw, 5.55cqh)/1 'Geist Variable',
    sans-serif;
  letter-spacing: -0.03em;
  text-wrap: balance;
}
p {
  grid-row: 4;
  font-size: min(4.5cqw, 2.6cqh);
  line-height: 1.28;
  letter-spacing: -0.025em;
  text-shadow: 0 2px 6px #101112;
  text-wrap: pretty;
  overflow-wrap: anywhere;
}
.more {
  display: flex;
  align-items: center;
  gap: 6px;
  min-height: 44px;
  cursor: pointer;
  justify-self: start;
  color: var(--lime);
  letter-spacing: -0.02em;
  font-size: min(4.2cqw, 2.5cqh);
  font-weight: 710;
}
.more::after {
  content: '';
  position: absolute;
  inset: 0;
  z-index: 2;
}
.more:focus-visible {
  outline: 2px solid currentColor;
}
.stage {
  container-type: size;
  position: relative;
  text-align: center;
}
.illustration,
.stat {
  position: absolute;
  inset: 0;
  display: flex;
  justify-content: center;
  align-items: center;
}
.illustration img {
  image-rendering: pixelated;
}
.stat {
  flex-direction: column;
  line-height: 1;
  gap: min(2cqw, 3cqh);
}
.stat b {
  font-size: min(calc(128cqw / var(--digits)), 52cqh);
  letter-spacing: -0.07em;
  padding-right: 0.07em;
  font-weight: 920;
  line-height: 0.9;
  color: var(--lime);
  white-space: nowrap;
}
.stat span {
  line-height: 1.05;
  letter-spacing: -0.025em;
  max-width: 80%;
  font-size: min(6.6cqw, 10cqh);
  font-weight: 760;
  text-wrap: balance;
}

.ellipse {
  position: absolute;
  width: 106%;
  height: 58%;
  border: 1.5px solid var(--lilac);
  border-radius: 50%;
  rotate: -21deg;
}
.ellipse.second {
  rotate: 19deg;
  border-color: var(--lime);
}
.ellipse img {
  width: min(19cqw, 25cqh);
  position: absolute;
  right: 9%;
  top: -2%;
}
.ellipse.second img {
  right: auto;
  left: 8%;
  top: auto;
  bottom: 2%;
  rotate: -18deg;
}
.orbit .stat {
  background: radial-gradient(closest-side, #101112 40%, transparent 100%);
}
.orbit .stat b {
  font-size: min(calc(109cqw / var(--digits)), 37cqh);
}
.orbit .stat span {
  max-width: 62%;
  font-size: min(5.5cqw, 7.5cqh);
}

.echo .stat {
  rotate: -8deg;
  top: 15%;
}
.echo b {
  position: relative;
  font-style: italic;
}
.echo b::before,
.echo b::after {
  content: attr(data-value);
  position: absolute;
  inset: 0;
  color: transparent;
  -webkit-text-stroke: min(0.4cqw, 0.6cqh) var(--lilac);
  translate: 0 -22%;
  z-index: -1;
}
.echo b::after {
  translate: 0 -44%;
  opacity: 0.48;
}
.echo img {
  position: absolute;
  width: min(23cqw, 26cqh);
  top: 4%;
  right: 5%;
  rotate: 15deg;
}

.calendar .illustration,
.calendar .stat {
  rotate: -6deg;
}
.leaf {
  position: relative;
  width: 86%;
  height: 75%;
  max-height: 72cqw;
  border-radius: 5cqw;
  background: linear-gradient(to bottom, var(--lime) 20%, var(--lilac) 20%);
  box-shadow: 0 1.4cqh #9287c0;
}
.leaf::before,
.leaf::after {
  content: '';
  position: absolute;
  top: -5%;
  left: 13%;
  width: 4%;
  height: 17%;
  border-radius: 20px;
  background: #101112;
}
.leaf::after {
  left: auto;
  right: 13%;
}
.leaf img {
  position: absolute;
  height: 23%;
  top: -5%;
  left: 50%;
  translate: -50%;
}
.calendar .stat {
  translate: 0 min(7cqh, 7cqw);
  color: #121214;
}
.calendar b {
  color: inherit;
  font-size: min(calc(108cqw / var(--digits)), 36cqh);
}
.calendar .stat span {
  font-size: min(5.5cqw, 7cqh);
  max-width: 75%;
}

.pair .illustration {
  bottom: 48%;
}
.pair img {
  height: min(43cqw, 49cqh);
  rotate: 10deg;
}
.pair img + img {
  margin-left: -7%;
  rotate: -10deg;
}
.pair .stat {
  top: 48%;
}
.pair b {
  font-size: min(calc(123cqw / var(--digits)), 33cqh);
}
.pair .stat span {
  font-size: min(5.6cqw, 7.5cqh);
  max-width: 100%;
}

.spark svg {
  width: 100%;
  height: 100%;
  color: var(--lilac);
}
.spark img {
  position: absolute;
  top: 7%;
  right: 14%;
  width: min(19cqw, 25cqh);
  rotate: 17deg;
}
.spark .stat b {
  font-size: min(calc(101cqw / var(--digits)), calc(102cqh / var(--digits)));
}
.spark .stat span {
  max-width: min(61cqw, 64cqh);
  font-size: min(5cqw, 6cqh);
}

@media (prefers-reduced-motion: no-preference) {
  .more svg {
    transition: translate 0.24s;
  }
  .more:hover svg {
    translate: 3px 2px;
  }
  .ellipse {
    animation: arc 7s ease-in-out infinite alternate;
  }
  .ellipse.second {
    animation-direction: alternate-reverse;
  }
  .spark svg {
    animation: spin 38s linear infinite;
  }
  .moment:has([aria-expanded='true']) .stat {
    scale: 0.92;
  }
  .stat {
    transition: scale 0.35s ease;
  }
  p {
    animation: appear 0.32s cubic-bezier(0.18, 0.8, 0.22, 1) 0.09s backwards;
  }
}
@keyframes appear {
  from {
    opacity: 0;
    translate: 0 12px;
  }
}
@keyframes arc {
  from {
    transform: rotate(-5deg);
  }
  to {
    transform: rotate(5deg);
  }
}
@keyframes spin {
  to {
    transform: rotate(360deg);
  }
}
</style>
