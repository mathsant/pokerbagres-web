import { gsap } from 'gsap'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { DESK } from '../layout'
import type { Motion } from '../scene'
import { playMotions } from './playMotions'

const ALL: Motion[] = [
  { kind: 'bet', seat: 1 },
  { kind: 'deal', seat: 0, card: 0, delay: 110 },
  { kind: 'board', card: 0, first: 0, count: 3 },
  { kind: 'pay', seat: 1 },
  { kind: 'flipMine' },
]

let root: HTMLElement
const styles = () => [...root.querySelectorAll('div')].map((el) => el.style.transform)
const play = (motions: Motion[]) =>
  playMotions(motions, { root, g: DESK, position: (s) => s, mySeat: 0, dealer: 0 })

beforeEach(() => {
  root = document.createElement('section')
  root.innerHTML = `
    <div data-motion="bet-1"></div>
    <div data-motion="hand-0"><div data-motion="card-0-0"><div data-flip></div></div></div>
    <div data-motion="board-0"></div>
    <div data-motion="pay-1"></div>`
})

afterEach(() => {
  vi.unstubAllGlobals()
})

describe('playMotions', () => {
  it('starts away from the final place and leaves nothing behind when cut', () => {
    const stop = play(ALL)
    // Everything but the wrapper of the own hand, which only holds the cards.
    expect(styles().filter((t) => t === '')).toHaveLength(1)
    stop()
    expect(styles().every((t) => t === '')).toBe(true)
    expect([...root.querySelectorAll('div')].every((el) => el.style.opacity === '')).toBe(true)
  })

  it('animates only transform and opacity', () => {
    play(ALL)()
    const props = new Set<string>()
    play(ALL)
    for (const el of root.querySelectorAll('div')) for (const p of el.style) props.add(p)
    for (const p of ['transform', 'opacity', 'translate', 'rotate', 'scale']) props.delete(p)
    expect([...props]).toEqual([])
    gsap.globalTimeline.clear()
  })

  it('moves nothing with "reduzir movimento"', () => {
    vi.stubGlobal('matchMedia', () => ({ matches: true }))
    play(ALL)
    expect(styles().every((t) => t === '')).toBe(true)
  })
})
