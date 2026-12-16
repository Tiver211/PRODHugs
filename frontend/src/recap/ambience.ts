import type { CoverAudio } from './coverAudio'
import { score, type SoundtrackStats } from './score'
import type { Part, Tracks } from './music.worker'

// All layers share a transport. Scene changes only move the faders.
const mixes = [
  // pad, lead, sparkle, bass, kick, tops
  [1, 0.85, 0, 0.68, 0.62, 0.12],
  [0.58, 1, 0.1, 1, 1, 0.9],
  [1.12, 0.14, 0.95, 0.32, 0, 0],
  [0.78, 0.85, 0.85, 0.85, 0.58, 0.94],
  [0.56, 0.06, 1.28, 1, 1, 0.74],
  [1.2, 0.38, 0, 0.25, 0, 0],
  [0.66, 0.95, 0.7, 1, 1, 1],
  [1.15, 0, 0.65, 0, 0, 0],
] as const
const parts: Part[] = ['pad', 'lead', 'sparkle', 'bass', 'kick', 'tops']

export function ambience(
  { ctx, master: output, origin, handoff }: CoverAudio,
  stats: SoundtrackStats,
  onFailure: () => void,
) {
  const { beat, spread, warmth } = score(stats)
  const tone = ctx.createBiquadFilter()
  tone.type = 'lowpass'
  tone.Q.value = -4
  const fade = ctx.createGain()
  fade.gain.value = 0
  fade.connect(output)
  tone.connect(fade)
  // A short stereo echo instead of a long convolution on mobile.
  for (const side of [-1, 1]) {
    const delay = ctx.createDelay(1),
      feedback = ctx.createGain(),
      pan = ctx.createStereoPanner()
    delay.delayTime.value = beat * (side < 0 ? 0.75 : 1.25)
    feedback.gain.value = 0.29
    pan.pan.value = side * spread
    tone.connect(delay).connect(feedback).connect(delay)
    feedback.connect(pan).connect(fade)
  }
  const buses = parts.map((part) => {
    const gain = ctx.createGain()
    gain.gain.value = 0
    gain.connect(['pad', 'lead', 'sparkle'].includes(part) ? tone : fade)
    return gain
  })
  // Keep the air layer independent from the drums and avoid a hard seam on repeat.
  const air = ctx.createBufferSource()
  const hiss = ctx.createBuffer(1, ctx.sampleRate * 3, ctx.sampleRate)
  const samples = hiss.getChannelData(0)
  for (let i = 0; i < samples.length; i++)
    samples[i] = (Math.random() * 2 - 1) * Math.min(1, i / 256, (samples.length - i - 1) / 256)
  air.buffer = hiss
  air.loop = true
  const breeze = ctx.createBiquadFilter()
  breeze.type = 'bandpass'
  breeze.frequency.value = 950
  breeze.Q.value = 0.72
  const wind = ctx.createGain()
  wind.gain.value = 0.018
  air.connect(breeze).connect(wind).connect(output)
  air.start()

  const worker = new Worker(new URL('./music.worker.ts', import.meta.url), { type: 'module' })
  const timeout = window.setTimeout(onFailure, 10000)
  function stopWorker() {
    clearTimeout(timeout)
    worker.onmessage = worker.onerror = worker.onmessageerror = null
    worker.terminate()
  }
  worker.onerror = worker.onmessageerror = onFailure
  worker.onmessage = ({ data }: MessageEvent<{ tracks: Tracks; rate: number }>) => {
    stopWorker()
    try {
      play(data.tracks, data.rate)
    } catch {
      onFailure()
    }
  }
  worker.postMessage(stats)

  function play(tracks: Tracks, rate: number) {
    const sources = parts.map((part, i) => {
      const buffer = ctx.createBuffer(1, tracks[part].length, rate)
      buffer.copyToChannel(tracks[part], 0)
      const source = ctx.createBufferSource()
      source.buffer = buffer
      source.loop = true
      source.connect(buses[i]!)
      return source
    })
    const at = ctx.currentTime + 0.03
    fade.gain.setValueAtTime(0, at)
    fade.gain.linearRampToValueAtTime(1, at + 0.32)
    handoff(at)
    // Keep the pulse in phase, starting within the opening chord.
    const offset = (at - origin) % beat
    for (const source of sources) source.start(at, offset)
  }

  function mix(scene: number) {
    const now = ctx.currentTime
    const levels = mixes[scene]!
    buses.forEach((gain, i) => gain.gain.setTargetAtTime(levels[i]!, now, 0.09))
    const brightness = [2900, 5300, 3200, 5100, 6500, 820, 6500, 2000][scene]!
    tone.frequency.setTargetAtTime(brightness * warmth, now, 0.14)
  }
  function drift(position: number) {
    const t = ctx.currentTime
    breeze.frequency.setTargetAtTime(580 + position * 85, t, 0.15)
    wind.gain.cancelScheduledValues(t)
    wind.gain.setTargetAtTime(0.052, t, 0.095)
    wind.gain.setTargetAtTime(0.018, t + 0.22, 0.45)
  }
  return { mix, drift, dispose: stopWorker }
}
