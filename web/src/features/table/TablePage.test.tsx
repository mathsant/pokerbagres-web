import { render, screen, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { MemoryRouter } from 'react-router'
import { describe, expect, it, vi } from 'vitest'
import type { Seat, TableStateMessage } from '../../generated/messages'
import { TableScreen } from './TablePage'

const seat = (i: number, nickname: string, patch: Partial<Seat> = {}): Seat => ({
  seat: i,
  nickname,
  stack: 5000,
  status: 'active',
  connected: true,
  inHand: true,
  allIn: false,
  streetBet: 0,
  lastAction: '',
  holeCards: null,
  leavingAfterHand: false,
  ...patch,
})

function preflop(): TableStateMessage {
  return {
    type: 'table_state',
    stateSeq: 12,
    table: {
      code: '7K2QM9XA',
      name: 'Mesa de terça',
      smallBlind: 25,
      bigBlind: 50,
      seatCount: 4,
      phase: 'playing',
      handSeq: 3,
      dealerSeat: 2,
    },
    you: {
      seat: 1,
      status: 'active',
      isHost: false,
      holeCards: ['As', 'Kd'],
      bestHand: { category: 'high_card', ranks: ['A', 'K'], cards: [] },
      legal: {
        types: ['fold', 'call', 'raise', 'all_in'],
        callAmount: 50,
        minTo: 100,
        maxTo: 5000,
      },
    },
    seats: [
      seat(0, 'Bia', { streetBet: 50, lastAction: 'post_big_blind' }),
      seat(1, 'Você'),
      seat(2, 'Duda', { inHand: false, lastAction: 'fold' }),
      null,
    ],
    hand: {
      street: 'preflop',
      board: [],
      pots: [],
      potTotal: 75,
      toAct: 1,
      history: [
        { seat: 3, street: 'preflop', type: 'post_small_blind', amount: 25 },
        { seat: 0, street: 'preflop', type: 'post_big_blind', amount: 50 },
        { seat: 2, street: 'preflop', type: 'fold', amount: 0 },
      ],
    },
    clock: { seat: 1, turnRemainingMs: 18000, reserveRemainingMs: 30000, usingReserve: false },
    scoreboard: [
      { nickname: 'Bia', buyIns: 1, stack: 5000, net: 0, seated: true },
      { nickname: 'Você', buyIns: 1, stack: 5000, net: 0, seated: true },
    ],
  }
}

function draw(view: TableStateMessage) {
  const send = vi.fn()
  const result = render(
    <MemoryRouter>
      <TableScreen
        code="7K2QM9XA"
        view={view}
        status="open"
        rejected={null}
        receivedAt={performance.now()}
        clockTotals={{ key: 'k', turn: 20000, reserve: 30000 }}
        startingStack={5000}
        send={send}
      />
    </MemoryRouter>,
  )
  return { send, ...result }
}

/** Every card face drawn on the screen. */
function faces(): string[] {
  return screen
    .queryAllByRole('img')
    .map((el) => el.getAttribute('aria-label') ?? '')
    .filter((l) => / de (espadas|copas|ouros|paus)$/.test(l))
}

describe('TableScreen', () => {
  it('pre-flop on the player turn: own cards, backs for the others, the action bar', () => {
    const { send } = draw(preflop())
    expect(screen.getByRole('heading', { name: 'Mesa de terça' })).toBeInTheDocument()
    expect(screen.getByText('Blinds 25/50')).toBeInTheDocument()
    expect(faces().sort()).toEqual(['A de espadas', 'K de ouros'])
    // Bia is in the hand (two backs); Duda folded (none).
    expect(
      within(screen.getByRole('group', { name: 'Cartas de Bia' })).getAllByRole('img', {
        name: 'Carta virada',
      }),
    ).toHaveLength(2)
    expect(screen.queryByRole('group', { name: 'Cartas de Duda' })).not.toBeInTheDocument()
    expect(screen.getByRole('group', { name: 'Você, você' })).toHaveTextContent('Sua vez')
    expect(screen.getByText('carta alta, ás')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Lugar vago. Copiar convite' })).toBeInTheDocument()
    expect(screen.getByRole('list', { name: 'Últimas ações' })).toHaveTextContent('Duda desistiu')
    return userEvent.click(screen.getByRole('button', { name: 'Pagar 50' })).then(() => {
      expect(send).toHaveBeenCalledWith({ type: 'player_action', action: 'call' })
    })
  })

  it('shows no action bar out of turn', () => {
    const view = preflop()
    view.you.legal = undefined
    view.clock = { seat: 0, turnRemainingMs: 18000, reserveRemainingMs: 30000, usingReserve: false }
    draw(view)
    expect(screen.queryByRole('group', { name: 'Sua vez' })).not.toBeInTheDocument()
    expect(screen.getByRole('group', { name: 'Você, você' })).toHaveTextContent('Você')
    expect(screen.getByRole('group', { name: /^Bia/ })).toHaveClass('turn')
  })

  it('showdown: the result line and only the cards the server sent', () => {
    const view = preflop()
    view.table.phase = 'showdown_pause'
    view.you.legal = undefined
    view.clock = null
    view.seats[0] = seat(0, 'Bia', { holeCards: ['Qh', 'Qc'] })
    view.hand = {
      street: 'finished',
      board: ['2c', '7d', 'Qs', '9h', '3s'],
      pots: [{ amount: 400, eligible: [0, 1] }],
      potTotal: 400,
      toAct: -1,
      history: [],
      result: {
        pots: [
          {
            amount: 400,
            winners: [
              {
                seat: 0,
                amount: 400,
                rank: {
                  category: 'three_of_a_kind',
                  ranks: ['Q', '9', '7'],
                  cards: ['Qh', 'Qc', 'Qs', '9h', '7d'],
                },
              },
            ],
          },
        ],
        shown: [],
        finalStacks: [],
      },
    }
    draw(view)
    expect(screen.getByText('Bia leva 400 com trinca de damas')).toBeInTheDocument()
    expect(faces().sort()).toEqual(
      [
        '2 de paus',
        '7 de ouros',
        'Q de espadas',
        '9 de copas',
        '3 de espadas',
        'Q de copas',
        'Q de paus',
        'A de espadas',
        'K de ouros',
      ].sort(),
    )
    expect(screen.getByRole('img', { name: 'Q de copas' })).toHaveClass('glow')
    expect(screen.queryByRole('button', { name: /Próxima mão/ })).not.toBeInTheDocument()
  })

  it('waiting: says it is waiting for players', () => {
    const view = preflop()
    view.table.phase = 'waiting'
    view.hand = null
    view.clock = null
    view.you = { seat: 1, status: 'active', isHost: true }
    view.seats = [null, seat(1, 'Você', { inHand: false }), null, null]
    draw(view)
    expect(screen.getByText(/Esperando jogadores/)).toBeInTheDocument()
    expect(faces()).toEqual([])
    expect(screen.getAllByRole('button', { name: 'Lugar vago. Copiar convite' })).toHaveLength(3)
  })

  it('busted: offers a new stack', async () => {
    const view = preflop()
    view.hand = null
    view.clock = null
    view.table.phase = 'waiting'
    view.you = { seat: 1, status: 'busted', isHost: false }
    const { send } = draw(view)
    await userEvent.click(screen.getByRole('button', { name: 'Pegar mais 5.000 fichas' }))
    expect(send).toHaveBeenCalledWith({ type: 'rebuy' })
  })

  it('sitting out: offers to come back', async () => {
    const view = preflop()
    view.you = { seat: 1, status: 'sitting_out', isHost: false }
    view.clock = null
    const { send } = draw(view)
    expect(faces()).toEqual([])
    await userEvent.click(screen.getByRole('button', { name: 'Voltar ao jogo' }))
    expect(send).toHaveBeenCalledWith({ type: 'sit_back' })
  })

  it('host: removes a player and closes the table', async () => {
    const view = preflop()
    view.you.isHost = true
    const { send } = draw(view)
    await userEvent.click(screen.getByRole('button', { name: /^Duda.*Tirar da mesa$/ }))
    await userEvent.click(screen.getByRole('button', { name: 'Tirar da mesa' }))
    expect(send).toHaveBeenCalledWith({ type: 'remove_player', seat: 2 })
    await userEvent.click(screen.getByRole('button', { name: 'Fechar mesa' }))
    await userEvent.click(
      within(screen.getByRole('dialog')).getByRole('button', { name: 'Fechar mesa' }),
    )
    expect(send).toHaveBeenCalledWith({ type: 'close_table' })
  })

  it('opens the scoreboard and leaves the table', async () => {
    const { send } = draw(preflop())
    await userEvent.click(screen.getByRole('button', { name: 'Placar' }))
    expect(screen.getByRole('table', { name: 'Placar da mesa' })).toBeInTheDocument()
    await userEvent.click(screen.getByRole('button', { name: 'Fechar' }))
    await userEvent.click(screen.getByRole('button', { name: 'Sair da mesa' }))
    expect(send).toHaveBeenCalledWith({ type: 'leave' })
  })
})
