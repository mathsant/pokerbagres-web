import { useQueryClient } from '@tanstack/react-query'
import { Fragment, useEffect, useRef, useState, type ReactNode } from 'react'
import { Link, Navigate, useNavigate, useSearchParams } from 'react-router'
import type {
  RejectReason,
  Revealed,
  Seat,
  TableStateMessage,
  Tournament,
} from '../../generated/messages'
import { ME, tableQueryKey, useConfig } from '../../shared/api/queries'
import type { SocketStatus } from '../../shared/api/socket'
import { copyText } from '../../shared/clipboard'
import { Brand } from '../../shared/components/Brand'
import { Button } from '../../shared/components/Button'
import { CardBackArt } from '../../shared/components/cardBack'
import { ChipStack } from '../../shared/components/ChipStack'
import { formatChips, inviteUrl } from '../../shared/format'
import { payoutPlace } from './animations/playMotions'
import type { ClockTotals } from './clock'
import { ActionBar } from './components/ActionBar'
import { AddBotDialog } from './components/AddBotDialog'
import { BotDialog } from './components/BotDialog'
import { ClosedNotice } from './components/ClosedNotice'
import { CustomizeTable } from './components/CustomizeTable'
import { Dialog } from './components/Dialog'
import { EmptySeat } from './components/EmptySeat'
import { HandCards } from './components/HandCards'
import { HandsPanel } from './components/HandsPanel'
import { CloseTableDialog, RemovePlayerDialog } from './components/HostSeatDialog'
import { LeaveMatchDialog } from './components/LeaveMatchDialog'
import { MatchBar, MatchWait } from './components/MatchBar'
import { MyBar, PlayerSeat, type TurnInfo } from './components/PlayerSeat'
import { PlayerDialog } from './components/PlayerDialog'
import { PotDisplay } from './components/PotDisplay'
import { ReactionAnnouncer } from './components/ReactionAnnouncer'
import { ReactionBubble } from './components/ReactionBubble'
import { ReactionPicker } from './components/ReactionPicker'
import { RevealedLabel } from './components/RevealedLabel'
import { RebuyPanel, WalletRebuyPanel } from './components/RebuyPanel'
import { ScoreboardPanel } from './components/ScoreboardPanel'
import { SitOutBanner } from './components/SitOutBanner'
import { LeaveTournamentDialog, StandingsPanel } from './components/StandingsPanel'
import { SoundButton } from './components/SoundButton'
import { TableTop } from './components/TableTop'
import { WallClock } from './components/WallClock'
import { TournamentBar, TournamentWait } from './components/TournamentBar'
import { handName, resultText } from './handName'
import { historyLine, rejectText, seatBadge } from './labels'
import { fit, geometry, screenPosition } from './layout'
import type { Frame } from './scene'
import { playSound, unlockSoundOnTouch } from './sound'
import { useTableStore, type Command } from './tableStore'
import { backArt } from './themes/catalog'
import { pageLook } from './themes/look'
import { useThemeStore } from './themes/themeStore'
import { useScenePlayer } from './useScenePlayer'
import { useTableSocket } from './useTableSocket'
import styles from './TablePage.module.css'

/** Size of the window, kept up to date. */
function useViewport() {
  const [size, setSize] = useState(() => ({ w: window.innerWidth, h: window.innerHeight }))
  useEffect(() => {
    const onResize = () => {
      setSize({ w: window.innerWidth, h: window.innerHeight })
    }
    window.addEventListener('resize', onResize)
    return () => {
      window.removeEventListener('resize', onResize)
    }
  }, [])
  return size
}

/** "Bia desistiu: um par de reis"; without a name, the player's own hand. */
function revealedText(r: Revealed, name: string | null, gaveUp = ' desistiu'): string | undefined {
  const who = name === null ? (r.folded ? 'Desistiu' : 'Você') : name + (r.folded ? gaveUp : '')
  return r.rank ? `${who}: ${handName(r.rank)}` : who
}

