import { act, render, screen, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { MemoryRouter } from 'react-router'
import { afterEach, describe, expect, it, vi } from 'vitest'
import type { Seat, TableStateMessage } from '../../generated/messages'
import { TopBar } from '../../shared/components/TopBar'
import { ME } from '../../test/account'
import { mockFetch, renderPage } from '../../test/render'
import { TablePage, TableScreen } from './TablePage'
import { useTableStore } from './tableStore'
import { DEFAULT_THEME } from './themes/catalog'
import { useThemeStore } from './themes/themeStore'

const seat = (i: number, nickname: string, patch: Partial<Seat> = {}): Seat => ({
  seat: i,
  playerId: `p${i}`,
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
  joiningNextHand: false,
  bot: null,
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
      visibility: 'private',
      chipKind: 'table',
      closing: false,
      saving: false,
      revealHands: false,
      noRebuy: false,
      playTimeMs: 0,
      playTimeRunning: false,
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
    clock: {
      seat: 1,
      graceRemainingMs: 0,
      turnRemainingMs: 18000,
      reserveRemainingMs: 30000,
      usingReserve: false,
    },
    waitingCount: 0,
    tournament: null,
    scoreboard: [
      {
        nickname: 'Bia',
        buyIns: 1,
        stack: 5000,
        net: 0,
        seated: true,
        isBot: false,
        isDeleted: false,
        position: 0,
      },
      {
        nickname: 'Você',
        buyIns: 1,
        stack: 5000,
        net: 0,
        seated: true,
        isBot: false,
        isDeleted: false,
        position: 0,
      },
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
        botStack={5000}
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
    view.clock = {
      seat: 0,
      graceRemainingMs: 0,
      turnRemainingMs: 18000,
      reserveRemainingMs: 30000,
      usingReserve: false,
    }
    draw(view)
    expect(screen.queryByRole('group', { name: 'Sua vez' })).not.toBeInTheDocument()
    expect(screen.getByRole('group', { name: 'Você, você' })).toHaveTextContent('Você')
    expect(screen.getByRole('button', { name: /^Bia/ })).toHaveClass('turn')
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
    const { container } = draw(view)
    expect(screen.getByText('Bia leva 400 com trinca de damas')).toBeInTheDocument()
    // The winner has the chips: the pot stays, empty and without a total.
    expect(container.querySelector('[data-pot]')).toHaveAttribute('data-chips', '')
    expect(screen.queryByText('Pote', { selector: 'small' })).not.toBeInTheDocument()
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
    view.you = { seat: 1, status: 'active', isHost: false }
    view.seats = [null, seat(1, 'Você', { inHand: false }), null, null]
    draw(view)
    expect(screen.getByText(/Esperando jogadores/)).toBeInTheDocument()
    expect(faces()).toEqual([])
    expect(screen.getAllByRole('button', { name: 'Lugar vago. Copiar convite' })).toHaveLength(3)
    expect(screen.queryByRole('button', { name: 'Adicionar bot' })).toBeNull()
  })

  it('waiting, host alone: asks for a bot and adds one', async () => {
    const view = preflop()
    view.table.phase = 'waiting'
    view.hand = null
    view.clock = null
    view.you = { seat: 1, status: 'active', isHost: true }
    view.seats = [null, seat(1, 'Você', { inHand: false }), null, null]
    const { send } = draw(view)
    expect(screen.getByText('Adicione um bot para jogar')).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: /Lugar vago/ })).toBeNull()
    const add = screen.getAllByRole('button', { name: 'Adicionar bot' })
    expect(add).toHaveLength(3)
    await userEvent.click(add[0] as HTMLElement)
    const dialog = screen.getByRole('dialog', { name: 'Adicionar bot' })
    expect(dialog).toHaveTextContent('com 5.000 fichas')
    await userEvent.click(within(dialog).getByRole('button', { name: 'Médio' }))
    expect(send).toHaveBeenCalledWith({ type: 'add_bot', seat: 0, level: 'medium' })
  })

  it('host: changes, removes and keeps a bot', async () => {
    const view = preflop()
    view.you.isHost = true
    view.seats[0] = seat(0, 'Dourado', { connected: false, bot: { level: 'medium' } })
    const { send, rerender } = draw(view)
    expect(screen.getByRole('group', { name: 'Cartas de Dourado' })).toBeInTheDocument()
    await userEvent.click(
      screen.getByRole('button', { name: /^Dourado, bot nível médio.*Mudar ou remover$/ }),
    )
    await userEvent.click(screen.getByRole('button', { name: 'Mudar para Difícil' }))
    expect(send).toHaveBeenCalledWith({ type: 'set_bot_level', seat: 0, level: 'hard' })
    await userEvent.click(screen.getByRole('button', { name: /^Dourado.*Mudar ou remover$/ }))
    await userEvent.click(screen.getByRole('button', { name: 'Remover da mesa' }))
    expect(send).toHaveBeenCalledWith({ type: 'remove_bot', seat: 0 })

    const leaving = preflop()
    leaving.you.isHost = true
    leaving.seats[0] = seat(0, 'Dourado', {
      connected: false,
      leavingAfterHand: true,
      bot: { level: 'medium' },
    })
    rerender(
      <MemoryRouter>
        <TableScreen
          code="7K2QM9XA"
          view={leaving}
          status="open"
          rejected={null}
          receivedAt={performance.now()}
          clockTotals={{ key: 'k', turn: 20000, reserve: 30000 }}
          startingStack={5000}
          botStack={5000}
          send={send}
        />
      </MemoryRouter>,
    )
    expect(screen.getByText('Sai após a mão')).toBeInTheDocument()
    await userEvent.click(screen.getByRole('button', { name: /^Dourado.*Mudar ou remover$/ }))
    await userEvent.click(screen.getByRole('button', { name: 'Manter na mesa' }))
    expect(send).toHaveBeenCalledWith({ type: 'keep_bot', seat: 0 })
  })

  it('a guest sees the bot badge but cannot open the bot dialog', () => {
    const view = preflop()
    view.seats[0] = seat(0, 'Dourado', { connected: false, bot: { level: 'easy' } })
    draw(view)
    expect(screen.getByRole('group', { name: /^Dourado, bot nível fácil/ })).toHaveTextContent(
      'bot',
    )
    expect(screen.queryByRole('button', { name: /Mudar ou remover/ })).toBeNull()
  })

  it('waiting for a bot seat: the public table and the notice', () => {
    const view = preflop()
    view.you = { seat: -1, status: 'waiting', isHost: false }
    view.clock = {
      seat: 0,
      graceRemainingMs: 0,
      turnRemainingMs: 18000,
      reserveRemainingMs: 30000,
      usingReserve: false,
    }
    view.waitingCount = 1
    view.seats[3] = seat(3, 'Dourado', {
      connected: false,
      leavingAfterHand: true,
      bot: { level: 'hard' },
    })
    draw(view)
    expect(screen.getByText('Você entra na próxima mão, no lugar de um bot')).toBeInTheDocument()
    expect(faces()).toEqual([])
    expect(screen.queryByRole('group', { name: 'Você, você' })).toBeNull()
    expect(screen.getByRole('button', { name: 'Sair da mesa' })).toBeInTheDocument()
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
    await userEvent.click(screen.getByRole('button', { name: /^Duda.*tirar da mesa$/ }))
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

  it('changes the look of the table, which stops answering meanwhile', async () => {
    const { send, container } = draw(preflop())
    const page = container.querySelector('[data-look]')
    const opener = screen.getByRole('button', { name: 'Personalizar' })
    await userEvent.click(opener)
    expect(page).toHaveAttribute('inert')
    // It is this player's turn: the table tells it over there too.
    expect(screen.getByRole('button', { name: 'Voltar à mesa' })).toBeInTheDocument()
    await userEvent.click(screen.getByRole('button', { name: 'Arraiá' }))
    expect(page?.querySelector('[data-table]')).toBeNull()
    await userEvent.click(screen.getByRole('button', { name: 'Usar na mesa' }))
    await userEvent.click(screen.getByRole('button', { name: 'Voltar à mesa' }))
    expect(page).not.toHaveAttribute('inert')
    expect(opener).toHaveFocus()
    expect(page?.querySelector('[data-table="chita"]')).not.toBeNull()
    expect(send).not.toHaveBeenCalled()
    useThemeStore.setState({ theme: DEFAULT_THEME })
  })

  describe('host of a public table', () => {
    const hosting = (visibility: 'private' | 'public') => {
      const v = preflop()
      return {
        ...v,
        table: { ...v.table, visibility },
        you: { ...v.you, isHost: true },
        seats: [
          seat(0, 'Bia'),
          seat(1, 'Você'),
          seat(2, 'Dourado', { bot: { level: 'easy' } }),
          null,
        ],
      } satisfies TableStateMessage
    }

    it('takes care of the bots, but not of the people nor of the end', async () => {
      const { send } = draw(hosting('public'))
      expect(screen.queryByRole('button', { name: 'Fechar mesa' })).not.toBeInTheDocument()
      expect(screen.queryByRole('button', { name: /tirar da mesa/ })).not.toBeInTheDocument()
      await userEvent.click(screen.getByRole('button', { name: /Bia.*Silenciar reações/ }))
      const dialog = screen.getByRole('dialog', { name: 'Bia' })
      expect(within(dialog).queryByText(/Tirar da mesa/)).not.toBeInTheDocument()
      expect(within(dialog).getByRole('button', { name: /Silenciar/ })).toBeInTheDocument()
      await userEvent.click(within(dialog).getByRole('button', { name: 'Cancelar' }))
      expect(screen.getByRole('button', { name: 'Adicionar bot' })).toBeInTheDocument()
      expect(screen.getByRole('button', { name: /Dourado.*Mudar ou remover/ })).toBeInTheDocument()
      expect(send).not.toHaveBeenCalled()
    })

    it('keeps both controls at a private table', () => {
      draw(hosting('private'))
      expect(screen.getByRole('button', { name: 'Fechar mesa' })).toBeInTheDocument()
      expect(screen.getByRole('button', { name: /Bia.*tirar da mesa/ })).toBeInTheDocument()
    })

    it('says that the player now takes care of the bots, until dismissed', async () => {
      useTableStore.setState({ becameHost: true })
      draw(hosting('public'))
      expect(screen.getByText(/Agora você cuida dos bots/)).toBeInTheDocument()
      await userEvent.click(screen.getByRole('button', { name: 'Entendi' }))
      expect(screen.queryByText(/Agora você cuida dos bots/)).not.toBeInTheDocument()
    })
  })

  describe('wallet table', () => {
    const wallet = (patch: Partial<TableStateMessage['table']> = {}): TableStateMessage => {
      const v = preflop()
      return {
        ...v,
        table: { ...v.table, chipKind: 'wallet', ...patch },
        you: { ...v.you, isHost: true },
      }
    }

    it('has no way to add bots, not even for the host', () => {
      draw(wallet({ phase: 'waiting' }))
      expect(screen.queryByRole('button', { name: /bot/i })).not.toBeInTheDocument()
      expect(screen.queryByText('Adicione um bot para jogar')).not.toBeInTheDocument()
      expect(screen.getByRole('button', { name: 'Lugar vago. Copiar convite' })).toBeInTheDocument()
    })

    it('tells that it closes when the hand ends, and does not ask twice', () => {
      draw(wallet({ closing: true }))
      expect(screen.getByText('A mesa fecha ao fim desta mão')).toBeInTheDocument()
      expect(screen.queryByRole('button', { name: 'Fechar mesa' })).not.toBeInTheDocument()
      // The hand goes on.
      expect(screen.getByRole('button', { name: 'Pagar 50' })).toBeEnabled()
    })

    it('tells that it is saving', () => {
      draw(wallet({ saving: true }))
      expect(screen.getByText(/Salvando a mesa/)).toBeInTheDocument()
    })

    it('says none of it at a common table', () => {
      draw(preflop())
      expect(screen.queryByText(/fecha ao fim|Salvando/)).not.toBeInTheDocument()
    })
  })
})

