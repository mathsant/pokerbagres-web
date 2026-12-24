import { useLayoutEffect, useRef, useState } from 'react'
import { BotBadge } from '../../shared/components/BotBadge'
import { ChipStack } from '../../shared/components/ChipStack'
import { PlayingCard } from '../../shared/components/PlayingCard'
import { avatarColor } from '../../shared/components/avatar'
import { formatChips } from '../../shared/format'
import styles from './HeroTable.module.css'
import { Sample } from './Sample'

/** The width the table is drawn at, before it is scaled to the page. */
const WIDTH = 1440

const CHAIRS = [
  { left: 650, top: 88, width: 140, height: 150, turn: 0 },
  { left: 236, top: 112, width: 150, height: 180, turn: -12 },
  { left: 1054, top: 112, width: 150, height: 180, turn: 12 },
  { left: 26, top: 316, width: 172, height: 230, turn: -8 },
  { left: 1242, top: 316, width: 172, height: 230, turn: 8 },
]

/** The thickness of the table, from the floor up. */
const LAYERS = [
  { depth: -34, color: '#0b0506' },
  { depth: -26, color: '#130a0b' },
  { depth: -18, color: '#1a0c0f' },
  { depth: -10, color: '#221013' },
  { depth: -5, color: '#2a1417' },
]

const BOARD = ['Kd', '7c', '2s', 'Jh', '4s']

const CLOSED_HANDS = [
  { left: 238, top: 465 },
  { left: 332, top: 259 },
  { left: 1004, top: 259 },
]

const PEOPLE = [
  { name: 'Rafa', stack: 4975, left: 24, top: 436, scale: 1 },
  { name: 'Bia', stack: 3950, left: 220, top: 196, scale: 0.92 },
  { name: 'Pintado', stack: 7100, left: 622, top: 160, scale: 0.9, bot: true },
  { name: 'Duda', stack: 5850, left: 1024, top: 196, scale: 0.92 },
  { name: 'Léo', stack: 2825, left: 1220, top: 436, scale: 1 },
]

/**
 * Still picture of the table on a computer (design/components.md#herotable).
 * It is not a table: it gets nothing from the server. On a phone the people
 * are left out, as they would be too small to read.
 */
export function HeroTable() {
  const box = useRef<HTMLDivElement>(null)
  const [scale, setScale] = useState(0)

  useLayoutEffect(() => {
    const el = box.current
    if (!el) return
    const fit = () => {
      setScale(el.clientWidth / WIDTH)
    }
    fit()
    const observer = new ResizeObserver(fit)
    observer.observe(el)
    return () => {
      observer.disconnect()
    }
  }, [])

  return (
    <Sample>
      <div ref={box} className={styles.box}>
        <div className={styles.scene} style={{ transform: `scale(${scale}) translateY(-76px)` }}>
          {CHAIRS.map(({ turn, ...place }) => (
            <div
              key={place.left}
              className={styles.chair}
              style={{ ...place, transform: `rotate(${turn}deg)` }}
            />
          ))}
          <div className={styles.view}>
            <div className={styles.table}>
              {LAYERS.map(({ depth, color }) => (
                <div
                  key={depth}
                  className={styles.layer}
                  style={{ background: color, transform: `translateZ(${depth}px)` }}
                />
              ))}
              <div className={styles.rail} />
              <div className={styles.felt} />
              <div className={styles.line} />
              <div className={styles.board}>
                {BOARD.map((card, i) => (
                  <div key={card} className={styles.deal} style={{ animationDelay: delay(i + 2) }}>
                    <PlayingCard card={card} width={112} />
                  </div>
                ))}
              </div>
            </div>
          </div>
          {CLOSED_HANDS.map((place) => (
            <div key={place.left} className={styles.closed} style={place}>
              <PlayingCard width={50} />
              <PlayingCard width={50} />
            </div>
          ))}
          <div className={styles.people}>
            {PEOPLE.map((p, i) => (
              <div
                key={p.name}
                className={styles.seat}
                style={{ left: p.left, top: p.top, transform: `scale(${p.scale})` }}
              >
                <span className={styles.avatar} style={{ background: avatarColor(i) }}>
                  {p.name.charAt(0)}
                </span>
                <span className={styles.who}>
                  <span className={styles.name}>
                    {p.name}
                    {p.bot && <BotBadge />}
                  </span>
                  <span className={styles.stack}>{formatChips(p.stack)}</span>
                </span>
              </div>
            ))}
          </div>
          <Bet amount={125} width={60} left={384} bottom={340} />
          <Bet amount={200} width={52} left={896} bottom={572} />
          <div className={styles.pot}>
            <ChipStack amount={1375} width={62} />
            <span className={styles.potText}>
              Pote <b>{formatChips(1700)}</b>
            </span>
          </div>
          <div className={styles.mine} style={{ left: 602, transform: 'rotate(-5deg)' }}>
            <div className={styles.deal}>
              <PlayingCard card="Ks" width={122} />
            </div>
          </div>
          <div className={styles.mine} style={{ left: 720, transform: 'rotate(5deg)' }}>
            <div className={styles.deal} style={{ animationDelay: delay(1) }}>
              <PlayingCard card="7h" width={122} />
            </div>
          </div>
        </div>
      </div>
    </Sample>
  )
}

/** The cards come one by one: the hand first, then the board. */
function delay(order: number): string {
  return `${order * 0.12}s`
}

function Bet(props: { amount: number; width: number; left: number; bottom: number }) {
  const { amount, width, left, bottom } = props
  return (
    <div className={styles.bet} style={{ left, bottom }}>
      <ChipStack amount={amount} width={width} />
      {amount}
    </div>
  )
}
