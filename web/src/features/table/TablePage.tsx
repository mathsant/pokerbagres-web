import { useQueryClient } from '@tanstack/react-query'
import { useEffect, useState } from 'react'
import { Link } from 'react-router'
import type { RejectReason, Seat, TableStateMessage } from '../../generated/messages'
import { tableQueryKey, useConfig } from '../../shared/api/queries'
import type { SocketStatus } from '../../shared/api/socket'
import { copyText } from '../../shared/clipboard'
import { ChipStack } from '../../shared/components/ChipStack'
import { PlayingCard } from '../../shared/components/PlayingCard'
import { formatChips, inviteUrl } from '../../shared/format'
import type { ClockTotals } from './clock'
import { ActionBar } from './components/ActionBar'
import { AddBotDialog } from './components/AddBotDialog'
import { BotDialog } from './components/BotDialog'
import { ClosedNotice } from './components/ClosedNotice'
import { Dialog } from './components/Dialog'
import { EmptySeat } from './components/EmptySeat'
import { CloseTableDialog, RemovePlayerDialog } from './components/HostSeatDialog'
import { MyBar, PlayerSeat, type TurnInfo } from './components/PlayerSeat'
import { PotDisplay } from './components/PotDisplay'
import { RebuyPanel } from './components/RebuyPanel'
import { ScoreboardPanel } from './components/ScoreboardPanel'
import { SitOutBanner } from './components/SitOutBanner'
import { TableTop } from './components/TableTop'
import { handName, resultText } from './handName'
import { historyLine, rejectText } from './labels'
import { fit, geometry, screenPosition } from './layout'
import { useTableStore, type Command } from './tableStore'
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
  const config = useConfig()
  const queryClient = useQueryClient()

  // Left the table, or the server refused the connection: the invite page decides what to show.
  // Someone waiting for a bot's seat has no seat yet but stays (spec 003).
  const gone =
    (view !== null && view.you.seat < 0 && view.you.status !== 'waiting') ||
    (status === 'closed' && ending === null)
  useEffect(() => {
    if (gone) void queryClient.invalidateQueries({ queryKey: tableQueryKey(code) })
  }, [gone, code, queryClient])

  if (ending) {
    const me = view?.seats.find((s) => s?.seat === view.you.seat)?.nickname
    return ending.kind === 'closed' ? (
      <ClosedNotice kind="closed" scoreboard={ending.scoreboard} me={me} />
    ) : (
      <ClosedNotice kind="removed" />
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
  view: TableStateMessage
  status: SocketStatus
  rejected: RejectReason | null
  receivedAt: number
  clockTotals: ClockTotals | null
  startingStack: number | undefined
  botStack: number | undefined
  send: (cmd: Command) => void
}

/** Draws one table_state as it is, without animation (RF-036). */
export function TableScreen(props: ScreenProps) {
  const { code, view, status, rejected, receivedAt, clockTotals, startingStack, botStack, send } =
    props
  const viewport = useViewport()
  const { mode, scale, top } = fit(viewport.w, viewport.h)
  const g = geometry(mode)
  const [copied, setCopied] = useState(false)
  const [dialog, setDialog] = useState<'score' | 'menu' | 'close' | null>(null)
  const [removing, setRemoving] = useState<Seat | null>(null)
  const [botSeatAt, setBotSeatAt] = useState<number | null>(null)
  const [addingAt, setAddingAt] = useState<number | null>(null)

  useEffect(() => {
    if (!copied) return
    const id = setTimeout(() => {
      setCopied(false)
    }, 2000)
    return () => {
      clearTimeout(id)
    }
  }, [copied])

  const { table, you, hand, clock } = view
  // The bot of the open dialog, as the last state shows it (it may have left).
  const botSeat = botSeatAt === null ? null : (view.seats[botSeatAt] ?? null)
  const mySeat = you.seat
  const me = view.seats.find((s) => s?.seat === mySeat) ?? null
  const nameOf = (seat: number) => view.seats[seat]?.nickname ?? `Lugar ${seat + 1}`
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
  let message: string | null = null
  if (table.phase === 'waiting') {
    message =
      you.isHost && able < 2
        ? 'Adicione um bot para jogar'
        : 'Esperando jogadores. Mande o convite para mais gente.'
  } else if (hand?.result) message = resultText(hand.result, nameOf, mySeat)

  const actedThisStreet = new Set(
    (hand?.history ?? []).filter((h) => h.street === hand?.street).map((h) => h.seat),
  )
  const streetBets = view.seats.reduce((sum, s) => sum + (s?.streetBet ?? 0), 0)
  const dealerPos = hand ? screenPosition(table.dealerSeat, mySeat, table.seatCount) : null
  const handText = you.bestHand ? handName(you.bestHand) : undefined

  const myBar = me && (
    <MyBar
      nickname={me.nickname}
      stack={me.stack}
      allIn={me.allIn && me.inHand}
      mode={mode}
      turn={turnOf(mySeat)}
      handText={handText}
      badge={me.leavingAfterHand ? 'Sai após a mão' : me.connected ? null : 'Desconectado'}
    />
  )

  const blinds = `Blinds ${formatChips(table.smallBlind)}/${formatChips(table.bigBlind)}`
  const reconnecting = status !== 'open' && (
    <span className={styles.reconnecting} role="status">
      Reconectando…
    </span>
  )

  return (
    <div className={[styles.page, mode].join(' ')}>
      <header className={styles.top}>
        {mode === 'desk' ? (
          <>
            <Link to="/" className={styles.brand}>
              PokerBagres
            </Link>
            <h1 className={styles.name}>{table.name}</h1>
            <span className={styles.blinds}>{blinds}</span>
            {reconnecting}
            <nav className={styles.nav} aria-label="Mesa">
              <button type="button" onClick={copyInvite}>
                {copied ? 'Link copiado' : 'Copiar convite'}
              </button>
              <button
                type="button"
                onClick={() => {
                  setDialog('score')
                }}
              >
                Placar
              </button>
              {you.isHost && (
                <button
                  type="button"
                  onClick={() => {
                    setDialog('close')
                  }}
                >
                  Fechar mesa
                </button>
              )}
              <button
                type="button"
                className={styles.ghost}
                onClick={() => {
                  send({ type: 'leave' })
                }}
              >
                Sair da mesa
              </button>
            </nav>
          </>
        ) : (
          <>
            <div className={styles.titles}>
              <h1 className={styles.name}>{table.name}</h1>
              <span className={styles.blinds}>{blinds}</span>
            </div>
            {reconnecting}
            <nav className={styles.nav} aria-label="Mesa">
              <button type="button" onClick={copyInvite}>
                {copied ? 'Copiado' : 'Convidar'}
              </button>
              <button
                type="button"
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
          <TableTop mode={mode} board={hand?.board ?? []} winning={winning} dealer={dealerPos} />

          {view.seats.map((seat, i) => {
            const pos = screenPosition(i, mySeat, table.seatCount)
            if (pos === 0 && mySeat >= 0) return null
            if (!seat) {
              return (
                <EmptySeat
                  key={i}
                  position={pos}
                  mode={mode}
                  copied={copied}
                  onCopy={copyInvite}
                  onAddBot={
                    you.isHost
                      ? () => {
                          setAddingAt(i)
                        }
                      : undefined
                  }
                />
              )
            }
            return (
              <PlayerSeat
                key={i}
                seat={seat}
                position={pos}
                mode={mode}
                turn={turnOf(i)}
                actedThisStreet={actedThisStreet.has(i)}
                onSelect={
                  you.isHost
                    ? () => {
                        if (seat.bot) setBotSeatAt(i)
                        else setRemoving(seat)
                      }
                    : undefined
                }
              />
            )
          })}

          {view.seats.map((seat, i) => {
            if (!seat?.inHand || i === mySeat) return null
            const pos = screenPosition(i, mySeat, table.seatCount)
            const [x, y] = g.cards[pos] ?? [0, 0]
            const faces = seat.holeCards
            return (
              <div
                key={`c${i}`}
                className={styles.hand}
                style={{
                  left: x - g.otherCard - 2,
                  top: y - (g.otherCard * 1.4) / 2,
                  transform: faces ? undefined : `scaleY(${g.flat})`,
                }}
                role="group"
                aria-label={`Cartas de ${seat.nickname}`}
              >
                {faces
                  ? faces.map((c) => (
                      <PlayingCard key={c} card={c} width={g.otherCard} glow={winning.has(c)} />
                    ))
                  : [0, 1].map((k) => <PlayingCard key={k} width={g.otherCard} />)}
              </div>
            )
          })}

          {view.seats.map((seat, i) => {
            if (!seat || seat.streetBet <= 0) return null
            const [x, y] = g.bets[screenPosition(i, mySeat, table.seatCount)] ?? [0, 0]
            return (
              <div key={`b${i}`} className={styles.bet} style={{ left: x, top: y }}>
                <ChipStack amount={seat.streetBet} width={g.betStack} />
                <span className={styles.betAmount}>{formatChips(seat.streetBet)}</span>
              </div>
            )
          })}

          {hand && (
            <PotDisplay
              mode={mode}
              amount={hand.potTotal}
              chipsAmount={hand.potTotal - streetBets}
              pots={hand.pots}
            />
          )}

          <p
            className={styles.message}
            style={{ left: g.message[0], top: g.message[1], width: g.message[2] }}
            aria-live="polite"
          >
            {message}
          </p>

          {you.holeCards && you.holeCards.length > 0 && (
            <div
              className={styles.myCards}
              style={{
                left: (g.cards[0]?.[0] ?? 0) - (g.myCard + g.myCardGap) / 2,
                top: (g.cards[0]?.[1] ?? 0) - (g.myCard * 1.4) / 2,
                gap: g.myCardGap - g.myCard,
              }}
              role="group"
              aria-label="Suas cartas"
            >
              {you.holeCards.map((c, k) => (
                <PlayingCard
                  key={c}
                  card={c}
                  width={g.myCard}
                  glow={winning.has(c)}
                  className={k === 0 ? styles.tiltLeft : styles.tiltRight}
                />
              ))}
            </div>
          )}

          {mode === 'desk' && myBar && <div className={styles.myBarDesk}>{myBar}</div>}
        </div>
      </main>

      {mode === 'desk' && hand && hand.history.length > 0 && (
        <ol className={styles.log} aria-label="Últimas ações">
          {hand.history.slice(-4).map((h, k) => (
            <li key={k}>{historyLine(nameOf(h.seat), h.type, h.amount)}</li>
          ))}
        </ol>
      )}

      <section className={styles.hud} aria-label="Suas ações">
        {mode === 'mob' && myBar}
        {rejected && (
          <p className={styles.rejected} role="alert">
            {rejectText(rejected)}
          </p>
        )}
        {you.legal && (
          <ActionBar
            key={`${table.handSeq}:${hand?.history.length ?? 0}`}
            legal={you.legal}
            potTotal={hand?.potTotal ?? 0}
            mode={mode}
            onAction={(action, amount) => {
              send({ type: 'player_action', action, ...(amount === undefined ? {} : { amount }) })
            }}
          />
        )}
        {you.status === 'busted' && (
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
            onSitBack={() => {
              send({ type: 'sit_back' })
            }}
          />
        )}
      </section>

      {dialog === 'score' && (
        <ScoreboardPanel
          rows={view.scoreboard}
          me={me?.nickname}
          onClose={() => {
            setDialog(null)
          }}
        />
      )}
      {dialog === 'close' && (
        <CloseTableDialog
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
              Placar
            </button>
            {you.isHost && (
              <button
                type="button"
                onClick={() => {
                  setDialog('close')
                }}
              >
                Fechar mesa
              </button>
            )}
            <button
              type="button"
              onClick={() => {
                send({ type: 'leave' })
                setDialog(null)
              }}
            >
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
      {removing && (
        <RemovePlayerDialog
          nickname={removing.nickname}
          onRemove={() => {
            send({ type: 'remove_player', seat: removing.seat })
          }}
          onClose={() => {
            setRemoving(null)
          }}
        />
      )}
    </div>
  )
}
