<script setup lang="ts">
import { computed } from 'vue'

const props = withDefaults(defineProps<{ value: number; animate?: boolean }>(), { animate: true })
// Keep each decimal place mounted. 129 → 130 only moves the last two columns.
const digits = computed(() => Array.from(String(props.value)))
</script>

<template>
  <span class="number">
    <span class="sr-only">{{ value }}</span>
    <span v-for="(digit, i) in digits" :key="digits.length - i" aria-hidden="true" class="place">
      <Transition name="roll" :css="animate">
        <span :key="digit" :style="{ '--lag': (digits.length - 1 - i) * 28 + 'ms' }">{{
          digit
        }}</span>
      </Transition>
    </span>
  </span>
</template>

<style scoped>
.number {
  display: inline-flex;
  font-variant-numeric: tabular-nums;
  letter-spacing: normal;
  vertical-align: top;
}
.place {
  display: grid;
  /* Only mask the vertical roll. Bold glyphs can overhang their advance width. */
  overflow: visible clip;
  position: relative;
}
.place > span {
  grid-area: 1 / 1;
}
.roll-leave-active {
  position: absolute;
  inset: 0;
}
@media (prefers-reduced-motion: no-preference) {
  .roll-enter-active,
  .roll-leave-active {
    transition:
      transform 390ms cubic-bezier(0.22, 0.82, 0.16, 1) var(--lag),
      opacity 235ms ease var(--lag);
  }
  .roll-enter-from {
    transform: translateY(88%);
    opacity: 0;
  }
  .roll-leave-to {
    transform: translateY(-88%);
    opacity: 0;
  }
}
</style>
