import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { act, render, screen, waitFor } from '@testing-library/react'
import { createMemoryRouter, Outlet, RouterProvider } from 'react-router'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { Guest, Me, MyLeagueMatch, MySitAndGo } from '../../generated/messages'
import { tableQueryKey } from '../../shared/api/queries'
import { ME } from '../../test/account'
import { mockFetch } from '../../test/render'
import { playSound } from '../table/sound'
import { SitAndGoWatcher } from './SitAndGoWatcher'

vi.mock('../table/sound', () => ({ playSound: vi.fn() }))

class FakeSocket {
  static all: FakeSocket[] = []
  onopen: (() => void) | null = null
  onmessage: ((ev: { data: string }) => void) | null = null
  onclose: ((ev: { code: number }) => void) | null = null
  constructor(readonly url: string) {
    FakeSocket.all.push(this)
  }
  close() {}
}

const QUEUED: MySitAndGo = { id: 2, buyIn: 1000, seats: 2, occupied: 1, code: '' }
const PLAYING: MySitAndGo = { ...QUEUED, occupied: 2, code: '7K2QM9XA' }

function setup(me: Me | Guest, at = '/', on: object = { sitAndGo: true }) {
  mockFetch((url) => ({
    body: url === '/api/config' ? { accounts: true, googleLogin: true, ...on } : me,
  }))
  const client = new QueryClient()
  client.setQueryData(tableQueryKey('ABCDEFGH'), { you: { seated: true, waiting: false } })
  const element = (
    <>
      <Outlet />
      <SitAndGoWatcher />
    </>
  )
  const router = createMemoryRouter([{ element, children: [{ path: '*', element: null }] }], {
    initialEntries: [at],
  })
  render(
    <QueryClientProvider client={client}>
      <RouterProvider router={router} />
    </QueryClientProvider>,
  )
  return router
}

async function push(sitAndGo: MySitAndGo | null, leagueMatch: MyLeagueMatch | null = null) {
  await waitFor(() => {
    expect(FakeSocket.all).toHaveLength(1)
  })
  act(() => {
    FakeSocket.all[0]?.onmessage?.({
      data: JSON.stringify({ type: 'my_sit_and_go', sitAndGo, leagueMatch }),
    })
  })
}

beforeEach(() => {
  FakeSocket.all = []
  vi.mocked(playSound).mockClear()
  vi.stubGlobal('WebSocket', FakeSocket)
})
afterEach(() => {
  vi.unstubAllGlobals()
})

describe('SitAndGoWatcher', () => {
  it('opens the table when the queue fills up', async () => {
    const router = setup({ ...ME, sitAndGo: QUEUED }, '/wallet')
    await push(QUEUED)
    expect(FakeSocket.all[0]?.url).toMatch(/\/ws\/me$/)
    expect(router.state.location.pathname).toBe('/wallet')
    await push(PLAYING)
    await waitFor(() => {
      expect(router.state.location.pathname).toBe('/m/7K2QM9XA')
    })
    expect(screen.queryByRole('link', { name: 'Ir para o Sit & Go' })).not.toBeInTheDocument()
  })

  it('does not take the person out of another table: tells with a sound', async () => {
    const router = setup({ ...ME, sitAndGo: QUEUED }, '/m/ABCDEFGH')
    await push(PLAYING)
    expect(await screen.findByText('Seu Sit & Go encheu e vai começar')).toBeInTheDocument()
    expect(screen.getByRole('link', { name: 'Ir para o Sit & Go' })).toHaveAttribute(
      'href',
      '/m/7K2QM9XA',
    )
    expect(playSound).toHaveBeenCalledWith('turn')
    expect(router.state.location.pathname).toBe('/m/ABCDEFGH')
  })

  it('only shows the way back to a tournament that was running', async () => {
    const router = setup({ ...ME, sitAndGo: PLAYING })
    expect(await screen.findByText('Seu Sit & Go está em andamento')).toBeInTheDocument()
    expect(router.state.location.pathname).toBe('/')
  })

  it('follows a match of a league, also with the Sit & Go off', async () => {
    const router = setup(ME, '/wallet', { leagues: true })
    await push(null)
    await push(null, { code: '7K2QM9XA', league: 'Liga dos Bagres' })
    await waitFor(() => {
      expect(router.state.location.pathname).toBe('/m/7K2QM9XA')
    })
  })

  it('shows the way to both games', async () => {
    setup({
      ...ME,
      sitAndGo: PLAYING,
      leagueMatch: { code: 'ABCDEFGH', league: 'Liga dos Bagres' },
    })
    expect(await screen.findByText('Sua partida da liga está em andamento')).toBeInTheDocument()
    expect(screen.getByRole('link', { name: 'Ir para a partida' })).toHaveAttribute(
      'href',
      '/m/ABCDEFGH',
    )
    expect(screen.getByRole('link', { name: 'Ir para o Sit & Go' })).toBeInTheDocument()
  })

  it.each([
    ['a guest', { account: null }, { sitAndGo: true, leagues: true }],
    ['everybody while both are off', ME, {}],
  ])('opens no connection for %s', async (_who, me, on) => {
    setup(me, '/', on)
    await act(() => new Promise((r) => setTimeout(r, 50)))
    expect(FakeSocket.all).toHaveLength(0)
  })
})
