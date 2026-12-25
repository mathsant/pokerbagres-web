import { readFileSync } from 'node:fs'
import { join } from 'node:path'
import { describe, expect, it } from 'vitest'
import { contrast, over, rgb } from '../../../test/contrast'
import { TABLES } from './catalog'
import { FELT_SCRIM_PERCENT } from './look'
import { POT_PAINTS, potPaint } from './pots'

const read = (path: string) => readFileSync(join(import.meta.dirname, path), 'utf8')
const tokens = read('../../../shared/styles/tokens.css')
const token = (name: string) =>
  rgb(new RegExp(`${name}: (#[0-9a-f]{6})`, 'i').exec(tokens)?.[1] ?? '')

describe('pots', () => {
  it('has one for each table, and the classic one for an unknown id', () => {
    expect(Object.keys(POT_PAINTS)).toEqual(TABLES.map((t) => t.id))
    expect(potPaint('nope')).toBe(POT_PAINTS.classic)
  })

  it.each(TABLES)('stands out on the felt of $name', ({ id, felt }) => {
    for (const spot of felt) {
      expect(contrast(rgb(potPaint(id).outline), rgb(spot))).toBeGreaterThanOrEqual(3)
    }
  })

  // The other tables are in look.test.ts: they use the same percent.
  it('keeps the total readable on the classic felt', () => {
    const css = read('../components/PotDisplay.module.css')
    const [, r, g, b, alpha] =
      /--on-felt, rgba\((\d+), (\d+), (\d+), ([\d.]+)\)/.exec(css)?.map(Number) ?? []
    const scrim = [r, g, b] as [number, number, number]
    expect(alpha).toBeLessThanOrEqual(FELT_SCRIM_PERCENT / 100)
    for (const spot of TABLES[0]?.felt ?? []) {
      const behind = over(scrim, (alpha ?? 0) * 100, rgb(spot))
      for (const name of ['--color-text', '--color-felt-label']) {
        expect(contrast(token(name), behind)).toBeGreaterThanOrEqual(4.5)
      }
    }
  })
})
