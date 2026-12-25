import { useState } from 'react'
import type { OpenTable } from '../../../generated/messages'
import { useOpenTables } from '../../../shared/api/queries'
import { Button } from '../../../shared/components/Button'
import { Panel } from '../../../shared/components/Panel'
import { SeatDots } from '../../../shared/components/SeatDots'
import { formatChips } from '../../../shared/format'
import layout from '../lobby.module.css'
import styles from './OpenTables.module.css'

interface Props {
  /** Called with the button that asks for a new table. */
  onCreate: (opener: HTMLElement) => void
}

/**
 * "Mesas abertas" of the tables page (design/screens/home.md): the public tables
 * with someone there, in the order of the server.
 */
export function OpenTables({ onCreate }: Props) {
  const list = useOpenTables()
  const [onlyFree, setOnlyFree] = useState(false)

  let content
  if (list.isPending) {
    content = (
      <p role="status" className={layout.note}>
        Carregando as mesas…
      </p>
    )
  } else if (list.isError) {
    content = (
      <div className={styles.message}>
        <p role="alert">Não deu para carregar as mesas.</p>
        <Button
          variant="secondary"
          size="md"
          onClick={() => {
            void list.refetch()
          }}
        >
          Tentar de novo
        </Button>
      </div>
    )
  } else {
    const all = list.data.tables
    const shown = onlyFree ? all.filter((t) => t.canSit) : all
    if (shown.length > 0) {
      content = (
        <ul className={styles.list}>
          {shown.map((t) => (
            <Row key={t.code} table={t} />
          ))}
        </ul>
      )
    } else {
      content = (
        <div className={styles.message}>
          <p className={layout.note}>
            {all.length === 0
              ? 'Nenhuma mesa aberta agora.'
              : all.some((t) => t.matchStarted)
                ? 'Nenhuma mesa aberta tem lugar vago agora.'
                : 'Todas as mesas abertas estão cheias.'}
          </p>
          <Button
            variant="secondary"
            size="md"
            onClick={(e) => {
              onCreate(e.currentTarget)
            }}
          >
            Crie a sua
          </Button>
        </div>
      )
    }
  }

  return (
    <section className={styles.section} aria-labelledby="open-tables">
      <div className={styles.header}>
        <h2 id="open-tables" className={styles.title}>
          Mesas abertas
        </h2>
        <label className={styles.filter}>
          <input
            type="checkbox"
            checked={onlyFree}
            onChange={(e) => {
              setOnlyFree(e.target.checked)
            }}
          />
          Só com lugar vago
        </label>
      </div>
      <Panel>{content}</Panel>
    </section>
  )
}

function Row({ table: t }: { table: OpenTable }) {
  return (
    <li className={styles.row}>
      <h3 className={styles.name}>
        {t.name}
        {t.chipKind === 'wallet' && (
          <>
            {' '}
            <span className={styles.tag}>Só contas</span>
          </>
        )}
        {t.noRebuy && (
          <>
            {' '}
            <span className={styles.tag}>Sem reentrada</span>
          </>
        )}
      </h3>
      <span className={styles.blinds}>
        Blinds {formatChips(t.smallBlind)}/{formatChips(t.bigBlind)}
      </span>
      <span className={styles.seats}>
        <SeatDots taken={t.people} total={t.seatCount} label={occupancy(t)} />
      </span>
      <span className={styles.action}>
        {t.canSit ? (
          <Button to={`/m/${t.code}`} variant="secondary" size="md">
            Sentar <span className="visually-hidden">na {t.name}</span>
          </Button>
        ) : t.matchStarted ? (
          'Em andamento'
        ) : (
          'Cheia'
        )}
      </span>
    </li>
  )
}

/** "2 pessoas e 3 bots em 6 lugares": the dots light only for people. */
function occupancy(t: OpenTable): string {
  const people = t.people === 1 ? '1 pessoa' : `${t.people} pessoas`
  const bots = t.bots === 0 ? '' : t.bots === 1 ? ' e 1 bot' : ` e ${t.bots} bots`
  return `${people}${bots} em ${t.seatCount} lugares`
}
