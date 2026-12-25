import { create } from 'zustand'
import type {
  ActionRejectedMessage,
  ClientMessage,
  NightRecap,
  RejectReason,
  ReactionKind,
  ReactionMessage,
  RemovedMessage,
  ScoreRow,
  SeatLostMessage,
  TableClosedMessage,
  TableStateMessage,
} from '../../generated/messages'
import type { SocketStatus } from '../../shared/api/socket'
import { nextTotals, type ClockTotals } from './clock'
import { MAX_HANDS, summarizeHand, type HandSummary } from './handSummary'
import { loadMuted, saveMuted } from './mutedPlayers'
import { planScene, sameMoment, type Frame } from './scene'

export type ServerMessage =
  | TableStateMessage
  | ActionRejectedMessage
  | TableClosedMessage
  | RemovedMessage
  | SeatLostMessage
  | ReactionMessage

/** A command without actionSeq: the store adds the current stateSeq. */
export type Command = Omit<ClientMessage, 'actionSeq'>

export type Ending =
  | { kind: 'closed'; scoreboard: ScoreRow[]; recap?: NightRecap | undefined }
  | { kind: 'removed' }
  | { kind: 'seat_lost' }

/** The frames between two states, and the one on screen. */
export interface Scene {
  id: number
  prev: TableStateMessage
  frames: Frame[]
  index: number
}

/** The reaction over a plate; `id` tells two equal ones apart. */
export interface ShownReaction {
  id: number
  kind: ReactionKind
}

interface TableStore {
  status: SocketStatus
  closeCode: number | undefined
  /** Last table_state, replaced whole on each message (R13). */
  view: TableStateMessage | null
  /** performance.now() when the view arrived, for the clock. */
  receivedAt: number
  clockTotals: ClockTotals | null
  rejected: RejectReason | null
  ending: Ending | null
  /** At a public table, the player now takes care of the bots and was not told yet. */
  becameHost: boolean
  /** Null when the screen shows the view itself. */
  scene: Scene | null
  /** After the connection dropped, the next state is not animated. */
  resync: boolean
  /** Nickname of who was dealt each seat in the running hand. */
  handNames: Record<number, string>
  /** Hands that ended while the page was open, newest first. */
  hands: HandSummary[]
  /** Last reaction of each seat, while it is on screen. */
  reactions: Record<number, ShownReaction>
  /** The player reacted a moment ago and must wait. */
  coolingDown: boolean
  reactionInterval: number
  /** playerIds whose reactions this browser hides at this table. */
  muted: string[]
  sender: ((msg: ClientMessage) => void) | null

  receive: (msg: ServerMessage) => void
  setStatus: (status: SocketStatus, closeCode?: number) => void
  setSender: (sender: ((msg: ClientMessage) => void) | null) => void
  send: (cmd: Command) => void
  dismissRejected: () => void
  dismissBecameHost: () => void
  /** Moves scene `id` to its next frame, or ends it after the last one. */
  advanceScene: (id: number) => void
  /** Drops the scene: the screen shows the last state at once. */
  finishScene: () => void
  react: (kind: ReactionKind) => void
  setReactionInterval: (ms: number) => void
  clearReaction: (seat: number, id: number) => void
  toggleMuted: (playerId: string) => void
  reset: () => void
}

const initial = {
  status: 'connecting' as SocketStatus,
  closeCode: undefined,
  view: null,
  receivedAt: 0,
  clockTotals: null,
  rejected: null,
  ending: null,
  becameHost: false,
  scene: null,
  resync: true,
  handNames: {},
  hands: [],
  reactions: {},
  coolingDown: false,
  reactionInterval: 3000,
  muted: [],
  sender: null,
}

let nextId = 1
let cooldownTimer: ReturnType<typeof setTimeout> | undefined

/** The scene to show with `msg`, or null to show it at once. */
function nextScene(s: TableStore, msg: TableStateMessage): Scene | null {
  const { view, scene } = s
  if (!view || s.resync || document.hidden) return null
  if (scene && sameMoment(view, msg)) {
    // The hand did not move: the same scene goes on, with the new data.
    const frames = planScene(scene.prev, msg)
    return frames.length === scene.frames.length ? { ...scene, frames } : null
  }
  const frames = planScene(view, msg)
  return frames.length > 0 ? { id: nextId++, prev: view, frames, index: 0 } : null
}

/** The control of the bots passed to the player between two views (spec 005, RF-022). */
function passedToMe(prev: TableStateMessage | null, msg: TableStateMessage): boolean {
  // A wallet table has no bots to take care of (spec 006).
  const { visibility, chipKind } = msg.table
  return visibility === 'public' && chipKind === 'table' && prev !== null && !prev.you.isHost
}

