import gsap from 'gsap'
import { Group, LatheGeometry, Scene, TorusGeometry, Vector2, Vector3 } from 'three'
import {
  type AwardScene,
  CHIP,
  ChipBurst,
  Chips,
  clamp01,
  eye,
  floor,
  mesh,
  painted,
  paint,
  seeded,
  token,
  vinyl,
} from '../kit'
import { TIMING } from '../order'

const RIM = 2.15
const FILL = 130

/** A clay pot fills up with chips until it blows. */
export function biggestPot(): AwardScene {
  const { revealAt } = TIMING.biggest_pot
  const scene = new Scene()
  scene.add(floor())

  const pot = new Group()
  const profile = [
    [0, 0.02],
    [0.78, 0.02],
    [0.95, 0.12],
    [1.32, 0.55],
    [1.46, 1],
    [1.36, 1.42],
    [1.1, 1.75],
    [1.04, 1.9],
    [1.24, 2.06],
    [1.24, RIM],
    [1.02, RIM],
    [0.92, 1.88],
    [1.2, 1.4],
    [1.3, 1],
    [1.1, 0.5],
    [0, 0.3],
  ].map(([x = 0, y = 0]) => new Vector2(x, y))
  const clay = token('--chip-5000-base').lerp(token('--color-rail-1'), 0.35)
  const band = token('--color-felt-light')
  const cream = token('--card-back-line')
  // More rings, so that the painted bands have clean edges.
  const smooth = profile.flatMap((p, i) => {
    const next = profile[i + 1]
    return next ? [0, 0.25, 0.5, 0.75].map((k) => p.clone().lerp(next, k)) : [p]
  })
  const wall = paint(new LatheGeometry(smooth, 48), (p) => {
    if (p.y > 0.72 && p.y < 1.22) return band
    if ((p.y > 0.6 && p.y < 1.34) || p.y > 2.04) return cream
    return clay
  })
  pot.add(mesh(wall, painted(0.42)))
  for (const x of [-1, 1]) {
    const handle = mesh(new TorusGeometry(0.36, 0.11, 12, 24), vinyl(clay, 0.42))
    handle.position.set(x * 1.44, 1.5, 0)
    const e = eye(0.24)
    e.position.set(x * 0.36, 1.1, 1.36)
    e.rotation.x = -0.05
    pot.add(handle, e)
  }
  const grin = mesh(new TorusGeometry(0.2, 0.045, 10, 20, Math.PI), vinyl('--color-felt-edge'))
  grin.rotation.z = Math.PI
  grin.position.set(0, 0.98, 1.44)
  pot.add(grin)
  scene.add(pot)

  const rnd = seeded(3)
  const filling = Array.from({ length: FILL }, (_, i) => {
    const level = i / FILL
    const y = 0.5 + level * (RIM - 0.25)
    const a = rnd() * Math.PI * 2
    const r = Math.sqrt(rnd()) * (y > 1.4 ? 0.58 : 0.85)
    return {
      at: 0.15 + level * (revealAt - 0.75),
      to: new Vector3(Math.sin(a) * r, y, Math.cos(a) * r),
      tilt: rnd() * 0.5 - 0.25,
    }
  })
  const inside = new Chips(pot, FILL)
  const lean = new Group() // only its rotation is used

  const spray = new Chips(scene, 330)
  const burst = new ChipBurst(spray, 21, (i, r) => {
    const boom = i < 150
    const a = r() * Math.PI * 2
    const out = boom ? 0.6 + r() * 2.3 : 0.7 + r() * 0.8
    return {
      at: boom ? revealAt + r() * 0.1 : revealAt + 0.25 + (i - 150) * 0.021,
      from: new Vector3(Math.sin(a) * 0.6, RIM + 0.1, Math.cos(a) * 0.6),
      speed: new Vector3(
        Math.sin(a) * out,
        boom ? 3.5 + r() * 4.6 : 1.8 + r() * 1.8,
        Math.cos(a) * out,
      ),
    }
  })

  const view = {
    target: new Vector3(0, 1.6, 0),
    width: 4.4,
    height: 4,
    azimuth: 0.55,
    elevation: 0.5,
  }
  const timeline = gsap
    .timeline({ paused: true })
    .to(view, { azimuth: 0.1, elevation: 0.3, duration: revealAt, ease: 'sine.inOut' }, 0)
    .to(pot.scale, { x: 1.13, z: 1.13, y: 0.88, duration: 0.4, ease: 'power2.in' }, revealAt - 0.4)
    .to(pot.scale, { x: 0.9, z: 0.9, y: 1.18, duration: 0.1 }, revealAt)
    .to(pot.scale, { x: 1, z: 1, y: 1, duration: 1.1, ease: 'elastic.out(1.2, 0.3)' }, '>')
    .to(view, { width: 6, height: 5.4, duration: 0.5, ease: 'power3.out' }, revealAt)
    .to(view, { azimuth: -0.4, duration: 4.4, ease: 'sine.inOut' }, revealAt)

  return {
    scene,
    view,
    timeline,
    update(t) {
      filling.forEach((c, i) => {
        const fall = clamp01((t - c.at) / 0.5)
        if (fall <= 0) {
          inside.hide(i)
          return
        }
        lean.rotation.set(c.tilt + (1 - fall) * 6, 0, c.tilt - (1 - fall) * 4)
        inside.set(
          i,
          c.to.x,
          c.to.y + (1 - fall * fall) * 4.5 + CHIP.height / 2,
          c.to.z,
          lean.quaternion,
        )
      })
      inside.commit()
      const power = t < revealAt ? clamp01((t - 1.1) / (revealAt - 1.1)) : 0.25
      pot.rotation.z = Math.sin(t * 38) * 0.05 * power
      pot.position.x = Math.sin(t * 49) * 0.05 * power
      burst.update(t)
    },
  }
}
