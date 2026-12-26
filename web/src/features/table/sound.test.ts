import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

/** Counts what would sound; every node connects to the next. */
class FakeAudioContext {
  static made = 0
  static started = 0
  static gains: { gain: { value: number } }[] = []
  sampleRate = 1000
  currentTime = 0
  destination = {}
  constructor() {
    FakeAudioContext.made++
  }
  private node = () => ({
    frequency: { value: 0 },
    Q: { value: 0 },
    gain: {
      value: 1,
      setValueAtTime: () => undefined,
      exponentialRampToValueAtTime: () => undefined,
    },
    connect: (next: unknown) => next,
    start: () => FakeAudioContext.started++,
    stop: () => undefined,
  })
  createGain = () => {
    const n = this.node()
    FakeAudioContext.gains.push(n)
    return n
  }
  createOscillator = this.node
  createBufferSource = this.node
  createBiquadFilter = this.node
  createBuffer = (_: number, n: number) => ({ getChannelData: () => new Float32Array(n) })
  resume = () => Promise.resolve()
}

let hidden = false

async function load() {
  vi.resetModules()
  return import('./sound')
}

beforeEach(() => {
  hidden = false
  FakeAudioContext.made = FakeAudioContext.started = 0
  FakeAudioContext.gains = []
  vi.stubGlobal('AudioContext', FakeAudioContext)
  vi.spyOn(document, 'hidden', 'get').mockImplementation(() => hidden)
})

afterEach(() => {
  vi.restoreAllMocks()
  vi.unstubAllGlobals()
  window.localStorage.clear()
})

describe('sound', () => {
  it('stays silent, with no error, until the first touch', async () => {
    const s = await load()
    const stop = s.unlockSoundOnTouch()
    s.playSound('card')
    expect(FakeAudioContext.made).toBe(0)
    window.dispatchEvent(new Event('pointerdown'))
    for (const k of ['card', 'chip', 'check', 'turn', 'win'] as const) {
      const before = FakeAudioContext.started
      s.playSound(k)
      expect(FakeAudioContext.started, k).toBeGreaterThan(before)
    }
    window.dispatchEvent(new Event('pointerdown'))
    expect(FakeAudioContext.made).toBe(1)
    stop()
  })

  it('mute silences at once and stays for the next visit', async () => {
    const s = await load()
    s.unlockSoundOnTouch()
    window.dispatchEvent(new Event('pointerdown'))
    expect(s.useSoundStore.getState().muted).toBe(false)
    s.useSoundStore.getState().toggle()
    expect(FakeAudioContext.gains[0]?.gain.value).toBe(0)
    s.playSound('turn')
    expect(FakeAudioContext.started).toBe(0)

    const again = await load()
    expect(again.useSoundStore.getState().muted).toBe(true)
    again.useSoundStore.getState().toggle()
    expect((await load()).useSoundStore.getState().muted).toBe(false)
  })

  it('keeps the volume, which is the gain of every sound', async () => {
    const s = await load()
    expect(s.useSoundStore.getState().volume).toBe(100)
    s.unlockSoundOnTouch()
    window.dispatchEvent(new Event('pointerdown'))
    const gain = () => FakeAudioContext.gains[0]?.gain.value
    expect(gain()).toBe(1)
    s.useSoundStore.getState().setVolume(50)
    expect(gain()).toBe(0.25)
    s.useSoundStore.getState().setVolume(0)
    expect(gain()).toBe(0)
    expect((await load()).useSoundStore.getState()).toMatchObject({ volume: 50, muted: true })
  })

  it('respects who was mute before there was a volume, and ignores a bad one', async () => {
    window.localStorage.setItem('pokerbagres.sound', 'muted')
    expect((await load()).useSoundStore.getState()).toMatchObject({ volume: 100, muted: true })
    for (const bad of ['', '0', '101', 'x', '1.5']) {
      window.localStorage.setItem('pokerbagres.volume', bad)
      expect((await load()).useSoundStore.getState().volume, bad).toBe(100)
    }
  })

  it('with the page hidden, only the turn sounds', async () => {
    const s = await load()
    s.unlockSoundOnTouch()
    window.dispatchEvent(new Event('pointerdown'))
    hidden = true
    for (const k of ['card', 'chip', 'check', 'win'] as const) s.playSound(k)
    expect(FakeAudioContext.started).toBe(0)
    s.playSound('turn')
    expect(FakeAudioContext.started).toBeGreaterThan(0)
  })

  it('works without audio support', async () => {
    vi.stubGlobal('AudioContext', undefined)
    const s = await load()
    s.unlockSoundOnTouch()
    window.dispatchEvent(new Event('pointerdown'))
    expect(() => {
      s.playSound('win')
    }).not.toThrow()
  })
})
