import { expect, test } from 'bun:test'
import type { Hug } from '../src/recap/types'
import { profiles } from '../src/recap/fixtures'
import { makeStories, summarize } from '../src/recap/insights'

const hug = (day: string, friend = 'Друг'): Hug => ({
  day,
  friend,
  friendId: friend,
  time: '17:30',
  sent: true,
  comment: false,
  kind: 'standard',
})
const ids = (events: Hug[]) => makeStories(summarize(events)).map((c) => c.id)

test('reunion requires two hugs with the same person at least 30 calendar days apart', () => {
  const first = hug('2026-01-01')
  expect(ids([first, hug('2026-01-30')])).not.toContain('reunion')
  expect(ids([first, hug('2026-01-31', 'Другой')])).not.toContain('reunion')
  expect(ids([first, hug('2026-01-31')])).toContain('reunion')
  const summary = summarize([hug('2026-06-11'), first, hug('2026-06-12')])
  expect(summary.memories.reunion).toMatchObject({ distance: 161, since: 1 })
})
test('unrelated years, sparse data and streaks across a month boundary', () => {
  expect(ids([hug('2025-12-31')])).toEqual(['cover', 'empty'])
  expect(ids([hug('2026-01-01')])).toEqual(['cover', 'count', 'hello', 'final'])
  const rows = ['2026-01-30', '2026-01-31', '2026-02-01'].map((day) => hug(day))
  expect(summarize(rows).streak.length).toBe(3)
  expect(ids(rows)).toContain('streak')
  expect(ids(rows)).not.toContain('first')
})
test('profiles have unique, stable sequences and consistent totals', () => {
  const sequences = new Set()
  for (const { hugs } of profiles) {
    const d = summarize(hugs),
      list = ids(hugs)
    expect(list).toEqual(ids([...hugs].reverse()))
    expect(new Set(list).size).toBe(list.length)
    expect(list.length).toBeLessThanOrEqual(12)
    expect(list.at(-1)).toBe('final')
    expect(d.months.reduce((a, b) => a + b, 0)).toBe(hugs.length)
    expect([...d.weekdays, ...d.weekends].reduce((a, b) => a + b, 0)).toBe(hugs.length)
    if (list.includes('first')) expect(d.memories.first?.name).toBe(d.hugs[0]?.friend)
    sequences.add(list.join())
  }
  expect(sequences.size).toBe(profiles.length)
})

test('namesakes are separate people and cannot create a false reunion', () => {
  const rows = [hug('2026-01-01'), { ...hug('2026-10-01'), friendId: 'other' }]
  const d = summarize(rows)
  expect(d.people).toBe(2)
  expect(d.memories.first?.together).toBe(1)
  expect(d.memories.reunion).toBeUndefined()
})
