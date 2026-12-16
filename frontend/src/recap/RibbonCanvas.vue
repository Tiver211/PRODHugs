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
  [0.12, 0.53, 0.79, 0.99],
  [0.52, 0.48, 0.51, 0.49],
  [0.53, 0.46, 0.72, 0.6],
  [0.64, 0.55, 0.46, 0.4],
] as const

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
  float t = time * .38;
  float wave = sin(2. * a + .48 + phase + .6 * sin(t));
  float fold = cos(3. * a + 1. + phase - t * .73);
  float d = r - 1. + .17 * wave + .11 * fold + .035 * sin(5. * a + t);
  float twist = sin(2. * a + 1.55 + phase + t * .8);
  float width = .20 + .118 * twist;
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
    draw(seconds: number, scene: number) {
      const w = gl.drawingBufferWidth,
        h = gl.drawingBufferHeight
      gl.viewport(0, 0, w, h)
      gl.uniform2f(size, w, h)
      const [cx, cy, rx, ry] = loops[scene] ?? loops[0]
      gl.uniform4f(ring, cx, cy, rx, ry)
      gl.uniform1f(time, seconds)
      gl.uniform1f(phase, scene * 1.6)
      gl.drawArrays(gl.TRIANGLES, 0, 3)
    },
    dispose() {
      gl.deleteBuffer(buffer)
      gl.deleteProgram(program)
    },
  }
}

let dispose: (() => void) | undefined
const fallback = ref(false)
onMounted(() => {
  const el = canvas.value!
  const gl = el.getContext('webgl', { antialias: false, depth: false, stencil: false })
  if (!gl) {
    fallback.value = true
    return
  }
  let renderer = createRenderer(gl)
  const motion = window.matchMedia('(prefers-reduced-motion: reduce)')
  let frame = 0,
    last = 0,
    elapsed = 0
  function loop(now: number) {
    frame = requestAnimationFrame(loop)
    if (now - last < 1000 / 30 - 1) return
    elapsed += Math.min(100, now - last) / 1000
    last = now
    renderer?.draw(elapsed, props.scene)
  }
  function refresh() {
    cancelAnimationFrame(frame)
    fallback.value = !renderer
    if (document.hidden || !renderer) return
    const width = el.clientWidth,
      height = el.clientHeight
    if (!width || !height) return
    const ratio = Math.min(devicePixelRatio, Math.sqrt(1000000 / (width * height)))
    const w = Math.round(width * ratio),
      h = Math.round(height * ratio)
    if (el.width !== w || el.height !== h) {
      el.width = w
      el.height = h
    }
    renderer.draw(elapsed, props.scene)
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
  watch(() => props.scene, refresh)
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
  <canvas ref="canvas" class="ribbon" :class="{ fallback }" aria-hidden="true" />
</template>

<style scoped>
.fallback {
  background:
    radial-gradient(
      ellipse 52% 25% at 56% 61%,
      transparent 73%,
      #dcd3ff24 79%,
      #b5a8fbcb 84%,
      #8c77d32c 90%,
      transparent 96%
    ),
    radial-gradient(
      ellipse 56% 28% at 57% 61%,
      transparent 71%,
      #e0ff3724 83%,
      #e0ff37a6 87%,
      #e0ff3714 94%,
      transparent 100%
    );
}
@media (prefers-reduced-motion: no-preference) {
  .fallback {
    animation: swell 7s ease-in-out infinite alternate;
  }
  @keyframes swell {
    from {
      transform: rotate(-12deg) scale(1.05);
    }
    to {
      transform: rotate(9deg) scale(1.14);
    }
  }
}
</style>
