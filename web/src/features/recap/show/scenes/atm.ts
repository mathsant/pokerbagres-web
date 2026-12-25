import gsap from 'gsap'
import {
  BoxGeometry,
  CapsuleGeometry,
  CylinderGeometry,
  Group,
  MeshStandardMaterial,
  Scene,
  Vector3,
} from 'three'
import { RoundedBoxGeometry } from 'three/addons/geometries/RoundedBoxGeometry.js'
import { type AwardScene, ChipBurst, Chips, eye, floor, gold, mesh, token, vinyl } from '../kit'
import { TIMING } from '../order'

/** The machine drops in, shakes, and spits chips through its mouth. */
export function atm(): AwardScene {
  const { revealAt } = TIMING.atm
  const scene = new Scene()
  scene.add(floor())

  const machine = new Group()
  const body = mesh(new RoundedBoxGeometry(2.3, 3.2, 1.5, 5, 0.26), vinyl('--card-back'))
  body.position.y = 1.75
  const base = mesh(new RoundedBoxGeometry(2.6, 0.34, 1.8, 4, 0.14), vinyl('--color-rail-3'))
  base.position.y = 0.17
  const sign = mesh(new RoundedBoxGeometry(1.7, 0.5, 0.9, 4, 0.2), gold())
  sign.position.y = 3.5
  const bezel = mesh(
    new RoundedBoxGeometry(1.86, 1.24, 0.2, 4, 0.1),
    vinyl('--color-ink-on-light', 0.25),
  )
  bezel.position.set(0, 2.55, 0.72)
  const screen = mesh(
    new RoundedBoxGeometry(1.64, 1.02, 0.1, 4, 0.05),
    new MeshStandardMaterial({
      color: token('--color-felt'),
      emissive: token('--color-felt-light'),
      emissiveIntensity: 0.9,
      roughness: 0.3,
    }),
    false,
  )
  screen.position.set(0, 2.55, 0.8)
  machine.add(body, base, sign, bezel, screen)

  const eyes = [-0.38, 0.38].map((x) => {
    const e = eye(0.27)
    e.position.set(x, 2.58, 0.86)
    machine.add(e)
    return e
  })

  // The mouth is the slot of the money.
  const lip = mesh(new CapsuleGeometry(0.2, 1.05, 6, 16), gold())
  lip.rotation.z = Math.PI / 2
  lip.scale.z = 0.7
  lip.position.set(0, 1.45, 0.76)
  const mouth = mesh(new CapsuleGeometry(0.11, 1, 6, 16), vinyl('--color-table-base', 0.6), false)
  mouth.rotation.z = Math.PI / 2
  mouth.position.set(0, 1.45, 0.86)
  machine.add(lip, mouth)

  for (let i = 0; i < 9; i++) {
    const key = mesh(
      new RoundedBoxGeometry(0.19, 0.13, 0.12, 2, 0.04),
      vinyl(i === 8 ? '--chip-25-base' : i === 6 ? '--chip-5-base' : '--color-text'),
    )
    key.position.set(-0.27 + (i % 3) * 0.27, 0.98 - Math.floor(i / 3) * 0.18, 0.78)
    machine.add(key)
  }
  for (const x of [-1, 1]) {
    const bolt = mesh(new CylinderGeometry(0.17, 0.17, 0.24, 20), gold())
    bolt.rotation.z = Math.PI / 2
    bolt.position.set(x * 1.2, 2.5, 0)
    const lamp = mesh(new BoxGeometry(0.06, 1.7, 0.06), gold())
    lamp.position.set(x * 1.02, 1.6, 0.72)
    machine.add(bolt, lamp)
  }
  machine.position.y = 7
  scene.add(machine)

  const chips = new Chips(scene, 300)
  const burst = new ChipBurst(chips, 11, (i, rnd) => ({
    at: revealAt + i * 0.0155,
    from: new Vector3((rnd() - 0.5) * 0.8, 1.45, 0.95),
    speed: new Vector3((rnd() - 0.5) * 3.6, 0.6 + rnd() * 2.1, 1.3 + rnd() * 2.6),
  }))

  const view = {
    target: new Vector3(0, 1.9, 0.3),
    width: 4.2,
    height: 4.6,
    azimuth: 0.5,
    elevation: 0.16,
  }
  const timeline = gsap
    .timeline({ paused: true })
    .to(machine.position, { y: 0, duration: 0.45, ease: 'power2.in' }, 0)
    .to(machine.scale, { y: 0.82, x: 1.1, z: 1.1, duration: 0.09 }, 0.45)
    .to(machine.scale, { y: 1, x: 1, z: 1, duration: 0.55, ease: 'elastic.out(1.1, 0.4)' }, 0.54)
    .to(mouth.scale, { x: 1.7, duration: 0.25, ease: 'back.out(3)' }, revealAt - 0.12)
    .to(lip.scale, { x: 1.45, duration: 0.25, ease: 'back.out(3)' }, revealAt - 0.12)
    .to(view, { azimuth: 0.12, duration: 2, ease: 'power1.inOut' }, 0.3)
    .to(
      view,
      { azimuth: -0.38, width: 5, height: 4.7, duration: 4.6, ease: 'sine.inOut' },
      revealAt,
    )
  for (const e of eyes) {
    timeline.to(e.scale, { x: 1.28, y: 1.28, duration: 0.4, ease: 'back.out(4)' }, revealAt - 0.2)
  }

  return {
    scene,
    view,
    timeline,
    update(t) {
      // It shakes more and more, then keeps a steady tremble while it pays.
      const power = t < 0.9 ? 0 : t < revealAt ? (t - 0.9) / (revealAt - 0.9) : 0.42
      machine.rotation.z = Math.sin(t * 41) * 0.05 * power
      machine.rotation.x = Math.sin(t * 33) * 0.025 * power
      machine.position.x = Math.sin(t * 57) * 0.05 * power
      burst.update(t)
    },
  }
}
