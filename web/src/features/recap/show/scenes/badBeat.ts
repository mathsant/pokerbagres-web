import gsap from 'gsap'
import { ExtrudeGeometry, Group, Scene, Shape, Vector3 } from 'three'
import type { Award } from '../../../../generated/messages'
import { type AwardScene, card3D, Drops, eye, floor, mesh, vinyl } from '../kit'
import { TIMING } from '../order'

// The crack, from the notch to the tip.
const CRACK: [number, number][] = [
  [0, 0.55],
  [0.2, 0.28],
  [-0.16, 0.02],
  [0.18, -0.3],
  [-0.1, -0.6],
  [0, -1.15],
]

/** Half of a heart about 2.4 wide; side is -1 for the left one. */
function half(side: 1 | -1) {
  const s = new Shape()
  s.moveTo(0, 0.55)
  s.bezierCurveTo(side * 0.12, 1.02, side * 1.18, 1.18, side * 1.2, 0.36)
  s.bezierCurveTo(side * 1.2, -0.3, side * 0.42, -0.7, 0, -1.15)
  for (const [x, y] of CRACK.slice(1, -1).reverse()) s.lineTo(x, y)
  s.closePath()
  const g = new ExtrudeGeometry(s, {
    depth: 0.34,
    bevelThickness: 0.14,
    bevelSize: 0.06,
    bevelSegments: 5,
    curveSegments: 20,
  })
  g.translate(0, 0, -0.17)
  return mesh(g, vinyl('--card-red', 0.24))
}

/** The cards of the hand turn one by one, and a heart breaks. */
export function badBeat(award: Award): AwardScene {
  const { revealAt } = TIMING.bad_beat
  const scene = new Scene()
  scene.add(floor())

  const heart = new Group()
  const halves = ([-1, 1] as const).map((side) => {
    const g = new Group()
    // It turns around its tip.
    const m = half(side)
    m.position.y = 1.15
    const e = eye(0.17)
    e.position.set(side * 0.42, 1.42, 0.3)
    g.add(m, e)
    heart.add(g)
    return g
  })
  heart.position.set(0, 2.75, -0.3)
  scene.add(heart)

  const row = (cards: string[], width: number, gap: number, y: number, z: number, tilt: number) =>
    cards.map((c, i) => {
      const g = card3D(c)
      g.scale.setScalar(width)
      g.position.set((i - (cards.length - 1) / 2) * gap, y, z)
      g.rotation.set(tilt, Math.PI, 0)
      scene.add(g)
      return g
    })
  // On the way: first the hand that looked so good, then the table.
  const mine = row(award.players[0]?.holeCards ?? [], 1, 1.1, 0.72, 0.9, -0.08)
  const board = row(award.board ?? [], 0.86, 0.93, 2.08, 0.1, -0.08)

  const view = {
    target: new Vector3(0, 2.6, 0),
    width: 4.75,
    height: 5,
    azimuth: -0.4,
    elevation: 0.1,
  }
  const timeline = gsap
    .timeline({ paused: true })
    .to(view, { azimuth: 0, duration: 2.4, ease: 'sine.out' }, 0)
  ;[...mine, ...board].forEach((c, i) => {
    const at = 0.3 + i * 0.27
    timeline
      .to(c.rotation, { y: 0, duration: 0.42, ease: 'back.out(1.4)' }, at)
      .to(c.position, { z: '+=0.5', duration: 0.18, ease: 'power2.out', yoyo: true, repeat: 1 }, at)
  })
  halves.forEach((h, i) => {
    const side = i === 0 ? -1 : 1
    timeline
      .to(h.rotation, { z: -side * 0.42, duration: 0.7, ease: 'elastic.out(1, 0.45)' }, revealAt)
      .to(h.position, { x: side * 0.22, duration: 0.4, ease: 'back.out(3)' }, revealAt)
      .to(h.rotation, { x: 0.22, duration: 2.6, ease: 'sine.inOut' }, revealAt + 1)
  })
  timeline.to(view, { azimuth: 0.22, duration: 5.6, ease: 'sine.inOut' }, revealAt)

  const tears = new Drops(scene, 8, 46, (rnd) => {
    const side = rnd() < 0.5 ? -1 : 1
    return {
      at: revealAt + 0.3 + rnd() * 5.5,
      from: new Vector3(side * (1 + rnd() * 0.15), 4.1, 0.2),
      speed: new Vector3(side * (0.35 + rnd() * 0.5), 1 + rnd() * 0.9, 0.2 + rnd() * 0.4),
    }
  })

  return {
    scene,
    view,
    timeline,
    update(t) {
      // It beats, faster and faster, until it breaks.
      const before = t < revealAt
      const beat = before ? Math.pow(Math.max(0, Math.sin(t * (4 + t * 1.6))), 6) : 0
      heart.scale.setScalar(1 + beat * 0.12)
      heart.rotation.z = before
        ? Math.sin(t * 60) * 0.03 * Math.max(0, t - 2.3)
        : Math.sin(t * 2) * 0.03
      heart.position.y = 2.75 + Math.sin(t * 2.2) * 0.05
      tears.update(t, 0)
    },
  }
}
