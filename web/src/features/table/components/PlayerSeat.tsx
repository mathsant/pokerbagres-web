import type { Clock, Seat } from '../../../generated/messages'
import { avatarColor, initial } from '../../../shared/components/avatar'
import { BotBadge } from '../../../shared/components/BotBadge'
import { formatChips } from '../../../shared/format'
import type { ClockTotals } from '../clock'
import { lastActionTag, levelText, seatBadge } from '../labels'
import { geometry, type Mode } from '../layout'
import { TurnClock } from './TurnClock'
import styles from './seat.module.css'

export interface TurnInfo {
  clock: Clock
  totals: ClockTotals
  receivedAt: number
}

interface Props {
  seat: Seat
  /** Screen position, 1-5. */
  position: number
  mode: Mode
  /** Set when this player has the turn: ring and clock for everybody (RF-018). */
  turn?: TurnInfo | undefined
  /** Whether the seat acted in the current street. */
  actedThisStreet?: boolean
  /** Only for the host: opens "Tirar da mesa", or the bot dialog. */
  onSelect?: (() => void) | undefined
}

/** Plate of another player (design/components.md#playerseat). */
export function PlayerSeat({
  seat,
  position,
  mode,
  turn,
  actedThisStreet = true,
  onSelect,
}: Props) {
  const g = geometry(mode)
  const [x, y, k] = g.plates[position] ?? [0, 0, 1]
  const half = mode === 'desk' ? [98, 34] : [49, 24]
  const tag = lastActionTag(seat, actedThisStreet)
  const badge = seatBadge(seat)
  const out = !seat.inHand
  const away = !seat.connected && !seat.bot
  const cls = [styles.plate, out && styles.out, away && styles.away, turn && styles.turn]
    .filter(Boolean)
    .join(' ')
  const stackText = seat.allIn && seat.inHand ? 'All-in' : formatChips(seat.stack)
  const who = seat.bot
    ? `${seat.nickname}, bot nível ${levelText(seat.bot.level).toLowerCase()}`
    : seat.nickname
  const label = `${who}, ${stackText === 'All-in' ? 'all-in' : `${stackText} fichas`}${badge ? `, ${badge.toLowerCase()}` : ''}`

  const content = (
    <>
      {tag && (
        <span className={[styles.tag, tag.hot && styles.hot].filter(Boolean).join(' ')}>
          {tag.text}
        </span>
      )}
      <span
        className={styles.avatar}
        style={{ background: avatarColor(seat.seat) }}
        aria-hidden="true"
      >
        {initial(seat.nickname)}
      </span>
      <span className={styles.info}>
        <span className={styles.nameRow}>
          <span className={styles.name}>{seat.nickname}</span>
          {seat.bot && <BotBadge />}
        </span>
        <span className={styles.stack}>{stackText}</span>
      </span>
      {badge && <span className={styles.badge}>{badge}</span>}
      {turn && <TurnClock clock={turn.clock} totals={turn.totals} receivedAt={turn.receivedAt} />}
    </>
  )
  const style = { left: x - (half[0] ?? 0), top: y - (half[1] ?? 0), transform: `scale(${k})` }
  if (onSelect) {
    return (
      <button
        type="button"
        className={cls}
        style={style}
        onClick={onSelect}
        aria-label={`${label}. ${seat.bot ? 'Mudar ou remover' : 'Tirar da mesa'}`}
        data-position={position}
      >
        {content}
      </button>
    )
  }
  return (
    <div className={cls} style={style} aria-label={label} role="group" data-position={position}>
      {content}
    </div>
  )
}

interface MyBarProps {
  nickname: string
  stack: number
  allIn: boolean
  mode: Mode
  turn?: TurnInfo | undefined
  /** Name of the best hand, in pt-BR. */
  handText?: string | undefined
  badge?: string | null | undefined
}

/** The player's own bar: "Sua vez" or "Você", the stack, the ring and the clock. */
export function MyBar({ nickname, stack, allIn, mode, turn, handText, badge }: MyBarProps) {
  let title = turn ? 'Sua vez' : 'Você'
  if (mode === 'mob' && turn && handText) title = `Sua vez: ${handText}`
  return (
    <div className={styles.meBox}>
      <div
        className={[styles.me, turn && styles.turn].filter(Boolean).join(' ')}
        role="group"
        aria-label={`${nickname}, você`}
      >
        <span className={styles.meAvatar} aria-hidden="true">
          {initial(nickname)}
        </span>
        <span className={styles.meInfo}>
          <span className={styles.name}>{title}</span>
          <span className={[styles.stack, styles.meStack].join(' ')}>
            {allIn ? 'All-in' : formatChips(stack)}
          </span>
        </span>
        {badge && <span className={styles.meBadge}>{badge}</span>}
        {turn && <TurnClock clock={turn.clock} totals={turn.totals} receivedAt={turn.receivedAt} />}
      </div>
      {mode === 'desk' && handText && <p className={styles.myHand}>{handText}</p>}
    </div>
  )
}
