import { create } from 'zustand'
import type {
  ActionRejectedMessage,
  ClientMessage,
  RejectReason,
  RemovedMessage,
  ScoreRow,
  TableClosedMessage,
  TableStateMessage,
} from '../../generated/messages'
import type { SocketStatus } from '../../shared/api/socket'
import { nextTotals, type ClockTotals } from './clock'

export type ServerMessage =
  TableStateMessage | ActionRejectedMessage | TableClosedMessage | RemovedMessage

/** A command without actionSeq: the store adds the current stateSeq. */
export type Command = Omit<ClientMessage, 'actionSeq'>

export type Ending = { kind: 'closed'; scoreboard: ScoreRow[] } | { kind: 'removed' }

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
  sender: ((msg: ClientMessage) => void) | null

  receive: (msg: ServerMessage) => void
  setStatus: (status: SocketStatus, closeCode?: number) => void
  setSender: (sender: ((msg: ClientMessage) => void) | null) => void
  send: (cmd: Command) => void
  dismissRejected: () => void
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
  sender: null,
}

/**
 * Live state of the open table. The browser keeps no rule: it shows the
 * last view from the server and asks for actions.
 */
export const useTableStore = create<TableStore>()((set, get) => ({
  ...initial,

  receive: (msg) => {
    switch (msg.type) {
      case 'table_state':
        set((s) => ({
          view: msg,
          rejected: null,
          receivedAt: performance.now(),
          clockTotals: nextTotals(s.clockTotals, msg),
        }))
        break
      case 'action_rejected':
        set({ rejected: msg.reason })
        break
      case 'table_closed':
        set({ ending: { kind: 'closed', scoreboard: msg.scoreboard } })
        break
      case 'removed':
        set({ ending: { kind: 'removed' } })
        break
    }
  },

  setStatus: (status, closeCode) => {
    set({ status, closeCode })
  },

  setSender: (sender) => {
    set({ sender })
  },

  send: (cmd) => {
    const { view, sender } = get()
    if (!view || !sender) return
    sender({ ...cmd, actionSeq: view.stateSeq })
  },

  dismissRejected: () => {
    set({ rejected: null })
  },

  reset: () => {
    set(initial)
  },
}))
