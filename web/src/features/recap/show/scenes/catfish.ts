import gsap from 'gsap'
import {
  CatmullRomCurve3,
  CylinderGeometry,
  ExtrudeGeometry,
  Group,
  LatheGeometry,
  MeshStandardMaterial,
  Quaternion,
  Scene,
  Shape,
  SphereGeometry,
  TorusGeometry,
  TubeGeometry,
  Vector2,
  Vector3,
} from 'three'
import {
  type AwardScene,
  Chips,
  clamp01,
  cutBelow,
  Drops,
  eye,
  gold,
  mesh,
  paint,
  painted,
  token,
  vinyl,
} from '../kit'
import { TIMING } from '../order'

const POND = 2.7
const LENGTH = 2.7

const hide = () => token('--chip-1000-edge').lerp(token('--color-rail-1'), 0.45)

function flatFin(points: [number, number][]) {
  const s = new Shape()
  s.moveTo(0, 0)
  const [a = [0, 0], b = [0, 0], c = [0, 0]] = points
  s.quadraticCurveTo(...a, ...b)
  s.quadraticCurveTo(...c, 0, 0)
  const g = new ExtrudeGeometry(s, {
    depth: 0.04,
    bevelThickness: 0.05,
    bevelSize: 0.05,
    bevelSegments: 3,
    curveSegments: 10,
  })
  g.translate(0, 0, -0.02)
  return mesh(g, vinyl(hide().lerp(token('--chip-5000-base'), 0.35), 0.36))
}

