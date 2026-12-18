import { expect, test } from 'bun:test'
import { demoPeople } from './people'

const users = [
  { username: 'cup', display_name: 'Кофья' },
  { username: 'coffee', display_name: 'Кофя' },
  { username: 'mishanya', display_name: 'Мишаня' },
  { username: 'artist', display_name: 'Василий Соколов' },
]

test('demo orders direct hits before typo suggestions and respects @', () => {
  const names = (q: string) => demoPeople(users, q).map((user) => user.username)
  expect(names('КОФЯ')).toEqual(['coffee', 'cup'])
  expect(names('Кфоя')).toEqual(['coffee'])
  expect(names('Кфя')).toEqual([])
  expect(names('мишня')).toEqual(['mishanya'])
  expect(names('@миша')).toEqual([])
  expect(names('@mish')).toEqual(['mishanya'])
  expect(names('ьшырфтнф')).toEqual(['mishanya'])
  expect(names('Соклоов')).toEqual(['artist'])
})
