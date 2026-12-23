import { act, screen } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { mockFetch, renderPage } from '../test/render'
import { useTableStore } from '../features/table/tableStore'
import { TableRoute } from './router'

afterEach(() => {
  vi.unstubAllGlobals()
})

describe('TableRoute', () => {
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
    expect(fetch).toHaveBeenCalledTimes(1)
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
