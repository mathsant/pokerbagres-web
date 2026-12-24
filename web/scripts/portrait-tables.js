// Draws the phone version of each table from its desktop art: the same rail,
// felt and ornaments around a plane that stands up. The design only has the
// desktop ones (specs/012-table-themes/research.md, R4).
//
//   node web/scripts/portrait-tables.js
import { readdirSync, readFileSync, writeFileSync } from 'node:fs'
import { join } from 'node:path'

const ART = join(import.meta.dirname, '../src/features/table/themes/art')
const FROM = { w: 1120, h: 760, r: 380 }
// The plane of the phone (360x600, radius 160) with the art 2.5 times larger.
const TO = { w: 900, h: 1500, r: 400 }

/** The plane with every side moved in by `d`. */
const inset = (p, d) => ({ w: p.w - 2 * d, h: p.h - 2 * d, r: p.r - d, d })

/** Straight and round parts, clockwise from the left end of the top side. */
function parts({ w, h, r }) {
  const [sx, sy, arc] = [w - 2 * r, h - 2 * r, (Math.PI * r) / 2]
  return [sx, arc, sy, arc, sx, arc, sy, arc]
}

const length = (box) => parts(box).reduce((sum, n) => sum + n, 0)

/** Point at `s` along the outline of the box, and the way the side runs, in degrees. */
function at(box, s) {
  const { w, h, r, d } = box
  const all = parts(box)
  let left = ((s % length(box)) + length(box)) % length(box)
  let i = 0
  while (i < 7 && left > all[i]) left -= all[i++]
  const side = i >> 1
  // Where each side starts, and the center of the corner that follows it.
  const starts = [
    [r, 0],
    [w, r],
    [w - r, h],
    [0, h - r],
  ]
  const centers = [
    [w - r, r],
    [w - r, h - r],
    [r, h - r],
    [r, r],
  ]
  const turn = (deg) => [Math.cos((deg * Math.PI) / 180), Math.sin((deg * Math.PI) / 180)]
  if (i % 2 === 0) {
    const [dx, dy] = turn(side * 90)
    const [x, y] = starts[side]
    return { x: d + x + dx * left, y: d + y + dy * left, angle: side * 90 }
  }
  const angle = side * 90 + ((left / r) * 180) / Math.PI
  const [dx, dy] = turn(angle)
  const [cx, cy] = centers[side]
  return { x: d + cx + dy * r, y: d + cy - dx * r, angle }
}

const round = (n) => Math.round(n * 10) / 10

/** Every rectangle keeps its distance from the edge of the plane. */
function rects(svg) {
  return svg.replace(
    /<rect x="([\d.]+)" y="\1" width="([\d.]+)" height="([\d.]+)"([^>]*?) rx="[\d.]+"/g,
    (all, x, w, h, rest) => {
      const d = Number(x)
      if (Number(w) !== FROM.w - 2 * d || Number(h) !== FROM.h - 2 * d) return all
      const box = inset(TO, d)
      return `<rect x="${d}" y="${d}" width="${box.w}" height="${box.h}"${rest} rx="${box.r}"`
    },
  )
}

const ORNAMENT = /<g transform="translate\(([\d.]+) ([\d.]+)\) rotate\([\d.]+\)">([\s\S]*?)<\/g>/g

/** Shortest list that gives the whole one when repeated. */
function cycle(list) {
  for (let n = 1; n < list.length; n++) {
    if (list.every((item, i) => item === list[i % n])) return list.slice(0, n)
  }
  return list
}

/** Spreads the ornaments of the rail along the new outline, about as far apart as before. */
function ornaments(svg) {
  const found = [...svg.matchAll(ORNAMENT)]
  if (found.length === 0) return svg
  const d = Number(found[0][2]) // the first one is on the top side
  const start = FROM.r
  // A second row starts between two of the first one (the leaves of chita).
  const rows = []
  for (const [, x, y, drawing] of found) {
    const isStart = Number(y) === d && (rows.length === 0 || Number(x) < rows.at(-1).last)
    if (isStart) rows.push({ shift: Number(x) - start, items: [], last: 0 })
    const row = rows.at(-1)
    row.items.push(drawing)
    row.last = Number(y) === d ? Number(x) : Infinity
  }
  const [from, to] = [inset(FROM, d), inset(TO, d)]
  const out = rows.map(({ shift, items }) => {
    const pattern = cycle(items)
    const step = length(from) / items.length
    const count = Math.round(length(to) / step / pattern.length) * pattern.length
    const newStep = length(to) / count
    return Array.from({ length: count }, (_, i) => {
      const p = at(to, (i + shift / step) * newStep)
      const place = `translate(${round(p.x)} ${round(p.y)}) rotate(${Math.round(p.angle)})`
      return `<g transform="${place}">${pattern[i % pattern.length]}</g>`
    }).join('')
  })
  const first = found[0].index
  return svg.slice(0, first) + out.join('') + svg.slice(first).replace(ORNAMENT, '')
}

/** How far a point is from the edge of the plane, on its straight top side. */
function wave(loop) {
  const points = [...loop.matchAll(/(-?[\d.]+) (-?[\d.]+)/g)].map((m) => [+m[1], +m[2]])
  const top = []
  for (const p of points) {
    if (p[0] > FROM.w - FROM.r || (top.length > 0 && p[0] < top.at(-1)[0])) break
    top.push(p)
  }
  // The profile is a sine: its middle, height and length are enough.
  const ys = top.map((p) => p[1])
  const [min, max] = [Math.min(...ys), Math.max(...ys)]
  return { middle: (min + max) / 2, height: (max - min) / 2, rising: top[1][1] < top[0][1] }
}

const WAVE_LENGTH = 164

/** The waves of Portuguese stone: each band is the space between two closed lines. */
function waves(svg) {
  return svg.replace(/<path fill-rule="evenodd" d="([^"]+)"/g, (_, d) => {
    const total = length({ ...TO, d: 0 })
    const count = Math.round(total / WAVE_LENGTH)
    const steps = count * 16
    const lines = d
      .split('Z')
      .filter((loop) => loop.trim() !== '')
      .map((loop) => {
        const { middle, height, rising } = wave(loop)
        const points = Array.from({ length: steps }, (_, i) => {
          const phase = (i / steps) * count * 2 * Math.PI
          const depth = middle + height * Math.sin(phase) * (rising ? -1 : 1)
          const p = at({ ...TO, d: 0 }, (i / steps) * total)
          const a = (p.angle * Math.PI) / 180
          return `${round(p.x - Math.sin(a) * depth)} ${round(p.y + Math.cos(a) * depth)}`
        })
        return `M${points.join('L')}Z`
      })
    return `<path fill-rule="evenodd" d="${lines.join('')}"`
  })
}

for (const file of readdirSync(join(ART, 'tables'))) {
  if (file === 'classic.svg') continue // the table draws it by itself
  const svg = readFileSync(join(ART, 'tables', file), 'utf8')
  const portrait = waves(ornaments(rects(svg))).replace(
    `viewBox="0 0 ${FROM.w} ${FROM.h}"`,
    `viewBox="0 0 ${TO.w} ${TO.h}"`,
  )
  writeFileSync(join(ART, 'tables-portrait', file), portrait)
}
