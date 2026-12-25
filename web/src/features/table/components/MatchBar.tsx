import type { Match } from '../../../generated/messages'
import { formatWait } from '../../../shared/format'
import { useCountdown } from '../../../shared/useCountdown'
import { NextBlinds } from './TournamentBar'
import styles from './TournamentBar.module.css'

interface Props {
  match: Match
  /** performance.now() when the state arrived. */
  receivedAt: number
}

/** The match of a table without rebuy, under the top bar (spec 017, RF-018). */
export function MatchBar({ match, receivedAt }: Props) {
  const waiting = match.status === 'waiting' || match.status === 'starting'
  return (
    <section className={styles.bar} aria-label="Partida">
      <span>Sem reentrada</span>
      {waiting ? (
        <span>Blinds sobem a cada {formatWait(match.nextLevelInMs)}</span>
      ) : (
        <>
          <NextBlinds blinds={match} receivedAt={receivedAt} />
          <span>
            {match.playersLeft} de {match.players} no jogo
          </span>
        </>
      )}
    </section>
  )
}

/** What the table says with no hand running. */
export function MatchWait({ match, receivedAt }: Props) {
  const left = Math.ceil(useCountdown(match.startsInMs, receivedAt) / 1000)
  switch (match.status) {
    case 'waiting':
      return match.canStart
        ? 'Comece quando todos estiverem na mesa'
        : 'Esperando quem cuida da mesa começar a partida'
    case 'starting':
      return `A partida começa em ${left} s`
    case 'paused':
      return 'Partida pausada até alguém voltar ao jogo'
    default:
      return null
  }
}
