import type { League, LeagueMember } from '../../../generated/messages'
import { Button } from '../../../shared/components/Button'
import styles from '../league.module.css'

interface Props {
  league: League
  busy: boolean
  /** Takes out a member, or the person themselves. */
  onRemove: (member: LeagueMember) => void
}

export function Members({ league, busy, onRemove }: Props) {
  return (
    <section>
      <h2 className={styles.h2}>Membros</h2>
      <ul className={styles.rows}>
        {league.members.map((m) => (
          <li key={m.id}>
            <span>
              {m.nickname}
              {m.isYou && ' (você)'}
              {m.isOrganizer && ' · organiza a liga'}
            </span>
            {(m.isYou || league.isOrganizer) && (
              <Button
                size="sm"
                variant="secondary"
                disabled={busy}
                aria-label={m.isYou ? undefined : `Remover ${m.nickname}`}
                onClick={() => {
                  onRemove(m)
                }}
              >
                {m.isYou ? 'Sair da liga' : 'Remover'}
              </Button>
            )}
          </li>
        ))}
      </ul>
    </section>
  )
}
