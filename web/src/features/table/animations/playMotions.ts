import { gsap } from 'gsap'
import { CustomEase } from 'gsap/CustomEase'
import { potMouth, project, type Geometry } from '../layout'
import { TIMES, type Motion } from '../scene'

gsap.registerPlugin(CustomEase)
// The curves of tokens.css (--ease-out-snap, --ease-flip, --ease-pot).
CustomEase.create('snap', '0.2,0.8,0.2,1')
CustomEase.create('flip', '0.3,0.7,0.2,1')
CustomEase.create('pot', '0.5,0,0.2,1')

export interface MotionContext {
  root: HTMLElement
  g: Geometry
  /** Screen position (0-5) of a seat; 0 is the player's own place. */
  position: (seat: number) => number
  mySeat: number
  /** Screen position of the dealer, where the cards come from. */
  dealer: number
}

const sec = (ms: number) => ms / 1000

/** Whether the person asked the system for less movement (RF-017). */
export function prefersReducedMotion(): boolean {
  return (
    typeof window.matchMedia === 'function' &&
    window.matchMedia('(prefers-reduced-motion: reduce)').matches
  )
}

/**
 * Animates what the frame drew, only transform and opacity. The elements are
 * wrappers marked with data-motion that have no transform of their own, so
 * the returned cleanup leaves them exactly as React drew them.
 */
export function playMotions(motions: Motion[], ctx: MotionContext): () => void {
  if (motions.length === 0 || prefersReducedMotion()) return () => undefined
  const targets: Element[] = []
  const find = (selector: string) => {
    const found = [...ctx.root.querySelectorAll(selector)]
    targets.push(...found)
    return found
  }
  for (const m of motions) play(m, ctx, find)
  return () => {
    gsap.killTweensOf(targets)
    gsap.set(targets, { clearProps: 'transform,opacity' })
  }
}

function play(m: Motion, ctx: MotionContext, find: (selector: string) => Element[]) {
  const { g } = ctx
  const flip = (selector: string, delay = 0) => {
    gsap.fromTo(
      find(`${selector} [data-flip]`),
      { rotateY: 180, transformPerspective: 900 },
      { rotateY: 0, duration: sec(TIMES.flip), delay: sec(delay), ease: 'flip' },
    )
  }
  switch (m.kind) {
    case 'bet': {
      const at = ctx.position(m.seat)
      const [x, y] = g.bets[at] ?? [0, 0]
      const [fx, fy] = g.cards[at] ?? [0, 0]
      gsap.fromTo(
        find(`[data-motion="bet-${m.seat}"]`),
        { x: fx - x - 20, y: fy - y, scale: 0.7, opacity: 0 },
        { x: 0, y: 0, scale: 1, opacity: 1, duration: sec(TIMES.bet), ease: 'snap' },
      )
      break
    }
    case 'sweep': {
      const [x, y] = g.bets[ctx.position(m.seat)] ?? [0, 0]
      const [px, py] = potMouth(g)
      gsap.to(find(`[data-motion="bet-${m.seat}"]`), {
        x: px - g.betStack / 2 - x,
        y: py - y,
        scale: 0.85,
        opacity: 0.3,
        duration: sec(TIMES.sweep),
        ease: 'power1.in',
      })
      break
    }
    case 'deal': {
      const [x, y] = g.cards[ctx.position(m.seat)] ?? [0, 0]
      const [dx, dy] = project(g, g.dealer[ctx.dealer] ?? [0, 0])
      // The cards of the others are drawn flat, which shortens the way down.
      const flat = m.seat === ctx.mySeat ? 1 : g.flat
      const start = { x: dx - x, y: (dy - y) / flat, rotation: -200, scale: 0.45, opacity: 0 }
      const card = find(`[data-motion="card-${m.seat}-${m.card}"]`)
      gsap.set(card, start)
      gsap.to(card, {
        keyframes: {
          '0%': start,
          '55%': {
            x: (dx - x) * 0.35,
            y: ((dy - y) * 0.35 - 34) / flat,
            rotation: -50,
            scale: 0.85,
            opacity: 1,
          },
          '100%': { x: 0, y: 0, rotation: 0, scale: 1, opacity: 1 },
          easeEach: 'none',
        },
        duration: sec(TIMES.deal),
        delay: sec(m.delay),
        ease: 'snap',
      })
      break
    }
    case 'board': {
      const span = g.boardCard + g.boardGap
      const start = { x: (2 - m.card) * span, y: -g.th * 0.33, rotation: 24, opacity: 0 }
      const card = find(`[data-motion="board-${m.card}"]`)
      gsap.set(card, start)
      gsap.to(card, {
        keyframes: {
          '0%': start,
          '60%': { x: (m.first - m.card) * span, y: 0, rotation: 0, opacity: 1 },
          '100%': { x: 0, y: 0, rotation: 0, opacity: 1 },
          easeEach: 'none',
        },
        duration: sec(TIMES.boardArrive),
        ease: 'snap',
      })
      break
    }
    case 'fold': {
      const [x, y] = g.cards[ctx.position(m.seat)] ?? [0, 0]
      gsap.to(find(`[data-motion="hand-${m.seat}"]`), {
        x: (g.cx - x) * 0.7,
        y: (g.cy - 40 - y) * 0.7,
        rotation: 30,
        scaleX: 0.4,
        scaleY: 0.28,
        opacity: 0,
        duration: sec(TIMES.fold),
        ease: 'power1.in',
      })
      break
    }
    case 'pay': {
      const [x, y] = payoutPlace(g, ctx.position(m.seat), m.seat === ctx.mySeat)
      const [px, py] = potMouth(g)
      gsap.fromTo(
        find(`[data-motion="pay-${m.seat}"]`),
        { x: px - g.potStack / 2 - x, y: py - y },
        { x: 0, y: 0, duration: sec(TIMES.pay), ease: 'pot' },
      )
      break
    }
    case 'flipMine':
      flip(`[data-motion="hand-${ctx.mySeat}"]`)
      break
    case 'reveal':
      flip(`[data-motion="hand-${m.seat}"]`)
      break
    case 'flipBoard':
      flip(`[data-motion="board-${m.card}"]`, m.delay)
      break
  }
}

/** Where the pile of a winner stops: bottom left corner, in px. */
export function payoutPlace(g: Geometry, position: number, mine: boolean): [number, number] {
  const cards = g.cards[0] ?? [0, 0]
  const [x, y] = mine
    ? [cards[0] + g.myCard * 1.25, cards[1] + g.myCard * 0.6]
    : (g.plates[position] ?? [0, 0])
  return [x - g.potStack / 2, y + 24]
}
