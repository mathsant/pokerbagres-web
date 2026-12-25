import {
  DirectionalLight,
  HemisphereLight,
  Mesh,
  NeutralToneMapping,
  type Object3D,
  PCFShadowMap,
  PerspectiveCamera,
  PMREMGenerator,
  Texture,
  WebGLRenderer,
} from 'three'
import { RoomEnvironment } from 'three/addons/environments/RoomEnvironment.js'
import type { Award, AwardKind } from '../../../generated/messages'
import { type AwardScene, token } from './kit'
import { TIMING } from './order'
import { allInKing } from './scenes/allInKing'
import { atm } from './scenes/atm'
import { badBeat } from './scenes/badBeat'
import { biggestPot } from './scenes/biggestPot'
import { catfish } from './scenes/catfish'
import { shark } from './scenes/shark'
import { CUES } from './showSounds'

export interface StageEvents {
  /** The climax, by the clock or by reveal(). */
  onReveal: () => void
  /** The time of the award is over. */
  onEnd: () => void
  /** The 3D stopped. */
  onError: () => void
}

export interface Stage {
  /** Starts the scene of awards[index]. */
  play: (index: number) => void
  /** Jumps to the climax. */
  reveal: () => void
  dispose: () => void
}

const SCENES: Record<AwardKind, (award: Award) => AwardScene> = {
  atm,
  all_in_king: allInKing,
  biggest_pot: biggestPot,
  bad_beat: badBeat,
  shark,
  catfish,
}

const FOV = 32
// Kept free for the controls on top and the texts at the bottom.
const TOP = 0.1
const BOTTOM = 0.32
const CAPTION = 165 // px that the texts need on a short screen
// Above this, in ms, the picture gets less sharp to keep the movement (RF-020).
const SLOW_FRAME = 26

