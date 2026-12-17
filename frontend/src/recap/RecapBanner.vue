<script setup lang="ts">
import { ref, onMounted, shallowRef } from 'vue'
import type { profiles as demoProfiles } from './fixtures'
import { ArrowRight } from 'lucide-vue-next'
import { summarize } from '@/recap/insights'
import { primeCover } from '@/recap/coverAudio'
import lotti from '@/assets/recap/newhug.png'
const demoId = ref('main')
const profiles = shallowRef<typeof demoProfiles>([])
if (import.meta.env.MODE === 'recap-demo') {
  onMounted(async () => {
    profiles.value = (await import('./fixtures')).profiles
  })
}
function open(event: MouseEvent) {
  const profile = profiles.value.find((p) => p.id === demoId.value)
  primeCover(event, profile ? summarize(profile.hugs).musicStats : undefined)
}
</script>
<template>
  <RouterLink
    class="recap"
    :to="demoId === 'main' ? '/year/2026' : { name: 'recap', query: { profile: demoId } }"
    @click="open($event)"
  >
    <strong>Твой год объятий</strong>
    <b>2026</b>
    <img :src="lotti" width="451" height="494" alt="" />
    <span>Смотреть итоги <ArrowRight :size="19" /></span>
  </RouterLink>
  <div v-if="profiles.length" class="demo-picker">
    <label
      >Демо итогов
      <select v-model="demoId" aria-label="Профиль для итогов">
        <option v-for="profile in profiles" :key="profile.id" :value="profile.id">
          {{ profile.name }} · {{ profile.hugs.length }}
        </option>
      </select>
    </label>
    <span>{{ profiles.find((p) => p.id === demoId)?.description }}</span>
  </div>
</template>
<style scoped>
.demo-picker,
.demo-picker label {
  display: flex;
  align-items: center;
  gap: 12px;
  flex-wrap: wrap;
}
.demo-picker {
  grid-column: 1 / -1;
  font-size: 14px;
  color: #b8b8c2;
}
.demo-picker select {
  font: inherit;
  background: #1c1c23;
  color: #dcd3ff;
  border-radius: 9px;
  padding: 8px;
  cursor: pointer;
}

.recap {
  position: relative;
  isolation: isolate;
  overflow: hidden;
  display: flex;
  flex-direction: column;
  justify-content: center;
  align-items: flex-start;
  border-radius: 20px;
  container-type: inline-size;
  background: var(--lilac);
  color: #191623;
  padding: clamp(20px, 2.4vw, 36px);
  min-height: clamp(230px, 22vw, 325px);
  -webkit-tap-highlight-color: transparent;
}
strong {
  font-size: clamp(15px, 5.1cqw, 30px);
  font-weight: 680;
  line-height: 1.15;
  letter-spacing: -0.04em;
}
b {
  font-size: 21cqw;
  font-weight: 870;
  line-height: 1.02;
  letter-spacing: -0.07em;
  margin-left: -0.04em;
}
img {
  position: absolute;
  width: 43%;
  height: auto;
  bottom: 0;
  right: 1%;
  image-rendering: pixelated;
  transform: rotate(-9deg);
  transform-origin: 50% 80%;
  z-index: -1;
}
.recap span {
  display: inline-flex;
  align-items: center;
  gap: 10px;
  font-weight: 640;
  font-size: clamp(14px, 3.2cqw, 18px);
  margin-top: 5cqw;
}
@media (prefers-reduced-motion: no-preference) {
  .recap img {
    transition: transform 420ms cubic-bezier(0.22, 1.3, 0.35, 1);
  }
  .recap svg {
    transition: transform 240ms ease-out;
  }
  .recap:is(:hover, :focus-visible) img {
    transform: translateY(-3%) rotate(2deg);
  }
  .recap:is(:hover, :focus-visible) svg {
    transform: translateX(5px);
  }
  .recap:active img {
    transform: scale(0.96);
  }
}
@media (max-width: 700px) {
  .recap {
    min-height: 0;
    padding: 16px 20px;
    border-radius: 16px;
  }
  .recap img {
    width: 36%;
    max-width: 154px;
    right: 3%;
    bottom: -5%;
  }
  strong {
    font-size: clamp(16px, 5.4cqw, 21px);
  }
  b {
    font-size: clamp(48px, 16cqw, 74px);
  }
  .recap span {
    margin-top: 10px;
    font-size: 14px;
  }
}
</style>
