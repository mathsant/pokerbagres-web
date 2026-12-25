import gsap from 'gsap'
import {
  CapsuleGeometry,
  CircleGeometry,
  ConeGeometry,
  DoubleSide,
  ExtrudeGeometry,
  Group,
  LatheGeometry,
  Matrix4,
  Scene,
  Shape,
  SphereGeometry,
  Vector2,
  Vector3,
} from 'three'
import {
  type AwardScene,
  CHIP,
  ChipBurst,
  Chips,
  clamp01,
  cutBelow,
  eye,
  mesh,
  paint,
  painted,
  seeded,
  token,
  vinyl,
} from '../kit'
import { TIMING } from '../order'

const SNOUT = 1.55

const skin = () => token('--chip-1-spot').lerp(token('--color-avatar-1'), 0.25)

function fin(width: number, height: number) {
  const s = new Shape()
  s.moveTo(-width / 2, 0)
  s.quadraticCurveTo(-width * 0.2, height * 0.75, width * 0.42, height)
  s.quadraticCurveTo(width * 0.16, height * 0.45, width / 2, 0)
  s.closePath()
  const g = new ExtrudeGeometry(s, {
    depth: 0.06,
    bevelThickness: 0.06,
    bevelSize: 0.05,
    bevelSegments: 3,
    curveSegments: 12,
  })
  g.translate(0, 0, -0.03)
  return mesh(g, vinyl(skin(), 0.32))
}

/** Half of the snout, with its teeth: the one of the back is the top jaw. */
function jaw(top: boolean): Group {
  const g = new Group()
  const start = top ? Math.PI : 0
  const shell = mesh(
    new SphereGeometry(1, 28, 16, start, Math.PI, 0, Math.PI / 2),
    vinyl(top ? skin() : token('--color-text'), 0.32),
  )
  shell.scale.set(1, SNOUT, 0.92)
  const red = vinyl('--card-red', 0.5)
  red.side = DoubleSide
  const inside = mesh(new CircleGeometry(0.96, 28, 0, Math.PI), red)
  inside.scale.y = SNOUT
  g.add(shell, inside)
  const way = top ? 1 : -1
  for (let i = 0; i < 11; i++) {
    const a = (Math.PI * (i + 0.9)) / 11.8
    const tooth = mesh(new ConeGeometry(0.1, 0.3, 8), vinyl('--color-white', 0.2))
    tooth.position.set(Math.cos(a) * 0.95, Math.sin(a) * 0.96 * SNOUT, way * 0.12)
    tooth.rotation.x = (way * Math.PI) / 2
    g.add(tooth)
  }
  return g
}

