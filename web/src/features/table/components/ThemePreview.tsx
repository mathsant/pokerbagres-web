import { useLayoutEffect, useRef, useState } from 'react'
import type { Seat } from '../../../generated/messages'
import { CardBackArt } from '../../../shared/components/cardBack'
import { screenPosition, type Mode } from '../layout'
import { backArt, type TableTheme } from '../themes/catalog'
import { pageLook } from '../themes/look'
import { HandCards } from './HandCards'
import { PlayerSeat } from './PlayerSeat'
import { PotDisplay } from './PotDisplay'
import { TableTop } from './TableTop'
import styles from './ThemePreview.module.css'

const SIZE = { desk: { w: 1440, h: 900 }, mob: { w: 390, h: 844 } }

const sample = (
  seat: number,
  nickname: string,
  stack: number,
  patch: Partial<Seat> = {},
): Seat => ({
  seat,
  playerId: `sample-${seat}`,
  nickname,
  stack,
  status: 'active',
  connected: true,
  inHand: true,
  allIn: false,
  streetBet: 0,
  lastAction: '',
  holeCards: null,
  leavingAfterHand: false,
  joiningNextHand: false,
  bot: null,
  ...patch,
})

// Never the real table: only what it could look like (RF-005).
const SEATS: Seat[] = [
  sample(1, 'Rafa', 4975),
  sample(2, 'Bia', 3950),
  sample(3, 'Pintado', 7100, { inHand: false, bot: { level: 'medium' } }),
  sample(4, 'Duda', 5850),
  sample(5, 'Léo', 2825, { inHand: false }),
]
const BOARD = ['Kd', '7c', '2s', 'Jh', '4s']
const MINE = ['Ks', '7h']
const NONE = new Set<string>()

interface Props {
  theme: TableTheme
  mode: Mode
}

/**
 * The table with a theme, drawn with the pieces of the real one and sample
 * players (design/components.md#themepreview). On the computer it fits in
 * the box; on the phone it takes the width and the bottom is cut.
 */
export function ThemePreview({ theme, mode }: Props) {
  const { w, h } = SIZE[mode]
  const box = useRef<HTMLDivElement>(null)
  const [scale, setScale] = useState(0.5)
  useLayoutEffect(() => {
    const el = box.current
    if (!el) return
    const fit = () => {
      const across = el.clientWidth / w
      setScale(mode === 'mob' ? across : Math.min(across, el.clientHeight / h))
    }
    fit()
    const observer = new ResizeObserver(fit)
    observer.observe(el)
    return () => {
      observer.disconnect()
    }
  }, [mode, w, h])

  return (
    <div ref={box} className={styles.box} role="img" aria-label="Prévia da mesa">
      <div
        className={styles.frame}
        style={{ width: w * scale, height: mode === 'mob' ? '100%' : h * scale }}
        aria-hidden="true"
        inert
      >
        <div
          className={[styles.page, mode].join(' ')}
          style={{ width: w, height: h, transform: `scale(${scale})`, ...pageLook(theme, mode) }}
        >
          <CardBackArt value={backArt(theme.cardBack)}>
            <TableTop mode={mode} board={BOARD} winning={NONE} dealer={1} table={theme.table} />
            {SEATS.map((seat) => (
              <PlayerSeat
                key={seat.seat}
                seat={seat}
                position={screenPosition(seat.seat, 0, 6)}
                mode={mode}
              />
            ))}
            {SEATS.filter((s) => s.inHand).map(({ seat }) => (
              <HandCards
                key={seat}
                seat={seat}
                label=""
                position={seat}
                mode={mode}
                faces={null}
                turning={false}
                winning={NONE}
              />
            ))}
            <HandCards
              seat={0}
              label=""
              position={0}
              mode={mode}
              mine
              faces={MINE}
              turning={false}
              winning={NONE}
            />
            <PotDisplay
              mode={mode}
              table={theme.table}
              amount={1700}
              chipsAmount={1700}
              pots={[]}
            />
          </CardBackArt>
        </div>
      </div>
    </div>
  )
}
