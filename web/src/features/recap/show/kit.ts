import {
  BufferGeometry,
  CanvasTexture,
  CircleGeometry,
  Color,
  CylinderGeometry,
  DoubleSide,
  ExtrudeGeometry,
  Float32BufferAttribute,
  Group,
  InstancedMesh,
  type Material,
  Plane,
  Matrix4,
  Mesh,
  MeshStandardMaterial,
  Object3D,
  Quaternion,
  RingGeometry,
  type Scene,
  ShadowMaterial,
  Shape,
  ShapeGeometry,
  SphereGeometry,
  SRGBColorSpace,
  Vector3,
} from 'three'
import { mergeGeometries } from 'three/addons/utils/BufferGeometryUtils.js'
import { parseCard, SUITS } from '../../../shared/components/PlayingCard'

/** Where the camera looks from. The timelines move it; the stage applies it. */
export interface View {
  target: Vector3
  /** The box that must fit the screen, whatever its shape. */
  width: number
  height: number
  /** Around the target and above it, in radians. */
  azimuth: number
  elevation: number
}

/** What a scene does at a time. Everything comes from t, so it can jump to the climax. */
export interface AwardScene {
  scene: Scene
  view: View
  timeline: gsap.core.Timeline
  update?: (t: number) => void
}

/** A color of the design (tokens.css). */
export const token = (name: string) =>
  new Color(getComputedStyle(document.documentElement).getPropertyValue(name).trim())

/** The same numbers every time, so a scene always looks as it was checked. */
export function seeded(seed: number): () => number {
  let a = seed
  return () => {
    a = (a + 0x6d2b79f5) | 0
    let t = Math.imul(a ^ (a >>> 15), 1 | a)
    t = (t + Math.imul(t ^ (t >>> 7), 61 | t)) ^ t
    return ((t ^ (t >>> 14)) >>> 0) / 4294967296
  }
}

export const clamp01 = (x: number) => Math.min(1, Math.max(0, x))

/** The shiny plastic of a toy. */
export const vinyl = (color: Color | string, roughness = 0.34) =>
  new MeshStandardMaterial({
    color: typeof color === 'string' ? token(color) : color,
    roughness,
    metalness: 0,
  })

export const gold = () =>
  new MeshStandardMaterial({ color: token('--chip-1000-base'), roughness: 0.22, metalness: 0.75 })

export function mesh(geometry: BufferGeometry, material: Material, shadow = true): Mesh {
  const m = new Mesh(geometry, material)
  m.castShadow = shadow
  m.receiveShadow = shadow
  return m
}

/** Hides what is under a height: a body still in the water must not show below it. */
export function cutBelow(object: Object3D, y: number) {
  const planes = [new Plane(new Vector3(0, 1, 0), -y)]
  object.traverse((o) => {
    if (o instanceof Mesh) (o as Mesh<BufferGeometry, Material>).material.clippingPlanes = planes
  })
}

/** An invisible floor that only gets the shadows. */
export function floor(y = 0): Mesh {
  const m = new Mesh(new CircleGeometry(14, 32), new ShadowMaterial({ opacity: 0.38 }))
  m.rotation.x = -Math.PI / 2
  m.position.y = y
  m.receiveShadow = true
  return m
}

/** A cartoon eye looking at +z. */
export function eye(radius: number): Group {
  const g = new Group()
  const white = mesh(new SphereGeometry(radius, 20, 16), vinyl('--color-white', 0.15), false)
  const pupil = mesh(
    new SphereGeometry(radius * 0.56, 16, 12),
    vinyl('--color-ink-on-light', 0.1),
    false,
  )
  pupil.position.z = radius * 0.58
  const glint = mesh(new SphereGeometry(radius * 0.15, 8, 8), vinyl('--color-white', 0.1), false)
  glint.position.set(radius * 0.2, radius * 0.24, radius * 1.05)
  g.add(white, pupil, glint)
  return g
}

