<script setup lang="ts">
import { onMounted, onUnmounted, ref, watch } from 'vue'

const props = defineProps<{ scene: number }>()
const canvas = ref<HTMLCanvasElement>()

// Centre in viewport coordinates, radii in fractions of the shorter side.
const loops = [
  [0.58, 0.62, 0.49, 0.42],
  [0.46, 0.44, 0.72, 0.52],
  [0.51, 0.51, 0.48, 0.37],
  [0.47, 0.46, 0.58, 0.4],
  [0.33, 0.53, 0.65, 0.74],
  [0.52, 0.48, 0.51, 0.49],
  [0.53, 0.46, 0.72, 0.6],
  [0.64, 0.55, 0.46, 0.4],
] as const

type Shape = { x: number; y: number; rx: number; ry: number; phase: number }
function shape(scene: number): Shape {
  const [x, y, rx, ry] = loops[scene] ?? loops[0]
  return { x, y, rx, ry, phase: Math.sin(scene * 1.6) * 0.48 }
}
// A critically damped spring keeps its velocity when a swipe changes the destination.
function advance(current: Shape, velocity: Shape, target: Shape, dt: number) {
  function spring(key: keyof Shape, speed: number) {
    const offset = current[key] - target[key]
    const force = velocity[key] + speed * offset
    const decay = Math.exp(-speed * dt)
    current[key] = target[key] + (offset + force * dt) * decay
    velocity[key] = (velocity[key] - speed * force * dt) * decay
  }
  spring('x', 5.9)
  spring('y', 5.2)
  spring('rx', 4.8)
  spring('ry', 4.4)
  spring('phase', 3.7)
}

const fragment = `
precision highp float;
uniform vec2 size;
uniform vec4 ring;
uniform float time;
uniform float phase;

float grain(vec2 p) {
  vec3 q = fract(vec3(p.xyx) * vec3(.1031, .1030, .0973));
  q += dot(q, q.yzx + 33.33);
  return fract((q.x + q.y) * q.z) - .5;
}

void main() {
  vec2 uv = gl_FragCoord.xy / size;
  uv.y = 1. - uv.y;
  vec2 p = (uv - ring.xy) * size / min(size.x, size.y) / ring.zw;
  float r = length(p);
  float a = atan(p.y, p.x + 0.00001);
  float t = time * .29 + .32 * sin(time * .39) + .16 * sin(time * .61);
  float breath = .024 * sin(time * .79) + .014 * sin(time * .43 + .7);
  float wave = sin(2. * a + .48 + phase + .6 * sin(t));
  float fold = cos(3. * a + 1. + phase - t * .73);
  float d = r - 1. - breath + .145 * wave + .092 * fold + .026 * sin(5. * a + t);
  float twist = sin(2. * a + 1.55 + phase + t * .8);
  float width = .216 + .098 * twist;
  float x = d / width;
  // Two ridges on a broad, softly lit ribbon. The light travels along the fold.
  float rim = x - .34;
  float inner = x + .32;
  float light = .5 + .5 * sin(a * 2. - t * 1.7 + phase);
  vec3 lime = mix(vec3(.75,.91,.08), vec3(.92,.99,.54), smoothstep(.28,.65,x));
  vec3 lilac = mix(vec3(.42,.34,.73), vec3(.83,.79,1.), light);
  vec3 glow = exp(-rim * rim * 11.) * lime * (.84 - .36 * light)
            + exp(-inner * inner * 15.) * lilac * (.54 + .34 * light)
            + exp(-x * x * 1.8) * mix(lilac,lime,smoothstep(-.25,.25,x)) * .135;
  float fade = smoothstep(.05,.26,uv.y) * (1. - smoothstep(.83,.98,uv.y));
  float noise = grain(gl_FragCoord.xy);
  vec3 base = vec3(.063,.067,.071);
  gl_FragColor = vec4(base + fade * glow + noise * (.012 + .051 * fade * exp(-x*x)), 1.);
}
`

// A single full-screen triangle. No textures, readbacks or per-frame buffer uploads.
function createRenderer(gl: WebGLRenderingContext) {
  const program = gl.createProgram()!
  function attach(type: number, source: string) {
    const shader = gl.createShader(type)!
    gl.shaderSource(shader, source)
    gl.compileShader(shader)
    gl.attachShader(program, shader)
    gl.deleteShader(shader)
  }
  attach(gl.VERTEX_SHADER, 'attribute vec2 p; void main(){gl_Position=vec4(p,0.,1.);}')
  attach(gl.FRAGMENT_SHADER, fragment)
  gl.linkProgram(program)
  if (!gl.getProgramParameter(program, gl.LINK_STATUS)) {
    gl.deleteProgram(program)
    return
  }
  gl.useProgram(program)
  const buffer = gl.createBuffer()
  gl.bindBuffer(gl.ARRAY_BUFFER, buffer)
  gl.bufferData(gl.ARRAY_BUFFER, new Float32Array([-1, -1, 3, -1, -1, 3]), gl.STATIC_DRAW)
  const p = gl.getAttribLocation(program, 'p')
  gl.enableVertexAttribArray(p)
  gl.vertexAttribPointer(p, 2, gl.FLOAT, false, 0, 0)
  const location = (key: string) => gl.getUniformLocation(program, key)
  const time = location('time'),
    ring = location('ring'),
    size = location('size'),
    phase = location('phase')
  return {
    draw(seconds: number, ringShape: Shape) {
      const w = gl.drawingBufferWidth,
        h = gl.drawingBufferHeight
      gl.viewport(0, 0, w, h)
      gl.uniform2f(size, w, h)
      const { x: cx, y: cy, rx, ry } = ringShape
      gl.uniform4f(ring, cx, cy, rx, ry)
      gl.uniform1f(time, seconds)
      gl.uniform1f(phase, ringShape.phase)
      gl.drawArrays(gl.TRIANGLES, 0, 3)
    },
    dispose() {
      gl.deleteBuffer(buffer)
      gl.deleteProgram(program)
    },
  }
}

