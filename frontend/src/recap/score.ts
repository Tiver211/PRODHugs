export interface SoundtrackStats {
  months: number[]
  peakHour: number
  invited: number
  streak: number
}

// The common tones keep sounding while the other voices drift into the next chord.
const chords = [
  [38, 45, 54, 61, 64, 69],
  [35, 42, 54, 57, 62, 69],
  [31, 43, 54, 59, 62, 69],
  [33, 45, 52, 59, 62, 66],
  [38, 45, 52, 57, 61, 66],
  [31, 43, 50, 57, 59, 66],
  [35, 42, 50, 57, 62, 66],
  [33, 45, 52, 57, 62, 64],
]

export function score({ months, peakHour, invited, streak }: SoundtrackStats) {
  const total = months.reduce((a, b) => a + b, 0)
  const top = months.indexOf(Math.max(...months))
  const transpose = [0, 2, 4, 5, 7, -3, -5, 2, 0, 4, -2, 5][top] ?? 0
  const spread = 0.45 + 0.35 * Math.min(1, invited / Math.max(1, total))
  const warmth = peakHour >= 20 || peakHour < 6 ? 0.82 : 1
  const bpm = 116 + Math.min(12, Math.round(Math.sqrt(total) / 2))
  const beat = 60 / bpm
  return { transpose, spread, warmth, beat, chords, swingNotes: streak >= 10 }
}
