import { chipStackColumn } from './chipSplit'
import styles from './ChipStack.module.css'

interface Props {
  amount: number
  /** Width in px; the height grows with the number of chips. */
  width?: number
}

/**
 * A stack of chips that shows an amount (design/components.md#chipstack).
 * Decorative: the amount in text always comes next to it.
 */
export function ChipStack({ amount, width = 120 }: Props) {
  const chips = chipStackColumn(amount)
  const n = Math.max(1, chips.length)
  const height = 24 + 8 * (n - 1) + 8 + 22 + 2
  const jitter = [0, 1.6, -1.2, 0.8, -1.7, 1.1]
  return (
    <svg
      aria-hidden="true"
      className={styles.stack}
      width={width}
      height={(width * height) / 80}
      viewBox={`0 0 80 ${height}`}
      data-chips={chips.join(',')}
    >
      {chips.map((value, i) => {
        const c = chipColors(value)
        const x = 40 + (jitter[i % 6] ?? 0)
        const y = 24 + 8 * (n - 1 - i)
        return (
          <g key={i} transform={`translate(${x} ${y})`}>
            <path d="M-36 0v8a36 22 0 0 0 72 0v-8z" style={{ fill: c.edge }} />
            <path
              d="M-28 13.8L-17 19.4v8L-28 21.8zM-5.5 21.7Q0 22.1 5.5 21.7v8Q0 30.1-5.5 29.7zM28 13.8L17 19.4v8L28 21.8z"
              style={{ fill: c.spot }}
            />
            <path d="M-36 8a36 22 0 0 0 72 0" fill="none" stroke="#000" strokeOpacity=".5" />
            <g transform="scale(.72 .44) translate(-50 -50)">
              <circle cx="50" cy="50" r="50" style={{ fill: c.base }} />
              <circle
                cx="50"
                cy="50"
                r="42.5"
                fill="none"
                style={{ stroke: c.spot }}
                strokeWidth="14"
                strokeDasharray="19 25.506"
                strokeDashoffset="-12.7"
              />
              <circle cx="50" cy="50" r="35" style={{ fill: c.base }} />
              <circle
                cx="50"
                cy="50"
                r="32"
                fill="none"
                style={{ stroke: c.spot }}
                strokeWidth="2.4"
                strokeDasharray="1.8 3.4"
              />
              <circle cx="50" cy="50" r="28" fill="#F1F1F0" stroke="#000" strokeOpacity=".35" />
              <circle
                cx="50"
                cy="50"
                r="23"
                fill="none"
                style={{ stroke: c.base }}
                strokeWidth="3"
              />
              <path
                d="M20 28A38 38 0 0 1 62 13"
                fill="none"
                stroke="#fff"
                strokeOpacity=".5"
                strokeWidth="5"
                strokeLinecap="round"
              />
            </g>
          </g>
        )
      })}
    </svg>
  )
}

function chipColors(value: number) {
  const base = value === 100 ? 'var(--chip-100-stack-base)' : `var(--chip-${value}-base)`
  return { base, spot: `var(--chip-${value}-spot)`, edge: `var(--chip-${value}-edge)` }
}
