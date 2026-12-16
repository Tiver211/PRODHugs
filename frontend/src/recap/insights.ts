import type { Hug } from './types'
import { plural, hugTypeLabel } from '../lib/utils'

export type Moment = {
  title: string
  value: string
  unit: string
  body: string
  art: 'orbit' | 'echo' | 'calendar' | 'pair' | 'spark'
  detail?: string
}
type Story = { id: string; title: string; preset: number; moment?: Moment }
export const monthNames =
  'январе феврале марте апреле мае июне июле августе сентябре октябре ноябре декабре'.split(' ')
const dateFmt = new Intl.DateTimeFormat('ru', { day: 'numeric', month: 'long', timeZone: 'UTC' })
export const dateLabel = (day: string) => dateFmt.format(Date.parse(day))
const dayId = (day: string) => Date.parse(day) / 86400000
const monthOf = (h: Hug) => Number(h.day.slice(5, 7)) - 1
const hourOf = (h: Hug) => Number(h.time.slice(0, 2))
const weekday = (h: Hug) => new Date(h.day).getUTCDay()
const off = (h: Hug) => [0, 6].includes(weekday(h))
const times = (n: number) => plural(n, 'раз', 'раза', 'раз')
const hugsText = (n: number) => plural(n, 'объятие', 'объятия', 'объятий')
function group(rows: Hug[], key: (h: Hug) => string) {
  const map = new Map<string, Hug[]>()
  for (const row of rows) {
    const id = key(row)
    if (!map.has(id)) map.set(id, [])
    map.get(id)!.push(row)
  }
  return [...map.values()]
}
function histogram(rows: Hug[], n: number, key: (h: Hug) => number) {
  const counts = Array<number>(n).fill(0)
  for (const h of rows) counts[key(h)]!++
  return counts
}
export function summarize(history: Hug[], year = 2026) {
  const hugs = history
    .filter((h) => h.day.startsWith(year + '-'))
    .sort((a, b) => (a.day + a.time).localeCompare(b.day + b.time))
  const months = histogram(hugs, 12, monthOf)
  const byDay = group(hugs, (h) => h.day)
  const pairs = group(hugs, (h) => h.friendId).sort((a, b) => b.length - a.length)
  const friends = pairs.map((rows) => ({
    id: rows[0]!.friendId,
    name: rows[0]!.friend,
    counts: histogram(rows, 4, (h) => Math.floor(monthOf(h) / 3)),
    total: rows.length,
    sent: rows.filter((h) => h.sent).length,
  }))
  const quarters = ['Янв — мар', 'Апр — июн', 'Июл — сен', 'Окт — дек']
  // Rank all friends before limiting the chart. Annual order breaks quarterly ties.
  const leaders = friends.length
    ? quarters.map((_, i) => friends.reduce((a, b) => (a.counts[i]! >= b.counts[i]! ? a : b)))
    : []
  const top = friends[0]
  const first = hugs[0]
  const firstPerson = friends.find((f) => f.id === first?.friendId)
  const best = byDay.reduce((a, b) => (a.length >= b.length ? a : b), [] as Hug[])
  let run = 0,
    start = 0,
    length = 0
  byDay.forEach((rows, i) => {
    if (i === 0 || dayId(rows[0]!.day) - dayId(byDay[i - 1]![0]!.day) !== 1) run = i
    if (i - run + 1 > length) {
      length = i - run + 1
      start = run
    }
  })
  const series = byDay.slice(start, start + length).flat()
  let reunion:
    { name: string; before: string; after: string; since: number; distance: number } | undefined
  for (const pair of pairs)
    for (let i = 1; i < pair.length; i++) {
      const before = pair[i - 1]!.day,
        after = pair[i]!.day,
        distance = dayId(after) - dayId(before)
      if (distance >= 30 && distance > (reunion?.distance ?? 0))
        reunion = { name: pair[i]!.friend, before, after, since: pair.length - i - 1, distance }
    }
  const hours = histogram(hugs, 24, hourOf)
  const invited = hugs.filter((h) => h.sent).length
  const streak = {
    length,
    days: byDay.slice(start, start + length).map((rows) => rows[0]!.day),
    count: series.length,
    people: new Set(series.map((h) => h.friendId)).size,
  }
  const peakHour = hours.indexOf(Math.max(...hours))
  return {
    year,
    hugs,
    months,
    invited,
    streak,
    peakHour,
    byDay,
    pairs,
    people: pairs.length,
    repeated: pairs.filter((p) => p.length > 1).length,
    friend: {
      name: top?.name ?? '',
      sent: top?.sent ?? 0,
      received: (top?.total ?? 0) - (top?.sent ?? 0),
    },
    bestDay: {
      month: best.length ? monthOf(best[0]!) : -1,
      date: best.length ? dateLabel(best[0]!.day) : '',
      count: best.length,
    },
    weekdays: histogram(
      hugs.filter((h) => !off(h)),
      24,
      hourOf,
    ),
    weekends: histogram(hugs.filter(off), 24, hourOf),
    musicStats: { months, invited, streak: length, peakHour },
    memories: {
      quarters,
      leaders,
      friends: [...new Set(leaders)],
      first: first
        ? {
            name: first.friend,
            time: first.time,
            date: dateLabel(first.day),
            together: firstPerson!.total,
          }
        : undefined,
      reunion,
    },
  }
}
export type Summary = ReturnType<typeof summarize>

