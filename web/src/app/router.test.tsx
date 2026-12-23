import { screen } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { mockFetch, renderPage } from '../test/render'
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
        you: { isHost: false, seated: false, waiting: true, removed: false },
      },
    }))
    renderPage(<TableRoute />, '/m/:code', '/m/7K2QM9XA')
    expect(await screen.findByText('Conectando à mesa…')).toBeInTheDocument()
  })
})