export const CHIP = { radius: 0.3, height: 0.1 }

const CHIP_COLORS = ['5', '25', '100-stack', '500', '1000', '5000']

/** Many chips at once: the body in its color and the light spots, two draws in all. */
export class Chips {
  readonly count: number
  private readonly body: InstancedMesh
  private readonly spots: InstancedMesh
  private readonly dummy = new Object3D()

  constructor(scene: Object3D, count: number, colors: string[] = CHIP_COLORS, shadow = true) {
    this.count = count
    const { radius: r, height: h } = CHIP
    const body = new CylinderGeometry(r, r, h, 20)
    const parts: BufferGeometry[] = []
    const arc = Math.PI / 7
    for (let i = 0; i < 6; i++) {
      const at = (i * Math.PI) / 3
      parts.push(new CylinderGeometry(r * 1.015, r * 1.015, h * 0.96, 3, 1, true, at, arc))
      for (const side of [1, -1]) {
        const face = new RingGeometry(r * 0.74, r * 1.01, 3, 1, at - Math.PI / 2, arc)
        face.rotateX((-side * Math.PI) / 2)
        if (side < 0) face.rotateY(-2 * at - arc + Math.PI)
        face.translate(0, side * (h / 2 + 0.002), 0)
        parts.push(face)
      }
    }
    for (const side of [1, -1]) {
      const ring = new RingGeometry(r * 0.46, r * 0.56, 18)
      ring.rotateX((-side * Math.PI) / 2)
      ring.translate(0, side * (h / 2 + 0.002), 0)
      parts.push(ring)
    }
    this.body = new InstancedMesh(body, vinyl('--color-white', 0.4), count)
    this.spots = new InstancedMesh(mergeGeometries(parts), vinyl('--chip-5-spot', 0.4), count)
    for (const p of parts) p.dispose()
    const palette = colors.map((c) => token(`--chip-${c}-base`))
    for (let i = 0; i < count; i++) {
      this.body.setColorAt(i, palette[(i * 7 + (i >> 2)) % palette.length] ?? new Color())
    }
    this.body.castShadow = shadow
    this.body.receiveShadow = true
    // They move all over the scene: the box of the start says nothing.
    this.body.frustumCulled = this.spots.frustumCulled = false
    scene.add(this.body, this.spots)
  }

  color(i: number, color: Color) {
    this.body.setColorAt(i, color)
  }

  set(i: number, x: number, y: number, z: number, turn?: Quaternion, scale = 1) {
    this.dummy.position.set(x, y, z)
    if (turn) this.dummy.quaternion.copy(turn)
    else this.dummy.quaternion.identity()
    this.dummy.scale.setScalar(scale)
    this.dummy.updateMatrix()
    this.body.setMatrixAt(i, this.dummy.matrix)
    this.spots.setMatrixAt(i, this.dummy.matrix)
  }

  hide(i: number) {
    this.body.setMatrixAt(i, HIDDEN)
    this.spots.setMatrixAt(i, HIDDEN)
  }

  commit() {
    this.body.instanceMatrix.needsUpdate = true
    this.spots.instanceMatrix.needsUpdate = true
  }
}

const HIDDEN = new Matrix4().makeScale(0, 0, 0)
const GRAVITY = 9

interface Throw {
  at: number
  from: Vector3
  speed: Vector3
}

interface Flight extends Throw {
  axis: Vector3
  spin: number
  rest: Quaternion
  restY: number
  land: number
}

/**
 * Chips thrown in the air that fall and pile up. Where each one is comes only
 * from the time, with no simulation to run.
 */
export class ChipBurst {
  private readonly flights: Flight[]
  private readonly chips: Chips
  private readonly q = new Quaternion()

