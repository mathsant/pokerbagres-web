/**
 * Geometry of the table, in px of the composition, from
 * design/screens/table.md ("Perspectiva" and "Lugares") and the prototype.
 * Screen position 0 is always the player; the others go clockwise.
 */
export type Mode = 'desk' | 'mob'

type Pt = readonly [number, number]

export interface Geometry {
  w: number
  h: number
  perspective: number
  tilt: number
  cx: number
  cy: number
  tw: number
  th: number
  radius: number
  rail: number
  line: number
  edges: readonly number[]
  chairs: readonly (readonly [number, number, number, number, number])[]
  /** Center and scale of the plates of positions 1-5 (index 0 unused). */
  plates: readonly (readonly [number, number, number])[]
  cards: readonly Pt[]
  bets: readonly Pt[]
  /** Name of a revealed hand of positions 1-5: middle, edge, width, side. */
  revealed: readonly ({ x: number; y: number; width: number; below?: boolean } | null)[]
  /** Dealer button, from the center of the plane. */
  dealer: readonly Pt[]
  /** Middle of the base of the pot; the total goes to its right. */
  pot: Pt
  potWidth: number
  message: readonly [number, number, number]
  /** Middle of the top of the clock on the wall. */
  wallClock: Pt
  boardCard: number
  boardGap: number
  boardTop: number
  otherCard: number
  myCard: number
  myCardGap: number
  dealerSize: number
  betStack: number
  /** Pile that a winner gets. */
  potStack: number
  flat: number
}

export const DESK: Geometry = {
  w: 1440,
  h: 846,
  perspective: 1100,
  tilt: 50,
  cx: 720,
  cy: 400,
  tw: 1120,
  th: 760,
  radius: 380,
  rail: 46,
  line: 122,
  edges: [-34, -28, -22, -16, -10, -5],
  chairs: [
    [650, 88, 140, 150, 0],
    [236, 112, 150, 180, -12],
    [1054, 112, 150, 180, 12],
    [26, 316, 172, 230, -8],
    [1242, 316, 172, 230, 8],
  ],
  plates: [
    [720, 763, 1],
    [122, 470, 1],
    [318, 230, 0.92],
    [720, 194, 0.9],
    [1122, 230, 0.92],
    [1318, 470, 1],
  ],
  cards: [
    [720, 637],
    [290, 500],
    [384, 294],
    [720, 254],
    [1056, 294],
    [1150, 500],
  ],
  bets: [
    [866, 585],
    [384, 562],
    [470, 330],
    [814, 252],
    [890, 330],
    [988, 562],
  ],
  revealed: [
    null,
    { x: 122, y: 430, width: 220 },
    { x: 318, y: 192, width: 240 },
    { x: 720, y: 156, width: 300 },
    { x: 1122, y: 192, width: 240 },
    { x: 1318, y: 430, width: 220 },
  ],
  dealer: [
    [-150, 235],
    [-440, 20],
    [-440, -95],
    [-130, -262],
    [440, -95],
    [440, 20],
  ],
  pot: [660, 361],
  potWidth: 104,
  message: [720, 494, 620],
  wallClock: [505, 62],
  boardCard: 112,
  boardGap: 14,
  boardTop: 322,
  otherCard: 50,
  myCard: 106,
  myCardGap: 104,
  dealerSize: 46,
  betStack: 54,
  potStack: 58,
  flat: 0.64,
}

export const MOB: Geometry = {
  w: 390,
  h: 616,
  perspective: 900,
  tilt: 42,
  cx: 195,
  cy: 330,
  tw: 360,
  th: 600,
  radius: 160,
  rail: 18,
  line: 0,
  edges: [-18, -14, -10, -5],
  chairs: [
    [153, 72, 84, 104, 0],
    [4, 128, 84, 104, -12],
    [302, 128, 84, 104, 12],
    [-26, 316, 84, 104, -8],
    [332, 316, 84, 104, 8],
  ],
  plates: [
    [195, 0, 1],
    [56, 416, 1],
    [56, 224, 1],
    [195, 146, 1],
    [334, 224, 1],
    [334, 416, 1],
  ],
  cards: [
    [195, 547],
    [56, 382],
    [56, 190],
    [195, 112],
    [334, 190],
    [334, 382],
  ],
  bets: [
    [176, 474],
    [10, 476],
    [10, 288],
    [152, 218],
    [306, 288],
    [306, 476],
  ],
  revealed: [
    null,
    { x: 56, y: 444, width: 106, below: true },
    { x: 56, y: 150, width: 106 },
    { x: 195, y: 72, width: 200 },
    { x: 334, y: 150, width: 106 },
    { x: 334, y: 444, width: 106, below: true },
  ],
  dealer: [
    [-62, 158],
    [-92, 62],
    [-78, -160],
    [-95, -215],
    [78, -160],
    [92, 62],
  ],
  pot: [146, 298],
  potWidth: 72,
  message: [195, 366, 184],
  wallClock: [52, 58],
  boardCard: 56,
  boardGap: 6,
  boardTop: 262,
  otherCard: 35,
  myCard: 94,
  myCardGap: 95,
  dealerSize: 28,
  betStack: 36,
  potStack: 44,
  flat: 1,
}

/** Height of the pot, for a width of 1. */
export const POT_RATIO = 74 / 120

/** Middle of the mouth of the pot, where the chips go in and come out. */
export function potMouth(g: Geometry): Pt {
  return [g.pot[0], g.pot[1] - (g.potWidth * 47) / 120]
}

export function geometry(mode: Mode): Geometry {
  return mode === 'desk' ? DESK : MOB
}

// Screen positions used for each table size, so smaller tables spread out.
const POSITIONS: Record<number, readonly number[]> = {
  2: [0, 3],
  3: [0, 2, 4],
  4: [0, 1, 3, 5],
  5: [0, 1, 2, 4, 5],
  6: [0, 1, 2, 3, 4, 5],
}

/**
 * Screen position (0-5) of a table seat, turned so the player's own seat is
 * at the bottom. mySeat is -1 when not seated.
 */
export function screenPosition(seat: number, mySeat: number, seatCount: number): number {
  const offset = (seat - Math.max(mySeat, 0) + seatCount) % seatCount
  return POSITIONS[seatCount]?.[offset] ?? offset
}

/** Point of the plane, from its center, on the screen composition ("proj()"). */
export function project(g: Geometry, [x, y]: Pt): Pt {
  const a = (g.tilt * Math.PI) / 180
  const s = g.perspective / (g.perspective - y * Math.sin(a))
  return [g.cx + x * s, g.cy + y * Math.cos(a) * s]
}

/** Composition to use and its scale for a viewport (prototype "layout()"). */
export function fit(width: number, height: number): { mode: Mode; scale: number; top: number } {
  if (width < 860 && height > width * 0.8) {
    const room = height - 60 - 200
    const scale = Math.min(width / MOB.w, room / 546)
    return { mode: 'mob', scale, top: Math.max(0, (room - 546 * scale) / 2) - 40 * scale }
  }
  const scale = Math.min(width / DESK.w, (height - 64) / DESK.h)
  return { mode: 'desk', scale, top: 0 }
}
