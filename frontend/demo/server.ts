// Local demo only. Place the recap-demo build in dist/ beside this file.
// No upstream API or credentials. Demo state is reset on restart.
import { join } from 'node:path'

const me = {
  id: 'mishanya',
  username: 'mishanya',
  display_name: 'Мишаня',
  gender: 'male',
  role: 'user',
  captcha_type: 'none',
  total_hugs: 428,
  hugs_given: 231,
  hugs_received: 197,
  rank: 'Мастер обнимашек',
  balance: 2792,
}
const friends = [
  ['tiver', 'Тивер', 'male'],
  ['nana', 'Нана', 'female'],
  ['albert', 'Альберт', 'male'],
  ['asya', 'Ася', 'female'],
  ['mira', 'Мира', 'female'],
].map(([username, display_name, gender], i) => ({
  id: username,
  username,
  display_name,
  gender,
  role: 'user',
  captcha_type: 'none',
  total_hugs: 540 - i * 76,
  hugs_given: 260 - i * 36,
  hugs_received: 280 - i * 40,
  rank: i === 0 ? 'Легенда' : 'Мастер обнимашек',
  mutual_total: i === 0 ? 86 : 18,
  mutual_given: i === 0 ? 45 : 10,
  mutual_received: i === 0 ? 41 : 8,
}))
const people = [me, ...friends]
const history = Array.from({ length: 30 }, (_, i) => {
  const friend = friends[i % friends.length]!
  const [giver, receiver] = i % 2 ? [friend, me] : [me, friend]
  const created_at = new Date(Date.now() - (i * 160 + 11) * 60000).toISOString()
  return {
    id: 'hug-' + i,
    status: 'completed',
    created_at,
    accepted_at: created_at,
    giver_id: giver.id,
    giver_username: giver.username,
    giver_gender: giver.gender,
    giver_display_name: giver.display_name,
    receiver_id: receiver.id,
    receiver_username: receiver.username,
    receiver_gender: receiver.gender,
    receiver_display_name: receiver.display_name,
    hug_type: i % 3 ? 'standard' : 'warm',
    has_comment: i % 3 === 0,
    comment: i % 3 === 0 ? 'Пусть сегодня будет тепло!' : null,
  }
})

let claimed = false
const missing = () => Response.json({ message: 'Нет данных в демоверсии' }, { status: 404 })
function api(path: string, url: URL, method: string) {
  const json = Response.json
  if (path === '/auth/refresh') return json({ token: 'local-demo' })
  if (path === '/auth/logout' || path === '/announcements/active')
    return new Response(null, { status: 204 })
  if (path === '/daily-reward' && method === 'POST') {
    const already_claimed = claimed
    if (!claimed) me.balance += 10
    claimed = true
    return json({ amount: 10, streak_days: 3, new_balance: me.balance, already_claimed })
  }
  if (method !== 'GET') return missing()
  switch (path) {
    case '/users/me':
      return json(me)
    case '/balance':
      return json({ user_id: me.id, amount: me.balance })
    case '/daily-reward/status':
      return json({
        can_claim: !claimed,
        streak_days: claimed ? 3 : 2,
        next_claim_at: new Date((Math.floor(Date.now() / 86400000) + 1) * 86400000).toISOString(),
      })
    case '/users/search': {
      const q = (url.searchParams.get('q') || '').toLowerCase().replace(/^@/, '')
      return json(
        friends.filter(
          (user) => user.username.includes(q) || user.display_name.toLowerCase().includes(q),
        ),
      )
    }
    case '/users/vips':
    case '/users/me/blocked':
    case '/intimacy/leaderboard':
    case '/intimacy/connections':
    case '/streaks/top':
    case '/hugs/activity':
    case '/hugs/inbox':
      return json([])
    case '/hugs/inbox/count':
      return json({ count: 0 })
    case '/hugs/outgoing':
      return json({ hugs: [], slots: { used_slots: 0, total_slots: 2, next_slot_cost: 20 } })
    case '/hugs/history':
      return json(history)
    case '/hugs/feed':
      return json(history.slice(Number(url.searchParams.get('offset'))))
    case '/leaderboard':
      return json(
        people
          .map((user) => ({ ...user, user_id: user.id }))
          .sort((a, b) => b.total_hugs - a.total_hugs),
      )
  }
  const id = path.split('/').pop()
  if (path.startsWith('/hugs/detail/')) {
    const hug = history.find((h) => h.id === id)
    return hug ? json(hug) : missing()
  }
  if (path.startsWith('/hugs/cooldown/'))
    return json({
      giver_id: me.id,
      receiver_id: id,
      can_hug: true,
      remaining_seconds: 0,
      cooldown_seconds: 3600,
      effective_cooldown_seconds: 3600,
      intimacy_reduction_pct: 0,
    })
  if (path.startsWith('/streaks/'))
    return json({ streak: { current_streak: 0, best_streak: 3, tier_level: 0 }, calendar: [] })
  const profile = path.match(/^\/users\/([^/]+)\/profile$/)
  if (profile) {
    const user = people.find((u) => u.username === profile[1].replace(/^(@|%40)/, ''))
    return user ? json(user) : missing()
  }
  return missing()
}

Bun.serve({
  hostname: '0.0.0.0',
  port: 3000,
  async fetch(req, server) {
    const url = new URL(req.url)
    const path = url.pathname
    if (path === '/api/v1/ws' && server.upgrade(req)) return
    if (path.startsWith('/api/')) return api(path.replace(/^\/api\/v[12]/, ''), url, req.method)
    // Only serve the built app, including direct SPA links such as /year/2026.
    const asset = /^\/(assets\/)?[\w.-]+\.[\w]+$/.test(path)
    const file = Bun.file(join(import.meta.dir, 'dist', asset ? path : 'index.html'))
    if (!(await file.exists())) return missing()
    return new Response(file, { headers: { 'Cache-Control': 'no-store' } })
  },
  websocket: {
    message(ws) {
      ws.send(JSON.stringify({ type: 'online_users', data: { user_ids: [me.id, friends[0]!.id] } }))
    },
  },
})
