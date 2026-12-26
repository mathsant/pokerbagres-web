import { useState, type SubmitEvent } from 'react'
import { Link } from 'react-router'
import type { NightRecap as Recap, ScoreRow, TableSummary } from '../../generated/messages'
import { ApiError } from '../../shared/api/client'
import { useConfig, useMe, useSeat, useStartMatch, useTableSummary } from '../../shared/api/queries'
import { BotBadge } from '../../shared/components/BotBadge'
import { Button } from '../../shared/components/Button'
import { DataTable } from '../../shared/components/DataTable'
import { LoadingPage } from '../../shared/components/LoadingPage'
import { MiniTable, type MiniSeat } from '../../shared/components/MiniTable'
import { SignInButtons } from '../../shared/components/SignInButtons'
import { TextInput } from '../../shared/components/TextInput'
import { TopBar } from '../../shared/components/TopBar'
import { avatarColor, initial } from '../../shared/components/avatar'
import { DELETED_ACCOUNT, formatChips, formatNet, formatWait } from '../../shared/format'
import { handsWonColumn } from '../../shared/handsWon'
import { LoginNotice } from '../account/LoginNotice'
import { NightRecap } from '../recap/NightRecap'
import { championText, isRanked, placeText } from '../table/ranking'
import { buyInRange, parseBuyIn, type BuyInRange } from './buyIn'
import { AdultNotice } from './components/AdultNotice'
import { BuyInField } from './components/BuyInField'
import { errorText } from './errors'
import layout from './lobby.module.css'
import styles from './JoinTablePage.module.css'

const MAX_NICKNAME = 12

/**
 * Join a table from an invite (design/screens/join-table.md), with the
 * states the design lacks: full, invalid or closed, removed and taken
 * nickname. It is also where the host picks a nickname. At a wallet table the
 * nickname is the one of the account, and the person picks how much to bring.
 */
export function JoinTablePage({ code }: { code: string }) {
  const summary = useTableSummary(code)
  if (summary.isPending) return <LoadingPage />
  if (summary.isError) {
    const err = summary.error
    if (!(err instanceof ApiError)) return <Gone scoreboard={undefined} />
    if (err.recap && err.scoreboard) {
      return <GoneWithRecap code={code} recap={err.recap} scoreboard={err.scoreboard} />
    }
    return <Gone scoreboard={err.scoreboard} />
  }
  return <JoinForm code={code} summary={summary.data} />
}

function JoinForm({ code, summary }: { code: string; summary: TableSummary }) {
  const seat = useSeat(code)
  const config = useConfig()
  const me = useMe()
  const account = me.data?.account ?? null
  // Null until typed: the one of the account comes filled in.
  const [ownNickname, setNickname] = useState<string | null>(null)
  const [amountText, setAmountText] = useState<string | null>(null)

  const failure = seat.error instanceof ApiError ? seat.error.code : undefined
  if (summary.you.removed || failure === 'removed') {
    return <Notice title="Você foi removido desta mesa" />
  }
  if (failure === 'table_closed' || failure === 'table_not_found') {
    return <Gone scoreboard={undefined} />
  }
  if (summary.matchStarted || failure === 'match_started') {
    return (
      <Notice title="Esta partida já começou">
        <p className={layout.lead}>
          A <strong>{summary.name}</strong> é uma mesa sem reentrada: só joga quem estava sentado no
          começo.
        </p>
      </Notice>
    )
  }
  if (summary.chipKind === 'tournament') {
    return (
      <Notice title="Esta partida já começou">
        <p className={layout.lead}>
          Só joga quem já estava nela.{' '}
          {config.data?.sitAndGo && <Link to="/sit-and-go">Ver as partidas de Sit & Go</Link>}
        </p>
        {config.data?.accounts && me.data?.account === null && (
          <>
            <p>Se você está nela, entre na sua conta.</p>
            <SignInButtons size="xl" variant="primary" />
          </>
        )}
      </Notice>
    )
  }
  const buyIn = summary.chipKind === 'wallet' ? summary.buyIn : undefined
  const nickname = ownNickname ?? account?.nickname ?? ''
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

  // The wallet of who is signed in, at a wallet table.
  const wallet = buyIn && me.data?.account ? me.data : null
  const range = buyIn && wallet ? buyInRange(buyIn, wallet.balance) : null
  const amount = range && (amountText === null ? range.min : parseBuyIn(amountText, range))

  function submit(e: SubmitEvent<HTMLFormElement>) {
    e.preventDefault()
    if (!buyIn) {
      seat.mutate({ nickname })
    } else if (amount !== null) {
      seat.mutate({ amount })
    }
  }

  const fieldError =
    failure === 'nickname_taken' || failure === 'invalid_nickname' || failure === 'blocked_nickname'
      ? errorText(seat.error)
      : undefined
  const elsewhere = seat.error instanceof ApiError ? seat.error.table : undefined
  const lostSeat = summary.you.lostSeat && (
    <p role="status" className={styles.error}>
      Você ficou ausente e perdeu o lugar.
      {buyIn
        ? ' Suas fichas voltaram para a carteira.'
        : !full && ' Se quiser voltar, sente de novo com fichas novas.'}
    </p>
  )

  const start = summary.canStart && <StartWithoutSeat code={code} />

  return (
    <div className="page-root">
      <TopBar active="none" />
      <main className={layout.main}>
        <LoginNotice />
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
              {start}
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
              {summary.noRebuy && (
                <p className={layout.lead}>
                  Mesa sem reentrada: quem fica sem fichas sai do jogo, e o último vence. Depois que
                  a partida começa, ninguém mais entra
                  {config.data &&
                    `, e os blinds sobem a cada ${formatWait(config.data.noRebuyLevelMs)}`}
                  .
                </p>
              )}
              {summary.revealHands && (
                <p className={layout.lead}>
                  Nesta mesa, no fim de cada mão, as cartas de todos abrem, inclusive de quem
                  desistiu.
                </p>
              )}
              {!buyIn && (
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
              )}
              {buyIn && wallet && (
                <>
                  <p>
                    Você aparece como <strong>{wallet.account.nickname}</strong>.
                  </p>
                  <BuyInField
                    buyIn={buyIn}
                    bigBlind={summary.bigBlind}
                    me={wallet}
                    value={amountText}
                    onChange={(v) => {
                      setAmountText(v)
                      seat.reset()
                    }}
                  />
                </>
              )}
              {elsewhere && (
                <p role="alert" className={styles.error}>
                  Você já está na {elsewhere.name}.{' '}
                  {buyIn
                    ? 'Saia dela antes de sentar aqui.'
                    : 'Saia dela para sentar em outra mesa pública.'}{' '}
                  <Link to={`/m/${elsewhere.code}`}>Voltar para a {elsewhere.name}</Link>
                </p>
              )}
              {seat.isError && !fieldError && !elsewhere && (
                <p role="alert" className={styles.error}>
                  {errorText(seat.error)}
                </p>
              )}
              {buyIn ? (
                <WalletAction me={me} range={range} disabled={seat.isPending || amount === null} />
              ) : (
                <>
                  <Button type="submit" size="xl" fullWidth disabled={seat.isPending}>
                    {summary.replacesBot ? 'Sentar na próxima mão' : 'Sentar na mesa'}
                  </Button>
                  <p className={layout.note}>
                    Você recebe {formatChips(summary.startingStack)} fichas que só valem nesta mesa.
                    Não precisa de conta.
                  </p>
                  {config.data?.accounts && me.data?.account === null && (
                    <SignInButtons size="md" googleText="Já tenho conta: entrar com Google" />
                  )}
                </>
              )}
              {start}
              <AdultNotice />
            </form>
          )}
        </div>
      </main>
    </div>
  )
}

