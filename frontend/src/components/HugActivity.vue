<script setup lang="ts">
import { computed, ref, onDeactivated } from 'vue'
import type { HugActivityItem } from '@/stores/hugs'
import { plural } from '@/lib/utils'
import MotionNumber from '@/components/MotionNumber.vue'
import face from '@/assets/recap/newface.png'

const props = defineProps<{ activity: HugActivityItem[]; live: boolean }>()
const total = computed(() => props.activity.reduce((n, h) => n + h.count, 0))
const peak = computed(() => Math.max(1, ...props.activity.map((h) => h.count)))
// Align segments to whole hugs. Group larger peaks into at most eight rows.
const unit = computed(() => Math.ceil(peak.value / 8))
const ceiling = computed(() => Math.max(4, Math.ceil(peak.value / unit.value)) * unit.value)
const peakIndex = computed(() => props.activity.findIndex((h) => h.count === peak.value))
const selected = ref<number | null>(null)
const returned = ref(false)
onDeactivated(() => {
  returned.value = true
  selected.value = null
})
const index = computed(() => selected.value ?? peakIndex.value)
const hour = computed(() => props.activity[index.value])
const time = new Intl.DateTimeFormat('ru-RU', { hour: '2-digit', minute: '2-digit' })
const label = (item: HugActivityItem) => time.format(new Date(item.timestamp))
function step(event: KeyboardEvent, position: number) {
  const offset = event.key === 'ArrowLeft' ? -1 : event.key === 'ArrowRight' ? 1 : 0
  if (!offset) return
  event.preventDefault()
  const el = (event.currentTarget as HTMLElement).querySelectorAll('button')[position + offset]
  el?.focus({ preventScroll: true })
}
const countText = (n: number) => plural(n, 'объятие', 'объятия', 'объятий')
function inspect(e: PointerEvent) {
  if (e.pointerType !== 'mouse' && !e.buttons) return
  const box = (e.currentTarget as HTMLElement).getBoundingClientRect()
  selected.value = Math.max(
    0,
    Math.min(
      props.activity.length - 1,
      Math.floor(((e.clientX - box.left) * props.activity.length) / box.width),
    ),
  )
}
</script>
<template>
  <section
    class="pulse"
    :class="{ returned, live }"
    aria-label="Объятия за последние 24 часа"
    @keydown.esc="selected = null"
  >
    <header>
      <h2>
        <strong><MotionNumber :value="total" :animate="live" /></strong
        ><span>{{ countText(total).split(' ')[1] }}<small>за 24 часа</small></span>
      </h2>
      <div v-if="hour" class="readout">
        <small>{{ selected === null ? 'Пик активности' : 'Выбранный час' }}</small><b
          >{{ label(hour) }} · {{ countText(hour.count) }}</b
        >
      </div>
    </header>
    <div
      v-if="activity.length"
      class="plot"
      :style="{ '--rows': ceiling / unit, '--hours': activity.length, '--selected': index }"
      @keydown="step($event, index)"
      @pointermove="inspect"
      @pointerdown="inspect"
      @pointerleave="
        (e) => {
          if (e.pointerType === 'mouse') selected = null
        }
      "
      @focusout="selected = null"
    >
      <div v-if="index >= 0" class="cursor" aria-hidden="true" />
      <button
        v-for="(item, i) in activity"
        :key="item.timestamp"
        type="button"
        :class="{ active: index === i }"
        :aria-label="label(item) + ', ' + countText(item.count)"
        :tabindex="i === Math.max(0, index) ? 0 : -1"
        @focus="selected = i"
        @click="selected = i"
      >
        <span class="column" :style="{ '--height': (100 * item.count) / ceiling + '%', '--i': i }">
          <img
            v-if="i === peakIndex"
            :src="face"
            alt=""
            :class="{ first: i === 0, last: i === activity.length - 1 }"
          />
          <i v-if="item.count" />
        </span>
        <span v-if="i % 6 === 0 || i === activity.length - 1" class="tick">{{ label(item) }}</span>
      </button>
    </div>
    <p v-else>Данных за последние сутки пока нет.</p>
  </section>