export function cardDays({ streak, byDay }: Summary) {
  const consecutive = streak.length >= 3
  const days = consecutive ? streak.length : byDay.length
  const unit = plural(days, 'день', 'дня', 'дней').split(' ')[1]
  return [days, unit + (consecutive ? ' подряд' : ' вместе')] as const
}

// Pick the strongest story per theme first, then order by narrative position.
export function makeStories(d: Summary): Story[] {
  const { hugs, people, months, byDay, streak, memories, friend, invited } = d
  const n = hugs.length
  const cover = { id: 'cover', title: 'Обложка', preset: 0 }
  const final = { id: 'final', title: 'Карточка', preset: 7 }
  const candidates: (Story & { group: string; score: number; order: number })[] = []
  function offer(
    condition: boolean,
    id: string,
    group: string,
    order: number,
    score: number,
    preset: number,
    title: string,
    moment?: Omit<Moment, 'title'>,
  ) {
    if (condition)
      candidates.push({
        id,
        title,
        group,
        order,
        score,
        preset,
        moment: moment ? { ...moment, title } : undefined,
      })
  }
  if (!n) return [cover, { id: 'empty', title: 'Начало', preset: 2 }]
  const first = hugs[0]!,
    last = hugs.at(-1)!
  const pair = friend.sent + friend.received
  const active = months.filter(Boolean).length
  const both = d.pairs.filter((p) => p.some((h) => h.sent) && p.some((h) => !h.sent)).length
  const comments = hugs.filter((h) => h.comment).length
  const commentsSent = hugs.filter((h) => h.comment && h.sent).length
  const starts = d.pairs.filter((p) => p[0]!.sent).length
  const mornings = hugs.filter((h) => hourOf(h) >= 5 && hourOf(h) < 10).length
  const nocturnal = hugs.filter((h) => hourOf(h) >= 22 || hourOf(h) < 5)
  const nights = nocturnal.length
  const nightDates = new Set(nocturnal.map((h) => dayId(h.day) - (hourOf(h) < 5 ? 1 : 0)))
  const late = group(nocturnal, (h) => h.friendId).sort((a, b) => b.length - a.length)[0]
  const weekend = hugs.filter(off).length
  const favoriteDay = byDay
    .map((rows) => ({ rows, people: new Map(rows.map((h) => [h.friendId, h.friend])) }))
    .reduce((a, b) => (a.people.size >= b.people.size ? a : b))
  const mostFriends = favoriteDay.people.size
  const names = new Map<string, number>()
  for (const name of favoriteDay.people.values()) names.set(name, (names.get(name) ?? 0) + 1)
  const partyNames = [...names]
    .slice(0, 3)
    .map(([name, count]) => (count === 1 ? name : `${name} × ${count}`))
    .join(', ')
  const partySize = plural(mostFriends, 'человек', 'человека', 'человек')
  const frequent = group(hugs, (h) => h.kind).sort((a, b) => b.length - a.length)[0]!
  const kind = hugTypeLabel(frequent[0]!.kind).toLowerCase()
  const pct = (v: number) => Math.round((v * 100) / n) + '%'
  offer(people >= 3, 'first', 'start', 1, 99, 5, 'Первое объятие')
  offer(people < 3, 'hello', 'start', 1, 95, 5, 'Так всё началось', {
    art: 'calendar',
    value: first.time,
    unit: dateLabel(first.day),
    body: `Первое объятие года. По ту сторону экрана — ${first.friend}.`,
    detail: n > 1 ? `А к концу года у вас уже ${hugsText(memories.first!.together)}.` : undefined,
  })
  offer(pair >= 5 && pair > (d.pairs[1]?.length ?? 0), 'duo', 'pair', 3, 92, 2, 'Чаще всего вместе')
  offer(
    people >= 3,
    'friends',
    'circle',
    4,
    89,
    3,
    'Твой круг объятий',
    people > 40
      ? {
          art: 'orbit',
          value: String(people),
          unit: plural(people, 'человек', 'человека', 'человек').split(' ')[1] + ' в круге',
          body: `Больше одного объятия у вас было с ${d.repeated} из ${people}. Остальные встречи пока единственные.`,
        }
      : undefined,
  )
  offer(
    people >= 3 &&
      active >= 6 &&
      memories.leaders.every((f, i) => f.counts[i]! > 0) &&
      memories.friends.length >= 2,
    'seasons',
    'change',
    5,
    89,
    4,
    'Кто был рядом',
  )
  offer(active >= 3, 'month', 'calendar', 6, 87, 4, 'По месяцам')
  offer(n >= 20 && Math.min(weekend, n - weekend) >= 4, 'clock', 'clock', 7, 90, 5, 'Время суток')
  offer(streak.length >= 3, 'streak', 'habit', 8, 89, 6, 'День за днём')
  offer(!!memories.reunion, 'reunion', 'return', 11, 96, 2, 'Снова вместе')
  offer(
    n >= 10 && Math.abs(invited / n - 0.5) < 0.065,
    'balance',
    'initiative',
    4.5,
    83,
    2,
    'Почти поровну',
    {
      art: 'pair',
      value: pct(invited),
      unit: 'по твоей инициативе',
      body: `От тебя — ${invited}, от друзей — ${n - invited}. Вы почти вровень.`,
    },
  )
  offer(
    people >= 3 && starts >= people * 0.6,
    'firstMove',
    'initiative',
    4.5,
    90,
    6,
    'Первый шаг за тобой',
    {
      art: 'spark',
      value: String(starts),
      unit: 'из ' + people,
      body: 'Именно столько ваших историй началось с твоего приглашения.',
      detail: `Всё началось с одного «обнимемся?». За год от тебя было приглашений — ${invited}.`,
    },
  )
  offer(people >= 3 && both >= people * 0.6, 'mutual', 'initiative', 4.5, 86, 2, 'Тепло в ответ', {
    art: 'pair',
    value: String(both),
    unit: 'из ' + people,
    body: 'С этими людьми вы оба делали первый шаг. Иногда звали тебя, иногда приглашение приходило от тебя.',
  })
  offer(n >= 10 && nights >= n * 0.42, 'night', 'clock', 7, 98, 5, 'Пока город спит', {
    art: 'orbit',
    value: pct(nights),
    unit: 'ночных объятий',
    body: `Между 22:00 и 05:00 у тебя набралось ${hugsText(nights)}. Кто-то тоже не спал.`,
    detail: late
      ? `Один из твоих ночных собеседников — ${late[0]!.friend}. За год вы обнялись ночью ${times(late.length)}.`
      : undefined,
  })
  offer(n >= 10 && mornings >= n * 0.4, 'morning', 'clock', 7, 96, 5, 'Доброе утро', {
    art: 'spark',
    value: pct(mornings),
    unit: 'до десяти утра',
    body: `С 05:00 до 10:00 у тебя уже ${hugsText(mornings)}. Кому кофе, а тебе обниматься.`,
  })
  offer(n >= 8 && weekend >= n * 0.6, 'weekend', 'calendar', 6, 91, 4, 'Планы на выходные', {
    art: 'calendar',
    value: pct(weekend),
    unit: 'в субботу и воскресенье',
    body: `На выходных вы обнялись ${times(weekend)}. В будни — ${times(n - weekend)}.`,
  })
  offer(
    comments >= 2,
    'words',
    'style',
    8.5,
    78 + Math.round((20 * comments) / n),
    3,
    'Ещё пара слов',
    {
      art: 'echo',
      value: String(comments),
      unit: 'с комментарием',
      body: `Иногда хотелось сказать чуть больше. Вы добавили послание к ${pct(comments)} объятий.`,
      detail: `От тебя — ${commentsSent}, для тебя — ${comments - commentsSent}. Сами слова останутся между вами.`,
    },
  )
  offer(n >= 5 && frequent.length >= n * 0.38, 'style', 'style', 8.5, 82, 3, 'Твой стиль', {
    art: 'echo',
    value: pct(frequent.length),
    unit: kind,
    body: `Из всех видов объятий вы чаще всего выбирали ${kind}. За год их было ${frequent.length}.`,
  })
  offer(
    mostFriends >= 3,
    'party',
    'calendar',
    6,
    70 + Math.min(15, mostFriends),
    6,
    'Все в один день',
    {
      art: 'orbit',
      value: String(mostFriends),
      unit: partySize.split(' ')[1] + ' за день',
      body: `${dateLabel(favoriteDay.rows[0]!.day)} в твоём круге — сразу ${partySize}. Это твой рекорд за день.`,
      detail: `За этот день у тебя ${hugsText(favoriteDay.rows.length)}. Рядом были ${partyNames}${names.size > 3 ? ' и другие' : ''}.`,
    },
  )
  offer(active === 12, 'year', 'habit', 8, 81, 4, 'Ни месяца врозь', {
    art: 'calendar',
    value: '12',
    unit: 'месяцев из 12',
    body: 'От января до декабря каждый месяц нашёлся хотя бы один повод обняться.',
  })
  const exchanges = d.pairs[0]!.slice(1).filter((h, i) => h.sent !== d.pairs[0]![i]!.sent).length
  offer(
    pair >= 8 && exchanges / (pair - 1) > 0.75 && people <= 2,
    'duet',
    'initiative',
    4,
    94,
    2,
    'На одной волне',
    {
      art: 'echo',
      value: String(exchanges),
      unit: times(exchanges).split(' ')[1] + ' из ' + (pair - 1),
      body: `Ты и ${friend.name} почти всегда звали друг друга по очереди. Вот сколько раз менялся инициатор.`,
      detail: `Ты и ${friend.name}. Всего у вас ${hugsText(pair)}, а инициатива переходила из рук в руки ${times(exchanges)}.`,
    },
  )
  offer(byDay.length >= 2 && byDay.length < n, 'days', 'habit', 8, 61, 6, 'Дни с объятиями', {
    art: 'calendar',
    value: String(byDay.length),
    unit: 'в календаре',
    body: `Первое объятие было ${dateLabel(first.day)}, а последнее — ${dateLabel(last.day)}.`,
  })
  const threshold = [500, 250, 100, 50, 25, 10, 5].find((x) => x <= n)
  if (threshold) {
    const h = hugs[threshold - 1]!
    offer(true, 'milestone', 'milestone', 9, 79, 1, 'Помнишь этот день?', {
      art: 'echo',
      value: String(threshold),
      unit: 'номер объятия',
      body: `${dateLabel(h.day)}, ${h.time}. С кем было это объятие? Попробуй вспомнить.`,
      detail: `По ту сторону экрана — ${h.friend}. Всего у вас за год ${hugsText(d.pairs.find((p) => p[0]!.friendId === h.friendId)!.length)}.`,
    })
  }
  offer(n >= 2 && people > 1, 'last', 'return', 11, 69, 2, 'Ближе к финалу', {
    art: 'pair',
    value: last.time,
    unit: dateLabel(last.day),
    body: `Последнее объятие в твоих итогах. На другом конце — ${last.friend}.`,
  })
  const longest = d.pairs
    .map((rows) => ({ name: rows[0]!.friend, count: new Set(rows.map(monthOf)).size }))
    .sort((a, b) => b.count - a.count)[0]!
  offer(
    longest.count >= 6,
    'constant',
    'habit',
    8,
    people === 1 ? 98 : 78,
    3,
    'Из месяца в месяц',
    {
      art: 'orbit',
      value: String(longest.count),
      unit: 'из 12 месяцев',
      body: `Ты и ${longest.name}. Столько месяцев в этом году у вас было хотя бы одно объятие.`,
    },
  )
  const seasons = ['зима', 'весна', 'лето', 'осень']
  const seasonCounts = histogram(hugs, 4, (h) => Math.floor(((monthOf(h) + 1) % 12) / 3))
  const high = Math.max(...seasonCounts)
  offer(
    active >= 4 && high / n >= 0.48 && seasonCounts.filter((count) => count === high).length === 1,
    'season',
    'calendar',
    6,
    89,
    6,
    'Ваше время года',
    {
      art: 'orbit',
      value: pct(high),
      unit: seasons[seasonCounts.indexOf(high)]!,
      body: `На этот сезон пришлось ${hugsText(high)} из ${n}. Больше, чем на любой другой.`,
    },
  )
  const firstHugs = histogram(
    d.pairs.map((pair) => pair[0]!),
    12,
    monthOf,
  )
  const record = Math.max(...firstHugs)
  const recordMonth = monthNames[firstHugs.indexOf(record)]
  const unique = firstHugs.filter((count) => count === record).length === 1
  offer(record >= 5, 'introductions', 'circle', 4, 90, 3, 'Круг расширяется', {
    art: 'orbit',
    value: String(record),
    unit: plural(record, 'человек', 'человека', 'человек').split(' ')[1] + ' за месяц',
    body: `В ${recordMonth} твой круг вырос на ${plural(record, 'человека', 'человека', 'человек')}. ${unique ? 'Ни в одном другом месяце такого не было.' : 'Это один из твоих рекордных месяцев.'}`,
  })
  const title =
    n < 10
      ? 'Первые шаги'
      : people === 1
        ? 'Дуэт года'
        : nights / n >= 0.42
          ? 'Ночная смена'
          : starts / people >= 0.6
            ? 'Первый шаг'
            : active === 12
              ? 'Круглый год рядом'
              : 'Всегда на связи'
  const signature: Moment =
    n < 10
      ? {
          title,
          art: 'spark',
          value: String(people),
          unit: plural(people, 'человек', 'человека', 'человек').split(' ')[1]!,
          body: `Всё началось ${dateLabel(first.day)}. Первое имя в твоей истории — ${first.friend}. Интересно, кто будет рядом через год?`,
        }
      : people === 1
        ? {
            title,
            art: 'pair',
            value: String(pair),
            unit: 'на двоих',
            body: `Ты и ${friend.name}. От первого «обнимемся?» до последнего в этом году — каждый раз вы выбирали друг друга.`,
          }
        : nights / n >= 0.42
          ? {
              title,
              art: 'calendar',
              value: String(nightDates.size),
              unit: plural(nightDates.size, 'ночь', 'ночи', 'ночей').split(' ')[1] + ' с объятиями',
              body: `Первая такая ночь — ${dateLabel(nocturnal[0]!.day)}. На часах ${nocturnal[0]!.time}, а по ту сторону экрана — ${nocturnal[0]!.friend}.`,
            }
          : {
              title,
              art: 'spark',
              value: String(byDay.length),
              unit: 'из ' + (dayId(d.year + 1 + '-01-01') - dayId(d.year + '-01-01')) + ' дней',
              body: `В эти дни у тебя было хотя бы одно объятие. А началось всё ${dateLabel(first.day)} в ${first.time}. Помнишь? Это ${first.friend}.`,
            }
  offer(n >= 3, 'signature', 'ending', 12, 100, 6, title, signature)
  // The finale has its own role. Don't let it suppress e.g. a morning or milestone story.
  const seen = new Set<string>()
  const picks = candidates
    .sort((a, b) => b.score - a.score)
    .filter((c) => {
      if (seen.has(c.group) || (c.moment && seen.has('art:' + c.moment.art))) return false
      seen.add(c.group)
      if (c.moment && c.id !== 'signature') seen.add('art:' + c.moment.art)
      return true
    })
    .slice(0, n < 10 ? 5 : people === 1 ? 7 : 9)
    .sort((a, b) => a.order - b.order)
  return [cover, { id: 'count', title: 'Объятия', preset: 1 }, ...picks, final]
}