/** The catfish bites a chip on a hook and is pulled out of the water. */
export function catfish(): AwardScene {
  const { revealAt } = TIMING.catfish
  const scene = new Scene()

  // A round piece of river.
  const side = mesh(
    new CylinderGeometry(POND, POND * 0.93, 0.9, 48, 1, true),
    vinyl('--color-felt', 0.25),
  )
  side.position.y = -0.45
  const bed = mesh(
    new CylinderGeometry(POND * 0.94, POND * 0.9, 0.2, 48),
    vinyl('--color-rail-1', 0.8),
  )
  bed.position.y = -0.95
  const water = mesh(
    pondSurface(),
    new MeshStandardMaterial({
      color: token('--color-felt-light'),
      roughness: 0.12,
      metalness: 0.1,
    }),
  )
  const waterY = water.geometry.getAttribute('position')
  const rest = Array.from({ length: waterY.count }, (_, i) =>
    Math.hypot(waterY.getX(i), waterY.getZ(i)),
  )
  scene.add(side, bed, water)
  for (const [x, z, h] of [
    [-2.1, -0.9, 1.7],
    [-1.8, -1.3, 2.2],
    [-2.3, -0.4, 1.2],
    [2.1, -1, 1.5],
    [2.3, -0.5, 1],
  ] as const) {
    const stem = mesh(new CylinderGeometry(0.035, 0.05, h, 8), vinyl('--chip-25-base'))
    stem.position.set(x, h / 2 - 0.1, z)
    stem.rotation.z = x * -0.05
    const head = mesh(new SphereGeometry(0.1, 12, 10), vinyl('--color-rail-1', 0.7))
    head.scale.y = 2.4
    head.position.y = h / 2
    stem.add(head)
    scene.add(stem)
  }

  // The line, the hook and the bait move together; the fish joins them.
  const tackle = new Group()
  const line = mesh(new CylinderGeometry(0.018, 0.018, 9, 6), vinyl('--color-text'), false)
  line.position.y = 4.9
  const hook = mesh(new TorusGeometry(0.17, 0.035, 8, 20, Math.PI * 1.4), gold())
  hook.rotation.z = Math.PI * 0.95
  hook.position.y = 0.2
  const bait = new Chips(tackle, 1, ['1000'])
  const upright = new Quaternion().setFromAxisAngle(new Vector3(1, 0, 0), Math.PI / 2)
  bait.set(0, 0, 0, 0.06, upright, 1.15)
  bait.commit()
  tackle.add(line, hook)
  scene.add(tackle)

  const fish = new Group()
  const profile = [
    [0.3, 0.02],
    [0.62, -0.06],
    [0.88, -0.3],
    [0.95, -0.6],
    [0.88, -1],
    [0.68, -1.5],
    [0.44, -2],
    [0.24, -2.4],
    [0.16, -LENGTH],
    [0, -LENGTH - 0.05],
  ].map(([x = 0, y = 0]) => new Vector2(x, y))
  const back = hide()
  const belly = token('--card-back-line')
  const smooth = profile.flatMap((p, i) => {
    const next = profile[i + 1]
    return next ? [0, 0.17, 0.33, 0.5, 0.67, 0.83].map((k) => p.clone().lerp(next, k)) : [p]
  })
  const geometry = paint(new LatheGeometry(smooth.reverse(), 72), (p) => {
    const inside = Math.min(0.5 * (1 + p.y / 3.1) - Math.abs(p.x), (-0.66 - p.y) * 0.7, p.z)
    return back.clone().lerp(belly, clamp01(inside / 0.05 + 0.5))
  })
  const body = mesh(geometry, painted(0.42))
  body.scale.z = 0.8
  const still = geometry.getAttribute('position').clone()
  const mouth = mesh(new TorusGeometry(0.34, 0.12, 12, 28), vinyl('--card-back-line', 0.35))
  mouth.rotation.x = Math.PI / 2
  mouth.scale.set(1.5, 1.05, 1.15)
  const throat = mesh(new SphereGeometry(0.33, 16, 10), vinyl('--card-back-center', 0.7), false)
  throat.scale.y = 0.3
  fish.add(body, mouth, throat)
  const whiskers = [-1, 1].flatMap((s) =>
    [0, 1, 2].map((k) => {
      const g = new Group()
      const long = [1.5, 1.05, 0.7][k] ?? 1
      const curve = new CatmullRomCurve3([
        new Vector3(0, 0, 0),
        new Vector3(s * long * 0.45, 0.16, 0.12),
        new Vector3(s * long * 0.85, -0.1, 0.2),
        new Vector3(s * long, -0.5, 0.16),
      ])
      g.add(mesh(new TubeGeometry(curve, 18, 0.045 - k * 0.008, 8), vinyl(back, 0.3)))
      g.position.set(s * (0.52 - k * 0.16), -0.12 - k * 0.12, 0.34 + k * 0.12)
      fish.add(g)
      return g
    }),
  )
  for (const s of [-1, 1]) {
    const e = eye(0.21)
    e.position.set(s * 0.46, -0.42, 0.6)
    e.rotation.y = s * 0.3
    fish.add(e)
  }
  const arms = [-1, 1].map((s) => {
    const f = flatFin([
      [s * 0.5, 0.25],
      [s * 0.95, -0.35],
      [s * 0.4, -0.55],
    ])
    f.position.set(s * 0.78, -0.85, 0.15)
    fish.add(f)
    return f
  })
  const tail = new Group()
  for (const s of [-1, 1]) {
    tail.add(
      flatFin([
        [s * 0.15, -0.5],
        [s * 0.75, -0.95],
        [s * 0.85, -0.1],
      ]),
    )
  }
  fish.add(tail)
  // Its mouth closes around the bait.
  fish.position.y = -0.1
  const swimmer = new Group()
  swimmer.add(fish)
  swimmer.visible = false
  cutBelow(swimmer, -0.5)
  scene.add(swimmer)

  const splash = new Drops(scene, 12, 90, (rnd) => {
    const a = rnd() * Math.PI * 2
    const out = 0.7 + rnd() * 1.9
    return {
      at: revealAt - 0.2 + rnd() * 0.15,
      from: new Vector3(Math.sin(a) * 0.6, 0.05, Math.cos(a) * 0.6),
      speed: new Vector3(Math.sin(a) * out, 2.5 + rnd() * 4, Math.cos(a) * out),
    }
  })
  const drips = new Drops(scene, 6, 80, (rnd) => ({
    at: revealAt + 0.4 + rnd() * 4.2,
    from: new Vector3((rnd() - 0.5) * 1.2, 0.8 + rnd() * 1.4, 0.3),
    speed: new Vector3((rnd() - 0.5) * 3.4, 0.6 + rnd() * 1.6, (rnd() - 0.3) * 1.6),
  }))

  const HANG = 3.3
  const state = { bait: 3.4, fin: 0 }
  const shadowFish = flatFin([
    [0.1, 0.5],
    [0.5, 0.5],
    [0.35, 0.2],
  ])
  scene.add(shadowFish)

  const view = {
    target: new Vector3(0, 0.9, 0),
    width: 5.6,
    height: 4,
    azimuth: -0.4,
    elevation: 0.42,
  }
  const timeline = gsap
    .timeline({ paused: true })
    .to(state, { bait: 0.12, duration: 0.55, ease: 'power2.in' }, 0)
    .to(state, { fin: 1, duration: 1.55, ease: 'none' }, 0.1)
    // The bite, and the fight before the pull.
    .to(state, { bait: -0.55, duration: 0.16, ease: 'power3.out' }, 1.65)
    .to(state, { bait: -0.3, duration: 0.12, yoyo: true, repeat: 3 }, 1.85)
    .set(swimmer, { visible: true }, 2.3)
    .to(state, { bait: HANG + 0.5, duration: 0.34, ease: 'power3.out' }, revealAt - 0.26)
    .to(state, { bait: HANG, duration: 0.8, ease: 'elastic.out(1, 0.35)' }, revealAt + 0.08)
    .to(view, { azimuth: 0, duration: 2.4, ease: 'sine.inOut' }, 0)
    .to(view, { height: 5.2, elevation: 0.12, duration: 0.6, ease: 'power2.out' }, 2.3)
    .to(view.target, { y: 1.65, duration: 0.6, ease: 'power2.out' }, 2.3)
    .to(view, { azimuth: 0.4, duration: 4, ease: 'sine.inOut' }, revealAt + 0.2)

  const position = geometry.getAttribute('position')
  return {
    scene,
    view,
    timeline,
    update(t) {
      const out = t > revealAt - 0.3
      tackle.position.y = state.bait + (t < 1.6 ? Math.sin(t * 6) * 0.05 : 0)
      swimmer.position.y = tackle.position.y
      const swing = out ? Math.sin((t - revealAt) * 4.2) * 0.1 : 0
      swimmer.rotation.z = swing
      swimmer.rotation.y = out ? Math.sin((t - revealAt) * 1.7) * 0.35 : 0
      tackle.rotation.y = swimmer.rotation.y

      // It bends more toward the tail, and it never gives up.
      const force = out ? 0.62 + 0.3 * Math.sin(t * 1.9) : 0.2
      const bend = (y: number) => {
        const k = clamp01(-y / LENGTH)
        return Math.sin(t * 15 - k * 2.2) * k * k * force
      }
      for (let i = 0; i < position.count; i++) {
        position.setX(i, still.getX(i) + bend(still.getY(i)))
      }
      position.needsUpdate = true
      tail.position.set(bend(-LENGTH), -LENGTH + 0.12, 0)
      tail.rotation.z = (bend(-LENGTH) - bend(-LENGTH + 0.3)) * 2.4
      whiskers.forEach((w, i) => {
        w.rotation.z = Math.sin(t * 9 + i) * 0.22
        w.rotation.x = Math.sin(t * 7 + i * 2) * 0.12
      })
      arms.forEach((a, i) => {
        a.rotation.z = Math.sin(t * 17) * 0.4 * (i ? 1 : -1)
      })

      // Before the bite only a fin shows, going around the bait.
      shadowFish.visible = state.fin > 0 && state.fin < 1
      const around = state.fin * 7
      const near = 1.7 - state.fin * 1.5
      shadowFish.position.set(Math.sin(around) * near, -0.1, Math.cos(around) * near)
      shadowFish.rotation.y = around + Math.PI

      const hit = Math.max(0, t - (revealAt - 0.25))
      for (let i = 0; i < waterY.count; i++) {
        const r = rest[i] ?? 0
        const big = hit > 0 ? Math.sin(r * 5 - hit * 12) * Math.exp(-hit * 1.1) * 0.16 : 0
        const small = Math.sin(waterY.getX(i) * 2.2 + t * 2) * 0.03 + Math.sin(r * 7 - t * 6) * 0.02
        waterY.setY(i, (big + small) * clamp01((POND - r) * 3))
      }
      waterY.needsUpdate = true
      water.geometry.computeVertexNormals()
      splash.update(t, -0.05)
      drips.update(t, 0)
    },
  }
}

/** A disc with enough rings to make waves. */
function pondSurface() {
  const rings = Array.from({ length: 27 }, (_, i) => new Vector2((i / 26) * POND, 0))
  return new LatheGeometry(rings.reverse(), 48)
}
