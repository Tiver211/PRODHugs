// Fixed 2026 fixture. Only the recap-demo route imports this module.
export const recap = {
  year: 2026,
  months: [26, 30, 64, 28, 44, 32, 28, 24, 39, 45, 38, 30],
  weekdays: [9, 4, 2, 0, 0, 1, 2, 4, 6, 9, 10, 8, 13, 10, 8, 9, 11, 12, 16, 19, 24, 32, 49, 28],
  weekends: [5, 3, 2, 1, 1, 0, 1, 1, 2, 3, 5, 7, 9, 12, 17, 13, 9, 8, 7, 7, 8, 9, 7, 5],
  invited: 231,
  friend: { name: 'Тивер', instrumental: 'Тивером', sent: 45, received: 41 },
  people: 37,
  repeated: 32,
  bestDay: { month: 2, date: '8 марта', count: 12 },
  streak: { start: 5, end: 18, month: 'марта', people: 16, count: 39 },
}

export const musicStats = {
  months: recap.months,
  invited: recap.invited,
  streak: recap.streak.end - recap.streak.start + 1,
  peakHour: recap.weekdays.indexOf(Math.max(...recap.weekdays)),
}
