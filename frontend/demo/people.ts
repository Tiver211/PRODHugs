// Approximate the search examples locally without a production API or a database.
function oneEdit(a: string, b: string) {
  if (Math.abs(a.length - b.length) > 1) return false
  let i = 0
  while (i < a.length && a[i] === b[i]) i++
  if (a.length !== b.length)
    return a.slice(i + Number(a.length > b.length)) === b.slice(i + Number(b.length > a.length))
  return (
    a.slice(i + 1) === b.slice(i + 1) ||
    (a[i] === b[i + 1] && a[i + 1] === b[i] && a.slice(i + 2) === b.slice(i + 2))
  )
}

export function demoPeople<T extends { username: string; display_name: string }>(
  people: T[],
  query: string,
) {
  const handlesOnly = query.startsWith('@')
  const q = query.replace(/^@/, '').trim().toLowerCase()
  if (!q) return people

  const en = "`qwertyuiop[]asdfghjkl;'zxcvbnm,."
  const ru = 'ёйцукенгшщзхъфывапролджэячсмитьбю'
  const [from, to] = /[а-яё]/.test(q) ? [ru, en] : [en, ru]
  const layout = Array.from(q, (c) => to[from.indexOf(c)] ?? c).join('')
  function score(value: string) {
    if (value === q) return 0
    if (value.startsWith(q)) return 2
    if (value.includes(q)) return 4
    if (q.length >= 3 && value.includes(layout)) return value === layout ? 6 : 8
    if (q.length >= 4 && [value, ...value.split(/\s+/)].some((word) => oneEdit(word, q))) return 10
    return Infinity
  }
  return people
    .map((person) => ({
      person,
      rank: Math.min(
        score(person.username),
        handlesOnly ? Infinity : score(person.display_name.toLowerCase()) + 1,
      ),
    }))
    .filter((item) => Number.isFinite(item.rank))
    .sort((a, b) => a.rank - b.rank)
    .map((item) => item.person)
}
