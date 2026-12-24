import { screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, describe, expect, it, vi } from 'vitest'
import type { Guest, Me, SitAndGoList } from '../../generated/messages'
import { ME } from '../../test/account'
import { mockFetch, renderPage } from '../../test/render'
import { SitAndGoPage } from './SitAndGoPage'

const LIST: SitAndGoList = {
  tournaments: [
    { id: 1, buyIn: 100, seats: 6, occupied: 2, firstPrize: 300 },
    { id: 2, buyIn: 1000, seats: 2, occupied: 1, firstPrize: 2000 },
    { id: 3, buyIn: 50000, seats: 6, occupied: 0, firstPrize: 150000 },
  ],
  startingStack: 1500,
  levels: [
    { small: 10, big: 20 },
    { small: 15, big: 30 },
  ],
  levelTimeMs: 300_000,
}

function setup(first: Me | Guest, refusal?: string) {
  const server: { me: Me | Guest; listFails: boolean } = { me: first, listFails: false }
  const fetch = mockFetch((url, init) => {
    if (url === '/api/config')
      return { body: { accounts: true, googleLogin: true, sitAndGo: true } }
    if (url === '/api/sit-and-go') {
      return server.listFails ? { status: 500, body: { error: 'internal_error' } } : { body: LIST }
    }
    if (url === '/api/sit-and-go/2/entry') {
      if (refusal) return { status: 409, body: { error: refusal } }
      server.me =
        init?.method === 'POST'
          ? {
              ...ME,
              balance: 14000,
              sitAndGo: { id: 2, buyIn: 1000, seats: 2, occupied: 2, code: '' },
            }
          : ME
    }
    return { body: server.me }
  })
  renderPage(<SitAndGoPage />, '/sit-and-go', '/sit-and-go')
  return { server, fetch }
}

const JOIN = 'Entrar na partida de 1.000 com 2 lugares'

afterEach(() => {
  vi.unstubAllGlobals()
})

describe('SitAndGoPage', () => {
  it('lists the tournaments and how the blinds go up', async () => {
    setup(ME)
    const offers = within(await screen.findByRole('list', { name: 'Partidas' })).getAllByRole(
      'listitem',
    )
    expect(offers).toHaveLength(3)
    expect(offers[1]).toHaveTextContent('Entrada 1.0001º lugar leva 2.0001 de 2 jogadores')
    const rows = within(screen.getByRole('table', { name: 'Níveis de blinds' })).getAllByRole('row')
    expect(rows.map((r) => r.textContent)).toEqual([
      'NívelBlindsComeça em',
      '110/200 min',
      '215/305 min',
    ])
    expect(screen.getByText(/Fichas são fictícias/)).toBeInTheDocument()
  })

  it('enters a queue, shows the new balance, and leaves it', async () => {
    const { fetch } = setup(ME)
    await userEvent.click(await screen.findByRole('button', { name: JOIN }))
    expect(await screen.findByRole('link', { name: 'Carteira: 14.000 fichas' })).toBeInTheDocument()
    expect(screen.getByText(/Você está na fila/)).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: /^Entrar/ })).not.toBeInTheDocument()
    expect(document.querySelectorAll('[data-dot="mine"]')).toHaveLength(1)

    await userEvent.click(
      screen.getByRole('button', { name: 'Sair da fila de 1.000 com 2 lugares' }),
    )
    expect(await screen.findByRole('link', { name: 'Carteira: 15.000 fichas' })).toBeInTheDocument()
    const entries = fetch.mock.calls.filter(([url]) => url.endsWith('/entry'))
    expect(entries.map(([, init]) => init?.method)).toEqual(['POST', 'DELETE'])
  })

  it('says why the entry was refused', async () => {
    setup(ME, 'tournament_full')
    await userEvent.click(await screen.findByRole('button', { name: JOIN }))
    expect(await screen.findByRole('alert')).toHaveTextContent('acabou de encher')
  })

  it('has no button where the balance is not enough', async () => {
    setup(ME)
    const offers = within(await screen.findByRole('list', { name: 'Partidas' })).getAllByRole(
      'listitem',
    )
    expect(await screen.findByText(/Saldo insuficiente/)).toBe(
      offers[2]?.querySelector('span[class*=poor]'),
    )
  })

  it('lets a guest see the tournaments and invites them to sign in', async () => {
    setup({ account: null })
    expect(await screen.findByRole('list', { name: 'Partidas' })).toBeInTheDocument()
    expect(await screen.findByText(/Para jogar, entre na sua conta/)).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: /^Entrar na partida/ })).not.toBeInTheDocument()
  })

  it('shows the error and tries again', async () => {
    const { server } = setup(ME)
    server.listFails = true
    expect(await screen.findByRole('alert')).toBeInTheDocument()
    server.listFails = false
    await userEvent.click(screen.getByRole('button', { name: 'Tentar de novo' }))
    expect(await screen.findByRole('list', { name: 'Partidas' })).toBeInTheDocument()
  })

  it('does not exist while it is off', async () => {
    mockFetch((url) => ({ body: url === '/api/config' ? { sitAndGo: false } : ME }))
    renderPage(<SitAndGoPage />, '/sit-and-go', '/sit-and-go')
    await waitFor(() => {
      expect(screen.getByText('other route')).toBeInTheDocument()
    })
  })
})