/** Who created a table without rebuy may start it for the others. */
function StartWithoutSeat({ code }: { code: string }) {
  const start = useStartMatch(code)
  return (
    <>
      <Button
        variant="secondary"
        size="md"
        fullWidth
        disabled={start.isPending}
        onClick={() => {
          start.mutate()
        }}
      >
        Começar a partida sem jogar
      </Button>
      {start.isError && (
        <p role="alert" className={styles.error}>
          {errorText(start.error)}
        </p>
      )}
    </>
  )
}

/** Under the amount: sit, or what is missing to be able to. */
function WalletAction(props: {
  me: ReturnType<typeof useMe>
  range: BuyInRange | null
  disabled: boolean
}) {
  const { me, range, disabled } = props
  if (range) {
    return range.enough ? (
      <>
        <Button type="submit" size="xl" fullWidth disabled={disabled}>
          Sentar na mesa
        </Button>
        <p className={layout.note}>
          As fichas saem da sua carteira e voltam para ela quando você sair da mesa.
        </p>
      </>
    ) : (
      <Button to="/wallet" size="xl" fullWidth>
        Ir para a Carteira
      </Button>
    )
  }
  if (me.data) {
    return (
      <>
        <p>Esta mesa é só para contas e usa as fichas da carteira.</p>
        <SignInButtons size="xl" variant="primary" fullWidth />
      </>
    )
  }
  if (me.isError) {
    return (
      <>
        <p role="alert" className={styles.error}>
          Não deu para carregar seu saldo.
        </p>
        <Button
          variant="secondary"
          onClick={() => {
            void me.refetch()
          }}
        >
          Tentar de novo
        </Button>
      </>
    )
  }
  return <p role="status">Carregando seu saldo…</p>
}

function Gone({ scoreboard }: { scoreboard: ScoreRow[] | undefined }) {
  return (
    <Notice title="Convite inválido ou mesa fechada">
      {scoreboard && scoreboard.length > 0 && (
        <>
          <Champion rows={scoreboard} />
          <FinalScoreboard rows={scoreboard} />
        </>
      )}
    </Notice>
  )
}

/** The link of a private table that closed: the night, for anyone who has it. */
function GoneWithRecap({
  code,
  recap,
  scoreboard,
}: {
  code: string
  recap: Recap
  scoreboard: ScoreRow[]
}) {
  return (
    <div className="page-root">
      <TopBar active="none" />
      <main className={layout.main}>
        <div className={layout.stack}>
          <Champion rows={scoreboard} />
          <NightRecap code={code} recap={recap} scoreboard={scoreboard} />
          <FinalScoreboard rows={scoreboard} />
          <p>
            <Link to="/">Voltar ao Início</Link>
          </p>
        </div>
      </main>
    </div>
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

function Champion({ rows }: { rows: ScoreRow[] }) {
  const text = championText(rows)
  return text && <p className={layout.h1}>{text}</p>
}

export function FinalScoreboard({ rows }: { rows: ScoreRow[] }) {
  const ranked = isRanked(rows)
  const won = handsWonColumn(rows)
  return (
    <DataTable
      ariaLabel="Placar final"
      columns={[
        { label: 'Jogador' },
        { label: ranked ? 'Posição' : 'Stacks', align: 'right' },
        ...won.columns,
        { label: 'Pilha', align: 'right' },
        { label: 'Saldo', align: 'right' },
      ]}
      rows={rows.map((r) => [
        <>
          {r.isDeleted ? DELETED_ACCOUNT : r.nickname}
          {r.isBot && (
            <>
              {' '}
              <BotBadge />
            </>
          )}
        </>,
        ranked ? placeText(r) : r.buyIns,
        ...won.cell(r),
        formatChips(r.stack),
        formatNet(r.net),
      ])}
    />
  )
}
