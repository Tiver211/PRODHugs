import type { Instrument } from './music.worker'

export function groove({ play, beat, transpose }: Instrument) {
  const tau = Math.PI * 2
  function kick(t: number) {
    return Math.sin(tau * (49 * t + 1.6 * (1 - Math.exp(-45 * t)))) * Math.exp(-12 * t) * 0.46
  }
  function sub(at: number, key: number, length: number) {
    const hz = 440 * 2 ** ((key + transpose - 69) / 12)
    play('bass', at, length, (t) => {
      const phase = tau * hz * (t + 0.0012 * (1 - Math.exp(-48 * t)))
      const gain = Math.min(1, t / 0.032, (length - t) / 0.048)
      return (
        gain *
        0.15 *
        Math.exp(-1.35 * t) *
        (Math.sin(phase) + 0.48 * Math.sin(2 * phase) + 0.21 * Math.sin(3 * phase))
      )
    })
  }
  return (at: number, index: number, root: number) => {
    const time = (step: number) => at + ((step + (step % 2 ? 0.115 : 0)) * beat) / 4
    const rest = index === 7
    for (const step of rest ? [0] : index % 2 ? [0, 7, 10] : [0, 6, 11])
      play('kick', time(step), 0.38, (t) => kick(t) * (step === 0 ? 1 : 0.83))
    for (const step of rest ? [4] : [4, 12]) {
      play(
        'tops',
        time(step) + 0.009,
        0.28,
        (t) =>
          0.078 * Math.sin(t * tau * 197) * Math.exp(-30 * t) +
          (Math.random() * 2 - 1) * 0.095 * Math.exp(-16 * t),
      )
    }
    for (const step of rest ? [2, 6] : [2, 5, 6, 9, 10, 14, 15]) {
      let previous = 0
      play('tops', time(step), 0.16, (t) => {
        const value = Math.random() * 2 - 1
        const high = value - previous
        previous = value
        return high * (step % 2 ? 0.012 : 0.028) * Math.exp(-35 * t)
      })
    }
    sub(time(0) + 0.085, root, beat * 1.06)
    if (!rest) {
      sub(time(6), root + 12, beat * 0.37)
      sub(time(9), root, beat * 0.84)
      if (index % 2 === 0) sub(time(14), root + 7, beat * 0.39)
    }
  }
}