  constructor(chips: Chips, seed: number, throwOf: (i: number, rnd: () => number) => Throw) {
    this.chips = chips
    const rnd = seeded(seed)
    const heap = new Map<string, number>()
    this.flights = Array.from({ length: chips.count }, (_, i) => {
      const t = throwOf(i, rnd)
      const flat = fallTime(t, 0)
      const cell = [t.from.x + t.speed.x * flat, t.from.z + t.speed.z * flat]
        .map((v) => Math.round(v / 0.42))
        .join()
      const below = heap.get(cell) ?? 0
      heap.set(cell, below + 1)
      const restY = CHIP.height * (0.5 + below * 0.8)
      const tilt = new Vector3(rnd() - 0.5, 0, rnd() - 0.5).normalize()
      return {
        ...t,
        axis: new Vector3(rnd() - 0.5, rnd() - 0.5, rnd() - 0.5).normalize(),
        spin: 5 + rnd() * 9,
        rest: new Quaternion().setFromAxisAngle(tilt, below ? rnd() * 0.45 : 0.03),
        restY,
        land: fallTime(t, restY),
      }
    })
  }

  update(t: number) {
    this.flights.forEach((f, i) => {
      const age = t - f.at
      if (age < 0) {
        this.chips.hide(i)
        return
      }
      const air = Math.min(age, f.land)
      let y = f.from.y + f.speed.y * air - (GRAVITY / 2) * air * air
      if (age > f.land) {
        // One short bounce.
        const up = 1.1
        const b = age - f.land
        y = f.restY + Math.max(0, up * b - (GRAVITY / 2) * b * b)
      }
      this.q.setFromAxisAngle(f.axis, f.spin * air)
      this.q.slerp(f.rest, clamp01((age - f.land * 0.8) / (f.land * 0.2 + 0.12)))
      const grow = clamp01(age / 0.12)
      this.chips.set(
        i,
        f.from.x + f.speed.x * air,
        Math.max(y, f.restY),
        f.from.z + f.speed.z * air,
        this.q,
        grow,
      )
    })
    this.chips.commit()
  }
}

function fallTime({ from, speed }: Throw, y: number): number {
  const v = speed.y
  return (v + Math.sqrt(Math.max(0, v * v + 2 * GRAVITY * (from.y - y)))) / GRAVITY
}

/** Small drops thrown again and again, for the water. */
export class Drops {
  private readonly points: InstancedMesh
  private readonly m = new Object3D()
  private readonly throws: Throw[]

  constructor(scene: Object3D, seed: number, count: number, throwOf: (rnd: () => number) => Throw) {
    const rnd = seeded(seed)
    this.throws = Array.from({ length: count }, () => throwOf(rnd))
    this.points = new InstancedMesh(
      new SphereGeometry(0.07, 8, 6),
      vinyl('--color-avatar-1', 0.1),
      count,
    )
    this.points.frustumCulled = false
    scene.add(this.points)
  }

  /** The drops live until they are back at the height floorY. */
  update(t: number, floorY: number) {
    this.throws.forEach((d, i) => {
      const age = t - d.at
      const y = d.from.y + d.speed.y * age - (GRAVITY / 2) * age * age
      const on = age > 0 && y > floorY
      this.m.position.set(d.from.x + d.speed.x * age, y, d.from.z + d.speed.z * age)
      this.m.scale.setScalar(on ? 0.6 + (i % 5) * 0.25 : 0)
      this.m.updateMatrix()
      this.points.setMatrixAt(i, this.m.matrix)
    })
    this.points.instanceMatrix.needsUpdate = true
  }
}

const CARD = { w: 1, h: 1.4, r: 0.09 }

function roundedCard(): Shape {
  const { w, h, r } = CARD
  const [x, y] = [-w / 2, -h / 2]
  const s = new Shape()
  s.moveTo(x + r, y)
  s.lineTo(x + w - r, y)
  s.absarc(x + w - r, y + r, r, -Math.PI / 2, 0, false)
  s.lineTo(x + w, y + h - r)
  s.absarc(x + w - r, y + h - r, r, 0, Math.PI / 2, false)
  s.lineTo(x + r, y + h)
  s.absarc(x + r, y + h - r, r, Math.PI / 2, Math.PI, false)
  s.lineTo(x, y + r)
  s.absarc(x + r, y + r, r, Math.PI, Math.PI * 1.5, false)
  return s
}

