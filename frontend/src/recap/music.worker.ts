import { score, type SoundtrackStats } from './score'
import { groove } from './groove'
import { winter } from './winter'

export type Part = 'pad' | 'lead' | 'sparkle' | 'bass' | 'kick' | 'tops'
export type Tracks = Record<Part, Float32Array<ArrayBuffer>>
export interface Instrument {
  beat: number
  transpose: number
  play: (part: Part, at: number, duration: number, sample: (t: number) => number) => void
}

// Render once off the UI thread. Wrap every note tail into the start of the loop.
self.onmessage = ({ data }: MessageEvent<SoundtrackStats>) => {
  const { beat, transpose, chords, swingNotes } = score(data)
  const rate = 24000
  const length = Math.round(beat * 4 * chords.length * rate)
  const track = () => new Float32Array(length)
  const tracks: Tracks = {
    pad: track(),
    lead: track(),
    sparkle: track(),
    bass: track(),
    kick: track(),
    tops: track(),
  }
  const play: Instrument['play'] = (part, at, duration, sample) => {
    const buffer = tracks[part],
      start = Math.round(at * rate),
      end = Math.round(duration * rate)
    for (let i = 0; i < end; i++) {
      const fade = Math.min(1, i / 120, (end - 1 - i) / 480)
      buffer[(start + i) % length]! += sample(i / rate) * fade
    }
  }
  const instrument = { play, beat, transpose }
  const rhythm = groove(instrument),
    phrase = winter(instrument, swingNotes)
  const levels = [0.018, 0.032, 0.042, 0.034, 0.028, 0.018]
  chords.forEach((notes, index) => {
    const at = index * beat * 4
    rhythm(at, index, notes[0]!)
    phrase(at, index, notes)
    notes.forEach((key, j) => {
      const hz = 440 * 2 ** ((key + transpose - 69) / 12)
      play('pad', at, beat * 7, (t) => {
        const phase = t * hz * 2 * Math.PI
        const fade = Math.min(1, t / beat, (7 - t / beat) / 3)
        return (
          fade *
          levels[j]! *
          (Math.sin(phase) + 0.74 * Math.sin(phase * 1.003) + 0.24 * Math.sin(phase * 2))
        )
      })
    })
  })
  self.postMessage(
    { rate, tracks },
    { transfer: Object.values(tracks).map((track) => track.buffer) },
  )
}
