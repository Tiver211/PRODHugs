<script setup lang="ts">
defineProps<{
  direction: 'prev' | 'next'
  disabled: boolean
}>()
</script>

<template>
  <button
    type="button"
    class="side"
    :class="direction"
    :disabled="disabled"
    :aria-label="direction === 'prev' ? 'Предыдущая история' : 'Следующая история'"
  >
    <svg viewBox="0 0 56 56" width="56" height="56" fill="none" aria-hidden="true">
      <!-- Shift toward the tip to balance the two rounded stroke ends. -->
      <path
        d="M24.32 20 32.32 28 24.32 36"
        :transform="direction === 'prev' ? 'translate(56 0) scale(-1 1)' : undefined"
        stroke="currentColor"
        stroke-width="2.4"
        stroke-linecap="round"
        stroke-linejoin="round"
      />
    </svg>
  </button>
</template>

<style scoped>
.side {
  flex: none;
  width: 56px;
  height: 56px;
  padding: 0;
  border: none;
  border-radius: 50%;
  background: #232426;
  color: var(--fg);
  cursor: pointer;
}
.side svg {
  display: block;
  width: 100%;
  height: 100%;
}
@media (hover: hover) {
  .side:enabled:hover {
    background: #363739;
    color: var(--lime);
  }
}
@media (prefers-reduced-motion: no-preference) {
  .side {
    transition:
      transform 180ms ease-out,
      background-color 180ms,
      color 180ms;
  }
  .side:enabled:hover {
    transform: scale(1.06);
  }
  .side:enabled:active {
    transform: scale(0.94);
  }
}
</style>
