import { act, render, screen, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { MemoryRouter, Route, Routes } from 'react-router'
import { afterEach, describe, expect, it, vi } from 'vitest'
import type { PlayerStatus, TableStateMessage, Tournament } from '../../generated/messages'
import { mockFetch, renderPage } from '../../test/render'
import { dealt, seatOf } from '../../test/tableStates'
import { TablePage, TableScreen } from './TablePage'
import { useTableStore } from './tableStore'

const TOURNAMENT: Tournament = {
  isLeague: false,
  level: 2,
  nextSmallBlind: 25,
  nextBigBlind: 50,
  nextLevelInMs: 245_000,
  clockRunning: true,
  startsInMs: 0,
  paused: false,
  prizes: [3000, 1800],
  standings: [
    {
      nickname: 'Ana',
      isDeleted: false,
      stack: 5000,
      away: false,
      position: 0,
      prize: 0,
      isYou: true,
    },
    {
      nickname: 'Bia',
      isDeleted: false,
      stack: 4950,
      away: true,
      position: 0,
      prize: 0,
      isYou: false,
    },
    {
      nickname: 'Caio',
      isDeleted: false,
      stack: 0,
      away: false,
      position: 3,
      prize: 0,
      isYou: false,
    },
  ],
}

/** The state of a tournament seen by seat 0. */
function state(
  status: PlayerStatus = 'active',
  patch: Partial<Tournament> = {},
): TableStateMessage {
  const s = dealt(3)
  const out = status === 'busted' ? { stack: 0, inHand: false } : {}
  s.seats[0] = { ...(s.seats[0] ?? seatOf(0)), status, ...out }
  return {
    ...s,
    table: { ...s.table, chipKind: 'tournament' },
    you: { ...s.you, status },
    tournament: { ...TOURNAMENT, ...patch },
  }
}

const waiting = (patch: Partial<Tournament>, handSeq = 0): TableStateMessage => {
  const s = state('active', patch)
  return { ...s, hand: null, clock: null, table: { ...s.table, phase: 'waiting', handSeq } }
}

function draw(view: TableStateMessage) {
  const send = vi.fn()
  const screenOf = (v: TableStateMessage) => (
    <MemoryRouter initialEntries={['/m/7K2QM9XA']}>
      <Routes>
        <Route
          path="/m/:code"
          element={
            <TableScreen
              code="7K2QM9XA"
              view={v}
              status="open"
              rejected={null}
              receivedAt={performance.now()}
              clockTotals={null}
              startingStack={5000}
              botStack={5000}
              send={send}
            />
          }
        />
        <Route path="/sit-and-go" element={<p>list route</p>} />
        <Route path="/league" element={<p>leagues route</p>} />
      </Routes>
    </MemoryRouter>
  )
  const { rerender } = render(screenOf(view))
  return {
    send,
    update: (v: TableStateMessage) => {
      rerender(screenOf(v))
    },
  }
}

afterEach(() => {
  vi.unstubAllGlobals()
  useTableStore.getState().reset()
})

describe('table of a tournament', () => {
  it('shows the next blinds, who is left and the prizes, and nothing of a common table', () => {
    draw(state())
    const bar = screen.getByRole('region', { name: 'Torneio' })
    expect(bar).toHaveTextContent('25/50 em 4:05')
    expect(bar).toHaveTextContent('2 de 3 no jogo')
    expect(bar).toHaveTextContent('Prêmios 3.000 · 1.800')
    expect(screen.queryByRole('button', { name: 'Copiar convite' })).not.toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Fechar mesa' })).not.toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Placar' })).not.toBeInTheDocument()
  })

  it('has the standings in place of the scoreboard', async () => {
    draw(state())
    await userEvent.click(screen.getByRole('button', { name: 'Classificação' }))
    const rows = within(screen.getByRole('table')).getAllByRole('row')
    expect(rows.slice(1).map((r) => r.textContent)).toEqual([
      'Ana5.000–',
      'Bia (ausente)4.950–',
      'Caio3º lugar–',
    ])
  })

  it('has no prizes in a match of a league', async () => {
    const { update } = draw(state('active', { isLeague: true, prizes: [0] }))
    expect(screen.getByRole('region', { name: 'Torneio' })).toHaveTextContent('Vale pontos na liga')
    expect(screen.queryByText(/Prêmio/)).not.toBeInTheDocument()
    await userEvent.click(screen.getByRole('button', { name: 'Classificação' }))
    expect(screen.queryByText('Prêmio')).not.toBeInTheDocument()
    await userEvent.click(screen.getByRole('button', { name: 'Fechar' }))

    await userEvent.click(screen.getByRole('button', { name: 'Sair da mesa' }))
    const dialog = screen.getByRole('dialog', { name: 'Sair da mesa?' })
    expect(dialog).not.toHaveTextContent('A entrada não volta')
    await userEvent.click(within(dialog).getByRole('button', { name: 'Sair da mesa' }))
    update(state('sitting_out', { isLeague: true, prizes: [0] }))
    expect(screen.getByText('leagues route')).toBeInTheDocument()
  })

  it('counts down to the start, to the return, and says when it is paused', () => {
    const { update } = draw(waiting({ startsInMs: 5000 }))
    expect(screen.getByText('A partida começa em 5 s')).toBeInTheDocument()
    update(waiting({ startsInMs: 9000 }, 4))
    expect(screen.getByText('O jogo volta em 9 s')).toBeInTheDocument()
    update(waiting({ paused: true }, 4))
    expect(screen.getByText('Partida pausada até alguém voltar ao jogo')).toBeInTheDocument()
  })

  it('asks before leaving, and goes once the server says the player is away', async () => {
    const { send, update } = draw(state())
    await userEvent.click(screen.getByRole('button', { name: 'Sair da mesa' }))
    expect(send).not.toHaveBeenCalled()
    const dialog = screen.getByRole('dialog', { name: 'Sair da mesa?' })
    expect(dialog).toHaveTextContent('A entrada não volta')
    await userEvent.click(within(dialog).getByRole('button', { name: 'Sair da mesa' }))
    expect(send).toHaveBeenCalledExactlyOnceWith({ type: 'leave' })
    expect(screen.queryByText('list route')).not.toBeInTheDocument()
    update(state('sitting_out'))
    expect(await screen.findByText('list route')).toBeInTheDocument()
  })

  it('lets an absent player come back', async () => {
    const { send } = draw(state('sitting_out'))
    expect(screen.getByText(/Suas fichas continuam pagando blinds/)).toBeInTheDocument()
    await userEvent.click(screen.getByRole('button', { name: 'Voltar ao jogo' }))
    expect(send).toHaveBeenCalledWith({ type: 'sit_back' })
  })

  it('offers no new stack to who is out', () => {
    draw(state('busted'))
    expect(screen.getByText('Você foi eliminado e está assistindo')).toBeInTheDocument()
    expect(
      screen.queryByRole('button', { name: /^(Pegar|Novo|Levar|Comprar)/ }),
    ).not.toBeInTheDocument()
    expect(screen.queryByRole('button', { name: /Reagir/ })).not.toBeInTheDocument()
  })
})

describe('end of a tournament', () => {
  class FakeSocket {
    close() {}
  }
  function open(at: string) {
    vi.stubGlobal('WebSocket', FakeSocket)
    mockFetch(() => ({ body: { reactionIntervalMs: 3000 } }))
    renderPage(<TablePage code="7K2QM9XA" />, '/m/:code', at)
  }
  const receive = (msg: Parameters<ReturnType<typeof useTableStore.getState>['receive']>[0]) => {
    act(() => {
      useTableStore.getState().receive(msg)
    })
  }

  it('goes to the result only after the end of the hand was seen', () => {
    open('/m/7K2QM9XA')
    const out = state('busted')
    receive({ ...out, table: { ...out.table, phase: 'showdown_pause' } })
    expect(screen.queryByText('other route')).not.toBeInTheDocument()
    receive(out)
    expect(screen.getByText('other route')).toBeInTheDocument()
  })

  it('stays for who chose to watch, until the end', () => {
    open('/m/7K2QM9XA?watch')
    receive(state('busted'))
    expect(screen.getByText('Você foi eliminado e está assistindo')).toBeInTheDocument()
    receive({ type: 'table_closed', scoreboard: [] })
    expect(screen.getByText('other route')).toBeInTheDocument()
  })
})
