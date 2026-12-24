import { useState } from 'react'
import type { League } from '../../../generated/messages'
import { Button } from '../../../shared/components/Button'
import { Panel } from '../../../shared/components/Panel'
import { TextInput } from '../../../shared/components/TextInput'
import { MatchCount } from '../LeaguesPage'
import styles from '../league.module.css'

interface Props {
  league: League
  busy: boolean
  onSchedule: (startsAt: string, done: () => void) => void
  onEndSeason: () => void
  onChangeInvite: () => void
}

/** What only the organizer does. */
export function Organize({ league, busy, onSchedule, onEndSeason, onChangeInvite }: Props) {
  // In the time of the browser, as the field gives it: 2026-12-29T21:00.
  const [at, setAt] = useState('')
  return (
    <Panel title="Organizar">
      {league.canSchedule ? (
        <form
          className={styles.form}
          onSubmit={(e) => {
            e.preventDefault()
            onSchedule(new Date(at).toISOString(), () => {
              setAt('')
            })
          }}
        >
          <TextInput
            label="Dia e hora da partida"
            type="datetime-local"
            required
            value={at}
            onChange={(e) => {
              setAt(e.target.value)
            }}
          />
          <Button type="submit" size="md" disabled={busy}>
            Marcar partida
          </Button>
        </form>
      ) : (
        <p>Todas as partidas da temporada já estão marcadas.</p>
      )}
      <Button size="sm" variant="secondary" disabled={busy} onClick={onChangeInvite}>
        Trocar o link de convite
      </Button>
      <Button size="sm" variant="secondary" disabled={busy} onClick={onEndSeason}>
        Encerrar a temporada
      </Button>
    </Panel>
  )
}

export function NewSeason(props: { busy: boolean; onStart: (matches: number) => void }) {
  const [matches, setMatches] = useState('8')
  return (
    <form
      className={styles.form}
      onSubmit={(e) => {
        e.preventDefault()
        props.onStart(Number(matches))
      }}
    >
      <MatchCount value={matches} onChange={setMatches} />
      <Button type="submit" size="md" disabled={props.busy}>
        Começar nova temporada
      </Button>
    </form>
  )
}
