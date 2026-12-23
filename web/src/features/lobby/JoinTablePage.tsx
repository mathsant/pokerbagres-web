import { useState, type SubmitEvent } from 'react'
import { Link } from 'react-router'
import type { ScoreRow, TableSummary } from '../../generated/messages'
import { ApiError } from '../../shared/api/client'
import { useSeat, useTableSummary } from '../../shared/api/queries'
import { BotBadge } from '../../shared/components/BotBadge'
import { Button } from '../../shared/components/Button'
import { DataTable } from '../../shared/components/DataTable'
import { LoadingPage } from '../../shared/components/LoadingPage'
import { MiniTable, type MiniSeat } from '../../shared/components/MiniTable'
import { TextInput } from '../../shared/components/TextInput'
import { TopBar } from '../../shared/components/TopBar'
import { avatarColor, initial } from '../../shared/components/avatar'
import { formatChips, formatNet } from '../../shared/format'
import { errorText } from './errors'
import layout from './lobby.module.css'
import styles from './JoinTablePage.module.css'

const MAX_NICKNAME = 12

/**
 * Join a table from an invite (design/screens/join-table.md), with the
 * states the design lacks: full, invalid or closed, removed and taken
 * nickname. It is also where the host picks a nickname.
 */
export function JoinTablePage({ code }: { code: string }) {
  const summary = useTableSummary(code)
  if (summary.isPending) return <LoadingPage />
  if (summary.isError) {
    const err = summary.error
    const scoreboard = err instanceof ApiError ? err.scoreboard : undefined
    return <Gone scoreboard={scoreboard} />
  }
  return <JoinForm code={code} summary={summary.data} />
}