/** Where the result of a tournament is. */
function resultPath(tour: Tournament | null, code: string): string {
  return tour?.isLeague ? `/league/result/${code}` : `/sit-and-go/${code}`
}

/** The live table: connects, feeds the store and draws the last state. */
export function TablePage({ code }: { code: string }) {
  useTableSocket(code)
  const view = useTableStore((s) => s.view)
  const status = useTableStore((s) => s.status)
  const ending = useTableStore((s) => s.ending)
  const rejected = useTableStore((s) => s.rejected)
  const receivedAt = useTableStore((s) => s.receivedAt)
  const clockTotals = useTableStore((s) => s.clockTotals)
  const send = useTableStore((s) => s.send)
  const frame = useTableStore((s) => s.scene?.frames[s.scene.index] ?? null)
  const setReactionInterval = useTableStore((s) => s.setReactionInterval)
  const inScene = useTableStore((s) => s.scene !== null)
  const [params] = useSearchParams()
  const config = useConfig()
  const queryClient = useQueryClient()

  // Left the table, or the server refused the connection: the invite page decides what to show.
  // Someone waiting for a bot's seat has no seat yet but stays (spec 003), and
  // who is out of a match may watch it (spec 017).
  const gone =
    (view !== null &&
      view.you.seat < 0 &&
      view.you.status !== 'waiting' &&
      !view.match?.yourPosition) ||
    (status === 'closed' && ending === null) ||
    ending?.kind === 'seat_lost'
  useEffect(() => {
    if (gone) void queryClient.invalidateQueries({ queryKey: tableQueryKey(code) })
  }, [gone, code, queryClient])

  // The balance never comes by the socket: it is asked again whenever chips may
  // have moved between the wallet and the table (spec 006, RF-022).
  const isWallet = view?.table.chipKind === 'wallet'
  const myStatus = view?.you.status
  const saving = view?.table.saving
  useEffect(() => {
    if (isWallet) void queryClient.invalidateQueries({ queryKey: ME })
  }, [isWallet, gone, ending, myStatus, saving, rejected, queryClient])

  const reactionInterval = config.data?.reactionIntervalMs
  useEffect(() => {
    if (reactionInterval !== undefined) setReactionInterval(reactionInterval)
  }, [reactionInterval, setReactionInterval])

  useEffect(unlockSoundOnTouch, [])
  // One call per turn, even with the page hidden (RF-022).
  const turnKey =
    view?.clock && view.clock.seat === view.you.seat
      ? `${view.table.handSeq}:${view.hand?.history.length ?? 0}`
      : null
  useEffect(() => {
    if (turnKey !== null) playSound('turn')
  }, [turnKey])

  // The result comes after the end of the hand was seen (spec 008, RF-027).
  if (view?.tournament) {
    const out = view.you.status === 'busted' && view.table.phase !== 'showdown_pause' && !inScene
    if (ending?.kind === 'closed' || (out && !params.has('watch'))) {
      return <Navigate to={resultPath(view.tournament, code)} replace />
    }
  }
  if (ending) {
    const me = view?.seats.find((s) => s?.seat === view.you.seat)?.nickname
    return ending.kind === 'closed' ? (
      <ClosedNotice
        kind="closed"
        code={code}
        scoreboard={ending.scoreboard}
        recap={ending.recap}
        me={me}
        wallet={isWallet}
      />
    ) : (
      <ClosedNotice kind={ending.kind} />
    )
  }
  if (!view) {
    return (
      <div className={styles.connecting} role="status">
        Conectando à mesa…
      </div>
    )
  }
  const startingStack = config.data ? view.table.bigBlind * config.data.startingStackBB : undefined
  const botStack = config.data ? view.table.bigBlind * config.data.botStackBB : undefined
  return (
    <TableScreen
      code={code}
      view={view}
      frame={frame}
      status={status}
      rejected={rejected}
      receivedAt={receivedAt}
      clockTotals={clockTotals}
      startingStack={startingStack}
      botStack={botStack}
      send={send}
    />
  )
}

