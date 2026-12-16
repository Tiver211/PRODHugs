// Completed hugs. Dates and times are Moscow wall time throughout the demo.
export interface Hug {
  day: string
  time: string
  friend: string
  sent: boolean
  kind: 'standard' | 'warm' | 'bear' | 'soul'
  comment: boolean
}

const pad = (n: number) => String(n).padStart(2, '0')
const date = (m: number, d: number) => '2026-' + pad(m) + '-' + pad(d)
const order = (a: Hug, b: Hug) => (a.day + a.time).localeCompare(b.day + b.time)
const names =
  'Саша Вика Максим Маша Лёша Ксюша Ваня Соня Даня Мира Олег Ника Артём Лиза Петя Лена Женя Миша Лера Серёжа Гриша Полина Дима Оля Егор Ира Антон Алиса Яна Настя Слава Катя Матвей'.split(
    ' ',
  )

// Stable variation without a dependency on the current time or device timezone.
function event(day: string, friend: string, i: number, hour: number): Hug {
  return {
    day,
    friend,
    time: pad(hour) + ':' + pad((17 + i * 31) % 60),
    sent: i % 2 === 1,
    kind: i % 9 === 0 ? 'soul' : i % 5 === 0 ? 'bear' : i % 3 === 0 ? 'standard' : 'warm',
    comment: i % 7 === 0 || i % 4 === 1,
  }
}

function main() {
  const hugs: Hug[] = []
  const months = [26, 30, 64, 28, 44, 32, 28, 24, 39, 45, 38, 30]
  const regulars = [
    ['Тивер', [8, 9, 14, 4, 6, 4, 3, 3, 5, 12, 10, 8]],
    ['Нана', [4, 4, 5, 5, 8, 6, 3, 2, 3, 2, 2, 2]],
    ['Альберт', [2, 2, 2, 3, 3, 3, 8, 6, 7, 5, 4, 3]],
  ] as const
  // Two visits separated by 99 days, then 17 more hugs with Ася.
  const reunionDates: Record<number, number[]> = {
    5: [2, 12, 28],
    9: [4, 9, 14, 23, 29],
    10: [3, 9, 15, 20, 25, 30],
    11: [4, 12, 21, 28],
    12: [2, 9, 14],
  }
  months.forEach((total, index) => {
    const m = index + 1
    const days = Array.from(
      { length: m === 12 ? 16 : new Date(Date.UTC(2026, m, 0)).getUTCDate() },
      (_, i) => i + 1,
    ).filter((d) => d % 7 !== 1 && (m !== 3 || d < 4 || d > 19))
    const fixed = reunionDates[m] ?? []
    const slots: number[] = []
    if (m === 3) {
      for (let d = 5; d <= 18; d++) {
        for (let j = 0; j < (d === 8 ? 12 : d === 11 ? 3 : 2); j++) slots.push(d)
      }
    }
    const add = (day: number, name: string) => {
      const key = date(m, day)
      const n = hugs.length
      const weekend = [0, 6].includes(new Date(key).getUTCDay())
      const hour = weekend
        ? [14, 17, 14, 12, 19, 21, 15][n % 7]!
        : [22, 19, 21, 22, 15, 18, 11, 20, 23][n % 9]!
      hugs.push(event(key, name, n, hour))
    }
    fixed.forEach((d) => add(d, 'Ася'))
    const singles = [1, 4, 7, 10, 12].indexOf(m)
    if (singles >= 0) add(10, names[28 + singles]!)
    const count = total - fixed.length - Number(singles >= 0)
    for (let i = slots.length; i < count; i++) slots.push(days[(i * 11 + index) % days.length]!)
    const queue: { name: string; at: number }[] = regulars.flatMap(([name, counts]) =>
      Array.from({ length: counts[index]! }, (_, i) => ({ name, at: (i + 0.3) / counts[index]! })),
    )
    const extra = count - queue.length
    for (let i = 0; i < extra; i++) {
      const group = Math.floor(index / 3) * 7
      queue.push({ name: names[group + ((i + index) % 7)]!, at: (i + 0.5) / extra })
    }
    queue.sort((a, b) => a.at - b.at)
    if (m === 3) {
      // Bring seven friends into the spring series instead of repeating a pair on the same day.
      for (const [offset, i] of [6, 7, 9, 11, 13, 16, 20].entries()) {
        const replacement = queue.find((entry, j) => j >= 39 && names.includes(entry.name))!
        replacement.name = queue[i]!.name
        queue[i]!.name = names[7 + offset]!
      }
    }
    slots.forEach((day, i) => {
      const name = queue[i]!.name
      // Spread repeat invitations out, including the 12-person gathering on March 8.
      const duplicate = (d: number) => hugs.some((h) => h.day === date(m, d) && h.friend === name)
      const available = duplicate(day) ? days.find((d) => !duplicate(d)) : day
      add(available ?? day, name)
    })
  })
  hugs.sort(order)
  const nana = hugs.find((h) => h.friend === 'Нана')!
  nana.day = date(1, 2)
  nana.time = '00:17'
  hugs.sort(order)
  for (const [subset, target] of [
    [hugs.filter((h) => h.friend === 'Тивер'), 45],
    [hugs.filter((h) => h.friend !== 'Тивер'), 186],
  ] as const) {
    subset.forEach(
      (h, i) =>
        (h.sent =
          Math.floor(((i + 1) * target) / subset.length) >
          Math.floor((i * target) / subset.length)),
    )
  }
  return hugs
}

const newcomer = ['Лиза', 'Лиза', 'Лиза', 'Ира', 'Лиза', 'Ира'].map((name, i) =>
  event(date(12, [7, 8, 9, 11, 13, 15][i]!), name, i, [10, 18, 12, 21, 17, 19][i]!),
)
const pair = Array.from({ length: 54 }, (_, i) =>
  event(
    new Date(Date.UTC(2026, 1, 1 + i * 5 + Math.floor(i / 3))).toISOString().slice(0, 10),
    'Мира',
    i,
    [8, 9, 8, 7, 8][i % 5]!,
  ),
)
const night = Array.from({ length: 138 }, (_, i) =>
  event(
    new Date(Date.UTC(2026, 2, 1 + i * 2)).toISOString().slice(0, 10),
    names[(i * 13) % 33]!,
    i,
    [23, 1, 23, 0, 22, 2, 23][i % 7]!,
  ),
)

export const profiles: { id: string; name: string; description: string; hugs: Hug[] }[] = [
  { id: 'main', name: 'Мишаня', description: 'Целый год в объятиях', hugs: main() },
  { id: 'new', name: 'Кирилл', description: 'Первые объятия в декабре', hugs: newcomer },
  { id: 'pair', name: 'Илья', description: 'Весь год вдвоём', hugs: pair },
  { id: 'night', name: 'Лев', description: 'Ночные посиделки', hugs: night },
]
