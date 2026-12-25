import { render, screen, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { MemoryRouter, Route, Routes } from 'react-router'
import { afterEach, describe, expect, it, vi } from 'vitest'
import type { Match, TableStateMessage } from '../../generated/messages'
import { dealt } from '../../test/tableStates'
import { TableScreen } from './TablePage'
import { useTableStore } from './tableStore'

const MATCH: Match = {
  status: 'running',
  canStart: false,
  startsInMs: 0,
  level: 2,
  nextSmallBlind: 25,
  nextBigBlind: 50,
  nextLevelInMs: 245_000,
  clockRunning: true,
  playersLeft: 3,
  players: 5,
  yourPosition: 0,
}

/** A table without rebuy seen by seat 0, with an empty seat at the end. */
function state(patch: Partial<Match> = {}): TableStateMessage {
  const s = dealt(3)
  return {
    ...s,
    table: { ...s.table, noRebuy: true, seatCount: 4 },
    seats: [...s.seats, null],
    match: { ...MATCH, ...patch },
  }
}

const before = (patch: Partial<Match> = {}): TableStateMessage => {
  const s = state({ status: 'waiting', players: 3, nextLevelInMs: 300_000, ...patch })
  return { ...s, hand: null, table: { ...s.table, phase: 'waiting', handSeq: 0 } }
}

/** The same table for who is out of the match. */
const watching = (): TableStateMessage => {
  const s = state({ yourPosition: 4 })
  return { ...s, you: { seat: -1, status: 'left', isHost: false } }
}

function draw(view: TableStateMessage) {
  const send = vi.fn()
  render(
    <MemoryRouter initialEntries={['/m/7K2QM9XA']}>
      <Routes>
        <Route
          path="/m/:code"
          element={
            <TableScreen
              code="7K2QM9XA"
              view={view}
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
        <Route path="/" element={<p>home route</p>} />
      </Routes>
    </MemoryRouter>,
  )
  return send
}

afterEach(() => {
  useTableStore.getState().reset()
})

describe('table without rebuy', () => {
  it('waits for the host, who starts it', async () => {
    const send = draw(before({ canStart: true }))
    const bar = screen.getByRole('region', { name: 'Partida' })
    expect(bar).toHaveTextContent('Sem reentrada')
    expect(bar).toHaveTextContent('Blinds sobem a cada 5min')
    expect(screen.getByRole('button', { name: 'Lugar vago. Copiar convite' })).toBeInTheDocument()
    await userEvent.click(screen.getByRole('button', { name: 'Começar' }))
    expect(send).toHaveBeenCalledWith({ type: 'start_match' })
  })

  it('tells the others what they wait for', () => {
    draw(before())
    expect(screen.getByText('Esperando quem cuida da mesa começar a partida')).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Começar' })).not.toBeInTheDocument()
  })

  it('counts down at a full public table', () => {
    draw(before({ status: 'starting', startsInMs: 8000 }))
    expect(screen.getByText('A partida começa em 8 s')).toBeInTheDocument()
  })

  it('shows blinds and players, and offers no invite, bot or seat, once started', () => {
    const s = state()
    draw({ ...s, you: { ...s.you, isHost: true } })
    const bar = screen.getByRole('region', { name: 'Partida' })
    expect(bar).toHaveTextContent('25/50 em 4:05')
    expect(bar).toHaveTextContent('3 de 5 no jogo')
    expect(screen.queryByRole('button', { name: /convite|Convidar/ })).not.toBeInTheDocument()
    expect(screen.queryByRole('button', { name: /bot/ })).not.toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Fechar mesa' })).toBeInTheDocument()
  })

  it('asks before leaving', async () => {
    const send = draw(state())
    await userEvent.click(screen.getByRole('button', { name: 'Sair da mesa' }))
    const dialog = screen.getByRole('dialog', { name: 'Sair da partida?' })
    expect(dialog).toHaveTextContent('não pode voltar a jogar nesta mesa')
    expect(send).not.toHaveBeenCalled()
    await userEvent.click(within(dialog).getByRole('button', { name: 'Sair da partida' }))
    expect(send).toHaveBeenCalledWith({ type: 'leave' })
  })

  it('offers no chips to who ran out of them', () => {
    const s = state({ yourPosition: 4 })
    draw({ ...s, you: { ...s.you, status: 'busted' } })
    expect(screen.queryByRole('button', { name: /Pegar|Levar/ })).not.toBeInTheDocument()
  })

  it('has the places in the scoreboard', async () => {
    const s = state()
    const [a, b, c] = s.scoreboard
    if (!a || !b || !c) throw new Error('three rows')
    draw({ ...s, scoreboard: [a, b, { ...c, seated: false, stack: 0, position: 3 }] })
    await userEvent.click(screen.getByRole('button', { name: 'Classificação' }))
    const rows = within(screen.getByRole('table')).getAllByRole('row')
    expect(rows[1]).toHaveTextContent('AnaNo jogo')
    expect(rows[3]).toHaveTextContent('Caio3º')
  })

  it('says the place of who is out and watches, with the way home', async () => {
    draw(watching())
    expect(screen.getByText('Você terminou em 4º lugar e está assistindo')).toBeInTheDocument()
    await userEvent.click(screen.getByRole('link', { name: 'Voltar ao Início' }))
    expect(screen.getByText('home route')).toBeInTheDocument()
  })

  it('leaves without asking who is only watching', async () => {
    const send = draw(watching())
    await userEvent.click(screen.getByRole('button', { name: 'Sair da mesa' }))
    expect(screen.getByText('home route')).toBeInTheDocument()
    expect(send).not.toHaveBeenCalled()
  })

  it('does not say the champion is watching', () => {
    draw(state({ status: 'finished', yourPosition: 1 }))
    expect(screen.queryByText(/está assistindo/)).not.toBeInTheDocument()
  })
})
