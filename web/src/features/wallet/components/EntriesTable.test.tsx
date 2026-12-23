import { screen, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, describe, expect, it, vi } from 'vitest'
import type { WalletEntry } from '../../../generated/messages'
import { mockFetch, renderPage } from '../../../test/render'
import { EntriesTable } from './EntriesTable'

const entry = (seq: number, patch: Partial<WalletEntry>): WalletEntry => ({
  seq,
  kind: 'refill',
  amount: 15000,
  balanceAfter: 30000,
  createdAt: new Date(2026, 11, 22, 20).toISOString(),
  ...patch,
})

afterEach(() => {
  vi.unstubAllGlobals()
})

const texts = () =>
  screen
    .getAllByRole('row')
    .slice(1)
    .map((r) => [...r.children].map((c) => c.textContent))

describe('EntriesTable', () => {
  it('describes each kind, with sign, day and balance, in the order of the server', async () => {
    mockFetch(() => ({
      body: {
        entries: [
          entry(4, {
            kind: 'table_cash_out',
            amount: 8200,
            balanceAfter: 33200,
            tableName: 'Mesa de terça',
          }),
          entry(3, {
            kind: 'table_buy_in',
            amount: -5000,
            balanceAfter: 25000,
            tableName: 'Mesa de terça',
          }),
          entry(2, {}),
          entry(1, { kind: 'welcome', balanceAfter: 15000 }),
        ],
        nextBefore: null,
      },
    }))
    renderPage(<EntriesTable />)
    const table = await screen.findByRole('table', { name: 'Movimentos da carteira' })
    expect(
      within(table)
        .getAllByRole('columnheader')
        .map((c) => c.textContent),
    ).toEqual(['O quê', 'Dia', 'Fichas', 'Saldo'])
    expect(texts()).toEqual([
      ['Saída da Mesa de terça', '22 dez', '+8.200', '33.200'],
      ['Entrada na Mesa de terça', '22 dez', '−5.000', '25.000'],
      ['Recarga', '22 dez', '+15.000', '30.000'],
      ['Boas-vindas', '22 dez', '+15.000', '15.000'],
    ])
    expect(screen.queryByRole('button', { name: 'Ver mais' })).not.toBeInTheDocument()
  })

  it('brings the older ones on "Ver mais", and keeps the list if that fails', async () => {
    let fail = true
    const fetch = mockFetch((url) => {
      if (!url.includes('before')) return { body: { entries: [entry(31, {})], nextBefore: 31 } }
      if (fail) return { status: 500, body: { error: 'internal_error' } }
      return { body: { entries: [entry(1, { kind: 'welcome' })], nextBefore: null } }
    })
    renderPage(<EntriesTable />)
    await userEvent.click(await screen.findByRole('button', { name: 'Ver mais' }))
    expect(await screen.findByRole('alert')).toBeInTheDocument()
    expect(texts()).toHaveLength(1)
    fail = false
    await userEvent.click(screen.getByRole('button', { name: 'Tentar de novo' }))
    expect(await screen.findByText('Boas-vindas')).toBeInTheDocument()
    expect(texts()).toHaveLength(2)
    expect(fetch).toHaveBeenLastCalledWith('/api/wallet/entries?before=31', expect.anything())
  })

  it('says when there is nothing, and when it failed', async () => {
    mockFetch(() => ({ body: { entries: [], nextBefore: null } }))
    const { unmount } = renderPage(<EntriesTable />)
    expect(await screen.findByText('Nenhum movimento ainda.')).toBeInTheDocument()
    unmount()
    mockFetch(() => ({ status: 500, body: { error: 'internal_error' } }))
    renderPage(<EntriesTable />)
    expect(await screen.findByRole('alert')).toHaveTextContent('Não deu para carregar')
    expect(screen.queryByText('Nenhum movimento ainda.')).not.toBeInTheDocument()
  })
})