</template>
<style scoped>
.pulse {
  background: #1b1c1e;
  color: #f6f6f4;
  border-radius: 20px;
  padding: clamp(16px, 3vw, 28px);
  font-variant-numeric: tabular-nums;
  container-type: inline-size;
}
header,
h2 {
  display: flex;
  align-items: center;
}
header {
  justify-content: space-between;
  gap: 12px;
  flex-wrap: wrap;
}
h2 {
  gap: 12px;
  font-weight: 600;
  line-height: 1.15;
  font-size: clamp(16px, 3cqw, 20px);
}
strong {
  font-size: clamp(44px, 9cqw, 68px);
  letter-spacing: -0.06em;
  line-height: 1;
  font-weight: 760;
  color: #e0ff37;
}
small,
p,
.tick {
  color: #afb0b9;
  font-size: 13px;
  font-weight: 450;
}
small {
  display: block;
  line-height: 1.5;
}
.readout {
  text-align: right;
  font-size: 15px;
  line-height: 1.6;
}
.readout b {
  font-weight: 550;
}
.plot {
  position: relative;
  display: flex;
  margin: 46px 0 27px;
  --step: calc(136px / var(--rows));
  height: 136px;
  touch-action: pan-y pinch-zoom;
  user-select: none;
}
button {
  position: relative;
  display: flex;
  align-items: end;
  justify-content: center;
  flex: 1;
  min-width: 0;
  height: 100%;
  border: 0;
  background: transparent;
  padding: 0;
  cursor: crosshair;
  color: inherit;
  outline-offset: 1px;
  -webkit-tap-highlight-color: transparent;
}
button:focus-visible {
  outline: 2px solid #dcd3ff;
}
button:before {
  content: '';
  position: absolute;
  inset: 0;
  background: radial-gradient(circle, #414247 1px, transparent 1.35px) center bottom / 100%
    var(--step);
}
.column {
  position: relative;
  width: 76%;
  height: var(--height);
  min-height: 3px;
}
.column:before {
  content: '';
  position: absolute;
  bottom: 0;
  left: 0;
  right: 0;
  height: 3px;
  background: #55565d;
  border-radius: 3px;
}
i {
  display: block;
  position: absolute;
  inset: 0;
  background: linear-gradient(to top, #9182cf, #ddd5ff);
  border-radius: 4px;
  mask-image: repeating-linear-gradient(
    to top,
    #000 0 calc(var(--step) - 3px),
    transparent calc(var(--step) - 3px) var(--step)
  );
}
.active i,
.active .column:before {
  background: #e0ff37;
}
.cursor {
  position: absolute;
  inset: 0 auto 0 0;
  pointer-events: none;
  width: calc(100% / var(--hours));
  transform: translateX(calc(100% * var(--selected)));
  border-radius: 5px;
  background: #e0ff3712;
}
.active:before {
  opacity: 0;
}
.readout b {
  font-variant-numeric: tabular-nums;
}
img {
  position: absolute;
  width: 37px;
  max-width: none;
  bottom: calc(100% + 6px);
  left: 50%;
  transform: translateX(-50%);
  image-rendering: pixelated;
}
img.first {
  left: 0;
  transform: none;
}
img.last {
  left: auto;
  right: 0;
  transform: none;
}
.tick {
  position: absolute;
  top: calc(100% + 10px);
  white-space: nowrap;
  font-size: 12px;
}
button:first-of-type .tick {
  left: 0;
}
button:last-child .tick {
  right: 0;
}
p {
  margin-top: 20px;
}
@container (max-width:440px) {
  .plot {
    --step: calc(104px / var(--rows));
    height: 104px;
    margin-top: 40px;
  }
  i {
    mask-image: repeating-linear-gradient(
      to top,
      #000 0 calc(var(--step) - 2px),
      transparent calc(var(--step) - 2px) var(--step)
    );
    border-radius: 2px;
  }
  .tick,
  small {
    font-size: 11px;
  }
  .readout {
    font-size: 13px;
    margin-left: auto;
  }
  h2 {
    gap: 8px;
  }
  img {
    width: 29px;
  }
}
@container (max-width:330px) {
  header {
    gap: 8px;
  }
  .readout {
    display: flex;
    justify-content: space-between;
    align-items: center;
    width: 100%;
  }
  .plot {
    margin-top: 35px;
  }
}
@media (prefers-reduced-motion: no-preference) {
  .cursor {
    transition: transform 155ms var(--ease-arrive);
  }
  button:before {
    transition: opacity 140ms;
  }
  .live .column {
    transition: height 0.38s cubic-bezier(0.2, 0.8, 0.2, 1);
  }
  .pulse:not(.returned) i {
    animation: paint 0.4s cubic-bezier(0.2, 0.8, 0.2, 1) calc(var(--i) * 9ms) backwards;
  }
  @keyframes paint {
    from {
      clip-path: inset(100% 0 0);
    }
    to {
      clip-path: inset(0);
    }
  }
}
</style>
