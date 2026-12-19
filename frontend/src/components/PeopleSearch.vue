<script setup lang="ts">
import { onActivated, onDeactivated, ref } from 'vue'
import { X } from 'lucide-vue-next'

const term = defineModel<string>({ required: true })
defineProps<{ busy: boolean }>()
const field = ref<HTMLInputElement>()

function clear() {
  term.value = ''
  field.value?.focus({ preventScroll: true })
}
function keydown(event: KeyboardEvent) {
  if (
    event.key !== '/' ||
    event.defaultPrevented ||
    event.metaKey ||
    event.ctrlKey ||
    event.altKey ||
    event.isComposing
  )
    return
  if (
    document.querySelector('[role="dialog"]') ||
    (event.target instanceof HTMLElement &&
      (event.target.isContentEditable || event.target.matches('input,textarea,select')))
  )
    return
  event.preventDefault()
  field.value?.focus()
}
onActivated(() => document.addEventListener('keydown', keydown))
onDeactivated(() => document.removeEventListener('keydown', keydown))
</script>

<template>
  <div class="finder" role="search" :class="{ busy, filled: term }">
    <svg
      class="lens"
      width="24"
      height="24"
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      stroke-width="1.8"
      stroke-linecap="round"
      aria-hidden="true"
    >
      <circle cx="10.5" cy="10.5" r="7.5" />
      <path d="M16 16l5 5" />
      <path class="spark" d="M7.3 10.1a3.3 3.3 0 0 1 3.2-3" />
    </svg>
    <input
      ref="field"
      v-model="term"
      type="search"
      autocapitalize="off"
      autocomplete="off"
      autocorrect="off"
      spellcheck="false"
      placeholder="Имя или @ник"
      aria-label="Поиск людей"
      aria-controls="people-results"
      maxlength="64"
      @keydown.esc.prevent="clear"
    />
    <Transition name="erase">
      <button
        v-if="term"
        type="button"
        aria-label="Очистить поиск"
        @pointerdown.prevent
        @click="clear"
      >
        <X :size="18" />
      </button>
    </Transition>
    <kbd v-if="!term" aria-hidden="true">/</kbd>
  </div>
</template>

<style scoped>
.finder {
  position: relative;
  display: flex;
  align-items: center;
  height: 56px;
  padding: 0 6px 0 16px;
  gap: 12px;
  color: var(--muted-foreground);
  background: var(--card);
  border-radius: 16px;
  box-shadow: inset 0 0 0 1px var(--border);
}
.finder:focus-within {
  box-shadow: inset 0 0 0 1.5px var(--acid);
  background: #202123;
}
.lens {
  flex: none;
}
.spark {
  opacity: 0;
  stroke-dasharray: 6;
  stroke-dashoffset: 6;
}
.finder:is(:focus-within, .filled) .lens {
  color: var(--acid);
}
.finder:is(:focus-within, .filled) .spark {
  opacity: 1;
  stroke-dashoffset: 0;
}
input {
  min-width: 0;
  flex: 1;
  height: 100%;
  color: var(--foreground);
  caret-color: var(--acid);
  font-size: 17px;
  outline: none;
  background: transparent;
  appearance: none;
}
input::-webkit-search-cancel-button {
  display: none;
}
input::placeholder {
  color: var(--muted-foreground);
}
button {
  width: 44px;
  height: 44px;
  display: grid;
  place-content: center;
  border-radius: 12px;
}
button:hover {
  color: var(--foreground);
}
kbd {
  display: none;
  margin-right: 10px;
  width: 24px;
  height: 24px;
  text-align: center;
  border-radius: 6px;
  border: 1px solid var(--input);
  font: 14px/22px var(--font-sans);
}
@media (hover: hover) and (pointer: fine) {
  kbd {
    display: block;
  }
  .finder:focus-within kbd {
    opacity: 0;
  }
}
@media (prefers-reduced-motion: no-preference) {
  .finder {
    transition:
      box-shadow 220ms var(--ease-arrive),
      background-color 240ms;
  }
  .lens {
    transition: color 180ms;
    transform-origin: 44% 44%;
  }
  .finder:focus-within .lens {
    animation: look 480ms var(--ease-arrive);
  }
  .spark {
    transition:
      stroke-dashoffset 330ms var(--ease-arrive) 75ms,
      opacity 160ms;
  }
  .busy .spark {
    animation: scan 820ms ease-in-out 220ms infinite;
    transform-origin: 10.5px 10.5px;
  }
  kbd {
    transition: opacity 140ms;
  }
  .erase-enter-active,
  .erase-leave-active {
    transition:
      opacity 145ms,
      transform 230ms var(--ease-arrive);
  }
  .erase-enter-from,
  .erase-leave-to {
    opacity: 0;
    transform: rotate(-48deg) scale(0.8);
  }
  .erase-leave-active {
    position: absolute;
    right: 6px;
    pointer-events: none;
  }
  @keyframes look {
    0% {
      transform: rotate(0);
    }
    36% {
      transform: rotate(-27deg);
    }
    72% {
      transform: rotate(5deg);
    }
    100% {
      transform: rotate(0);
    }
  }
  @keyframes scan {
    to {
      transform: rotate(360deg);
    }
  }
}
</style>
