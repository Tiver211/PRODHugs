<script setup lang="ts">
import { computed } from 'vue'

const props = defineProps<{ text: string; term: string }>()
const match = computed(() => {
  const needle = props.term.trim()
  if (!needle) return null
  const i = props.text.toLowerCase().indexOf(needle.toLowerCase())
  if (i < 0) return null
  return {
    before: props.text.slice(0, i),
    hit: props.text.slice(i, i + needle.length),
    after: props.text.slice(i + needle.length),
  }
})
</script>
<template>
  <template v-if="match"
    >{{ match.before }}<mark>{{ match.hit }}</mark
    >{{ match.after }}</template
  >
  <template v-else>{{ text }}</template>
</template>
<style scoped>
mark {
  background: none;
  color: var(--acid);
}
@media (prefers-reduced-motion: no-preference) {
  mark {
    animation: find-ink 280ms var(--ease-arrive) both;
  }
  @keyframes find-ink {
    from {
      color: inherit;
    }
    60% {
      color: #f0ff9b;
    }
    to {
      color: var(--acid);
    }
  }
}
</style>
