import type { Tournament } from '../../../generated/messages'
import { formatChips } from '../../../shared/format'
import { useCountdown } from '../../../shared/useCountdown'
import styles from './TournamentBar.module.css'

interface Props {
  tournament: Tournament
  /** performance.now() when the state arrived. */
  receivedAt: number
}

/** 4:05 */
function clockText(ms: number): string {
  const s = Math.ceil(ms / 1000)
  return `${Math.floor(s / 60)}:${String(s % 60).padStart(2, '0')}`
}

/** "50/100 em 4:05" */
export function NextBlinds(props: {
  blinds: Pick<Tournament, 'nextSmallBlind' | 'nextBigBlind' | 'nextLevelInMs' | 'clockRunning'>
  receivedAt: number
}) {
  const { nextSmallBlind, nextBigBlind, nextLevelInMs, clockRunning } = props.blinds
  const left = useCountdown(nextLevelInMs, props.receivedAt, clockRunning)
  const next = `${formatChips(nextSmallBlind)}/${formatChips(nextBigBlind)}`
  return (
    <span>
      {left > 0 ? `${next} em ${clockText(left)}` : `${next} na próxima mão`}
      {!clockRunning && left > 0 && ' (parado)'}
    </span>
  )
}

/** Next blinds, players left and prizes, under the top bar (spec 008, RF-018). */
export function TournamentBar({ tournament, receivedAt }: Props) {
  const { isLeague, prizes, standings } = tournament
  const playing = standings.filter((s) => s.position === 0).length
  return (
    <section className={styles.bar} aria-label="Torneio">
      <NextBlinds blinds={tournament} receivedAt={receivedAt} />
      <span>
        {playing} de {standings.length} no jogo
      </span>
      <span>
        {isLeague
          ? 'Vale pontos na liga'
          : `${prizes.length === 1 ? 'Prêmio' : 'Prêmios'} ${prizes.map(formatChips).join(' · ')}`}
      </span>
    </section>
  )
}

/** What the table says with no hand running. */
export function TournamentWait(props: Props & { started: boolean }) {
  const { tournament, receivedAt, started } = props
  const left = Math.ceil(useCountdown(tournament.startsInMs, receivedAt) / 1000)
  if (tournament.startsInMs > 0) {
    return started ? `O jogo volta em ${left} s` : `A partida começa em ${left} s`
  }
  if (tournament.paused) return 'Partida pausada até alguém voltar ao jogo'
  return null
}