// A second canvas can use 2D even after WebGL context loss on the first.
const backup = ref<HTMLCanvasElement>()
function drawFallback(el: HTMLCanvasElement, seconds: number, ringShape: Shape) {
  const ctx = el.getContext('2d')
  if (!ctx) return
  const { x: cx, y: cy, rx, ry } = ringShape
  const w = el.width,
    h = el.height,
    scale = Math.min(w, h)
  const t = seconds * 0.29 + 0.32 * Math.sin(seconds * 0.39) + 0.16 * Math.sin(seconds * 0.61)
  const breath = 0.024 * Math.sin(seconds * 0.79) + 0.014 * Math.sin(seconds * 0.43 + 0.7)
  const phase = ringShape.phase
  ctx.clearRect(0, 0, w, h)
  for (const side of [-1, 1]) {
    const path = new Path2D()
    for (let i = 0; i < 128; i++) {
      const a = (i * Math.PI) / 64
      const r =
        1 +
        breath -
        0.145 * Math.sin(a * 2 + 0.48 + phase + 0.6 * Math.sin(t)) -
        0.092 * Math.cos(3 * a + 1 + phase - t * 0.73) -
        0.026 * Math.sin(5 * a + t) +
        side * (0.06 + 0.035 * Math.cos(2 * a + t))
      const x = cx * w + Math.cos(a) * rx * scale * r,
        y = cy * h + Math.sin(a) * ry * scale * r
      if (i) path.lineTo(x, y)
      else path.moveTo(x, y)
    }
    path.closePath()
    const color = side > 0 ? '#dfff37' : '#c6adff'
    ctx.strokeStyle = color
    ctx.lineJoin = 'round'
    for (const [width, alpha] of [
      [0.105, 0.035],
      [0.068, 0.06],
      [0.044, 0.11],
      [0.026, 0.19],
      [0.012, 0.36],
    ] as const) {
      ctx.lineWidth = width * scale
      ctx.globalAlpha = alpha
      ctx.stroke(path)
    }
  }
}

let dispose: (() => void) | undefined
const fallback = ref(false)
onMounted(() => {
  const el = canvas.value!
  const gl = el.getContext('webgl', { antialias: false, depth: false, stencil: false })
  const spare = backup.value!
  let renderer = gl ? createRenderer(gl) : undefined
  const current = shape(props.scene)
  const velocity: Shape = { x: 0, y: 0, rx: 0, ry: 0, phase: 0 }
  let target = shape(props.scene)
  function draw() {
    if (motion.matches) {
      Object.assign(current, target)
      Object.assign(velocity, { x: 0, y: 0, rx: 0, ry: 0, phase: 0 })
    }
    if (renderer) renderer.draw(elapsed, current)
    else drawFallback(spare, elapsed, current)
  }
  const motion = window.matchMedia('(prefers-reduced-motion: reduce)')
  let frame = 0,
    last = 0,
    elapsed = 0
  function loop(now: number) {
    frame = requestAnimationFrame(loop)
    if (now - last < 1000 / 30 - 1) return
    const dt = Math.min(50, now - last) / 1000
    elapsed += dt
    advance(current, velocity, target, dt)
    last = now
    draw()
  }
  function refresh() {
    cancelAnimationFrame(frame)
    fallback.value = !renderer
    if (document.hidden) return
    const width = el.clientWidth,
      height = el.clientHeight
    if (!width || !height) return
    const ratio = Math.min(
      devicePixelRatio,
      Math.sqrt((renderer ? 1000000 : 420000) / (width * height)),
    )
    const w = Math.round(width * ratio),
      h = Math.round(height * ratio)
    const surface = renderer ? el : spare
    if (surface.width !== w || surface.height !== h) {
      surface.width = w
      surface.height = h
    }
    draw()
    last = performance.now()
    if (!motion.matches) frame = requestAnimationFrame(loop)
  }
  function lost(e: Event) {
    e.preventDefault()
    renderer = undefined
    refresh()
  }
  function restore() {
    renderer = createRenderer(gl!)
    refresh()
  }
  const observer = new ResizeObserver(refresh)
  observer.observe(el)
  el.addEventListener('webglcontextlost', lost)
  el.addEventListener('webglcontextrestored', restore)
  document.addEventListener('visibilitychange', refresh)
  motion.addEventListener('change', refresh)
  watch(
    () => props.scene,
    (scene) => {
      target = shape(scene)
      if (motion.matches) refresh()
    },
  )
  refresh()
  dispose = () => {
    cancelAnimationFrame(frame)
    observer.disconnect()
    el.removeEventListener('webglcontextlost', lost)
    el.removeEventListener('webglcontextrestored', restore)
    document.removeEventListener('visibilitychange', refresh)
    motion.removeEventListener('change', refresh)
    renderer?.dispose()
  }
})
onUnmounted(() => dispose?.())
</script>

<template>
  <div class="ribbon" aria-hidden="true">
    <canvas ref="canvas" :class="{ hiddenLayer: fallback }" />
    <canvas ref="backup" :class="{ hiddenLayer: !fallback }" />
  </div>
</template>
<style scoped>
canvas {
  position: absolute;
  inset: 0;
  width: 100%;
  height: 100%;
}
.hiddenLayer {
  visibility: hidden;
}
</style>