function JoinForm({ code, summary }: { code: string; summary: TableSummary }) {
  const seat = useSeat(code)
  const [nickname, setNickname] = useState('')

  const failure = seat.error instanceof ApiError ? seat.error.code : undefined
  if (summary.you.removed || failure === 'removed') {
    return <Notice title="Você foi removido desta mesa" />
  }
  if (failure === 'table_closed' || failure === 'table_not_found') {
    return <Gone scoreboard={undefined} />
  }
  const full = !summary.canSit || failure === 'table_full'

  const typed = nickname.trim()
  const seats: (MiniSeat | null)[] = Array.from({ length: summary.seatCount }, () => null)
  for (const p of summary.players) {
    seats[p.seat] = {
      initial: initial(p.nickname),
      color: avatarColor(p.seat),
      caption: p.isBot ? `${p.nickname} · bot` : p.nickname,
    }
  }
  const free = seats.indexOf(null)
  if (typed && free >= 0) {
    seats[free] = {
      initial: initial(typed),
      color: 'var(--color-avatar-me)',
      caption: 'você',
      captionColor: 'var(--color-accent)',
    }
  }

  const blinds = `Blinds ${formatChips(summary.smallBlind)}/${formatChips(summary.bigBlind)}`
  const occupancy = `${summary.occupied} de ${summary.seatCount} lugares ocupados`
  let intro
  if (summary.visibility === 'public') {
    intro = (
      <>
        A <strong>{summary.name}</strong> está aberta a qualquer pessoa.
      </>
    )
  } else if (summary.hostNickname) {
    intro = (
      <>
        {summary.hostNickname} chamou você para a <strong>{summary.name}</strong>.
      </>
    )
  } else if (summary.you.isHost) {
    intro = (
      <>
        Você criou a <strong>{summary.name}</strong>.
      </>
    )
  } else {
    intro = (
      <>
        Você foi chamado para a <strong>{summary.name}</strong>.
      </>
    )
  }

  function submit(e: SubmitEvent<HTMLFormElement>) {
    e.preventDefault()
    seat.mutate(nickname)
  }

  const fieldError =
    failure === 'nickname_taken' || failure === 'invalid_nickname' || failure === 'blocked_nickname'
      ? errorText(seat.error)
      : undefined
  const elsewhere = seat.error instanceof ApiError ? seat.error.table : undefined
  const lostSeat = summary.you.lostSeat && (
    <p role="status" className={styles.error}>
      Você ficou ausente e perdeu o lugar.
      {!full && ' Se quiser voltar, sente de novo com fichas novas.'}
    </p>
  )

  return (
    <div className="page-root">
      <TopBar active="none" />
      <main className={layout.main}>
        <div className={[layout.columns, styles.columns].join(' ')}>
          <MiniTable seats={seats} />
          {full ? (
            <div className={layout.stack}>
              <h1 className={layout.h1}>Mesa cheia</h1>
              {lostSeat}
              <p className={layout.lead}>
                Todos os {summary.seatCount} lugares da <strong>{summary.name}</strong> estão
                ocupados.
              </p>
              <p>
                <Link to="/">Voltar ao Início</Link>
              </p>
            </div>
          ) : (
            <form className={layout.stack} onSubmit={submit} noValidate>
              <h1 className={layout.h1}>Tem um lugar para você</h1>
              {lostSeat}
              <p className={layout.lead}>
                {intro} {blinds}, com {occupancy}.
              </p>
              {summary.replacesBot && (
                <p className={layout.lead}>
                  Os lugares estão ocupados, mas você entra na próxima mão no lugar de um bot.
                </p>
              )}
              <TextInput
                label="Como quer aparecer na mesa?"
                placeholder="Seu apelido"
                size="lg"
                maxLength={MAX_NICKNAME}
                value={nickname}
                error={fieldError}
                autoComplete="nickname"
                onChange={(e) => {
                  setNickname(e.target.value)
                  seat.reset()
                }}
              />
              {elsewhere && (
                <p role="alert" className={styles.error}>
                  Você já está na {elsewhere.name}. Saia dela para sentar em outra mesa pública.{' '}
                  <Link to={`/m/${elsewhere.code}`}>Voltar para a {elsewhere.name}</Link>
                </p>
              )}
              {seat.isError && !fieldError && !elsewhere && (
                <p role="alert" className={styles.error}>
                  {errorText(seat.error)}
                </p>
              )}
              <Button type="submit" size="xl" fullWidth disabled={seat.isPending}>
                {summary.replacesBot ? 'Sentar na próxima mão' : 'Sentar na mesa'}
              </Button>
              <p className={layout.note}>
                Você recebe {formatChips(summary.startingStack)} fichas que só valem nesta mesa. Não
                precisa de conta.
              </p>
            </form>
          )}
        </div>
      </main>
    </div>
  )
}

function Gone({ scoreboard }: { scoreboard: ScoreRow[] | undefined }) {
  return (
    <Notice title="Convite inválido ou mesa fechada">
      {scoreboard && scoreboard.length > 0 && <FinalScoreboard rows={scoreboard} />}
    </Notice>
  )
}

function Notice({ title, children }: { title: string; children?: React.ReactNode }) {
  return (
    <div className="page-root">
      <TopBar active="none" />
      <main className={layout.main}>
        <div className={layout.stack}>
          <h1 className={layout.h1}>{title}</h1>
          {children}
          <p>
            <Link to="/">Voltar ao Início</Link>
          </p>
        </div>
      </main>
    </div>
  )
}

export function FinalScoreboard({ rows }: { rows: ScoreRow[] }) {
  return (
    <DataTable
      ariaLabel="Placar final"
      columns={[
        { label: 'Jogador' },
        { label: 'Stacks', align: 'right' },
        { label: 'Pilha', align: 'right' },
        { label: 'Saldo', align: 'right' },
      ]}
      rows={rows.map((r) => [
        <>
          {r.nickname}
          {r.isBot && (
            <>
              {' '}
              <BotBadge />
            </>
          )}
        </>,
        r.buyIns,
        formatChips(r.stack),
        formatNet(r.net),
      ])}
    />
  )
}
