import { FlipCard } from '../../../shared/components/FlipCard'
import { geometry, type Mode } from '../layout'
import styles from './HandCards.module.css'

interface Props {
  seat: number
  /** Accessible name of the group. */
  label: string
  /** Screen position, 0-5. */
  position: number
  mode: Mode
  /** Larger and tilted, at the bottom. */
  mine?: boolean
  /** Without the faces, two backs. */
  faces: string[] | null
  turning: boolean
  winning: ReadonlySet<string>
  /** Revealed after the player gave up the hand: darker. */
  folded?: boolean
}

/** The two cards of a player, over the felt. */
export function HandCards({
  seat,
  label,
  position,
  mode,
  mine,
  faces,
  turning,
  winning,
  folded = false,
}: Props) {
  const g = geometry(mode)
  const [x, y] = g.cards[position] ?? [0, 0]
  const width = mine ? g.myCard : g.otherCard
  const step = mine ? g.myCardGap : g.otherCard + 4
  const open = !mine && faces !== null
  // Cards on the sides of the table grow in place; the ones on top, down.
  const drop = mode === 'mob' ? -6 : position === 1 || position === 5 ? 0 : 18
  return (
    <div
      className={[styles.hand, mine && styles.mine].filter(Boolean).join(' ')}
      style={{ left: x - (width + step) / 2, top: y - (width * 1.4) / 2 }}
      role="group"
      aria-label={label}
    >
      <div data-motion={`hand-${seat}`}>
        <div
          className={[styles.cards, open && styles.open].filter(Boolean).join(' ')}
          style={{
            gap: step - width,
            ['--drop' as string]: `${drop}px`,
            transform: mine || open ? undefined : `scaleY(${g.flat})`,
          }}
        >
          {[0, 1].map((k) => {
            const card = faces?.[k]
            return (
              <div key={k} data-motion={`card-${seat}-${k}`}>
                <div className={mine ? (k === 0 ? styles.tiltLeft : styles.tiltRight) : undefined}>
                  <FlipCard
                    card={card}
                    width={width}
                    turning={turning}
                    glow={card !== undefined && winning.has(card)}
                    dim={folded || (winning.size > 0 && card !== undefined && !winning.has(card))}
                  />
                </div>
              </div>
            )
          })}
        </div>
      </div>
    </div>
  )
}