function cardTexture(draw: (ctx: CanvasRenderingContext2D, w: number, h: number) => void) {
  const canvas = document.createElement('canvas')
  canvas.width = 320
  canvas.height = 448
  const ctx = canvas.getContext('2d')
  if (!ctx) throw new Error('no canvas')
  draw(ctx, canvas.width, canvas.height)
  const texture = new CanvasTexture(canvas)
  texture.colorSpace = SRGBColorSpace
  texture.anisotropy = 4
  return texture
}

const css = (name: string) => `#${token(name).getHexString()}`

/** A card 1 wide and 1.4 tall, its face to +z. */
export function card3D(card: string): Group {
  const parsed = parseCard(card)
  const face = cardTexture((ctx, w, h) => {
    ctx.fillStyle = css('--color-white')
    ctx.fillRect(0, 0, w, h)
    if (!parsed) return
    const suit = SUITS[parsed.suit]
    ctx.fillStyle = css(suit.red ? '--card-red' : '--card-black')
    ctx.font = '800 190px "Sofia Sans Extra Condensed", sans-serif'
    ctx.fillText(parsed.rank, 26, 164)
    const pip = new Path2D(suit.path)
    ctx.translate(w - 226, h - 226)
    ctx.scale(8.4, 8.4)
    ctx.fill(pip)
  })
  const back = cardTexture((ctx, w, h) => {
    ctx.fillStyle = css('--card-back')
    ctx.fillRect(0, 0, w, h)
    ctx.strokeStyle = css('--card-back-pattern')
    ctx.lineWidth = 5
    ctx.globalAlpha = 0.6
    for (let y = 20; y < h + 40; y += 36) {
      ctx.beginPath()
      for (let x = 0; x <= w; x += 8) ctx.lineTo(x, y + Math.sin(x / 13) * 9)
      ctx.stroke()
    }
    ctx.globalAlpha = 1
    ctx.strokeStyle = css('--card-back-line')
    ctx.lineWidth = 8
    ctx.strokeRect(18, 18, w - 36, h - 36)
  })
  const g = new Group()
  const shape = roundedCard()
  const flat = new ShapeGeometry(shape, 6)
  const pos = flat.getAttribute('position')
  const uv: number[] = []
  for (let i = 0; i < pos.count; i++) {
    uv.push(pos.getX(i) / CARD.w + 0.5, pos.getY(i) / CARD.h + 0.5)
  }
  flat.setAttribute('uv', new Float32BufferAttribute(uv, 2))
  const front = mesh(flat, new MeshStandardMaterial({ map: face, roughness: 0.45 }))
  front.position.z = 0.021
  const rear = mesh(flat, new MeshStandardMaterial({ map: back, roughness: 0.45 }))
  rear.rotation.y = Math.PI
  rear.position.z = -0.021
  const edge = mesh(
    new ExtrudeGeometry(shape, { depth: 0.04, bevelEnabled: false, curveSegments: 6 }),
    vinyl('--color-white', 0.5),
  )
  edge.position.z = -0.02
  g.add(front, rear, edge)
  return g
}

/** Paints each vertex of a geometry by its position. */
export function paint(geometry: BufferGeometry, colorAt: (p: Vector3) => Color): BufferGeometry {
  const pos = geometry.getAttribute('position')
  const p = new Vector3()
  const colors: number[] = []
  for (let i = 0; i < pos.count; i++) {
    colors.push(...colorAt(p.fromBufferAttribute(pos, i)).toArray())
  }
  geometry.setAttribute('color', new Float32BufferAttribute(colors, 3))
  return geometry
}

/** Vinyl that shows the colors of paint(). */
export const painted = (roughness = 0.34) =>
  new MeshStandardMaterial({ vertexColors: true, roughness, side: DoubleSide })
