import gsap from 'gsap'
import {
  BufferGeometry,
  DoubleSide,
  Float32BufferAttribute,
  Group,
  MeshStandardMaterial,
  OctahedronGeometry,
  Quaternion,
  Scene,
  SphereGeometry,
  TorusGeometry,
  Vector3,
} from 'three'
import {
  type AwardScene,
  CHIP,
  ChipBurst,
  Chips,
  clamp01,
  floor,
  gold,
  mesh,
  token,
  vinyl,
} from '../kit'
import { TIMING } from '../order'

const POINTS = 6
const RADIUS = 0.92

/** The wall of the crown, its top in points. */
function crownWall(): BufferGeometry {
  const around = POINTS * 12
  const position: number[] = []
  const index: number[] = []
  for (let i = 0; i <= around; i++) {
    const a = (i / around) * Math.PI * 2
    const saw = Math.abs((((i / around) * POINTS) % 1) - 0.5) * 2 // 1 at a point
    const height = 0.42 + 0.72 * saw
    for (const v of [0, 1]) {
      const r = RADIUS + v * height * 0.2
      position.push(Math.sin(a) * r, v * height, Math.cos(a) * r)
    }
    if (i < around) {
      const k = i * 2
      index.push(k, k + 2, k + 1, k + 1, k + 2, k + 3)
    }
  }
  const g = new BufferGeometry()
  g.setAttribute('position', new Float32BufferAttribute(position, 3))
  g.setIndex(index)
  g.computeVertexNormals()
  return g
}

function buildCrown(): Group {
  const crown = new Group()
  const metal = gold()
  metal.side = DoubleSide
  crown.add(mesh(crownWall(), metal))
  for (const y of [0, 0.3]) {
    const ring = mesh(new TorusGeometry(RADIUS + 0.02 + y * 0.18, 0.075, 12, 48), gold())
    ring.rotation.x = Math.PI / 2
    ring.position.y = y
    crown.add(ring)
  }
  const velvet = mesh(
    new SphereGeometry(RADIUS * 0.93, 28, 12, 0, Math.PI * 2, 0, Math.PI / 2),
    vinyl('--card-back', 0.8),
  )
  velvet.scale.y = 0.72
  crown.add(velvet)
  for (let i = 0; i < POINTS; i++) {
    const a = (i / POINTS) * Math.PI * 2
    const ball = mesh(new SphereGeometry(0.13, 16, 12), gold())
    const top = RADIUS + 1.14 * 0.2
    ball.position.set(Math.sin(a) * top, 1.2, Math.cos(a) * top)
    const gem = mesh(
      new OctahedronGeometry(0.12),
      new MeshStandardMaterial({
        color: token(i % 2 ? '--color-felt-light' : '--card-red'),
        roughness: 0.08,
        metalness: 0.2,
      }),
    )
    const b = a + Math.PI / POINTS
    gem.position.set(Math.sin(b) * 0.99, 0.16, Math.cos(b) * 0.99)
    gem.rotation.y = b
    crown.add(ball, gem)
  }
  return crown
}

const TALL = [13, 9, 11, 8, 12, 9, 10]

/** Every stack goes to the middle, and a crown falls on them. */
export function allInKing(): AwardScene {
  const { revealAt } = TIMING.all_in_king
  const scene = new Scene()
  scene.add(floor())

  const stacks = TALL.map((tall, i) => {
    const a = ((i - 1) / 6) * Math.PI * 2
    const to = i === 0 ? new Vector3() : new Vector3(Math.sin(a) * 0.68, 0, Math.cos(a) * 0.68)
    const far = i === 0 ? new Vector3(0, 0, -7) : to.clone().normalize().multiplyScalar(6.5)
    return { tall, to, far, at: 0.1 + i * 0.16 }
  })
  const chips = new Chips(
    scene,
    TALL.reduce((a, b) => a + b, 0),
  )
  const palette = ['1000', '5', '500', '25', '5000', '100-stack', '5'].map((c) =>
    token(`--chip-${c}-base`),
  )
  let n = 0
  stacks.forEach((s, i) => {
    for (let k = 0; k < s.tall; k++) chips.color(n++, palette[i] ?? token('--chip-5-base'))
  })

  const crown = buildCrown()
  const top = 13 * CHIP.height + 0.08
  crown.position.y = 9
  crown.rotation.set(0.5, 0, 0.35)
  scene.add(crown)

  const sparks = new Chips(scene, 70, ['1000', '5000'])
  const burst = new ChipBurst(sparks, 5, (_, rnd) => {
    const a = rnd() * Math.PI * 2
    const out = 1.4 + rnd() * 2
    return {
      at: revealAt,
      from: new Vector3(Math.sin(a) * 0.9, 1, Math.cos(a) * 0.9),
      speed: new Vector3(Math.sin(a) * out, 2.4 + rnd() * 3, Math.cos(a) * out),
    }
  })

  const view = {
    target: new Vector3(0, 1.1, 0),
    width: 5,
    height: 4.4,
    azimuth: -0.5,
    elevation: 0.62,
  }
  const timeline = gsap
    .timeline({ paused: true })
    .to(view, { elevation: 0.24, azimuth: 0, duration: revealAt, ease: 'power1.inOut' }, 0)
    .to(crown.position, { y: top, duration: 0.75, ease: 'power2.in' }, revealAt - 0.75)
    .to(crown.rotation, { x: 0, z: 0, y: 4, duration: 0.75, ease: 'power1.in' }, revealAt - 0.75)
    .to(crown.scale, { y: 0.7, x: 1.14, z: 1.14, duration: 0.09 }, revealAt)
    .to(crown.scale, { y: 1, x: 1, z: 1, duration: 0.8, ease: 'elastic.out(1.2, 0.35)' }, '>')
    .to(crown.rotation, { y: 4 + Math.PI, duration: 4.5, ease: 'sine.out' }, revealAt + 0.1)
    .to(
      view,
      { width: 3.7, height: 3.5, azimuth: 0.4, duration: 4.4, ease: 'sine.inOut' },
      revealAt,
    )
  timeline.to(view.target, { y: 1.5, duration: 1.4, ease: 'power2.out' }, revealAt)

  const turn = new Quaternion()
  const up = new Vector3(0, 1, 0)
  return {
    scene,
    view,
    timeline,
    update(t) {
      const slide = gsap.parseEase('power3.out')
      let i = 0
      stacks.forEach((s, k) => {
        const p = slide(clamp01((t - s.at) / 0.75))
        const x = s.far.x + (s.to.x - s.far.x) * p
        const z = s.far.z + (s.to.z - s.far.z) * p
        // The push leaves the top behind; the crown makes them jump.
        const lean = (1 - p) * p * 2.4
        const hit = Math.max(0, t - revealAt)
        const hop = Math.abs(Math.sin(hit * 9)) * Math.exp(-hit * 3.4) * 0.09
        for (let c = 0; c < s.tall; c++) {
          const h = c / s.tall
          turn.setFromAxisAngle(up, k + c * 2.4)
          chips.set(
            i++,
            x + (s.far.x - s.to.x) * 0.05 * lean * h,
            CHIP.height * (c + 0.5) + hop * h * 3,
            z + (s.far.z - s.to.z) * 0.05 * lean * h,
            turn,
          )
        }
      })
      chips.commit()
      burst.update(t)
      // Still alive after the landing.
      if (t > revealAt + 1) crown.position.y = top + (1 - Math.cos((t - revealAt - 1) * 3)) * 0.07
    },
  }
}
