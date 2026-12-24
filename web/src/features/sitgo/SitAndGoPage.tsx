import { Link, Navigate } from 'react-router'
import type { Me, OpenTournament } from '../../generated/messages'
import { useConfig, useMe, useSitAndGoEntry, useSitAndGoList } from '../../shared/api/queries'
import { Button } from '../../shared/components/Button'
import { Chip } from '../../shared/components/Chip'
import { DataTable } from '../../shared/components/DataTable'
import { SeatDots } from '../../shared/components/SeatDots'
import { SignInButtons } from '../../shared/components/SignInButtons'
import { TopBar } from '../../shared/components/TopBar'
import { formatChips } from '../../shared/format'
import { LoginNotice } from '../account/LoginNotice'
import { errorText } from '../lobby/errors'
import layout from '../lobby/lobby.module.css'
import styles from './sitgo.module.css'

/** The open tournaments and their queues (design/screens/sit-and-go.md). */
export function SitAndGoPage() {
  const config = useConfig()
  const list = useSitAndGoList()
  const me = useMe()
  const entry = useSitAndGoEntry()
  if (config.data && !config.data.sitAndGo) return <Navigate to="/" replace />

  const mine = me.data?.account ? me.data : null
  const waiting = mine?.sitAndGo && !mine.sitAndGo.code
  const failed = config.isError ? config : list.isError && !list.data ? list : null
  const minutes = (list.data?.levelTimeMs ?? 0) / 60_000
  return (
    <div className="page-root">
      <TopBar active="sitAndGo" />
      <main className={layout.main}>
        <LoginNotice />
        <div className={styles.head}>
          <h1 className={layout.h1}>Sit & Go</h1>
          <p className={layout.lead}>Uma mesa, um campeão. Começa sozinho quando enche.</p>
          {me.data?.account === null && (
            <div className={styles.guest}>
              <p>Para jogar, entre na sua conta: a entrada sai das fichas da carteira.</p>
              <div className={styles.buttons}>
                <SignInButtons size="md" variant="primary" />
              </div>
            </div>
          )}
          {waiting && (
            <p role="status" className={styles.notice}>
              Você está na fila. Pode navegar pelo site: quando encher, a mesa abre sozinha.
            </p>
          )}
          {entry.isError && (
            <p role="alert" className={styles.notice}>
              {errorText(entry.error)}
            </p>
          )}
        </div>
        {failed ? (
          <div className={layout.stack}>
            <p role="alert">{errorText(failed.error)}</p>
            <div>
              <Button
                variant="secondary"
                onClick={() => {
                  void failed.refetch()
                }}
              >
                Tentar de novo
              </Button>
            </div>
          </div>
        ) : !list.data ? (
          <p role="status">Carregando as partidas…</p>
        ) : (
          <div className={styles.columns}>
            <div className={styles.offers}>
              <ul className={styles.list} aria-label="Partidas">
                {list.data.tournaments.map((t) => (
                  <Offer
                    key={t.id}
                    tournament={t}
                    me={mine}
                    busy={entry.isPending}
                    onEntry={(join) => {
                      entry.mutate({ id: t.id, join })
                    }}
                  />
                ))}
              </ul>
              <p className={layout.note}>
                Fichas são fictícias. Não podem ser compradas, vendidas, transferidas nem trocadas
                por prêmio.
              </p>
            </div>
            <aside className={styles.blinds}>
              <h2 className={styles.h2}>Como os blinds sobem</h2>
              <p className={layout.note}>
                Todos começam com {formatChips(list.data.startingStack)} fichas de torneio. Os
                blinds sobem a cada {formatMinutes(minutes)} e, depois do último nível, dobram.
              </p>
              <DataTable
                ariaLabel="Níveis de blinds"
                columns={[
                  { label: 'Nível' },
                  { label: 'Blinds' },
                  { label: 'Começa em', align: 'right' },
                ]}
                rows={list.data.levels.map((l, i) => [
                  i + 1,
                  `${formatChips(l.small)}/${formatChips(l.big)}`,
                  formatMinutes(i * minutes),
                ])}
              />
            </aside>
          </div>
        )}
      </main>
    </div>
  )
}

/** 5 min; a level of the tests may last less than one. */
function formatMinutes(n: number): string {
  return `${n.toLocaleString('pt-BR', { maximumFractionDigits: 1 })} min`
}

interface OfferProps {
  tournament: OpenTournament
  me: Me | null
  busy: boolean
  onEntry: (join: boolean) => void
}

function Offer({ tournament: t, me, busy, onEntry }: OfferProps) {
  const here = me?.sitAndGo?.id === t.id
  const buyIn = formatChips(t.buyIn)
  const poor = me !== null && me.balance < t.buyIn
  let action = null
  if (here) {
    action = (
      <Button
        variant="secondary"
        size="md"
        disabled={busy}
        aria-label={`Sair da fila de ${buyIn} com ${t.seats} lugares`}
        onClick={() => {
          onEntry(false)
        }}
      >
        Sair da fila
      </Button>
    )
  } else if (me && !me.sitAndGo) {
    action = poor ? (
      <span className={styles.poor}>
        Saldo insuficiente. <Link to="/wallet">Ver a Carteira</Link>
      </span>
    ) : (
      <Button
        size="md"
        disabled={busy}
        aria-label={`Entrar na partida de ${buyIn} com ${t.seats} lugares`}
        onClick={() => {
          onEntry(true)
        }}
      >
        Entrar
      </Button>
    )
  }
  return (
    <li className={styles.offer}>
      <Chip amount={t.buyIn} />
      <div className={styles.about}>
        <strong className={styles.buyIn}>Entrada {buyIn}</strong>
        <span className={layout.note}>1º lugar leva {formatChips(t.firstPrize)}</span>
        <SeatDots
          taken={t.occupied}
          total={t.seats}
          mine={here}
          label={`${t.occupied} de ${t.seats} jogadores`}
        />
      </div>
      {action && <div className={styles.action}>{action}</div>}
    </li>
  )
}