/** A fin goes around a sea of chips, and the shark jumps to bite a stack. */
export function shark(): AwardScene {
  const { revealAt } = TIMING.shark
  const scene = new Scene()

  // The sea: chips on a spiral, so it is round and has no lines.
  const COUNT = 760
  const sea = new Chips(scene, COUNT, undefined, false)
  const rnd = seeded(9)
  const blues = [
    token('--color-felt-light'),
    token('--color-felt'),
    token('--chip-1-spot'),
    token('--color-felt').lerp(token('--color-felt-dark'), 0.5),
  ]
  for (let i = 0; i < COUNT; i++) {
    sea.color(i, blues[Math.floor(rnd() * blues.length)] ?? token('--color-felt'))
  }
  const spots = Array.from({ length: COUNT }, (_, i) => {
    const r = 4.3 * Math.sqrt((i + 0.5) / COUNT)
    const a = i * 2.39996
    return { x: Math.sin(a) * r, z: Math.cos(a) * r, r, tilt: rnd() * 0.5 - 0.25, dy: rnd() * 0.12 }
  })
  const wave = (x: number, z: number, t: number) =>
    Math.sin(x * 1.3 + t * 2.1) * 0.1 + Math.cos(z * 1.5 - t * 1.7) * 0.1
  const lean = new Group() // only its rotation is used

  // Something dark under the chips, or the gaps would show the page.
  const deep = mesh(new CircleGeometry(4.25, 40), vinyl('--color-felt-dark', 0.8))
  deep.rotation.x = -Math.PI / 2
  deep.position.y = -0.32
  scene.add(deep)

  const STACK = 12
  const prey = new Chips(scene, STACK, ['1000'])

  const circling = new Group()
  const tip = fin(1, 1.05)
  tip.position.set(1.9, -0.1, 0)
  tip.rotation.y = Math.PI / 2
  circling.add(tip)
  scene.add(circling)

  const beast = new Group()
  const profile = [
    [1, 0],
    [1.09, -0.5],
    [1.1, -1.1],
    [1.02, -1.9],
    [0.85, -2.8],
    [0.6, -3.7],
  ].map(([x = 0, y = 0]) => new Vector2(x, y))
  const white = token('--color-text')
  const blue = skin()
  const body = mesh(
    paint(new LatheGeometry(profile.reverse(), 40), (p) => (p.z > 0.22 ? white : blue)),
    painted(0.32),
  )
  body.scale.z = 0.92
  const throat = mesh(new SphereGeometry(0.93, 24, 12), vinyl('--card-back-center', 0.7), false)
  throat.scale.set(1, 0.3, 0.88)
  const top = jaw(true)
  const bottom = jaw(false)
  for (const x of [-1, 1]) {
    const e = eye(0.25)
    e.position.set(x * 0.43, 0.84, -0.7)
    // They look ahead once the shark leans to the camera.
    e.rotation.set(-1.05, x * 0.12, 0)
    const brow = mesh(
      new CapsuleGeometry(0.075, 0.4, 4, 12),
      vinyl('--color-felt-edge', 0.4),
      false,
    )
    brow.position.set(0, 0.2, 0.17)
    brow.rotation.z = Math.PI / 2 + x * 0.42
    e.add(brow)
    top.add(e)
    const side = fin(1, 1.5)
    side.position.set(x * 1, -1.5, 0.1)
    side.rotation.set(0.3, x > 0 ? 0 : Math.PI, x * -1.75)
    beast.add(side)
  }
  // Its root along the body, its tip out of the back and swept to the tail.
  const back = fin(1.5, 1.9)
  back.position.set(0, -1.5, -0.9)
  back.quaternion.setFromRotationMatrix(
    new Matrix4().makeBasis(new Vector3(0, -1, 0), new Vector3(0, 0, -1), new Vector3(1, 0, 0)),
  )
  beast.add(body, throat, top, bottom, back)
  beast.position.y = -5.5
  beast.rotation.y = -1.1 // jumps showing its side
  beast.visible = false
  cutBelow(beast, -0.3)
  scene.add(beast)

  const spray = new Chips(scene, 170)
  const burst = new ChipBurst(spray, 17, (i, r) => {
    const a = r() * Math.PI * 2
    const first = i < 100
    const out = 1.2 + r() * 1.6
    return {
      at: first ? revealAt - 0.35 + r() * 0.08 : revealAt + 0.15 + (i - 100) * 0.05,
      from: first
        ? new Vector3(Math.sin(a) * 1.1, 0, Math.cos(a) * 1.1)
        : new Vector3(i % 2 ? 1.1 : -1.1, 1, 0),
      speed: first
        ? new Vector3(Math.sin(a) * out, 3 + r() * 4, Math.cos(a) * out)
        : new Vector3((i % 2 ? 1 : -1) * (1.3 + r() * 1.4), 1.5 + r() * 2, 0.3 + r()),
    }
  })

  const view = {
    target: new Vector3(0, 0.6, 0),
    width: 5.4,
    height: 3.6,
    azimuth: 0.5,
    elevation: 0.5,
  }
  const timeline = gsap
    .timeline({ paused: true })
    .to(circling.rotation, { y: -Math.PI * 2.6, duration: 2.1, ease: 'power1.in' }, 0)
    .to(tip.position, { x: 0.4, y: -1.6, duration: 0.4, ease: 'power2.in' }, 1.7)
    .set(circling, { visible: false }, 2.15)
    .set(beast, { visible: true }, 2.15)
    .to(view, { azimuth: 0.1, duration: 2.2, ease: 'sine.inOut' }, 0)
    .to(top.rotation, { x: -0.62, duration: 0.25 }, 2.15)
    .to(bottom.rotation, { x: 0.75, duration: 0.25 }, 2.15)
    .to(beast.position, { y: 1.5, duration: 0.45, ease: 'power2.out' }, revealAt - 0.45)
    .to(top.rotation, { x: 0, duration: 0.1, ease: 'power3.in' }, revealAt - 0.08)
    .to(bottom.rotation, { x: 0, duration: 0.1, ease: 'power3.in' }, revealAt - 0.08)
    .to(view, { width: 5.6, height: 5, elevation: 0.2, duration: 0.6, ease: 'power2.out' }, 2.1)
    .to(view.target, { y: 1.3, duration: 0.6, ease: 'power2.out' }, 2.1)
    // Back to the sea, looking at who won.
    .to(beast.position, { y: 0.7, z: -0.9, duration: 0.7, ease: 'bounce.out' }, revealAt + 0.3)
    .to(beast.rotation, { x: 1.15, y: 0, duration: 0.6, ease: 'back.out(1.6)' }, revealAt + 0.3)
    .to(
      view,
      {
        azimuth: -0.4,
        elevation: 0.3,
        height: 3.6,
        width: 4.6,
        duration: 1.6,
        ease: 'sine.inOut',
      },
      revealAt + 0.4,
    )

  return {
    scene,
    view,
    timeline,
    update(t) {
      const hit = t - (revealAt - 0.4)
      spots.forEach((s, i) => {
        // A ring runs away from where the shark came out.
        const ring = hit > 0 ? Math.sin((s.r - hit * 5) * 3) * Math.exp(-hit * 1.6) * 0.3 : 0
        const edge = clamp01((4.3 - s.r) / 0.5)
        lean.rotation.set(s.tilt + Math.cos(s.x + t * 2) * 0.2, i, s.tilt)
        sea.set(i, s.x, wave(s.x, s.z, t) + s.dy + ring * edge - 0.15, s.z, lean.quaternion)
      })
      sea.commit()
      const eaten = t > revealAt - 0.03
      for (let i = 0; i < STACK; i++) {
        if (eaten) prey.hide(i)
        else prey.set(i, 0, 0.12 + wave(0, 0, t) + i * CHIP.height, 0)
      }
      prey.commit()
      // It chews.
      const chew = t - revealAt - 0.7
      if (chew > 0) {
        const open = Math.abs(Math.sin(chew * 5.5)) * 0.24
        top.rotation.x = -open * 0.6
        bottom.rotation.x = open
        beast.rotation.z = Math.sin(chew * 2.7) * 0.1
      } else {
        beast.rotation.z = 0
      }
      burst.update(t)
    },
  }
}
