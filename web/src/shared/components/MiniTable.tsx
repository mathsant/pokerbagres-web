import { ChipStack } from './ChipStack'
import styles from './MiniTable.module.css'

export interface MiniSeat {
  initial: string
  color: string
  caption?: string | undefined
  /** Ink of the caption, for the "você" preview in amber. */
  captionColor?: string | undefined
}

interface Props {
  /** One item per seat; null is a free seat. */
  seats: (MiniSeat | null)[]
  /** Piles in the middle; none by default. */
  piles?: number[]
}

/** The table seen from above (design/components.md#minitable). */
export function MiniTable({ seats, piles = [] }: Props) {
  const n = seats.length
  const taken = seats.filter(Boolean).length
  const places = seats.map((_, i) => {
    const a = Math.PI / 2 + (i * 2 * Math.PI) / n
    const x = 280 + 228 * Math.cos(a)
    const y = 200 + 120 * Math.sin(a)
    const k = 0.86 + (0.16 * (y - 80)) / 240
    const cx = 280 + 246 * Math.cos(a)
    const cy = 192 + 134 * Math.sin(a)
    return {
      at: `translate(${x.toFixed(1)} ${y.toFixed(1)}) scale(${k.toFixed(2)})`,
      chair: `translate(${cx.toFixed(1)} ${cy.toFixed(1)}) scale(${k.toFixed(2)})`,
    }
  })
  return (
    <div className={styles.wrap}>
      <svg
        role="img"
        aria-label={`Mesa com ${taken} de ${n} lugares ocupados`}
        viewBox="0 0 560 372"
        className={styles.svg}
      >
        <defs>
          <radialGradient id="mtFelt" cx="50%" cy="38%" r="68%">
            <stop offset="0" stopColor="#23898C" />
            <stop offset=".5" stopColor="#146269" />
            <stop offset="1" stopColor="#0A3B41" />
          </radialGradient>
          <linearGradient id="mtRail" x1="0" y1="0" x2="0" y2="1">
            <stop offset="0" stopColor="#6A373B" />
            <stop offset=".45" stopColor="#3C1D21" />
            <stop offset="1" stopColor="#62343A" />
          </linearGradient>
          <linearGradient id="mtChair" x1="0" y1="0" x2="0" y2="1">
            <stop offset="0" stopColor="#525A6C" />
            <stop offset="1" stopColor="#20242F" />
          </linearGradient>
        </defs>
        {places.map((p, i) => (
          <g key={`c${i}`} transform={p.chair}>
            <rect x="-31" y="-46" width="62" height="72" rx="20" fill="url(#mtChair)" />
            <rect x="-26" y="-41" width="52" height="66" rx="16" fill="#1A1E28" />
          </g>
        ))}
        <ellipse cx="280" cy="214" rx="238" ry="128" fill="#0B0506" />
        <ellipse cx="280" cy="200" rx="238" ry="128" fill="url(#mtRail)" />
        <ellipse
          cx="280"
          cy="198"
          rx="212"
          ry="108"
          fill="url(#mtFelt)"
          stroke="#0A2C31"
          strokeWidth="4"
        />
        <ellipse
          cx="280"
          cy="198"
          rx="172"
          ry="80"
          fill="none"
          stroke="#D6F0EE"
          strokeOpacity=".25"
          strokeWidth="2"
        />
        {seats.map((s, i) => (
          <g key={`s${i}`} transform={places[i]?.at} data-seat={s ? 'taken' : 'free'}>
            <circle
              r="25"
              style={{ fill: s ? s.color : 'var(--color-surface)' }}
              stroke={s ? '#0E1118' : '#8A95A6'}
              strokeWidth="3"
              strokeDasharray={s ? undefined : '5 5'}
            />
            <text
              y="8"
              textAnchor="middle"
              fontSize="23"
              fontWeight="700"
              fill={s ? '#10131A' : '#D5DBE3'}
            >
              {s ? s.initial : '+'}
            </text>
            {s?.caption && (
              <text
                y="41"
                textAnchor="middle"
                fontSize="14"
                fontWeight="700"
                style={{ fill: s.captionColor ?? '#FFFFFF' }}
              >
                {s.caption}
              </text>
            )}
          </g>
        ))}
      </svg>
      {piles.length > 0 && (
        <div className={styles.piles}>
          {piles.map((amount, i) => (
            <ChipStack key={i} amount={amount} width={i ? 50 : 42} />
          ))}
        </div>
      )}
    </div>
  )
}
