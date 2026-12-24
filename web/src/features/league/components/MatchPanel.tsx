import type { LeagueMatch } from '../../../generated/messages'
import { Button } from '../../../shared/components/Button'
import { Panel } from '../../../shared/components/Panel'
import { formatTime, formatWhen } from '../../../shared/format'
import styles from '../league.module.css'
import { join, nameOf } from '../text'

interface Props {
  title: string
  match: LeagueMatch
  /** The table where the person still plays. */
  myCode: string | undefined
  busy: boolean
  onGoing: (going: boolean) => void
  /** Only for the organizer. */
  onCancel: (() => void) | undefined
}

/** A match to come, or being played. */
export function MatchPanel({ title, match: m, myCode, busy, onGoing, onCancel }: Props) {
  if (m.code) {
    const mine = m.code === myCode
    return (
      <Panel tone="felt" title="Partida em andamento">
        <p className={styles.when}>{formatWhen(m.startsAt)}</p>
        <Button size="md" to={mine ? `/m/${m.code}` : `/league/result/${m.code}`}>
          {mine ? 'Ir para a partida' : 'Acompanhar'}
        </Button>
      </Panel>
    )
  }
  const count = m.confirmed.length
  return (
    <Panel tone="felt" title={title}>
      <p className={styles.when}>{formatWhen(m.startsAt)}</p>
      <p aria-live="polite">
        {count} de {m.seats} {count === 1 ? 'confirmado' : 'confirmados'}. Não gasta fichas da
        carteira.
      </p>
      {count > 0 && <p>Vão jogar: {join(m.confirmed.map(nameOf))}.</p>}
      {m.waitsUntil && (
        <p role="status">
          Esperando quem falta até {formatTime(Date.parse(m.waitsUntil))}. Deixe o site aberto: a
          mesa abre sozinha.
        </p>
      )}
      {!m.isGoing && count >= m.seats ? (
        <p>Os lugares acabaram.</p>
      ) : (
        <Button
          size="md"
          aria-pressed={m.isGoing}
          className={m.isGoing ? styles.going : undefined}
          disabled={busy}
          onClick={() => {
            onGoing(!m.isGoing)
          }}
        >
          {m.isGoing ? 'Presença confirmada' : 'Vou jogar'}
        </Button>
      )}
      {m.isGoing && !m.waitsUntil && (
        <p>Na hora, esteja com o site aberto. A espera por quem falta é curta.</p>
      )}
      {onCancel && (
        <Button size="sm" variant="secondary" disabled={busy} onClick={onCancel}>
          Desmarcar
        </Button>
      )}
    </Panel>
  )
}
