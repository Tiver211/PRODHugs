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
    <img :src="lotti" alt="" />
    <strong>Твой год объятий <em>2026</em></strong>
    <span>Смотреть итоги</span>
    <ArrowRight :size="23" />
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
.recap em {
  font-style: normal;
  color: var(--acid);
}
.demo-picker,
.demo-picker label {
  display: flex;
  align-items: center;
  gap: 12px;
  flex-wrap: wrap;
}
.demo-picker {
  margin-top: 10px;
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
  display: flex;
  align-items: center;
  gap: clamp(10px, 1.5vw, 22px);
  margin-top: clamp(16px, 2vw, 30px);
  padding: 0 clamp(16px, 2vw, 30px);
  overflow: hidden;
  border: 1px solid #dcd3ff38;
  border-radius: 20px;
  background: radial-gradient(ellipse 180px 100px at 5% 90%, #dcd3ff45, transparent), #1c1c23;
  -webkit-tap-highlight-color: transparent;
}
.recap img {
  width: clamp(64px, 9vw, 104px);
  margin-block: 6px -6px;
  transform: rotate(-10deg);
  image-rendering: pixelated;
}
.recap strong {
  font-size: clamp(18px, 2.2vw, 30px);
  line-height: 1.05;
  letter-spacing: -0.045em;
  padding-block: 14px;
  margin-right: auto;
}
.recap span {
  color: #dcd3ff;
  font-weight: 600;
}
.recap svg {
  color: var(--acid);
  flex: none;
}
.recap:is(:hover, :focus-visible) {
  border-color: var(--acid);
}
@media (prefers-reduced-motion: no-preference) {
  .recap {
    transition:
      border-color 280ms,
      background-color 280ms;
  }
  .recap img {
    transform-origin: 50% 75%;
    transition: transform 480ms cubic-bezier(0.22, 1.65, 0.35, 1);
  }
  .recap svg,
  .recap span {
    transition:
      transform 320ms cubic-bezier(0.22, 1, 0.36, 1),
      color 250ms;
  }
  .recap:is(:focus-visible, :active) img {
    transform: translateY(-4px) rotate(6deg);
  }
  @media (hover: hover) {
    .recap:hover {
      background-color: #24242e;
    }
    .recap:hover img {
      transform: translate(4px, -4px) rotate(6deg);
    }
    .recap:hover svg {
      transform: translateX(7px);
    }
    .recap:hover span {
      color: white;
      transform: translateX(3px);
    }
  }
}
@media (max-width: 630px) {
  .recap span {
    display: none;
  }
  .recap em {
    display: block;
  }
}
</style>
