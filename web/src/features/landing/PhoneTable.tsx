import { BotBadge } from '../../shared/components/BotBadge'
import { ChipStack } from '../../shared/components/ChipStack'
import { PlayingCard } from '../../shared/components/PlayingCard'
import { formatChips } from '../../shared/format'
import styles from './PhoneTable.module.css'

const CHAIRS = [
  { left: 153, top: 72, turn: 0 },
  { left: 4, top: 128, turn: -12 },
  { left: 302, top: 128, turn: 12 },
  { left: -26, top: 316, turn: -8 },
  { left: 332, top: 316, turn: 8 },
]

const LAYERS = [
  { depth: -18, color: '#0b0506' },
  { depth: -14, color: '#140a0b' },
  { depth: -10, color: '#1c0d10' },
  { depth: -5, color: '#2a1417' },
]

const PEOPLE = [
  { name: 'Pintado', stack: 7100, left: 147, top: 122, bot: true },
  { name: 'Bia', stack: 3950, left: 8, top: 200 },
  { name: 'Duda', stack: 5850, left: 286, top: 200, inHand: true },
  { name: 'Rafa', stack: 4975, left: 8, top: 392 },
]

/**
 * Still picture of the table on a phone (design/assets/TableMobile.dc.html),
 * drawn at 390x844 and scaled by --scale. Its buttons are only drawn.
 */
export function PhoneTable() {
  return (
    <div className={styles.screen}>
      <div className={styles.top}>
        <span>
          <b>Mesa de terça</b>
          Blinds 25/50
        </span>
        <span className={styles.invite}>Convidar</span>
      </div>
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
          <div className={styles.board}>
            {['Kd', '7c', '2s'].map((card) => (
              <PlayingCard key={card} card={card} width={56} />
            ))}
            <span className={styles.slot} />
            <span className={styles.slot} />
          </div>
        </div>
      </div>
      {PEOPLE.map((p) => (
        <div key={p.name} className={styles.seat} style={{ left: p.left, top: p.top }}>
          {p.inHand && (
            <span className={styles.closed}>
              <PlayingCard width={35} />
              <PlayingCard width={35} />
            </span>
          )}
          <span className={styles.name}>
            {p.name}
            {p.bot && <BotBadge />}
          </span>
          <span className={[styles.stack, p.inHand && styles.inHand].filter(Boolean).join(' ')}>
            {formatChips(p.stack)}
          </span>
        </div>
      ))}
      <span className={[styles.seat, styles.free].join(' ')}>Pôr bot</span>
      <div className={styles.pot}>
        <ChipStack amount={375} width={44} />
        <span>
          Pote <b>575</b>
        </span>
      </div>
      <div className={styles.bet}>
        <ChipStack amount={200} width={36} />
        200
      </div>
      <div className={styles.mine} style={{ left: 100, transform: 'rotate(-5deg)' }}>
        <PlayingCard card="Ks" width={94} />
      </div>
      <div className={styles.mine} style={{ left: 195, transform: 'rotate(5deg)' }}>
        <PlayingCard card="7h" width={94} />
      </div>
      <div className={styles.controls}>
        <div className={styles.me}>
          <span>
            <b>Sua vez</b>
            Dois pares, reis e setes
          </span>
          <span className={styles.myStack}>{formatChips(4850)}</span>
        </div>
        <div className={styles.shortcuts}>
          <span>Meio pote</span>
          <span>Pote</span>
          <span className={styles.slider} />
        </div>
        <div className={styles.actions}>
          <span className={styles.fold}>Desistir</span>
          <span className={styles.call}>Pagar 200</span>
          <span className={styles.raise}>Aumentar para 600</span>
        </div>
      </div>
    </div>
  )
}
