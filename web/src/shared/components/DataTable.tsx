import type { ReactNode } from 'react'
import styles from './DataTable.module.css'

export interface Column {
  label: string
  align?: 'left' | 'center' | 'right'
  /** Only screen readers get the label. */
  hideLabel?: boolean
}

interface Props {
  ariaLabel: string
  columns: Column[]
  /** The first cell of each row is its header. */
  rows: ReactNode[][]
  /** Row of the player, highlighted. */
  highlightRow?: number | undefined
}

/** Table of data with a quiet header (design/components.md#datatable). */
export function DataTable({ ariaLabel, columns, rows, highlightRow }: Props) {
  return (
    <table className={styles.table} aria-label={ariaLabel}>
      <thead>
        <tr>
          {columns.map((c) => (
            <th key={c.label} scope="col" className={c.align && styles[c.align]}>
              {c.hideLabel ? <span className="visually-hidden">{c.label}</span> : c.label}
            </th>
          ))}
        </tr>
      </thead>
      <tbody>
        {rows.map((row, r) => (
          <tr key={r} className={r === highlightRow ? styles.highlight : undefined}>
            {row.map((cell, c) => {
              const align = columns[c]?.align
              const cls = align && styles[align]
              return c === 0 ? (
                <th key={c} scope="row" className={cls}>
                  {cell}
                </th>
              ) : (
                <td key={c} className={cls}>
                  {cell}
                </td>
              )
            })}
          </tr>
        ))}
      </tbody>
    </table>
  )
}
