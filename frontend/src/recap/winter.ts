import type { Instrument } from './music.worker'

export function winter({ play, beat, transpose }: Instrument, swingNotes: boolean) {
  const tau = Math.PI * 2
  function pluck(at: number, key: number, strength: number) {
    const hz = 440 * 2 ** ((key + transpose - 69) / 12)
    play('lead', at, 1.9, (t) => {
      const x = tau * hz * t
      return (
        strength *
        Math.min(1, t / 0.014) *
        (Math.sin(x) * 0.082 * Math.exp(-t / 0.28) +
          Math.sin(1.003 * x) * 0.046 * Math.exp(-t / 0.38) +
          Math.sin(2.002 * x) * 0.032 * Math.exp(-t / 0.12) +
          Math.sin(3.008 * x) * 0.014 * Math.exp(-t / 0.065))
      )
    })
  }
  // Call / response over eight bars, leaving the last half bar open.
  const phrases = [
    [
      [0, 69],
      [3, 74],
      [6, 78],
      [10, 76],
      [14, 69],
    ],
    [
      [2, 71],
      [5, 74],
      [8, 69],
    ],
    [
      [0, 66],
      [3, 69],
      [6, 74],
      [11, 78],
      [14, 76],
    ],
    [
      [2, 71],
      [6, 69],
      [12, 64],
    ],
    [
      [0, 69],
      [3, 74],
      [6, 78],
      [9, 81],
      [12, 76],
    ],
    [
      [2, 74],
      [6, 71],
      [10, 69],
    ],
    [
      [0, 66],
      [3, 69],
      [6, 74],
      [10, 78],
      [14, 74],
    ],
    [
      [0, 71],
      [3, 69],
      [6, 64],
    ],
  ] as const

  return (at: number, index: number, notes: number[]) => {
    for (const [step, key] of phrases[index]!) {
      if (!swingNotes && step === 14) continue
      pluck(
        at + ((step + (step % 2 ? 0.115 : 0)) * beat) / 4,
        key,
        step === 0 ? 1 : step >= 12 ? 0.61 : 0.82,
      )
    }
    // An independent upper voice can answer the main phrase or play by itself.
    const order = swingNotes ? [2, 3, 4, 5, 4, 3, 5, 4] : [2, 4, 5, 3]
    order.forEach((rank, i) => {
      const hz = 440 * 2 ** ((notes[rank]! + transpose + 12 - 69) / 12)
      play('sparkle', at + (i * beat * 4) / order.length, 1.5, (t) => {
        const x = tau * hz * t
        return (
          0.062 *
          Math.min(1, t / 0.026) *
          Math.exp(-5 * t) *
          (Math.sin(x) + 0.24 * Math.sin(x * 2.005) + 0.08 * Math.sin(x * 3.1))
        )
      })
    })
  }
}
