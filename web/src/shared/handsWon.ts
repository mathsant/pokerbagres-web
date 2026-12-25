import type { Column } from './components/DataTable'

interface Row {
  handsWon?: number
}

/**
 * The column "Mãos ganhas" of a table of players, to spread into the columns
 * and into each row. It is empty when the server did not count them all.
 */
export function handsWonColumn(rows: Row[]) {
  const counted = rows.length > 0 && rows.every((r) => r.handsWon !== undefined)
  const columns: Column[] = counted ? [{ label: 'Mãos ganhas', align: 'right' }] : []
  return { columns, cell: (r: Row) => (counted ? [r.handsWon] : []) }
}
