import { expect, test } from 'bun:test'
import { TAB_FRESH_MS } from '../src/lib/tabs'
import { createPeoplePage } from '../src/lib/peoplePage'
import type { SearchUser } from '../src/stores/hugs'

const row = { id: 'one', username: 'one', role: 'user' } satisfies SearchUser

test('home and people share a request but never share pagination mutations', async () => {
  let requests = 0
  let time = 0
  const page = createPeoplePage(
    async () => {
      requests++
      return [row]
    },
    () => time,
  )
  const [a, b] = await Promise.all([page.read(), page.read()])
  b.push({ ...row, id: 'two' })
  expect(a.length).toBe(1)
  expect(page.peek()).toEqual([row])
  time = TAB_FRESH_MS - 1
  await page.read()
  expect(requests).toBe(1)
  time++
  await page.read()
  expect(requests).toBe(2)
})

test('failed background load leaves the screen intact and the next visit retries', async () => {
  let time = 0
  let failed = false
  const page = createPeoplePage(
    async () => {
      if (failed) throw new Error('offline')
      return [row]
    },
    () => time,
  )
  await page.read()
  time = TAB_FRESH_MS
  failed = true
  await expect(page.read()).rejects.toThrow('offline')
  expect(page.peek()).toEqual([row])
  failed = false
  expect(await page.read()).toEqual([row])
  expect(createPeoplePage(async () => []).peek()).toBeUndefined()
})
