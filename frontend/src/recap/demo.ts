import { profiles } from './fixtures'

export function profileFor(id: unknown) {
  return profiles.find((p) => p.id === id) ?? profiles[0]!
}