/** Builds every scene inside host and resolves when they are ready to draw. */
export async function createStage(
  host: HTMLElement,
  awards: Award[],
  events: StageEvents,
): Promise<Stage> {
  const renderer = new WebGLRenderer({ antialias: true, alpha: true })
  renderer.shadowMap.enabled = true
  renderer.shadowMap.type = PCFShadowMap
  renderer.toneMapping = NeutralToneMapping
  renderer.localClippingEnabled = true // see cutBelow in kit.ts
  const canvas = renderer.domElement
  const camera = new PerspectiveCamera(FOV, 1, 0.1, 80)
  const maxRatio = Math.min(window.devicePixelRatio || 1, 2)
  let ratio = maxRatio
  let scenes: AwardScene[] = []
  let current: { scene: AwardScene; kind: AwardKind; revealed: boolean; ended: boolean } | null =
    null
  let t = 0
  let frame = 0
  let last = 0
  let disposed = false
  let bottom = BOTTOM

  const pmrem = new PMREMGenerator(renderer)
  const room = new RoomEnvironment()
  const environment = pmrem.fromScene(room, 0.04)
  room.dispose()
  pmrem.dispose()

  function dispose() {
    if (disposed) return
    disposed = true
    cancelAnimationFrame(frame)
    resizing.disconnect()
    canvas.removeEventListener('webglcontextlost', onLost)
    for (const s of scenes) {
      s.timeline.kill()
      free(s.scene)
    }
    environment.dispose()
    renderer.dispose()
    renderer.forceContextLoss()
    canvas.remove()
  }

  function onLost(e: Event) {
    e.preventDefault()
    dispose()
    events.onError()
  }

  function resize() {
    const { clientWidth: w, clientHeight: h } = host
    if (!w || !h) return
    renderer.setPixelRatio(ratio)
    renderer.setSize(w, h)
    camera.aspect = w / h
    bottom = Math.min(0.5, Math.max(BOTTOM, CAPTION / h))
    // The scene goes in the middle of what the texts leave free.
    camera.setViewOffset(w, h, 0, ((bottom - TOP) / 2) * h, w, h)
    camera.updateProjectionMatrix()
    draw()
  }

  function draw() {
    if (!current) return
    const { target, width, height, azimuth, elevation } = current.scene.view
    const half = Math.tan((FOV * Math.PI) / 360)
    const distance = Math.max(
      height / (2 * half * (1 - TOP - bottom)),
      width / (2 * half * camera.aspect),
    )
    camera.position
      .set(
        Math.sin(azimuth) * Math.cos(elevation),
        Math.sin(elevation),
        Math.cos(azimuth) * Math.cos(elevation),
      )
      .multiplyScalar(distance)
      .add(target)
    camera.lookAt(target)
    renderer.render(current.scene.scene, camera)
  }

  function advance(to: number, sounds = true) {
    if (!current) return
    const from = t
    t = to
    current.scene.timeline.time(t, true)
    current.scene.update?.(t)
    if (sounds) {
      for (const cue of CUES[current.kind]) if (cue.at > from && cue.at <= t) cue.play()
    }
    const { revealAt, duration } = TIMING[current.kind]
    if (!current.revealed && t >= revealAt) {
      current.revealed = true
      events.onReveal()
    }
    if (!current.ended && t >= duration) {
      current.ended = true
      events.onEnd()
    }
  }

  let slow = 0
  function tick(now: number) {
    frame = requestAnimationFrame(tick)
    const ms = now - last
    last = now
    // A hidden tab draws no frame: the show goes on from where it was.
    advance(t + Math.min(ms, 100) / 1000)
    if (disposed) return
    draw()
    slow = ms > SLOW_FRAME ? slow + 1 : Math.max(0, slow - 1)
    if (slow > 12 && ratio > 0.75) {
      slow = 0
      ratio = Math.max(0.75, ratio * 0.8)
      resize()
    }
  }

  const resizing = new ResizeObserver(resize)
  canvas.addEventListener('webglcontextlost', onLost)
  try {
    // The faces of the cards are drawn with the font of the site.
    await document.fonts
      .load('800 100px "Sofia Sans Extra Condensed"', 'AKQJ')
      .catch(() => undefined)
    scenes = awards.map((award) => {
      const s = SCENES[award.kind](award)
      s.scene.environment = environment.texture
      s.scene.environmentIntensity = 0.55
      light(s)
      s.timeline.time(0, true)
      s.update?.(0)
      return s
    })
    await Promise.all(scenes.map((s) => renderer.compileAsync(s.scene, camera)))
  } catch (err) {
    dispose()
    throw err
  }
  host.append(canvas)
  resizing.observe(host)

  return {
    play(index) {
      const scene = scenes[index]
      const award = awards[index]
      if (disposed || !scene || !award) return
      cancelAnimationFrame(frame)
      current = { scene, kind: award.kind, revealed: false, ended: false }
      t = 0
      slow = 0
      last = performance.now()
      advance(0, false)
      resize()
      frame = requestAnimationFrame(tick)
    },
    reveal() {
      if (disposed || !current || current.revealed) return
      const { revealAt } = TIMING[current.kind]
      // What comes before is skipped, so only the sound of the climax is left.
      t = Math.max(t, revealAt - 0.02)
      advance(revealAt)
    },
    dispose,
  }
}

function light({ scene, view }: AwardScene) {
  scene.add(new HemisphereLight(token('--color-white'), token('--color-felt'), 1.1))
  const key = new DirectionalLight(token('--color-message'), 2.6)
  key.position.set(4, 9, 6).add(view.target)
  key.target.position.copy(view.target)
  key.castShadow = true
  key.shadow.mapSize.set(1024, 1024)
  key.shadow.camera.left = key.shadow.camera.bottom = -6
  key.shadow.camera.right = key.shadow.camera.top = 6
  key.shadow.camera.far = 26
  key.shadow.normalBias = 0.03
  const rim = new DirectionalLight(token('--color-avatar-1'), 1.8)
  rim.position.set(-5, 4, -6).add(view.target)
  rim.target.position.copy(view.target)
  scene.add(key, key.target, rim, rim.target)
}

function free(scene: Object3D) {
  scene.traverse((o) => {
    if (!(o instanceof Mesh)) return
    const { geometry, material } = o as Mesh
    geometry.dispose()
    for (const m of Array.isArray(material) ? material : [material]) {
      for (const v of Object.values(m)) if (v instanceof Texture) v.dispose()
      m.dispose()
    }
    if ('isInstancedMesh' in o) (o as unknown as { dispose: () => void }).dispose()
  })
}
