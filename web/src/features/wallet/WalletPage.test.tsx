import { screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, describe, expect, it, vi } from 'vitest'
import type { Guest, Me } from '../../generated/messages'
import { ME } from '../../test/account'
import { mockFetch, renderPage } from '../../test/render'
import { WalletPage } from './WalletPage'

type Reply = { status?: number; body: Me | Guest | { error: string } }

function setup(first: Reply, accounts = true) {
  const server = { me: first }
  mockFetch((url) => {
    if (url === '/api/config') return { body: { accounts } }
    if (url.startsWith('/api/wallet/entries')) return { body: { entries: [], nextBefore: null } }
    if (url === '/api/wallet/refill') server.me = { body: { ...ME, balance: 30000 } }
    if (url === '/api/auth/logout') {
      server.me = { body: { account: null } }
      return { body: {} }
    }
    return server.me
  })
  renderPage(<WalletPage />, '/wallet', '/wallet')
  return server
}

const READY: Me = { ...ME, refill: { ...ME.refill, availableInMs: 0 } }

afterEach(() => {
  vi.unstubAllGlobals()
})

describe('WalletPage', () => {
  it('collects the refill, and both balances rise together', async () => {
    setup({ body: READY })
    await userEvent.click(await screen.findByRole('button', { name: 'Coletar 15.000' }))
    expect(await screen.findByRole('link', { name: 'Carteira: 30.000 fichas' })).toBeInTheDocument()
    expect(screen.getAllByText('30.000')).toHaveLength(2)
    expect(screen.getByRole('heading', { name: /Próxima recarga em 4h/ })).toBeInTheDocument()
  })

  it('shows the chips in play apart, with the way to the table', async () => {
    setup({ body: { ...ME, inPlay: { code: '7K2QM9XA', name: 'Mesa de terça', stack: 5000 } } })
    expect(await screen.findByText(/Você tem 5.000 fichas na Mesa de terça/)).toBeInTheDocument()
    expect(screen.getByRole('link', { name: 'Voltar para a mesa' })).toHaveAttribute(
      'href',
      '/m/7K2QM9XA',
    )
    expect(screen.getByText(/Não podem ser compradas, vendidas/)).toBeInTheDocument()
  })

  it('shows the entry of a Sit & Go apart, with the way to it', async () => {
    const sitAndGo = { id: 2, buyIn: 1000, seats: 6, occupied: 6, code: '7K2QM9XA' }
    setup({ body: { ...ME, sitAndGo } })
    expect(await screen.findByText(/Sua entrada de 1.000 fichas está em jogo/)).toBeInTheDocument()
    expect(screen.getByRole('link', { name: 'Ir para o Sit & Go' })).toHaveAttribute(
      'href',
      '/m/7K2QM9XA',
    )
  })

  it('shows the error, never a zero, and tries again', async () => {
    const server = setup({ status: 500, body: { error: 'internal_error' } })
    expect(await screen.findByRole('alert')).toBeInTheDocument()
    expect(screen.queryByText('0')).not.toBeInTheDocument()
    expect(screen.queryByText('Suas fichas')).not.toBeInTheDocument()
    server.me = { body: ME }
    await userEvent.click(screen.getByRole('button', { name: 'Tentar de novo' }))
    expect(await screen.findByText('Suas fichas')).toBeInTheDocument()
  })

  it('has no balance nor entries after signing out', async () => {
    setup({ body: ME })
    await userEvent.click(await screen.findByRole('button', { name: 'Sair da conta' }))
    expect(
      await screen.findByRole('heading', { name: 'Entre para ver suas fichas' }),
    ).toBeInTheDocument()
    expect(screen.queryByText('15.000')).not.toBeInTheDocument()
    expect(screen.queryByText('Movimentos')).not.toBeInTheDocument()
  })

  it('does not exist with accounts off', async () => {
    setup({ body: ME }, false)
    await waitFor(() => {
      expect(screen.getByText('other route')).toBeInTheDocument()
    })
  })
})
