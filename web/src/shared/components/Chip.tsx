import { useId } from 'react'
import styles from './Chip.module.css'

const VALUES = [5000, 1000, 500, 100, 25, 5, 1] as const

interface Props {
  /** Shown as the largest chip that is not above it. */
  amount: number
  size?: number
}

/**
 * One chip seen from the front (design/components.md#chip). Decorative: the
 * amount in text always comes next to it.
 */
export function Chip({ amount, size = 72 }: Props) {
  const id = useId()
  const value = VALUES.find((v) => v <= amount) ?? 1
  const digits = String(value).length
  const font = digits < 3 ? 30 : digits === 3 ? 27 : 23
  const base = `var(--chip-${value}-base)`
  const spot = `var(--chip-${value}-spot)`
  const ink = `var(--chip-${value}-ink)`
  return (
    <svg
      aria-hidden="true"
      className={styles.chip}
      width={size}
      height={size}
      viewBox="0 0 100 100"
      data-chip={value}
    >
      <defs>
        <radialGradient id={id} cx="34%" cy="22%" r="80%">
          <stop offset="0" stopColor="#fff" stopOpacity=".42" />
          <stop offset=".45" stopColor="#fff" stopOpacity="0" />
          <stop offset="1" stopColor="#000" stopOpacity=".34" />
        </radialGradient>
      </defs>
      <g fill="none">
        <circle cx="50" cy="50" r="49" style={{ fill: base }} />
        <circle
          cx="50"
          cy="50"
          r="42.5"
          style={{ stroke: spot }}
          strokeWidth="13"
          strokeDasharray="19 25.506"
          strokeDashoffset="9.5"
        />
        <circle
          cx="50"
          cy="50"
          r="42.5"
          style={{ stroke: base }}
          strokeWidth="13"
          strokeDasharray="5 39.506"
          strokeDashoffset="2.5"
        />
        <circle cx="50" cy="50" r="35.8" style={{ fill: base }} stroke="#000" strokeOpacity=".35" />
        <circle
          cx="50"
          cy="50"
          r="32.4"
          style={{ stroke: spot }}
          strokeOpacity=".85"
          strokeWidth="2.6"
          strokeDasharray="1.6 3.49"
        />
        <circle cx="50" cy="50" r="29" fill="#F1F1F0" stroke="#000" strokeOpacity=".4" />
        <circle cx="50" cy="50" r="26.4" style={{ stroke: base }} strokeWidth="1.1" />
      </g>
      <text
        x="50"
        y={53 + font * 0.33}
        textAnchor="middle"
        fontSize={font}
        className={styles.value}
        style={{ fill: ink }}
      >
        {value}
      </text>
      <circle cx="50" cy="50" r="49" fill={`url(#${id})`} />
    </svg>
  )
}