interface ScreenProps {
  code: string
  /** The last state of the server. */
  view: TableStateMessage
  /** What to draw instead while a scene runs. */
  frame?: Frame | null
  status: SocketStatus
  rejected: RejectReason | null
  receivedAt: number
  clockTotals: ClockTotals | null
  startingStack: number | undefined
  botStack: number | undefined
  send: (cmd: Command) => void
}

/**
 * Draws the table as the frame shows it, or the last state without one. The
 * turn, the buttons and the messages always come from the last state.
 */
export function TableScreen(props: ScreenProps) {
  const { code, view, status, rejected, receivedAt, clockTotals, startingStack, botStack, send } =
    props
  const frame = props.frame ?? null
  const viewport = useViewport()
  const { mode, scale, top } = fit(viewport.w, viewport.h)
  const g = geometry(mode)
  const [copied, setCopied] = useState(false)
  const [dialog, setDialog] = useState<'score' | 'menu' | 'close' | 'hands' | 'leave' | null>(null)
  const [person, setPerson] = useState<Seat | null>(null)
  const [botSeatAt, setBotSeatAt] = useState<number | null>(null)
  const [addingAt, setAddingAt] = useState<number | null>(null)

  // The look of the table, only for this person (spec 012).
  const theme = useThemeStore((s) => s.theme)
  const back = backArt(theme.cardBack)
  useEffect(() => {
    // Before the first card is dealt.
    if (back) new Image().src = back
  }, [back])
  const [customizing, setCustomizing] = useState(false)
  // The button that opens the screen, or the menu it is in: the focus goes back to it.
  const opener = useRef<HTMLButtonElement>(null)
  const wasCustomizing = useRef(false)
  useEffect(() => {
    if (wasCustomizing.current && !customizing) opener.current?.focus()
    wasCustomizing.current = customizing
  }, [customizing])

  // Leaving a tournament: the page goes once the server says they are away.
  const [leaving, setLeaving] = useState(false)
  const navigate = useNavigate()
  const away = view.you.status === 'sitting_out'
  const lobby = view.tournament?.isLeague ? '/league' : '/sit-and-go'
  useEffect(() => {
    if (leaving && away) void navigate(lobby)
  }, [leaving, away, lobby, navigate])

  const root = useRef<HTMLDivElement>(null)
  useScenePlayer(root, mode)
  const handNames = useTableStore((s) => s.handNames)
  const hands = useTableStore((s) => s.hands)
  const muted = useTableStore((s) => s.muted)
  const toggleMuted = useTableStore((s) => s.toggleMuted)
  const becameHost = useTableStore((s) => s.becameHost)
  const dismissBecameHost = useTableStore((s) => s.dismissBecameHost)

  useEffect(() => {
    if (!copied) return
    const id = setTimeout(() => {
      setCopied(false)
    }, 2000)
    return () => {
      clearTimeout(id)
    }
  }, [copied])

  const { you, clock } = view
  // At a public table the host takes care of the bots only (spec 005, RF-021).
  const rulesTable = you.isHost && view.table.visibility !== 'public'
  const wallet = view.table.chipKind === 'wallet'
  const tour = view.tournament
  const { match } = view
  // From here on no one enters and no one gets more chips (spec 017).
  const started = !!match && match.status !== 'waiting' && match.status !== 'starting'
  const canInvite = !tour && !started
  const canAddBots = you.isHost && !wallet && !started
  const leave = () => {
    if (match && match.yourPosition > 0) {
      void navigate('/')
      return
    }
    setDialog(tour || started ? 'leave' : null)
    if (!tour && !started) send({ type: 'leave' })
  }
  const scoreName = tour || started ? 'Classificação' : 'Placar'
  const canClose = rulesTable && !view.table.closing
  const shown = frame?.view ?? view
  const { table, hand } = shown
  const deal = frame?.deal ?? 'up'
  const folding = frame?.folding ?? []
  const payouts = frame?.payouts ?? []
  // The chips left the pot: it stays empty until the next hand.
  const paid = hand?.result != null && (!frame || payouts.length > 0)
  const turningSeats = new Set<number>()
  const turningBoard = new Set<number>()
  for (const m of frame?.motions ?? []) {
    if (m.kind === 'flipMine') turningSeats.add(you.seat)
    if (m.kind === 'reveal') turningSeats.add(m.seat)
    if (m.kind === 'flipBoard') turningBoard.add(m.card)
  }
  // The list must not tell the end before the table does (RF-032).
  const ended = view.hand?.result && !hand?.result ? hands.slice(1) : hands
  // The bot of the open dialog, as the last state shows it (it may have left).
  const botSeat = botSeatAt === null ? null : (view.seats[botSeatAt] ?? null)
  const mySeat = you.seat
  const me = shown.seats.find((s) => s?.seat === mySeat) ?? null
  // Who is out of a tournament or match only watches.
  const canReact = me !== null && !((tour || started) && you.status === 'busted')
  const nameOf = (seat: number) =>
    handNames[seat] ?? shown.seats[seat]?.nickname ?? `Lugar ${seat + 1}`
  const copyInvite = () => {
    void copyText(inviteUrl(code)).then(setCopied)
  }

  const turnOf = (seat: number): TurnInfo | undefined =>
    clock && clockTotals && clock.seat === seat
      ? { clock, totals: clockTotals, receivedAt }
      : undefined

  const winning = new Set<string>()
  for (const pot of hand?.result?.pots ?? []) {
    for (const w of pot.winners) for (const c of w.rank?.cards ?? []) winning.add(c)
  }

  // Players with chips who are not sitting out; the server decides when a hand starts.
  const able = view.seats.filter((s) => s?.status === 'active' && s.stack > 0).length
  let message: ReactNode = null
  if (table.phase === 'waiting' && tour) {
    message = (
      <TournamentWait tournament={tour} receivedAt={receivedAt} started={table.handSeq > 0} />
    )
  } else if (table.phase === 'waiting' && match && (started || match.players >= 2)) {
    message = <MatchWait match={match} receivedAt={receivedAt} />
  } else if (table.phase === 'waiting') {
    message =
      canAddBots && able < 2
        ? 'Adicione um bot para jogar'
        : 'Esperando jogadores. Mande o convite para mais gente.'
  } else if (hand?.result) message = resultText(hand.result, nameOf, mySeat)

  const actedThisStreet = new Set(
    (hand?.history ?? []).filter((h) => h.street === hand?.street).map((h) => h.seat),
  )
  const streetBets = shown.seats.reduce((sum, s) => sum + (s?.streetBet ?? 0), 0)
  const dealerPos = hand ? screenPosition(table.dealerSeat, mySeat, table.seatCount) : null
  const bestHand = shown.you.bestHand
  const handText = bestHand && deal === 'up' ? handName(bestHand) : undefined
  const myCards = shown.you.holeCards ?? []
  // Every dealt hand, once it ended, at a table that reveals them (spec 011).
  const revealed = new Map(hand?.result?.revealed?.map((r) => [r.seat, r]))
  // The player may have just sat where someone left.
  const atMyPlace = revealed.get(mySeat)
  const notMine = myCards.length === 0 ? atMyPlace : undefined
  const showMyCards =
    myCards.length > 0 &&
    deal !== 'none' &&
    (me?.inHand || folding.includes(mySeat) || atMyPlace !== undefined)

  // Nothing to say of a hand the player won before the flop.
  const mineRevealed =
    atMyPlace && (notMine || atMyPlace.folded || atMyPlace.rank)
      ? revealedText(atMyPlace, notMine ? atMyPlace.nickname : null)
      : undefined

  const myBar = me && (
    <MyBar
      seat={me}
      mode={mode}
      turn={turnOf(mySeat)}
      handText={atMyPlace ? undefined : handText}
      revealed={mineRevealed}
      badge={
        tour || started
          ? seatBadge(me, true)
          : me.leavingAfterHand
            ? 'Sai após a mão'
            : me.connected
              ? null
              : 'Desconectado'
      }
    >
      <ReactionBubble seat={mySeat} />
    </MyBar>
  )

  const blinds = `Blinds ${formatChips(table.smallBlind)}/${formatChips(table.bigBlind)}`
  const reminder = table.revealHands && (
    <span className={styles.reminder}>Mãos reveladas no fim</span>
  )
  const reconnecting = status !== 'open' && (
    <span className={styles.reconnecting} role="status">
      Reconectando…
    </span>
  )

  const page = (
    <div
      ref={root}
      className={[styles.page, mode].join(' ')}
      style={pageLook(theme, mode)}
      data-look=""
      data-scene={frame ? '' : undefined}
      inert={customizing}
    >
      <header className={styles.top}>
        {mode === 'desk' ? (
          <>
            <Link to="/" className={styles.brand}>
              <Brand className={styles.logo} />
            </Link>
            <h1 className={styles.name}>{table.name}</h1>
            <span className={styles.blinds}>{blinds}</span>
            {reminder}
            {reconnecting}
            <nav className={styles.nav} aria-label="Mesa">
              {canInvite && (
                <button type="button" onClick={copyInvite}>
                  {copied ? 'Link copiado' : 'Copiar convite'}
                </button>
              )}
              <SoundButton />
              <button
                type="button"
                ref={opener}
                onClick={() => {
                  setCustomizing(true)
                }}
                aria-haspopup="dialog"
              >
                Personalizar
              </button>
              <button
                type="button"
                onClick={() => {
                  setDialog('score')
                }}
              >
                {scoreName}
              </button>
              {canClose && (
                <button
                  type="button"
                  onClick={() => {
                    setDialog('close')
                  }}
                >
                  Fechar mesa
                </button>
              )}
              <button type="button" className={styles.ghost} onClick={leave}>
                Sair da mesa
              </button>
            </nav>
          </>
        ) : (
          <>
            <div className={styles.titles}>
              <h1 className={styles.name}>{table.name}</h1>
              <span className={styles.blinds}>{blinds}</span>
              {reminder}
            </div>
            {reconnecting}
            <nav className={styles.nav} aria-label="Mesa">
              <SoundButton />
              {canInvite && (
                <button type="button" onClick={copyInvite}>
                  {copied ? 'Copiado' : 'Convidar'}
                </button>
              )}
              <button
                type="button"
                ref={opener}
                onClick={() => {
                  setDialog('menu')
                }}
                aria-haspopup="dialog"
              >
                Menu
              </button>
            </nav>
          </>
        )}
      </header>

      {tour && <TournamentBar tournament={tour} receivedAt={receivedAt} />}
      {match && <MatchBar match={match} receivedAt={receivedAt} />}

      <main className={styles.stage} aria-label="Mesa de poker">
        <div
          className={styles.zone}
          style={{
            width: g.w,
            height: g.h,
            top,
            left: (viewport.w - g.w * scale) / 2,
            transform: `scale(${scale})`,
          }}
        >
          <WallClock table={view.table} receivedAt={receivedAt} mode={mode} />
          <TableTop
            mode={mode}
            board={hand?.board ?? []}
            boardDown={frame?.boardDown}
            turning={turningBoard}
            winning={winning}
            dealer={dealerPos}
            table={theme.table}
          />

          {shown.seats.map((seat, i) => {
            const pos = screenPosition(i, mySeat, table.seatCount)
            if (pos === 0 && mySeat >= 0) return null
            if (!seat) {
              if (started) return null // no one can sit there any more
              return (
                <EmptySeat
                  key={i}
                  position={pos}
                  mode={mode}
                  copied={copied}
                  onCopy={copyInvite}
                  onAddBot={
                    canAddBots
                      ? () => {
                          setAddingAt(i)
                        }
                      : undefined
                  }
                />
              )
            }
            // Who left is still drawn until the scene ends, but cannot be chosen.
            const now = view.seats[i]
            const here = now?.playerId === seat.playerId ? now : null
            const choose = !here
              ? undefined
              : !here.bot
                ? () => {
                    setPerson(here)
                  }
                : you.isHost
                  ? () => {
                      setBotSeatAt(i)
                    }
                  : undefined
            return (
              <PlayerSeat
                key={i}
                seat={seat}
                position={pos}
                mode={mode}
                turn={turnOf(i)}
                actedThisStreet={actedThisStreet.has(i)}
                hideTag={revealed.has(i)}
                tournament={tour !== null || started}
                onSelect={choose}
                selectLabel={
                  seat.bot
                    ? 'Mudar ou remover'
                    : rulesTable
                      ? 'Silenciar ou tirar da mesa'
                      : 'Silenciar reações'
                }
              >
                <ReactionBubble seat={i} />
              </PlayerSeat>
            )
          })}

          {shown.seats.map((seat, i) => {
            if (i === mySeat || deal === 'none' || revealed.has(i)) return null
            if (!seat || (!seat.inHand && !folding.includes(i))) return null
            return (
              <HandCards
                key={`c${i}`}
                seat={i}
                label={`Cartas de ${seat.nickname}`}
                position={screenPosition(i, mySeat, table.seatCount)}
                mode={mode}
                faces={seat.holeCards}
                turning={turningSeats.has(i)}
                winning={winning}
              />
            )
          })}

          {[...revealed.values()].map((r) => {
            if (r.seat === mySeat && !notMine) return null
            const position = screenPosition(r.seat, mySeat, table.seatCount)
            return (
              <Fragment key={`c${r.seat}`}>
                <HandCards
                  seat={r.seat}
                  label={`Cartas de ${revealedText(r, r.nickname, ', desistiu')}`}
                  position={position}
                  mode={mode}
                  mine={r.seat === mySeat}
                  faces={r.holeCards}
                  turning={turningSeats.has(r.seat)}
                  winning={winning}
                  folded={r.folded}
                />
                <RevealedLabel
                  hand={r}
                  position={position}
                  mode={mode}
                  samePlate={shown.seats[r.seat]?.nickname === r.nickname}
                />
              </Fragment>
            )
          })}

          {shown.seats.map((seat, i) => {
            if (!seat || seat.streetBet <= 0) return null
            const [x, y] = g.bets[screenPosition(i, mySeat, table.seatCount)] ?? [0, 0]
            return (
              <div key={`b${i}`} className={styles.bet} style={{ left: x, top: y }}>
                <div className={styles.pile} data-motion={`bet-${i}`}>
                  <ChipStack amount={seat.streetBet} width={g.betStack} />
                  <span className={styles.betAmount}>{formatChips(seat.streetBet)}</span>
                </div>
              </div>
            )
          })}

          {payouts.map(({ seat, amount }) => {
            const pos = screenPosition(seat, mySeat, table.seatCount)
            const [left, y] = payoutPlace(g, pos, seat === mySeat)
            return (
              <div key={`w${seat}`} className={styles.payout} style={{ left, top: y }}>
                <div data-motion={`pay-${seat}`}>
                  <ChipStack amount={amount} width={g.potStack} />
                </div>
              </div>
            )
          })}

          {hand && (
            <PotDisplay
              mode={mode}
              table={theme.table}
              amount={paid ? null : hand.potTotal}
              chipsAmount={paid ? 0 : hand.potTotal - streetBets}
              pots={hand.pots}
              overCards={
                mode === 'desk' &&
                shown.seats.some(
                  (s, i) =>
                    (s?.holeCards || revealed.has(i)) &&
                    i !== mySeat &&
                    screenPosition(i, mySeat, table.seatCount) === 3,
                )
              }
            />
          )}

          <p
            className={styles.message}
            style={{ left: g.message[0], top: g.message[1], width: g.message[2] }}
            aria-live="polite"
          >
            {message && <span>{message}</span>}
          </p>

          {showMyCards && (
            <HandCards
              seat={mySeat}
              label="Suas cartas"
              position={0}
              mode={mode}
              mine
              faces={deal === 'up' ? myCards : null}
              turning={turningSeats.has(mySeat)}
              winning={winning}
              folded={atMyPlace?.folded}
            />
          )}

          {mode === 'mob' && canReact && (
            <div className={styles.reactMobile}>
              <ReactionPicker />
            </div>
          )}

          {mode === 'desk' && myBar && <div className={styles.myBarDesk}>{myBar}</div>}
        </div>
      </main>

      {mode === 'desk' && (
        <div className={styles.tools}>
          <button
            type="button"
            onClick={() => {
              setDialog('hands')
            }}
          >
            Últimas mãos
          </button>
          {canReact && <ReactionPicker />}
        </div>
      )}
      <ReactionAnnouncer />

      {mode === 'desk' && hand && hand.history.length > 0 && (
        <ol className={styles.log} aria-label="Últimas ações">
          {hand.history.slice(-4).map((h, k) => (
            <li key={k}>{historyLine(nameOf(h.seat), h.type, h.amount)}</li>
          ))}
        </ol>
      )}

      <section className={styles.hud} aria-label="Suas ações">
        {mode === 'mob' && myBar}
        {becameHost && (
          <div className={styles.hostNotice} role="status">
            <span>Agora você cuida dos bots desta mesa</span>
            <Button size="sm" variant="secondary" onClick={dismissBecameHost}>
              Entendi
            </Button>
          </div>
        )}
        {rejected && (
          <p className={styles.rejected} role="alert">
            {rejectText(rejected)}
          </p>
        )}
        {you.legal && (
          <ActionBar
            key={`${view.table.handSeq}:${view.hand?.history.length ?? 0}`}
            legal={you.legal}
            potTotal={view.hand?.potTotal ?? 0}
            mode={mode}
            onAction={(action, amount) => {
              send({ type: 'player_action', action, ...(amount === undefined ? {} : { amount }) })
            }}
          />
        )}
        {view.table.closing && (
          <p className={styles.waitingNotice} role="status">
            A mesa fecha ao fim desta mão
          </p>
        )}
        {view.table.saving && (
          <p className={styles.waitingNotice} role="status">
            Salvando a mesa. O jogo segue em instantes
          </p>
        )}
        {match?.canStart && (
          <div className={styles.hostNotice}>
            <span>Quando começar, ninguém mais entra</span>
            <Button
              size="sm"
              onClick={() => {
                send({ type: 'start_match' })
              }}
            >
              Começar
            </Button>
          </div>
        )}
        {match &&
          match.yourPosition > 0 &&
          you.seat < 0 &&
          shown.table.phase !== 'showdown_pause' && (
            <div className={styles.hostNotice} role="status">
              <span>Você terminou em {match.yourPosition}º lugar e está assistindo</span>
              <Button size="sm" variant="secondary" to="/">
                Voltar ao Início
              </Button>
            </div>
          )}
        {shown.you.status === 'busted' && wallet && !match && !view.table.closing && (
          <WalletRebuyPanel
            code={code}
            onRebuy={(amount) => {
              send({ type: 'rebuy', amount })
            }}
          />
        )}
        {tour && shown.you.status === 'busted' && shown.table.phase !== 'showdown_pause' && (
          <div className={styles.hostNotice}>
            <span>Você foi eliminado e está assistindo</span>
            <Button size="sm" variant="secondary" to={resultPath(tour, code)}>
              Ver resultado
            </Button>
          </div>
        )}
        {shown.you.status === 'busted' && !wallet && !tour && !match && (
          <RebuyPanel
            amount={startingStack}
            onRebuy={() => {
              send({ type: 'rebuy' })
            }}
          />
        )}
        {you.status === 'waiting' && (
          <p className={styles.waitingNotice} role="status">
            Você entra na próxima mão, no lugar de um bot
          </p>
        )}
        {you.status === 'sitting_out' && (
          <SitOutBanner
            tournament={tour !== null || started}
            onSitBack={() => {
              send({ type: 'sit_back' })
            }}
          />
        )}
      </section>

      {dialog === 'score' && tour && (
        <StandingsPanel
          // Not the last state: it would tell the end before the table does.
          tournament={shown.tournament ?? tour}
          onClose={() => {
            setDialog(null)
          }}
        />
      )}
      {dialog === 'leave' && match && (
        <LeaveMatchDialog
          wallet={wallet}
          onLeave={() => {
            setDialog(null)
            send({ type: 'leave' })
          }}
          onClose={() => {
            setDialog(null)
          }}
        />
      )}
      {dialog === 'leave' && tour && (
        <LeaveTournamentDialog
          out={you.status === 'busted'}
          isLeague={tour.isLeague}
          onLeave={() => {
            setDialog(null)
            if (you.status === 'active') {
              send({ type: 'leave' })
              setLeaving(true)
            } else {
              void navigate(lobby)
            }
          }}
          onClose={() => {
            setDialog(null)
          }}
        />
      )}
      {dialog === 'score' && !tour && (
        <ScoreboardPanel
          rows={shown.scoreboard}
          me={me?.nickname}
          title={scoreName}
          onClose={() => {
            setDialog(null)
          }}
        />
      )}
      {dialog === 'hands' && (
        <HandsPanel
          hands={ended}
          myTurn={you.legal !== undefined}
          onClose={() => {
            setDialog(null)
          }}
        />
      )}
      {dialog === 'close' && (
        <CloseTableDialog
          wallet={wallet}
          onCloseTable={() => {
            send({ type: 'close_table' })
          }}
          onClose={() => {
            setDialog(null)
          }}
        />
      )}
      {dialog === 'menu' && (
        <Dialog
          title="Mesa"
          onClose={() => {
            setDialog(null)
          }}
        >
          <div className={styles.menu}>
            <button
              type="button"
              onClick={() => {
                setDialog('score')
              }}
            >
              {scoreName}
            </button>
            <button
              type="button"
              onClick={() => {
                setDialog('hands')
              }}
            >
              Últimas mãos
            </button>
            <button
              type="button"
              onClick={() => {
                setDialog(null)
                setCustomizing(true)
              }}
            >
              Personalizar
            </button>
            {canClose && (
              <button
                type="button"
                onClick={() => {
                  setDialog('close')
                }}
              >
                Fechar mesa
              </button>
            )}
            <button type="button" onClick={leave}>
              Sair da mesa
            </button>
          </div>
        </Dialog>
      )}
      {addingAt !== null && (
        <AddBotDialog
          stack={botStack}
          onAdd={(level) => {
            send({ type: 'add_bot', seat: addingAt, level })
          }}
          onClose={() => {
            setAddingAt(null)
          }}
        />
      )}
      {botSeat?.bot && (
        <BotDialog
          nickname={botSeat.nickname}
          level={botSeat.bot.level}
          leaving={botSeat.leavingAfterHand}
          onLevel={(level) => {
            send({ type: 'set_bot_level', seat: botSeat.seat, level })
          }}
          onRemove={() => {
            send({ type: 'remove_bot', seat: botSeat.seat })
          }}
          onKeep={() => {
            send({ type: 'keep_bot', seat: botSeat.seat })
          }}
          onClose={() => {
            setBotSeatAt(null)
          }}
        />
      )}
      {person && rulesTable && (
        <RemovePlayerDialog
          wallet={wallet}
          nickname={person.nickname}
          muted={muted.includes(person.playerId)}
          onToggleMuted={() => {
            toggleMuted(person.playerId)
          }}
          onRemove={() => {
            send({ type: 'remove_player', seat: person.seat })
          }}
          onClose={() => {
            setPerson(null)
          }}
        />
      )}
      {person && !rulesTable && (
        <PlayerDialog
          nickname={person.nickname}
          muted={muted.includes(person.playerId)}
          onToggleMuted={() => {
            toggleMuted(person.playerId)
          }}
          onClose={() => {
            setPerson(null)
          }}
        />
      )}
    </div>
  )
  return (
    <CardBackArt value={back}>
      {page}
      {/* Outside the page: its cards must not move with the ones of the table. */}
      {customizing && (
        <CustomizeTable
          mode={mode}
          turn={mySeat >= 0 ? turnOf(mySeat) : undefined}
          reconnecting={status !== 'open'}
          onClose={() => {
            setCustomizing(false)
          }}
        />
      )}
    </CardBackArt>
  )
}
