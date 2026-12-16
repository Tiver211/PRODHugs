// Animate the composition, not every descendant. CSS owns the final rotations and layout.
const glide = 'cubic-bezier(.18,.8,.22,1)'
const settle = 'cubic-bezier(.2,.82,.22,1.08)'

export function enterStory(page: HTMLElement, forward: boolean) {
  const sign = forward ? 1 : -1
  const animations: Animation[] = []
  function play(
    selector: string,
    from: string | ((i: number) => string),
    duration: number,
    delay = 0,
    step = 0,
    easing = glide,
  ) {
    page.querySelectorAll(selector).forEach((el, i) => {
      const transform = typeof from === 'string' ? from : from(i)
      const timing = { duration, delay: delay + i * step, fill: 'backwards' as const, easing }
      animations.push(
        el.animate([{ transform }, { transform: 'none' }], { ...timing, composite: 'add' }),
        el.animate([{ opacity: 0 }, { opacity: 1 }], {
          ...timing,
          duration: duration * 0.65,
          easing: glide,
        }),
      )
    })
  }
  const rise = (px: number) => `translateY(${px * sign}px)`
  const tilt = (angle: number) =>
    `perspective(850px) rotateX(${sign * angle}deg) rotateZ(${-sign * angle * 0.32}deg) scale(.93)`
  const meet = (i: number) => `translateX(${i ? 22 : -22}%) rotate(${i ? 8 : -8}deg) scale(.95)`
  play('h1,h2', rise(18), 350)
  play('.intro p,.days,.legend,.dates', rise(10), 310)
  play('p:not(.intro p):not(.moment p),.more,.reveal,.periods', rise(12), 330, 130)
  play('.cover .mascot', tilt(15), 550, 45, 0, settle)
  play('.year', rise(16) + ' scale(.95)', 410, 65)
  play('.num', 'scale(.88) ' + rise(24), 450, 0, 0, settle)
  play('.metal', meet, 460, 55, 50, settle)

  // Keep the glass, clock and mascot on the same transform throughout.
  play('.stamp', rise(32) + ' ' + tilt(20), 540, 25, 0, settle)
  play('.who', rise(14), 380, 120)
  play('.pair img,.meeting img', meet, 520, 30, 0, settle)
  play('.pair span', rise(9), 300, 160, 20)
  play('.trail', 'scaleX(.35)', 440, 50)
  play('.people img', (i) => `scale(.68) rotate(${i % 2 ? 12 : -12}deg)`, 320, 35, 7, settle)

  play('.bars i', 'scaleY(.04)', 410, 40, 17, settle)
  play('.chart circle', 'scale(.4)', 230, 90, 25)
  play('.circle path', 'scale(.78)', 290, 30, 11)
  play('.circle text', rise(8), 320, 85, 40)
  play(
    '.run span,.run img',
    (i) => `perspective(480px) rotateX(${sign * 34}deg) translateY(${sign * (i % 2 ? 10 : 16)}px)`,
    360,
    25,
    16,
    settle,
  )

  play('.calendar .stage', tilt(18), 530, 25, 0, settle)
  play('.moment:not(.calendar) .stat', rise(12) + ' scale(.9)', 440, 65, 0, settle)
  play('.spark .illustration,.orbit .illustration', `rotate(${-sign * 20}deg) scale(.81)`, 570, 15)
  play('.echo .illustration', tilt(14), 460, 30)
  return () => animations.forEach((animation) => animation.cancel())
}
