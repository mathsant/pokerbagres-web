import { readFileSync } from 'node:fs'
import { join } from 'node:path'
import { describe, expect, it } from 'vitest'
import { DEFAULT_THEME, SCENES, TABLES } from './catalog'
import { FELT_SCRIM_PERCENT, SCRIM, pageLook } from './look'

type Rgb = [number, number, number]

const tokens = readFileSync(join(import.meta.dirname, '../../../shared/styles/tokens.css'), 'utf8')
function token(name: string): Rgb {
  const hex = new RegExp(`${name}: (#[0-9a-f]{6})`, 'i').exec(tokens)?.[1]
  if (!hex) throw new Error(`no token ${name}`)
  return rgb(hex)
}
function rgb(hex: string): Rgb {
  const at = (i: number) => parseInt(hex.slice(i, i + 2), 16)
  return [at(1), at(3), at(5)]
}
const over = (top: Rgb, percent: number, under: Rgb) =>
  top.map((c, i) => (c * percent + (under[i] ?? 0) * (100 - percent)) / 100) as Rgb
function luminance(color: Rgb): number {
  const [r, g, b] = color.map((c) =>
    c / 255 <= 0.04045 ? c / 255 / 12.92 : ((c / 255 + 0.055) / 1.055) ** 2.4,
  ) as Rgb
  return 0.2126 * r + 0.7152 * g + 0.0722 * b
}
function contrast(a: Rgb, b: Rgb): number {
  const [x, y] = [luminance(a), luminance(b)]
  return (Math.max(x, y) + 0.05) / (Math.min(x, y) + 0.05)
}

const WHITE: Rgb = [255, 255, 255]
const BLACK: Rgb = [0, 0, 0]

describe('contrast', () => {
  it.each(TABLES.filter((t) => t.id !== DEFAULT_THEME.table))(
    'keeps the texts readable on the felt of $name',
    ({ felt }) => {
      const dark = rgb(felt[2])
      for (const spot of felt) {
        const behind = over(dark, FELT_SCRIM_PERCENT, rgb(spot))
        for (const name of ['--color-text', '--color-felt-label', '--color-message']) {
          expect(contrast(token(name), behind)).toBeGreaterThanOrEqual(4.5)
        }
        // The ring of the winning cards and of the turn.
        expect(contrast(token('--color-accent'), rgb(spot))).toBeGreaterThanOrEqual(3)
      }
    },
  )

  // Whatever the art has there, even pure white.
  it.each(['--color-text', '--color-text-muted', '--color-text-log', '--color-text-soft'])(
    'keeps %s readable over any scene and rail',
    (name) => {
      for (const art of [WHITE, BLACK]) {
        const behind = over(rgb(SCRIM.color), SCRIM.percent, art)
        expect(contrast(token(name), behind)).toBeGreaterThanOrEqual(4.5)
      }
    },
  )
})

describe('pageLook', () => {
  it('changes nothing for the default', () => {
    expect(pageLook(DEFAULT_THEME, 'desk')).toEqual({})
    expect(pageLook({ ...DEFAULT_THEME, cardBack: 'chita' }, 'mob')).toEqual({})
  })

  it.each(SCENES.filter((s) => s.id !== DEFAULT_THEME.scene))(
    'puts $name behind, over the plain background',
    ({ id, art, focus }) => {
      const theme = { ...DEFAULT_THEME, scene: id }
      expect(pageLook(theme, 'mob')).toMatchObject({
        background: `url("${art}") ${focus} 0 / cover no-repeat, var(--bg-table-mobile)`,
      })
      const desk = pageLook(theme, 'desk')
      expect(desk.background).toContain('50% 0')
      expect(Object.keys(desk)).toEqual(['background', '--on-scene', '--on-rim'])
    },
  )

  it('helps the texts of a new table without touching the scene', () => {
    const look = pageLook({ ...DEFAULT_THEME, table: 'tin' }, 'desk')
    expect(Object.keys(look)).toEqual(['--on-felt', '--over-cards', '--on-rim'])
  })
})
