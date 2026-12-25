import { useContext } from 'react'
import { CardBackArt } from './cardBack'
import styles from './PlayingCard.module.css'

export const SUITS = {
  s: {
    name: 'espadas',
    red: false,
    path: 'M12 2C5 8 2 11 2 14.5a4.8 4.8 0 0 0 8.7 2.8L9 22h6l-1.7-4.7A4.8 4.8 0 0 0 22 14.5C22 11 19 8 12 2z',
  },
  h: {
    name: 'copas',
    red: true,
    path: 'M12 21.5C5 16 2 12.4 2 8.2a5.2 5.2 0 0 1 10-2 5.2 5.2 0 0 1 10 2c0 4.2-3 7.8-10 13.3z',
  },
  d: { name: 'ouros', red: true, path: 'M12 1.5l8 10.5-8 10.5L4 12z' },
  c: {
    name: 'paus',
    red: false,
    path: 'M12 2a4.6 4.6 0 0 0-4 6.9 4.7 4.7 0 1 0 2.9 7.6L9.5 22h5l-1.4-5.5A4.7 4.7 0 1 0 16 8.9 4.6 4.6 0 0 0 12 2z',
  },
} as const

type SuitKey = keyof typeof SUITS

interface Props {
  /** Short form from the server ("As", "Td"). Without it, the back is drawn. */
  card?: string | undefined
  width?: number
  glow?: boolean
  /** Darker: open at the showdown but not part of the winning hand. */
  dim?: boolean
  className?: string
}

/** Parses the engine's short form; null for anything else. */
export function parseCard(card: string): { rank: string; suit: SuitKey } | null {
  const r = card.charAt(0)
  const s = card.charAt(1)
  if (card.length !== 2 || !'23456789TJQKA'.includes(r) || !(s in SUITS)) return null
  return { rank: r === 'T' ? '10' : r, suit: s as SuitKey }
}

/**
 * Playing card (design/components.md#playingcard). A face-down card of another
 * player gets no card from the server, so the component draws the back
 * without knowing it.
 */
export function PlayingCard({ card, width = 140, glow = false, dim = false, className }: Props) {
  const backArt = useContext(CardBackArt)
  const parsed = card ? parseCard(card) : null
  const style = { width, height: width * 1.4, fontSize: width / 10 }
  const cls = [styles.card, className].filter(Boolean).join(' ')
  if (!parsed && backArt) {
    return (
      <div role="img" aria-label="Carta virada" className={cls} style={style}>
        <div className={styles.back}>
          <img src={backArt} alt="" draggable={false} />
        </div>
      </div>
    )
  }
  if (!parsed) {
    return (
      <div role="img" aria-label="Carta virada" className={cls} style={style}>
        <div className={styles.back}>
          <svg aria-hidden="true" viewBox="0 0 90 130" preserveAspectRatio="none">
            <defs>
              <pattern id="pbWave" width="18" height="10" patternUnits="userSpaceOnUse">
                <path
                  d="M0 7Q4.5 1 9 7T18 7"
                  fill="none"
                  style={{ stroke: 'var(--card-back-pattern)' }}
                  strokeWidth="1.1"
                />
              </pattern>
            </defs>
            <rect width="90" height="130" style={{ fill: 'var(--card-back)' }} />
            <rect width="90" height="130" fill="url(#pbWave)" opacity=".62" />
            <rect
              x="4"
              y="4"
              width="82"
              height="122"
              rx="4"
              fill="none"
              style={{ stroke: 'var(--card-back-line)' }}
              strokeWidth="1.4"
            />
            <ellipse
              cx="45"
              cy="65"
              rx="25"
              ry="25"
              style={{ fill: 'var(--card-back-center)', stroke: 'var(--card-back-line)' }}
              strokeWidth="1.4"
            />
            <path
              d="M29 65c5-8 17-8 24-1l8-6v13l-8-6c-7 7-19 7-24 0z"
              style={{ fill: 'var(--card-back-line)' }}
            />
            <path
              d="M31 67c-3 1-5 4-5 7M34 69c-2 2-3 5-2 8"
              fill="none"
              style={{ stroke: 'var(--card-back-line)' }}
              strokeWidth="1.4"
              strokeLinecap="round"
            />
          </svg>
        </div>
      </div>
    )
  }
  const suit = SUITS[parsed.suit]
  return (
    <div
      role="img"
      aria-label={`${parsed.rank} de ${suit.name}`}
      className={[
        cls,
        styles.face,
        suit.red ? styles.red : styles.black,
        glow && styles.glow,
        dim && styles.dim,
      ]
        .filter(Boolean)
        .join(' ')}
      style={style}
    >
      <div className={styles.corner}>
        <span className={styles.rank}>{parsed.rank}</span>
        <svg aria-hidden="true" viewBox="0 0 24 24" className={styles.pip} fill="currentColor">
          <path d={suit.path} />
        </svg>
      </div>
      <svg aria-hidden="true" viewBox="0 0 24 24" className={styles.big} fill="currentColor">
        <path d={suit.path} />
      </svg>
    </div>
  )
}
