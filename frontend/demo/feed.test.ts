import { expect, test } from 'bun:test'
import { createFeedTimeline, mergeFeedHead } from '../src/lib/feedTimeline'
import type { HugFeedItem } from '../src/stores/hugs'

const hug = (id: string) => ({ id }) as HugFeedItem

test('live hugs received before the initial page never appear twice', () => {
  const timeline = createFeedTimeline()
  expect(timeline.take(hug('fresh'))).toBe(true)
  expect(timeline.page([hug('fresh'), hug('old')])).toEqual([hug('old')])
  expect(timeline.take(hug('old'))).toBe(false)
  expect(timeline.offset).toBe(2)
})

test('queued hugs count towards the offset when loading earlier activity', () => {
  const timeline = createFeedTimeline()
  timeline.page([hug('a'), hug('b')])
  timeline.take(hug('d'))
  timeline.take(hug('c'))
  expect(timeline.offset).toBe(4)
  expect(timeline.page([hug('b'), hug('e'), hug('f')])).toEqual([hug('e'), hug('f')])
  expect(timeline.offset).toBe(6)
})

test('catching up deduplicates socket events and detects a whole missing page', () => {
  expect(mergeFeedHead([hug('c'), hug('a')], [hug('c'), hug('b'), hug('a')], 3)).toEqual({
    fresh: [hug('b')],
    gap: false,
  })
  expect(mergeFeedHead([hug('a')], [hug('d'), hug('c'), hug('b')], 3).gap).toBe(true)
})
