import { score, type SoundtrackStats } from './score'

// Play on the original user gesture, before the lazy route or its worker is ready.
function openCover(stats: SoundtrackStats, ctx = new AudioContext()) {
  const master = ctx.createGain()
  master.gain.value = 0.87
  master.connect(ctx.destination)
  const intro = ctx.createGain()
  intro.connect(master)
  const { beat, transpose, chords } = score(stats)
  const origin = ctx.currentTime + 0.008
  const voices: OscillatorNode[] = []
  function voice(key: number, level: number, speed: number, phase: number) {
    const osc = ctx.createOscillator()
    osc.frequency.value = 440 * 2 ** ((key + transpose - 69) / 12)
    const env = ctx.createGain()
    env.gain.value = 0
    // A repeating envelope lets the opening breathe even on slow devices.
    const pulse = ctx.createOscillator()
    pulse.frequency.value = 1 / (beat * speed)
    const depth = ctx.createGain()
    depth.gain.value = level * 0.36
    pulse.connect(depth).connect(env.gain)
    const at = origin + phase * beat
    env.gain.linearRampToValueAtTime(0, at)
    env.gain.linearRampToValueAtTime(level, at + 0.035)
    osc.connect(env).connect(intro)
    osc.start(at)
    pulse.start(at)
    voices.push(osc, pulse)
  }
  chords[0]!.forEach((key, i) =>
    voice(key, [0.064, 0.045, 0.046, 0.048, 0.036, 0.032][i]!, i < 2 ? 1 : 4, i * 0.075),
  )
  voice(74, 0.036, 2, 0.5)
  voice(78, 0.025, 3, 0.75)
  function handoff(at: number) {
    intro.gain.setValueAtTime(1, at)
    intro.gain.linearRampToValueAtTime(0, at + 0.32)
    voices.forEach((node) => node.stop(at + 0.34))
  }
  return { ctx, master, origin, handoff }
}

export type CoverAudio = ReturnType<typeof openCover>
let pending: CoverAudio | undefined
let unlocked: AudioContext | undefined
let expiry: number | undefined

export function releaseCover() {
  clearTimeout(expiry)
  void (pending?.ctx ?? unlocked)?.close()
  pending = undefined
  unlocked = undefined
}

export function primeCover(event: MouseEvent, stats?: SoundtrackStats) {
  if (event.ctrlKey || event.metaKey || event.altKey || event.shiftKey || pending || unlocked)
    return
  try {
    if (stats) pending = openCover(stats)
    else unlocked = new AudioContext()
    void (pending?.ctx ?? unlocked!).resume().catch(() => {})
    expiry = window.setTimeout(releaseCover, 20000)
  } catch {
    releaseCover()
  }
}

export function takeCoverAudio(stats: SoundtrackStats) {
  clearTimeout(expiry)
  const audio = pending
  const context = unlocked
  pending = undefined
  unlocked = undefined
  return audio ?? openCover(stats, context)
}
