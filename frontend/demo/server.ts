// Local demo only. Place the recap-demo build in dist/ beside this file.
// No upstream API or credentials. Demo state is reset on restart.
import { join } from 'node:path'
import { demoPeople } from './people'

const viewer = {
  id: 'mishanya',
  telegram_id: 123456 as number | null,
  tag: null as string | null,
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
  ['longname', 'Александра с очень длинным именем', 'female'],
  ['coffee', 'Кофя', 'female'],
  ['mike', 'Миша Волков', 'male'],
  ['artist', 'Василий Соколов', 'male'],
  ['cup', 'Кофья', 'female'],
  ['mirabel', 'Мирослава', 'female'],
  ['dad', 'папа', 'male'],
  ['misha', 'Миша', 'male'],
  ['kometa', 'Комета', 'female'],
  ['kira', 'Кира', 'female'],
  ['dima', 'Дмитрий', 'male'],
  ['mint', 'Мила', 'female'],
  ['konstantin', 'Костя', 'male'],
].map(([username, display_name, gender], i) => ({
  id: username,
  username,
  display_name,
  gender,
  role: 'user',
  captcha_type: 'none',
  total_hugs: 540 - Math.min(i, 5) * 76 - Math.max(0, i - 5) * 10,
  hugs_given: 260 - Math.min(i, 5) * 36 - Math.max(0, i - 5) * 5,
  hugs_received: 280 - Math.min(i, 5) * 40 - Math.max(0, i - 5) * 5,
  rank: i === 0 ? 'Легенда' : 'Мастер обнимашек',
  avg_response_time: [180, null, 720, 42, null, 123][i],
  mutual_total: i === 0 ? 86 : i === 4 ? 0 : 18,
  mutual_given: i === 0 ? 45 : i === 4 ? 0 : 10,
  mutual_received: i === 0 ? 41 : i === 4 ? 0 : 8,
}))
const me = viewer
const initialHistory = Array.from({ length: 30 }, (_, i) => {
  const friend = friends[i % 4]!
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

function invitations() {
  return [friends[0]!, friends[3]!].map((giver, i) => ({
    id: crypto.randomUUID(),
    giver_id: giver.id,
    giver_username: giver.username,
    giver_display_name: giver.display_name,
    giver_gender: giver.gender,
    receiver_id: viewer.id,
    hug_type: i === 0 ? 'warm' : 'standard',
    comment: i === 0 ? 'Ты сегодня молодец. Держи обнимашку 🫂' : null,
    created_at: new Date(Date.now() - (i ? 7 : 2) * 60000).toISOString(),
  }))
}

function publicHug(i: number, ago = 0) {
  const giver = friends[(i * 7) % friends.length]!
  const receiver = friends[(i * 7 + 1 + (i % 9)) % friends.length]!
  return {
    id: crypto.randomUUID(),
    giver_id: giver.id,
    giver_username: giver.username,
    giver_display_name: giver.display_name,
    giver_gender: giver.gender,
    receiver_id: receiver.id,
    receiver_username: receiver.username,
    receiver_display_name: receiver.display_name,
    created_at: new Date(Date.now() - ago).toISOString(),
    hug_type: ['warm', 'standard', 'standard', 'bear', 'soul'][i % 5],
    has_comment: false,
  }
}

function createSession() {
  return {
    me: { ...viewer },
    inbox: invitations(),
    history: [...initialHistory],
    publicFeed: Array.from({ length: 75 }, (_, i) =>
      publicHug(i, (2 + i * 25 + Math.round(86 * Math.sin(i / 3.8))) * 60000),
    ),
    feedOpenedAt: 0,
    liveCount: 0,
    claimed: false,
    codeActive: false,
    slots: 2,
    notes: new Map<string, string>(),
    blocked: new Set<string>(),
    outgoing: new Map<
      string,
      {
        id: string
        receiver_id: string
        receiver_username: string
        receiver_display_name?: string
        giver_id: string
        created_at: string
        hug_type: string
        comment?: string
      }
    >(),
    cooldownUntil: Date.now() + 1248000,
    baseSeconds: new Map<string, number>(),
  }
}
const sessions = new Map<string, ReturnType<typeof createSession>>()
function intimacy(id: string) {
  const close = id === 'tiver'
  const newPair = id === 'mira'
  return {
    tier: close ? 4 : newPair ? 0 : 2,
    tier_name: close ? 'Близкие' : newPair ? 'Незнакомцы' : 'Приятели',
    raw_score: close ? 67 : newPair ? 0 : 18,
    next_tier_at: close ? 80 : newPair ? 5 : 30,
    cooldown_reduction_pct: close ? 40 : newPair ? 0 : 20,
    bonus_coins: close ? 2 : newPair ? 0 : 1,
    available_hug_types: close
      ? ['standard', 'warm', 'group', 'bear', 'agressive']
      : newPair
        ? ['standard']
        : ['standard', 'bear', 'agressive'],
  }
}

const missing = () => Response.json({ message: 'Нет данных в демоверсии' }, { status: 404 })
async function api(path: string, url: URL, req: Request, state: ReturnType<typeof createSession>) {
  const { me, notes, blocked, outgoing, history, inbox } = state
  const remainingFor = (who: string) =>
    who === 'nana' ? Math.max(0, Math.ceil((state.cooldownUntil - Date.now()) / 1000)) : 0
  const method = req.method
  const slots = () => ({
    used_slots: outgoing.size,
    total_slots: state.slots,
    next_slot_cost: state.slots >= 5 ? null : state.slots * 10,
  })
  const people = [me, ...friends]
  const id = path.split('/').pop()!
  const target = people.find((u) => u.username === path.split('/')[2]?.replace(/^(@|%40)/, ''))
  const body = async () => (await req.json().catch(() => ({}))) as Record<string, string>
  const unavailable = () =>
    Response.json({ message: 'Действие недоступно в демо' }, { status: 409 })

  const json = Response.json
  if (path === '/auth/refresh') return json({ token: 'local-demo' })
  if (path === '/auth/logout' || path === '/announcements/active')
    return new Response(null, { status: 204 })
  if (path === '/users/me/settings' && method === 'PUT') {
    const { display_name, gender, tag } = await body()
    if (tag && tag !== me.tag) {
      if (me.balance < 5) return unavailable()
      me.balance -= 5
    }
    me.display_name = display_name || ''
    me.tag = tag || null
    if (gender) me.gender = gender
    return json(me)
  }
  if (path === '/users/me/telegram' && method === 'DELETE') {
    if ((await body()).password !== 'Demo-1234')
      return json({ code: 'WRONG_PASSWORD', message: 'Неверный текущий пароль' }, { status: 400 })
    me.telegram_id = null
    state.codeActive = false
    return json(me)
  }
  if (path === '/users/me/telegram/link-token' && method === 'POST') {
    me.telegram_id = 123456
    return json({ bot_url: null })
  }
  if (path === '/users/me/password/code' && method === 'POST') {
    state.codeActive = true
    return new Response(null, { status: 204 })
  }
  if (path === '/users/me/password' && method === 'PUT') {
    const { telegram_code, old_password } = await body()
    if (old_password !== undefined) {
      if (old_password !== 'Demo-1234')
        return json({ code: 'WRONG_PASSWORD', message: 'Неверный текущий пароль' }, { status: 400 })
      state.codeActive = false
      return json({ message: 'Demo only' })
    }
    if (!state.codeActive || telegram_code !== '482601')
      return json(
        { code: 'INVALID_PASSWORD_CODE', message: 'В демо используй код из подсказки.' },
        { status: 400 },
      )
    state.codeActive = false
    return json({ message: 'Demo only' })
  }
  if (path === '/daily-reward' && method === 'POST') {
    const already_claimed = state.claimed
    if (!state.claimed) me.balance += 10
    state.claimed = true
    return json({ amount: 10, streak_days: 3, new_balance: me.balance, already_claimed })
  }
  if (target && id === 'note') {
    if (method === 'DELETE') {
      notes.delete(target.id)
      return new Response(null, { status: 204 })
    }
    if (method === 'PUT') {
      const content = (await body()).content
      if (typeof content !== 'string' || !content.trim() || Array.from(content).length > 256)
        return unavailable()
      notes.set(target.id, content)
    }
    const content = notes.get(target.id)
    return content
      ? json({ content, target_id: target.id, updated_at: new Date().toISOString() })
      : missing()
  }
  if (target && id === 'block' && target.id !== me.id) {
    if (method === 'DELETE') blocked.delete(target.id)
    else if (method === 'POST') blocked.add(target.id)
    else return missing()
    return json({})
  }
  if (path === '/api/demo/outgoing' && method === 'GET') {
    outgoing.clear()
    state.slots = 2
    for (const [i, user] of [friends[2]!, friends[4]!].entries()) {
      const key = crypto.randomUUID()
      outgoing.set(key, {
        id: key,
        receiver_id: user.id,
        receiver_username: user.username,
        receiver_display_name: user.display_name,
        giver_id: me.id,
        created_at: new Date(Date.now() - (i + 1) * 180000).toISOString(),
        hug_type: 'standard',
      })
    }
    return new Response(null, { status: 303, headers: { Location: '/users' } })
  }
  if (path === '/api/demo/inbox' && method === 'GET') {
    state.inbox = invitations()
    return new Response(null, { status: 303, headers: { Location: '/dashboard#inbox' } })
  }
  if (method === 'POST' && /^\/hugs\/[^/]+\/(accept|decline)$/.test(path)) {
    const index = inbox.findIndex((item) => item.id === path.split('/')[2])
    if (index < 0) return missing()
    const item = inbox.splice(index, 1)[0]!
    if (id === 'decline') return json({ ...item, status: 'declined' })
    const accepted = {
      ...item,
      status: 'completed',
      accepted_at: new Date().toISOString(),
      receiver_username: me.username,
      receiver_display_name: me.display_name,
      receiver_gender: me.gender,
      has_comment: !!item.comment,
    }
    history.unshift(accepted)
    me.balance++
    me.hugs_received++
    me.total_hugs++
    return json(accepted)
  }
  if (path === '/hugs/slots/buy' && method === 'POST') {
    const price = slots().next_slot_cost
    if (price == null || me.balance < price) return unavailable()
    state.slots++
    me.balance -= price
    return json({ slots: slots(), new_balance: me.balance })
  }
  if (path.startsWith('/hugs/') && id === 'cancel' && method === 'POST') {
    outgoing.delete(path.split('/')[2]!)
    return json({})
  }
  if (path.startsWith('/hugs/cooldown/')) {
    const who = path.split('/')[3]!
    if (!friends.some((f) => f.id === who)) return missing()
    let base = state.baseSeconds.get(who) ?? 3600
    if (id === 'upgrade' && method === 'POST') {
      if (me.balance < 5 || base <= 300) return unavailable()
      const previous = base
      base = Math.max(300, base - 600)
      if (who === 'nana')
        state.cooldownUntil -=
          (previous - base) * 1000 * (1 - intimacy(who).cooldown_reduction_pct / 100)
      state.baseSeconds.set(who, base)
      me.balance -= 5
    }
    const reduction = intimacy(who).cooldown_reduction_pct
    const remaining = remainingFor(who)
    return json({
      giver_id: me.id,
      receiver_id: who,
      can_hug: !remaining && !blocked.has(who),
      remaining_seconds: remaining,
      cooldown_seconds: base,
      effective_cooldown_seconds: (base * (100 - reduction)) / 100,
      intimacy_reduction_pct: reduction,
    })
  }
  if (path === '/hugs/' + id && method === 'POST' && friends.some((f) => f.id === id)) {
    if (
      outgoing.size >= state.slots ||
      blocked.has(id) ||
      [...outgoing.values()].some((h) => h.receiver_id === id) ||
      (id === 'nana' && Date.now() < state.cooldownUntil)
    )
      return unavailable()
    const { hug_type, comment } = await body()
    const hug = {
      id: crypto.randomUUID(),
      receiver_id: id,
      receiver_username: id,
      receiver_display_name: friends.find((f) => f.id === id)?.display_name,
      giver_id: me.id,
      created_at: new Date().toISOString(),
      hug_type: hug_type || 'standard',
      comment,
    }
    outgoing.set(hug.id, hug)
    return json(hug)
  }
  if (method !== 'GET') return missing()
  switch (path) {
    case '/users/me':
      return json(me)
    case '/balance':
      return json({ user_id: me.id, amount: me.balance })
    case '/daily-reward/status':
      return json({
        can_claim: !state.claimed,
        streak_days: state.claimed ? 3 : 2,
        next_claim_at: new Date((Math.floor(Date.now() / 86400000) + 1) * 86400000).toISOString(),
      })
    case '/users/search': {
      const q = (url.searchParams.get('q') || '').trim()
      const offset = Number(url.searchParams.get('offset')) || 0
      const limit = Number(url.searchParams.get('limit')) || 30
      return json(
        demoPeople(
          people.filter((user) => !blocked.has(user.id)),
          q,
        )
          .slice(offset, offset + limit)
          .map((user) => {
            const { available_hug_types, bonus_coins } = intimacy(user.id)
            const remaining_seconds = remainingFor(user.id)
            return {
              ...user,
              hug_state: {
                available_hug_types,
                bonus_coins,
                remaining_seconds,
                can_hug: !remaining_seconds,
              },
            }
          }),
      )
    }
    case '/users/vips':
      return json([])
    case '/intimacy/connections':
      return json(
        friends
          .filter((user) => user.mutual_total && !blocked.has(user.id))
          .map((user) => ({
            user_id: user.id,
            username: user.username,
            display_name: user.display_name,
            intimacy: intimacy(user.id),
          })),
      )
    case '/hugs/activity': {
      const hour = new Date()
      hour.setMinutes(0, 0, 0)
      const events = [...history, ...state.publicFeed]
      return json(
        Array.from({ length: 24 }, (_, i) => {
          const start = hour.getTime() - (23 - i) * 3600000
          return {
            timestamp: new Date(start).toISOString(),
            count: events.filter((h) => {
              const at = Date.parse(h.created_at)
              return at >= start && at < start + 3600000
            }).length,
          }
        }),
      )
    }
    case '/hugs/inbox':
      return json(inbox)
    case '/users/me/blocked':
      return json(friends.filter((f) => blocked.has(f.id)))
    case '/streaks/top':
      return json(
        friends
          .filter((f, i) => i < 2 && !blocked.has(f.id))
          .map((f) => ({
            ...f,
            user_id: f.id,
            current_streak: f.id === 'tiver' ? 7 : 3,
            best_streak: 12,
            tier_level: 0,
          })),
      )
    case '/hugs/inbox/count':
      return json({ count: inbox.length })
    case '/hugs/outgoing':
      return json({ hugs: [...outgoing.values()], slots: slots() })
    case '/hugs/history':
      return json(history)
    case '/hugs/feed': {
      const offset = Number(url.searchParams.get('offset')) || 0
      const limit = Number(url.searchParams.get('limit')) || 50
      if (!offset) state.feedOpenedAt = Date.now()
      const completed = history.map(({ accepted_at, ...hug }) => ({
        ...hug,
        created_at: accepted_at,
      }))
      const feed = [...completed, ...state.publicFeed].sort(
        (a, b) => Date.parse(b.created_at) - Date.parse(a.created_at),
      )
      return json(feed.slice(offset, offset + limit))
    }
    case '/intimacy/leaderboard':
      return json(
        [
          [1, 2, 112],
          [0, 1, 67],
          [2, 4, 53],
          [3, 5, 39],
          [0, 2, 18],
          [6, 1, 9],
          [5, 4, 6],
        ].map(([a, b, score]) => {
          const left = people[a!]!,
            right = people[b!]!
          const tier = [5, 15, 30, 50, 80].filter((n) => score! >= n).length
          return {
            user_a_id: left.id,
            user_b_id: right.id,
            user_a_username: left.username,
            user_b_username: right.username,
            user_a_display_name: left.display_name,
            user_b_display_name: right.display_name,
            raw_score: score,
            tier,
            tier_name: ['Незнакомцы', 'Знакомые', 'Приятели', 'Друзья', 'Близкие', 'Родные души'][
              tier
            ],
          }
        }),
      )
    case '/leaderboard':
      return json(
        people
          .map((user) => ({ ...user, user_id: user.id }))
          .sort((a, b) => b.total_hugs - a.total_hugs),
      )
  }
  if (path.startsWith('/hugs/detail/')) {
    const hug = history.find((h) => h.id === id)
    return hug ? json(hug) : missing()
  }
  if (path.startsWith('/intimacy/')) return json(intimacy(id))
  if (path.startsWith('/streaks/')) {
    const streak = id === 'tiver' ? 7 : id === 'nana' ? 3 : 0
    const calendar = Array.from({ length: 90 }, (_, i) => ({
      date: new Date(Date.now() - (89 - i) * 86400000).toISOString().slice(0, 10),
      hug_count: i >= 90 - streak ? 2 : streak && i % 4 === 0 ? 1 : 0,
      completed: i >= 90 - streak,
    }))
    return json({
      streak: {
        current_streak: streak,
        best_streak: streak ? 12 : 0,
        tier_level: 0,
        a_hugged_today: !!streak,
        b_hugged_today: !!streak,
      },
      calendar,
    })
  }
  if (target && id === 'profile')
    return json({
      ...target,
      is_blocked: blocked.has(target.id),
      intimacy: target.id === me.id ? null : intimacy(target.id),
    })
  return missing()
}

Bun.serve({
  hostname: '0.0.0.0',
  port: 3000,
  async fetch(req, server) {
    const url = new URL(req.url)
    const path = url.pathname
    const key = req.headers.get('cookie')?.match(/(?:^|; *)prodhugs_motion_demo=([a-f0-9-]+)/)?.[1]
    if (path === '/api/v1/ws' && key && sessions.has(key) && server.upgrade(req, { data: { key } }))
      return
    if (path.startsWith('/api/')) {
      const current = key && sessions.get(key)
      const session = current || createSession()
      const response = await api(path.replace(/^\/api\/v[12]/, ''), url, req, session)
      if (!current) {
        const token = crypto.randomUUID()
        if (sessions.size >= 100) sessions.delete(sessions.keys().next().value!)
        sessions.set(token, session)
        response.headers.set(
          'Set-Cookie',
          'prodhugs_motion_demo=' + token + '; Path=/api; HttpOnly; SameSite=Strict',
        )
      }
      response.headers.set('Cache-Control', 'no-store')
      return response
    }
    // Only serve the built app, including direct SPA links such as /year/2026.
    const asset = /^\/(assets\/)?[\w.-]+\.[\w]+$/.test(path)
    const file = Bun.file(join(import.meta.dir, 'dist', asset ? path : 'index.html'))
    if (!(await file.exists())) return missing()
    return new Response(file, { headers: { 'Cache-Control': 'no-store' } })
  },
  websocket: {
    data: {} as { key: string; timer?: ReturnType<typeof setInterval> },
    open(ws) {
      // Only the demo emits synthetic events, for two minutes after opening the feed.
      ws.data.timer = setInterval(() => {
        const state = sessions.get(ws.data.key)
        if (!state || Date.now() - state.feedOpenedAt > 120000) return
        const data = publicHug(++state.liveCount)
        state.publicFeed.unshift(data)
        state.publicFeed.length = Math.min(150, state.publicFeed.length)
        ws.send(JSON.stringify({ type: 'hug_completed', data }))
      }, 6500)
    },
    close(ws) {
      clearInterval(ws.data.timer)
    },
    message(ws) {
      ws.send(JSON.stringify({ type: 'online_users', data: { user_ids: [me.id, friends[0]!.id] } }))
    },
  },
})
