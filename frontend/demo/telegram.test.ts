import { expect, test } from 'bun:test'
import { isTelegramLaunch } from '../src/lib/telegram'

function host(hash: string, bridge = false) {
  const view = {
    location: { hash },
    TelegramWebviewProxy: bridge ? {} : undefined,
  } as unknown as Window
  Object.defineProperty(view, 'parent', { value: view })
  return view
}

test('regular website links never start Telegram authentication', () => {
  for (const hash of ['', '#inbox', '#invite-42', '#tgWebAppData=example']) {
    expect(isTelegramLaunch(host(hash))).toBe(false)
  }
  expect(isTelegramLaunch(host('#inbox', true))).toBe(false)
})

test('recognize native launches and handle missing data without silently restoring cookies', () => {
  expect(isTelegramLaunch(host('#tgWebAppData=test%3D1&tgWebAppVersion=8.0', true))).toBe(true)
  expect(isTelegramLaunch(host('#tgWebAppVersion=8.0', true))).toBe(true)
})
