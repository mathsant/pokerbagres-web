import type { ReactNode } from 'react'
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
  /** The name of the revealed hand takes the place of the last action. */
  hideTag?: boolean
  /** At a Sit & Go: "Eliminado" and "Ausente". */
  tournament?: boolean
  /** Opens the dialog of this seat. */
  onSelect?: (() => void) | undefined
  /** What the dialog offers, for screen readers. */
  selectLabel?: string | undefined
  /** Drawn over the plate: the reaction. */
  children?: ReactNode
}

/** "All-in" while there is nothing left; the amount once chips come back. */
function stackLabel(seat: Pick<Seat, 'allIn' | 'inHand' | 'stack'>): string {
  return seat.allIn && seat.inHand && seat.stack === 0 ? 'All-in' : formatChips(seat.stack)
}

/** Plate of another player (design/components.md#playerseat). */
export function PlayerSeat({
  seat,
  position,
  mode,
  turn,
  actedThisStreet = true,
  hideTag = false,
  tournament = false,
  onSelect,
  selectLabel,
  children,
}: Props) {
  const g = geometry(mode)
  const [x, y, k] = g.plates[position] ?? [0, 0, 1]
  const half = mode === 'desk' ? [98, 34] : [49, 24]
  const tag = hideTag ? null : lastActionTag(seat, actedThisStreet)
  const badge = seatBadge(seat, tournament)
  const out = !seat.inHand
  const away = !seat.connected && !seat.bot
  const cls = [styles.plate, out && styles.out, away && styles.away, turn && styles.turn]
    .filter(Boolean)
    .join(' ')
  const stackText = stackLabel(seat)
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
      {children}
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
        aria-label={selectLabel ? `${label}. ${selectLabel}` : label}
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
  seat: Seat
  mode: Mode
  turn?: TurnInfo | undefined
  /** Name of the best hand, in pt-BR. */
  handText?: string | undefined
  /** The hand revealed at this place, with whose it is: "Desistiu: um par de ases". */
  revealed?: string | undefined
  badge?: string | null | undefined
  /** Drawn over the bar: the reaction. */
  children?: ReactNode
}

/** The player's own bar: "Sua vez" or "Você", the stack, the ring and the clock. */
export function MyBar({ seat, mode, turn, handText, revealed, badge, children }: MyBarProps) {
  let title = turn ? 'Sua vez' : 'Você'
  if (mode === 'mob' && turn && handText) title = `Sua vez: ${handText}`
  else if (mode === 'mob' && revealed) title = revealed
  return (
    <div className={styles.meBox}>
      <div
        className={[styles.me, turn && styles.turn].filter(Boolean).join(' ')}
        role="group"
        aria-label={`${seat.nickname}, você`}
      >
        <span className={styles.meAvatar} aria-hidden="true">
          {initial(seat.nickname)}
        </span>
        <span className={styles.meInfo}>
          <span className={styles.name}>{title}</span>
          <span className={[styles.stack, styles.meStack].join(' ')}>{stackLabel(seat)}</span>
        </span>
        {badge && <span className={styles.meBadge}>{badge}</span>}
        {turn && <TurnClock clock={turn.clock} totals={turn.totals} receivedAt={turn.receivedAt} />}
      </div>
      {children}
      {mode === 'desk' && (revealed ?? handText) && (
        <p className={styles.myHand}>{revealed ?? handText}</p>
      )}
    </div>
  )
}
