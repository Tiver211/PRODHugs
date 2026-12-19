import { expect, test } from 'bun:test'
import { clearTabPositions, isTab, rememberTab, tabPosition } from '../src/lib/tabs'

test('each main tab keeps its own position until the account scope is destroyed', () => {
  const tabs = ['dashboard', 'users', 'feed', 'connections', 'leaderboard']
  tabs.forEach((tab, i) => rememberTab(tab, i * 120 + 15))
  expect(tabs.map(tabPosition)).toEqual([15, 135, 255, 375, 495])
  rememberTab('feed', -9)
  expect(tabPosition('feed')).toBe(0)
  clearTabPositions()
  expect(tabs.map(tabPosition)).toEqual([0, 0, 0, 0, 0])
})

test('personal forms, profiles, admin, login and recap never become cached screens', () => {
  for (const name of [
    'user-profile',
    'user-profile-by-username',
    'settings',
    'admin',
    'login',
    'recap',
    'constructor',
    undefined,
  ]) {
    expect(isTab(name)).toBe(false)
    rememberTab(name, 111)
    expect(tabPosition(name)).toBe(0)
  }
})
