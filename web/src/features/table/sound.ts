import { create } from 'zustand'
import { readStored, writeStored } from '../../shared/storage'
import type { SoundKind } from './scene'

const KEY = 'pokerbagres.sound'
const VOLUME_KEY = 'pokerbagres.volume'

let ac: AudioContext | null = null
let out: GainNode | null = null

interface SoundStore {
  /** 1 to 100: what is heard now, or what comes back after the mute. */
  volume: number
  muted: boolean
  toggle: () => void
  /** 0 mutes, and `before` is the volume that comes back then. */
  setVolume: (volume: number, before?: number) => void
}

function storedVolume(): number {
  const v = Number(readStored(VOLUME_KEY))
  return Number.isInteger(v) && v >= 1 && v <= 100 ? v : 100
}

/** The volume of every sound; the choice stays in the browser (spec 019, RF-005). */
export const useSoundStore = create<SoundStore>()((set, get) => {
  const change = (volume: number, muted: boolean) => {
    writeStored(KEY, muted ? 'muted' : 'on')
    writeStored(VOLUME_KEY, String(volume))
    set({ volume, muted })
    if (out) out.gain.value = gainNow() // also changes what is playing
  }
  return {
    volume: storedVolume(),
    muted: readStored(KEY) === 'muted',
    toggle: () => {
      change(get().volume, !get().muted)
    },
    setVolume: (volume, before = get().volume) => {
      change(volume > 0 ? volume : before, volume === 0)
    },
  }
})

/** The ear does not hear gain in a straight line; its square sounds like one. */
function gainNow(): number {
  const { volume, muted } = useSoundStore.getState()
  return muted ? 0 : (volume / 100) ** 2
}

/**
 * Browsers block sound until the person touches the page, so the audio is
 * only created then (RF-021). Returns the cleanup.
 */
export function unlockSoundOnTouch(): () => void {
  const unlock = () => {
    if (ac?.state === 'running') return
    if (typeof AudioContext === 'undefined') return
    try {
      ac ??= new AudioContext()
      if (!out) {
        out = ac.createGain()
        out.gain.value = gainNow()
        out.connect(ac.destination)
      }
      void ac.resume()
    } catch {
      ac = out = null // no sound on this device; the table goes on
    }
  }
  // Phones may stop the audio when the page is left, so every touch checks it.
  window.addEventListener('pointerdown', unlock)
  window.addEventListener('keydown', unlock)
  return () => {
    window.removeEventListener('pointerdown', unlock)
    window.removeEventListener('keydown', unlock)
  }
}

/** Plays a sound now. With the page hidden, only the player's turn (RF-022). */
export function playSound(kind: SoundKind) {
  if (!ac || !out || useSoundStore.getState().muted) return
  if (document.hidden && kind !== 'turn') return
  SOUNDS[kind](ac, out)
}

type Play = (ac: AudioContext, to: AudioNode) => void

/** Plays sounds made elsewhere (the show of the recap), under the same volume. */
export function withAudio(play: Play) {
  if (ac && out && !useSoundStore.getState().muted && !document.hidden) play(ac, out)
}

// The sounds of docs/brief/reference/prototype.html ("som").
const SOUNDS: Record<SoundKind, Play> = {
  card: (ac, to) => {
    noise(ac, to, 0, 0.09, 2600, 0.8, 0.35)
  },
  chip: (ac, to) => {
    for (const t of [0, 0.05, 0.09]) {
      noise(ac, to, t, 0.03, 5200, 5, 0.5)
      tone(ac, to, t, 3100 + Math.random() * 700, 0.05, 0.025)
    }
  },
  check: (ac, to) => {
    noise(ac, to, 0, 0.05, 240, 2, 0.9)
    noise(ac, to, 0.12, 0.05, 240, 2, 0.7)
  },
  turn: (ac, to) => {
    tone(ac, to, 0, 660, 0.16, 0.05)
    tone(ac, to, 0.1, 880, 0.2, 0.05)
  },
  win: (ac, to) => {
    ;[523, 659, 784].forEach((f, i) => {
      tone(ac, to, i * 0.09, f, 0.35, 0.05)
    })
  },
}

export function noise(
  ac: AudioContext,
  to: AudioNode,
  at: number,
  length: number,
  frequency: number,
  q: number,
  volume: number,
) {
  const n = Math.ceil(ac.sampleRate * length)
  const buffer = ac.createBuffer(1, n, ac.sampleRate)
  const data = buffer.getChannelData(0)
  for (let i = 0; i < n; i++) data[i] = (Math.random() * 2 - 1) * Math.pow(1 - i / n, 3)
  const source = ac.createBufferSource()
  const filter = ac.createBiquadFilter()
  const gain = ac.createGain()
  source.buffer = buffer
  filter.type = 'bandpass'
  filter.frequency.value = frequency
  filter.Q.value = q
  gain.gain.value = volume
  source.connect(filter).connect(gain).connect(to)
  source.start(ac.currentTime + at)
}

export function tone(
  ac: AudioContext,
  to: AudioNode,
  at: number,
  frequency: number,
  length: number,
  volume: number,
) {
  const osc = ac.createOscillator()
  const gain = ac.createGain()
  const t = ac.currentTime + at
  osc.frequency.value = frequency
  gain.gain.setValueAtTime(volume, t)
  gain.gain.exponentialRampToValueAtTime(0.0001, t + length)
  osc.connect(gain).connect(to)
  osc.start(t)
  osc.stop(t + length)
}