/** Adds to the names of the hand who is in it now. */
function namesOfHand(s: TableStore, msg: TableStateMessage): Record<number, string> {
  const same = s.view?.table.handSeq === msg.table.handSeq
  const names: Record<number, string> = same ? { ...s.handNames } : {}
  for (const seat of msg.seats) if (seat?.inHand) names[seat.seat] ??= seat.nickname
  return names
}

/**
 * Live state of the open table. The browser keeps no rule: it shows the
 * last view from the server and asks for actions.
 */
export const useTableStore = create<TableStore>()((set, get) => {
  const startCooldown = () => {
    clearTimeout(cooldownTimer)
    set({ coolingDown: true })
    cooldownTimer = setTimeout(() => {
      set({ coolingDown: false })
    }, get().reactionInterval)
  }
  return {
    ...initial,

    receive: (msg) => {
      switch (msg.type) {
        case 'table_state':
          set((s) => {
            const handNames = namesOfHand(s, msg)
            const summary =
              s.hands[0]?.handSeq === msg.table.handSeq ? null : summarizeHand(msg, handNames)
            return {
              view: msg,
              rejected: null,
              becameHost: msg.you.isHost && (s.becameHost || passedToMe(s.view, msg)),
              receivedAt: performance.now(),
              clockTotals: nextTotals(s.clockTotals, msg),
              scene: nextScene(s, msg),
              resync: false,
              handNames,
              hands: summary ? [summary, ...s.hands].slice(0, MAX_HANDS) : s.hands,
              muted: s.view ? s.muted : loadMuted(msg.table.code),
            }
          })
          break
        case 'reaction': {
          const { view, muted } = get()
          const seat = view?.seats[msg.seat]
          if (!view || !seat) break
          // Counted from its arrival, which is after the server took its time.
          if (msg.seat === view.you.seat) startCooldown()
          if (muted.includes(seat.playerId)) break
          set((s) => ({
            reactions: { ...s.reactions, [msg.seat]: { id: nextId++, kind: msg.reaction } },
          }))
          break
        }
        case 'action_rejected':
          // A reaction too many says nothing about the game: the button waits.
          if (msg.reason === 'reaction_limit' || msg.reason === 'invalid_reaction') break
          set({ rejected: msg.reason })
          break
        case 'table_closed':
          set({ ending: { kind: 'closed', scoreboard: msg.scoreboard, recap: msg.recap } })
          break
        case 'removed':
          set({ ending: { kind: 'removed' } })
          break
        case 'seat_lost':
          set({ ending: { kind: 'seat_lost' } })
          break
      }
    },

    setStatus: (status, closeCode) => {
      set(
        status === 'open'
          ? { status, closeCode }
          : { status, closeCode, scene: null, resync: true },
      )
    },

    setSender: (sender) => {
      set({ sender })
    },

    send: (cmd) => {
      const { view, sender } = get()
      if (!view || !sender) return
      if (cmd.type === 'player_action') set({ scene: null }) // RF-008
      sender({ ...cmd, actionSeq: view.stateSeq })
    },

    dismissBecameHost: () => {
      set({ becameHost: false })
    },

    dismissRejected: () => {
      set({ rejected: null })
    },

    advanceScene: (id) => {
      set(({ scene }) => {
        if (scene?.id !== id) return {}
        const index = scene.index + 1
        return { scene: index < scene.frames.length ? { ...scene, index } : null }
      })
    },

    finishScene: () => {
      if (get().scene) set({ scene: null })
    },

    react: (kind) => {
      if (get().coolingDown) return
      startCooldown()
      get().send({ type: 'react', reaction: kind })
    },

    setReactionInterval: (ms) => {
      set({ reactionInterval: ms })
    },

    clearReaction: (seat, id) => {
      set(({ reactions }) => {
        if (reactions[seat]?.id !== id) return {}
        return {
          reactions: Object.fromEntries(
            Object.entries(reactions).filter(([key]) => Number(key) !== seat),
          ),
        }
      })
    },

    toggleMuted: (playerId) => {
      const { view, muted, reactions } = get()
      if (!view) return
      const next = muted.includes(playerId)
        ? muted.filter((id) => id !== playerId)
        : [...muted, playerId]
      saveMuted(view.table.code, next)
      set({
        muted: next,
        reactions: Object.fromEntries(
          Object.entries(reactions).filter(
            ([seat]) => !next.includes(view.seats[Number(seat)]?.playerId ?? ''),
          ),
        ),
      })
    },

    reset: () => {
      clearTimeout(cooldownTimer)
      set(initial)
    },
  }
})
