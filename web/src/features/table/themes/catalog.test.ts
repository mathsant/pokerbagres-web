import { existsSync, readFileSync } from 'node:fs'
import { join } from 'node:path'
import { describe, expect, it } from 'vitest'
import { CARD_BACKS, DEFAULT_THEME, PRESETS, SCENES, TABLES, pick, sameTheme } from './catalog'

interface Item {
  id: string
  name: string
  file: string
}
interface Design {
  scenes: (Item & { mobileFocusX: string })[]
  tables: (Item & { edgeColor: string; felt: string[] })[]
  cardBacks: Item[]
  presets: { name: string; scene: string; table: string; cardBack: string }[]
}

const DESIGN = join(import.meta.dirname, '../../../../../design/assets/themes')
const design = JSON.parse(readFileSync(join(DESIGN, 'themes.json'), 'utf8')) as Design

describe('catalog', () => {
  it('has the scenes, tables, backs and presets of the design', () => {
    expect(SCENES.map(({ id, name, focus }) => ({ id, name, focus }))).toEqual(
      design.scenes.map(({ id, name, mobileFocusX }) => ({ id, name, focus: mobileFocusX })),
    )
    expect(TABLES.map(({ id, name, edge, felt }) => ({ id, name, edge, felt }))).toEqual(
      design.tables.map(({ id, name, edgeColor, felt }) => ({ id, name, edge: edgeColor, felt })),
    )
    expect(CARD_BACKS.map(({ id, name }) => ({ id, name }))).toEqual(
      design.cardBacks.map(({ id, name }) => ({ id, name })),
    )
    expect(PRESETS).toEqual(
      design.presets.map(({ name, scene, table, cardBack }) => ({ name, scene, table, cardBack })),
    )
  })

  it('uses the art of the design, and has every table standing up', () => {
    const ours = join(import.meta.dirname, 'art')
    for (const { file } of [...design.scenes, ...design.tables, ...design.cardBacks]) {
      expect(readFileSync(join(ours, file), 'utf8')).toBe(readFileSync(join(DESIGN, file), 'utf8'))
    }
    for (const { id, portrait } of TABLES) {
      expect(portrait !== null).toBe(id !== DEFAULT_THEME.table)
      expect(existsSync(join(ours, `tables-portrait/${id}.svg`))).toBe(portrait !== null)
    }
  })

  it('starts with the default, which is what an unknown id gives', () => {
    expect(pick(SCENES, 'nope').id).toBe(DEFAULT_THEME.scene)
    expect(pick(TABLES, 'nope').id).toBe(DEFAULT_THEME.table)
    expect(pick(CARD_BACKS, 'nope').id).toBe(DEFAULT_THEME.cardBack)
    expect(PRESETS.some((p) => sameTheme(p, DEFAULT_THEME))).toBe(false)
  })
})
