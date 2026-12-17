<script setup lang="ts">
import wave from '@/assets/recap/newwave.png'
import friend from '@/assets/recap/newfriend.png'
</script>
<template>
  <div class="duet" aria-hidden="true">
    <img :src="wave" alt="" />
    <img :src="friend" alt="" />
    <svg viewBox="0 0 32 16" fill="currentColor" shape-rendering="crispEdges">
      <path d="M14 4h4v8h-4zM10 8h12v2H10z" />
      <path d="M2 9h2v6H2zM0 11h6v2H0zM27 1h2v6h-2zM25 3h6v2h-6z" />
    </svg>
  </div>
</template>
<style scoped>
.duet {
  position: relative;
  display: flex;
  align-items: center;
  aspect-ratio: 1.55;
}
img {
  width: 52%;
  image-rendering: pixelated;
  --side: -1;
  --mirror: 1;
  transform-origin: 50% 78%;
  transform: scaleX(var(--mirror)) rotate(10deg);
}
img + img {
  --side: 1;
  --mirror: -1;
  margin: 9% 0 0 -6%;
}
svg {
  position: absolute;
  width: 34%;
  left: 33%;
  top: -12%;
  opacity: 0;
}
@media (prefers-reduced-motion: no-preference) {
  img {
    animation: meet 620ms cubic-bezier(0.33, 0, 0.2, 1) backwards;
  }
  svg {
    animation: spark 320ms 290ms var(--ease-arrive) backwards;
  }
}
@keyframes meet {
  0% {
    translate: calc(var(--side) * 34%) 12%;
    transform: scaleX(var(--mirror)) rotate(-8deg);
    opacity: 0;
  }
  24% {
    translate: calc(var(--side) * 27%) -7%;
    opacity: 1;
  }
  51% {
    translate: calc(var(--side) * -3%) 2%;
    transform: scaleX(var(--mirror)) rotate(12deg);
  }
  67% {
    translate: calc(var(--side) * -3%) 3%;
    scale: 1.055 0.92;
  }
  84% {
    translate: 0 -1.5%;
    scale: 0.99 1.015;
  }
}
@keyframes spark {
  0% {
    opacity: 0;
    translate: 0 65%;
    scale: 0.45;
  }
  28%,
  60% {
    opacity: 1;
  }
  100% {
    opacity: 0;
    translate: 0 -16%;
    scale: 1.08;
  }
}
</style>