describe('TablePage', () => {
  class FakeSocket {
    close() {}
  }

  function open() {
    vi.stubGlobal('WebSocket', FakeSocket)
    const fetch = mockFetch((url) => ({
      body:
        url === '/api/config' ? { accounts: true, googleLogin: true } : url === '/api/me' ? ME : {},
    }))
    renderPage(
      <>
        <TopBar />
        <TablePage code="7K2QM9XA" />
      </>,
    )
    return () => fetch.mock.calls.filter(([url]) => url === '/api/me').length
  }
  const settle = () => new Promise((r) => setTimeout(r, 30))
  const receive = async (view: TableStateMessage) => {
    act(() => {
      useTableStore.getState().receive(view)
    })
    await act(settle)
  }

  afterEach(() => {
    vi.unstubAllGlobals()
    useTableStore.getState().reset()
  })

  it.each([
    ['wallet', true],
    ['table', false],
  ] as const)(
    'at a %s table, asks for the balance again when chips move: %s',
    async (kind, yes) => {
      const asked = open()
      await screen.findByRole('link', { name: /Carteira/ })
      const view = preflop()
      const table = { ...view.table, chipKind: kind }
      await receive({ ...view, table })
      const seated = asked()
      await receive({ ...view, stateSeq: 13, table, you: { ...view.you, status: 'sitting_out' } })
      const moved = asked()
      expect(moved > seated).toBe(yes)
      // Nothing moves: no new question.
      await receive({ ...view, stateSeq: 14, table, you: { ...view.you, status: 'sitting_out' } })
      expect(asked()).toBe(moved)
      act(() => {
        useTableStore.getState().receive({ type: 'table_closed', scoreboard: [] })
      })
      await act(settle)
      // The notice has the top bar, with the balance, at any table.
      expect(asked()).toBeGreaterThan(moved)
    },
  )
})
