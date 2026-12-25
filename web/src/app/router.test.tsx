import { act, render, screen } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { createMemoryRouter, RouterProvider } from 'react-router'
import { ME } from '../test/account'
import { mockFetch, renderPage } from '../test/render'
import { dealt } from '../test/tableStates'
import { useTableStore } from '../features/table/tableStore'
import { routes, TableRoute } from './router'

afterEach(() => {
  vi.unstubAllGlobals()
})

describe('routes', () => {
  it.each([
    ['/wallet', { account: null }, 'Entre para ver suas fichas'],
    ['/signup', { account: null }, 'Escolha seu apelido'],
    ['/privacy', ME, 'Privacidade'],
    ['/login', { account: null }, 'Entrar na sua conta'],
    ['/register', { account: null }, 'Criar conta'],
    ['/forgot-password', { account: null }, 'Esqueci minha senha'],
    ['/?login=failed', ME, 'Poker com os amigos, sem valer dinheiro'],
  ])('%s has its page', async (at, me, heading) => {
    mockFetch((url) => ({
      body:
        url === '/api/config'
          ? { accounts: true, googleLogin: true, passwordLogin: true, emailConfirmation: true }
          : me,
    }))
    render(
      <QueryClientProvider client={new QueryClient()}>
        <RouterProvider router={createMemoryRouter(routes, { initialEntries: [at] })} />
      </QueryClientProvider>,
    )
    expect(await screen.findByRole('heading', { level: 1, name: heading })).toBeInTheDocument()
    if (at.includes('?login')) {
      expect(screen.getByRole('status')).toHaveTextContent('Não deu para entrar com o Google')
    }
  })
})

describe('TableRoute', () => {
  it('leads the link of a tournament that is over to its result', async () => {
    mockFetch(() => ({ status: 410, body: { error: 'tournament_over' } }))
    renderPage(<TableRoute />, '/m/:code', '/m/7K2QM9XA')
    expect(await screen.findByText('other route')).toBeInTheDocument()
  })

  it('shows a closed table once, without asking the server again and again', async () => {
    const fetch = mockFetch(() => ({
      status: 410,
      body: { error: 'table_closed', scoreboard: [] },
    }))
    renderPage(<TableRoute />, '/m/:code', '/m/7K2QM9XA')
    expect(
      await screen.findByRole('heading', { name: 'Convite inválido ou mesa fechada' }),
    ).toBeInTheDocument()
    await new Promise((r) => setTimeout(r, 200))
    expect(fetch.mock.calls.filter(([url]) => url.startsWith('/api/tables/'))).toHaveLength(1)
  })

  it('shows the table to someone waiting for a bot seat', async () => {
    vi.stubGlobal(
      'WebSocket',
      class {
        close() {}
        addEventListener() {}
        removeEventListener() {}
      },
    )
    mockFetch(() => ({
      body: {
        code: '7K2QM9XA',
        name: 'Mesa',
        smallBlind: 25,
        bigBlind: 50,
        seatCount: 2,
        occupied: 2,
        startingStack: 5000,
        hostNickname: null,
        canSit: false,
        replacesBot: false,
        players: [],
        you: { isHost: false, seated: false, waiting: true, removed: false, lostSeat: false },
      },
    }))
    renderPage(<TableRoute />, '/m/:code', '/m/7K2QM9XA')
    expect(await screen.findByText('Conectando à mesa…')).toBeInTheDocument()
  })

  it('keeps who is out of a match at the table, but not who was removed (spec 017)', async () => {
    vi.stubGlobal(
      'WebSocket',
      class {
        close() {}
        addEventListener() {}
        removeEventListener() {}
      },
    )
    let removed = false
    mockFetch((url) => ({
      body: url.startsWith('/api/tables/')
        ? {
            name: 'Copa',
            players: [],
            matchStarted: true,
            you: { seated: false, waiting: false, removed, position: 3 },
          }
        : {},
    }))
    const { unmount } = renderPage(<TableRoute />, '/m/:code', '/m/7K2QM9XA')
    expect(await screen.findByText('Conectando à mesa…')).toBeInTheDocument()
    const s = dealt(3)
    act(() => {
      useTableStore.getState().receive({
        ...s,
        you: { seat: -1, status: 'left', isHost: false },
        match: {
          status: 'running',
          canStart: false,
          startsInMs: 0,
          level: 1,
          nextSmallBlind: 40,
          nextBigBlind: 80,
          nextLevelInMs: 60_000,
          clockRunning: true,
          playersLeft: 2,
          players: 3,
          yourPosition: 3,
        },
      })
    })
    expect(
      await screen.findByText('Você terminou em 3º lugar e está assistindo'),
    ).toBeInTheDocument()
    unmount()

    removed = true
    renderPage(<TableRoute />, '/m/:code', '/m/7K2QM9XA')
    expect(
      await screen.findByRole('heading', { name: 'Você foi removido desta mesa' }),
    ).toBeInTheDocument()
  })

  it('goes from the table to the join page when the seat is lost', async () => {
    vi.stubGlobal(
      'WebSocket',
      class {
        close() {}
        addEventListener() {}
        removeEventListener() {}
      },
    )
    let seated = true
    mockFetch((url) =>
      url === '/api/config'
        ? { body: { publicTables: true } }
        : {
            body: {
              code: '7K2QM9XA',
              name: 'Mesa',
              smallBlind: 25,
              bigBlind: 50,
              seatCount: 2,
              occupied: 1,
              startingStack: 5000,
              visibility: 'public',
              hostNickname: null,
              canSit: true,
              replacesBot: false,
              players: [],
              you: { isHost: false, seated, waiting: false, removed: false, lostSeat: !seated },
            },
          },
    )
    renderPage(<TableRoute />, '/m/:code', '/m/7K2QM9XA')
    await screen.findByText('Conectando à mesa…')
    seated = false
    act(() => {
      useTableStore.getState().receive({ type: 'seat_lost', reason: 'absent' })
    })
    expect(await screen.findByRole('button', { name: 'Sentar na mesa' })).toBeInTheDocument()
    expect(screen.getByRole('status')).toHaveTextContent('Você ficou ausente e perdeu o lugar')
  })
})
