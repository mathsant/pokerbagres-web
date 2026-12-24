/**
 * The looks a table can have (design/design-system.md, "Temas da mesa"). The
 * ids are stored in the browser of the players: do not rename them.
 */

// Files, never inside the JavaScript: a table only downloads what it shows.
const files = import.meta.glob<string>('./art/*/*.svg', {
  eager: true,
  query: '?url&no-inline',
  import: 'default',
})

function art(path: string): string {
  const url = files[`./art/${path}.svg`]
  if (url === undefined) throw new Error(`no art for ${path}`)
  return url
}

export interface Scene {
  id: string
  name: string
  /** Horizontal place of the art that stays in view on the phone. */
  focus: string
  art: string
}

export interface TableStyle {
  id: string
  name: string
  /** Middle, body and border of the felt. */
  felt: readonly [string, string, string]
  /** The thickness of the table. */
  edge: string
  art: string
  /** The same table standing up, for the phone; the classic one has no use for it. */
  portrait: string | null
}

export interface CardBack {
  id: string
  name: string
  art: string
}

/** What a person chose, by id. */
export interface TableTheme {
  scene: string
  table: string
  cardBack: string
}

export interface ThemePreset extends TableTheme {
  name: string
}

export const DEFAULT_THEME: TableTheme = {
  scene: 'tournament-night',
  table: 'classic',
  cardBack: 'bagre',
}

const scene = (id: string, name: string, focus: string): Scene => ({
  id,
  name,
  focus,
  art: art(`scenes/${id}`),
})

export const SCENES: readonly Scene[] = [
  scene('tournament-night', 'Noite de torneio', '50.0%'),
  scene('corner-bar', 'Boteco', '45.9%'),
  scene('rooftop', 'Laje', '28.3%'),
  scene('riverside', 'Beira do rio', '26.4%'),
  scene('june-festival', 'Festa junina', '98.6%'),
  scene('boardwalk', 'Calçadão', '38.1%'),
  scene('backyard', 'Quintal', '0.0%'),
  scene('cordel-backlands', 'Sertão de cordel', '86.9%'),
]

const table = (id: string, name: string, edge: string, felt: TableStyle['felt']): TableStyle => ({
  id,
  name,
  felt,
  edge,
  art: art(`tables/${id}`),
  portrait: id === DEFAULT_THEME.table ? null : art(`tables-portrait/${id}`),
})

export const TABLES: readonly TableStyle[] = [
  table('classic', 'Clássica', '#2A1417', ['#23898C', '#146269', '#0A3B41']),
  table('snooker', 'Sinuca', '#2A1209', ['#25783E', '#1A5F33', '#0E3F20']),
  table('tin', 'Mesa de lata', '#4A5259', ['#B5342A', '#8F241E', '#5F1512']),
  table('cane', 'Palhinha', '#25110A', ['#5F7038', '#45532A', '#2A3419']),
  table('portuguese-stone', 'Pedra portuguesa', '#4A4D4E', ['#1B7467', '#125C53', '#083A35']),
  table('chita', 'Chita', '#5A1029', ['#5E2A6E', '#451C54', '#2A0F36']),
  table('azulejo', 'Azulejo', '#5D6E7A', ['#2C66B4', '#1E4A8C', '#112E5C']),
  table('leather', 'Couro de vaqueiro', '#3A1D0C', ['#A5522C', '#7E3A1E', '#512211']),
]

const cardBack = (id: string, name: string): CardBack => ({
  id,
  name,
  art: art(`card-backs/${id}`),
})

export const CARD_BACKS: readonly CardBack[] = [
  cardBack('bagre', 'Bagre'),
  cardBack('azulejo', 'Azulejo'),
  cardBack('chita', 'Chita'),
  cardBack('cordel', 'Cordel'),
  cardBack('cane', 'Palhinha'),
  cardBack('portuguese-stone', 'Pedra portuguesa'),
]

const preset = (name: string, scene: string, table: string, cardBack: string): ThemePreset => ({
  name,
  scene,
  table,
  cardBack,
})

export const PRESETS: readonly ThemePreset[] = [
  preset('Boteco', 'corner-bar', 'tin', 'azulejo'),
  preset('Laje', 'rooftop', 'azulejo', 'azulejo'),
  preset('Pesqueiro', 'riverside', 'cane', 'bagre'),
  preset('Arraiá', 'june-festival', 'chita', 'chita'),
  preset('Orla', 'boardwalk', 'portuguese-stone', 'portuguese-stone'),
  preset('Domingo de churrasco', 'backyard', 'snooker', 'cane'),
  preset('Sertão', 'cordel-backlands', 'leather', 'cordel'),
]

/** The item with this id; the first of the list, the default, for any other. */
export function pick<T extends { id: string }>(list: readonly T[], id: string): T {
  const item = list.find((o) => o.id === id) ?? list[0]
  if (!item) throw new Error('empty catalog')
  return item
}

export const sameTheme = (a: TableTheme, b: TableTheme) =>
  a.scene === b.scene && a.table === b.table && a.cardBack === b.cardBack

/** The art of the back, or null for the one that PlayingCard draws. */
export const backArt = (id: string): string | null =>
  id === DEFAULT_THEME.cardBack ? null : pick(CARD_BACKS, id).art
