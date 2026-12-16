import hug from '@/assets/recap/newhug.png'
import type { Summary } from './insights'
import { plural } from '../lib/utils'
const mark = '/mark.svg?v=lotti'

export function drawSnow(canvas: HTMLCanvasElement, reduced: boolean) {
  const ctx = canvas.getContext('2d')!
  const snow = Array.from({ length: 62 }, () => ({
    x: Math.random() * canvas.width,
    y: Math.random() * canvas.height,
    r: Math.random() ** 3 * 3 + 0.7,
  }))
  let frame = 0,
    lastPaint = -100
  function paint(t: number) {
    if (!reduced) frame = requestAnimationFrame(paint)
    if (t - lastPaint < 32) return
    lastPaint = t
    ctx.clearRect(0, 0, canvas.width, canvas.height)
    for (const { x, y, r } of snow) {
      ctx.fillStyle = 'rgba(239,255,231,' + (0.34 + r * 0.12) + ')'
      const a = (x + t * 0.006) % canvas.width,
        b = (y + t * 0.018) % canvas.height,
        k = Math.round(1 + r)
      ctx.fillRect(a, b, k, k)
      if (r > 3.3) {
        ctx.fillRect(a - 2 * k, b, k * 5, k)
        ctx.fillRect(a, b - 2 * k, k, k * 5)
        for (const i of [-1, 1]) for (const j of [-1, 1]) ctx.fillRect(a + i * k, b + j * k, k, k)
      }
    }
  }
  paint(0)
  return () => cancelAnimationFrame(frame)
}

async function load(src: string) {
  const image = new Image()
  image.src = src
  await image.decode()
  return image
}

const lime = '#e0ff37'
const lilac = '#dcd3ff'
const white = '#f6f6f8'

// Layer concentric, slightly offset rings to keep the highlights crisp at export size.
function drawRibbon(ctx: CanvasRenderingContext2D) {
  ctx.save()
  ctx.translate(870, 384)
  ctx.rotate(-0.8)
  ctx.scale(1.22, 0.82)
  const glow = ctx.createRadialGradient(-34, 13, 135, 0, 0, 425)
  for (const [offset, color] of [
    [0, '#101112'],
    [0.26, '#242433'],
    [0.4, '#a69ac8'],
    [0.44, '#e1deff'],
    [0.49, '#847daa'],
    [0.54, '#262632'],
    [0.58, '#303523'],
    [0.67, '#d7f538'],
    [0.7, '#f3ffc2'],
    [0.75, '#87963d'],
    [1, '#10111200'],
  ] as const)
    glow.addColorStop(offset, color)
  ctx.fillStyle = glow
  ctx.fillRect(-430, -430, 860, 860)
  ctx.restore()
  const shade = ctx.createLinearGradient(0, 45, 0, 720)
  shade.addColorStop(0, '#101112')
  shade.addColorStop(0.26, '#10111200')
  shade.addColorStop(0.79, '#10111200')
  shade.addColorStop(1, '#101112')
  ctx.fillStyle = shade
  ctx.fillRect(0, 0, 1080, 1350)
  const edge = ctx.createLinearGradient(383, 0, 671, 0)
  edge.addColorStop(0, '#101112')
  edge.addColorStop(1, '#10111200')
  ctx.fillStyle = edge
  ctx.fillRect(0, 0, 1080, 1350)
}

export async function renderCard(recap: Summary): Promise<HTMLCanvasElement> {
  const { year, people } = recap
  const total = recap.hugs.length
  const [mascot, logo] = await Promise.all([
    load(hug),
    load(mark),
    document.fonts.load('900 48px "Geist Variable"', 'Объятия 0123'),
  ])
  const canvas = document.createElement('canvas')
  canvas.width = 1080
  canvas.height = 1350
  const ctx = canvas.getContext('2d')!
  ctx.fillStyle = '#101112'
  ctx.fillRect(0, 0, canvas.width, canvas.height)
  drawRibbon(ctx)
  ctx.imageSmoothingEnabled = false

  function text(
    value: string | number,
    x: number,
    y: number,
    size: number,
    color = white,
    weight = 800,
    maxWidth = 960,
  ) {
    ctx.fillStyle = color
    ctx.font = weight + ' ' + size + 'px "Geist Variable"'
    const tracking = typeof value === 'number' ? (size > 100 ? 0.068 : 0.063) : 0.025
    ctx.letterSpacing = -size * tracking + 'px'
    // Canvas compresses glyphs horizontally when fillText receives a width limit.
    const label = String(value)
    const width = ctx.measureText(label).width
    if (width > maxWidth) {
      const fitted = Math.floor((size * maxWidth) / width)
      ctx.font = weight + ' ' + fitted + 'px "Geist Variable"'
      ctx.letterSpacing = -fitted * tracking + 'px'
    }
    ctx.fillText(label, x, y)
  }
  ctx.drawImage(logo, 52, 48, 79, 59)
  text('PRODнимашки', 144, 94, 46)
  ctx.textAlign = 'right'
  text(year, 1020, 94, 56, lime, 900)
  ctx.textAlign = 'left'
  ctx.save()
  ctx.translate(835, 411)
  ctx.rotate(0.19)
  ctx.drawImage(mascot, -232, -253, 464, 506)
  ctx.restore()
  text(total, 42, 411, 315, lime, 900, 537)
  text(plural(total, 'объятие', 'объятия', 'объятий').split(' ')[1]!, 55, 507, 103)
  text(people === 1 ? 'вдвоём' : 'людей в круге · ' + people, 56, 603, 80, lilac, 750, 500)

  const streak = recap.streak.length
  const stats = [
    [recap.invited, 'позвал я'],
    [total - recap.invited, 'позвали меня'],
    streak >= 3
      ? [streak, plural(streak, 'день', 'дня', 'дней').split(' ')[1] + ' подряд']
      : [recap.byDay.length, 'дней вместе'],
  ] as const
  stats.forEach(([value, label], i) => {
    const x = 58 + i * 337
    text(value, x - 4, 804, 108, white, 850)
    text(label, x, 853, 38, lilac, 550, 285)
  })
  ctx.fillStyle = '#ffffff38'
  ctx.fillRect(60, 914, 960, 2)
  const peak = Math.max(...recap.months)
  const peakMonth = recap.months.indexOf(peak)
  const names =
    'Январь Февраль Март Апрель Май Июнь Июль Август Сентябрь Октябрь Ноябрь Декабрь'.split(' ')
  text('Самый тёплый месяц', 57, 1000, 51)
  ctx.textAlign = 'right'
  text(names[peakMonth] + ' · ' + peak, 1020, 1000, 50, lime)
  ctx.textAlign = 'center'
  recap.months.forEach((v, i) => {
    const x = 60 + i * 81
    const h = Math.round((156 * v) / peak)
    const color = i === peakMonth ? lime : lilac
    ctx.fillStyle = color
    ctx.beginPath()
    ctx.roundRect(x, 1216 - h, 69, h, 16)
    ctx.fill()
    text(names[i]![0]!, x + 34, 1280, 38, color, 700)
  })
  return canvas
}
