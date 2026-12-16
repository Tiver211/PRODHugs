import { ambience } from './ambience'
import { takeCoverAudio } from './coverAudio'
import { onMounted, onUnmounted, ref, type Ref } from 'vue'
import type { SoundtrackStats } from './score'

export function useSoundtrack(stats: SoundtrackStats, scene: Ref<number>) {
  const enabled = ref(true)
  let audio: AudioContext | undefined
  let soundscape: ReturnType<typeof ambience> | undefined
  let master: GainNode | undefined
  let pauseTimer: number | undefined
  let disposed = false

  function releaseAudio() {
    soundscape?.dispose()
    const ctx = audio
    if (ctx && master && ctx.state === 'running') {
      master.gain.setTargetAtTime(0, ctx.currentTime, 0.009)
      window.setTimeout(() => void ctx.close(), 80)
    } else void ctx?.close()
    soundscape = undefined
    master = undefined
    audio = undefined
  }

  function disable() {
    if (disposed) return
    enabled.value = false
    clearTimeout(pauseTimer)
    releaseAudio()
  }

  function resume(ctx: AudioContext) {
    ctx.resume().catch(() => {
      if (ctx === audio) disable()
    })
  }

  function syncMusic() {
    clearTimeout(pauseTimer)
    if (disposed) return
    if (!enabled.value || document.hidden) {
      if (audio) {
        master?.gain.setTargetAtTime(0, audio.currentTime, 0.028)
        pauseTimer = window.setTimeout(() => audio?.suspend(), 160)
      }
      return
    }
    try {
      if (!audio || !master) {
        const cover = takeCoverAudio(stats)
        audio = cover.ctx
        master = cover.master
        soundscape = ambience(cover, stats, disable)
      }
      soundscape?.mix(scene.value)
      resume(audio)
      master.gain.setTargetAtTime(scene.value === 7 ? 0.72 : 0.87, audio.currentTime, 0.085)
    } catch {
      disable()
    }
  }

  function drift(n: number) {
    if (enabled.value && !document.hidden && !disposed) soundscape?.drift(n)
  }
  function transition(forward: boolean) {
    syncMusic()
    if (!enabled.value || document.hidden || disposed) return
    soundscape?.drift(forward ? 8 : 2)
  }

  function toggle() {
    enabled.value = !enabled.value
    syncMusic()
  }

  // Opening the story by URL may require a gesture before playback can resume.
  function unlock() {
    if (enabled.value && audio?.state === 'suspended') resume(audio)
  }

  onMounted(() => {
    document.addEventListener('visibilitychange', syncMusic)
    document.addEventListener('pointerup', unlock)
    document.addEventListener('keydown', unlock)
    syncMusic()
  })
  onUnmounted(() => {
    disposed = true
    document.removeEventListener('pointerup', unlock)
    document.removeEventListener('keydown', unlock)
    document.removeEventListener('visibilitychange', syncMusic)
    clearTimeout(pauseTimer)
    releaseAudio()
  })
  return { enabled, toggle, drift, transition }
}
