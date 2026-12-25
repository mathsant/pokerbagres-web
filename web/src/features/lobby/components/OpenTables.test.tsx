import { screen, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, describe, expect, it, vi } from 'vitest'
import type { OpenTable } from '../../../generated/messages'
import { mockFetch, renderPage } from '../../../test/render'
import { OpenTables } from './OpenTables'

const table = (patch: Partial<OpenTable>): OpenTable => ({
  code: 'AAAAAAAA',
  name: 'Mesa A',
  smallBlind: 25,
  bigBlind: 50,
  seatCount: 6,
  people: 1,
  bots: 0,
  canSit: true,
  chipKind: 'table',
  noRebuy: false,
  matchStarted: false,
  ...patch,
})

const onCreate = vi.fn()

const FULL = table({ code: 'BBBBBBBB', name: 'Mesa B', seatCount: 2, people: 2, canSit: false })

function setup(tables: OpenTable[]) {
  mockFetch(() => ({ body: { tables } }))
  renderPage(<OpenTables onCreate={onCreate} />)
}

afterEach(() => {
  vi.useRealTimers()
  vi.unstubAllGlobals()
})

describe('OpenTables', () => {
  it('says that a match is running, and hides it with the filter', async () => {
    setup([table({ noRebuy: true }), { ...FULL, noRebuy: true, matchStarted: true }])
    const [a, b] = (await screen.findAllByRole('listitem')) as [HTMLElement, HTMLElement]
    expect(a).toHaveTextContent('Sem reentrada')
    expect(within(a).getByRole('link', { name: 'Sentar na Mesa A' })).toBeInTheDocument()
    expect(b).toHaveTextContent('Em andamento')
    expect(within(b).queryByRole('link')).not.toBeInTheDocument()
    await userEvent.click(screen.getByLabelText('Só com lugar vago'))
    expect(screen.getAllByRole('listitem')).toHaveLength(1)
  })

  it('shows each table with people and bots apart, in the order of the server', async () => {
    setup([table({ people: 2, bots: 3 }), table({ code: 'CCCCCCCC', name: 'Mesa C' }), FULL])
    const rows = await screen.findAllByRole('listitem')
    expect(rows.map((r) => within(r).getByRole('heading').textContent)).toEqual([
      'Mesa A',
      'Mesa C',
      'Mesa B',
    ])
    const [a, c, b] = rows as [HTMLElement, HTMLElement, HTMLElement]
    expect(a).toHaveTextContent('Blinds 25/50')
    expect(a).toHaveTextContent('2 pessoas e 3 bots em 6 lugares')
    expect(a.querySelectorAll('[data-dot="taken"]')).toHaveLength(2) // people only
    expect(within(a).getByRole('link', { name: 'Sentar na Mesa A' })).toHaveAttribute(
      'href',
      '/m/AAAAAAAA',
    )
    expect(c).toHaveTextContent('1 pessoa em 6 lugares')
    expect(b).toHaveTextContent('Cheia')
    expect(within(b).queryByRole('link')).not.toBeInTheDocument()
  })

  it('hides only the full tables with the filter, which starts off', async () => {
    // Every seat taken, but a bot gives its seat: not full.
    setup([table({ seatCount: 2, people: 1, bots: 1 }), FULL])
    await screen.findByText('Mesa B')
    const filter = screen.getByRole('checkbox', { name: 'Só com lugar vago' })
    expect(filter).not.toBeChecked()
    await userEvent.click(filter)
    expect(screen.queryByText('Mesa B')).not.toBeInTheDocument()
    expect(screen.getByText('Mesa A')).toBeInTheDocument()
  })

  it('says when there is no table, and when the filter hid them all', async () => {
    setup([])
    expect(await screen.findByText(/Nenhuma mesa aberta agora/)).toBeInTheDocument()
    const create = screen.getByRole('button', { name: 'Crie a sua' })
    await userEvent.click(create)
    expect(onCreate).toHaveBeenCalledExactlyOnceWith(create)
  })

  it('says when the filter hid every table', async () => {
    setup([FULL])
    await screen.findByText('Mesa B')
    await userEvent.click(screen.getByRole('checkbox', { name: 'Só com lugar vago' }))
    expect(screen.getByText(/Todas as mesas abertas estão cheias/)).toBeInTheDocument()
    expect(screen.queryByText(/Nenhuma mesa aberta/)).not.toBeInTheDocument()
  })

  it('shows that it is loading', () => {
    vi.stubGlobal(
      'fetch',
      vi.fn(() => new Promise(() => undefined)),
    )
    renderPage(<OpenTables onCreate={onCreate} />)
    expect(screen.getByRole('status')).toHaveTextContent('Carregando as mesas…')
  })

  it('shows an error and tries again', async () => {
    let fail = true
    mockFetch(() =>
      fail ? { status: 500, body: { error: 'internal_error' } } : { body: { tables: [table({})] } },
    )
    renderPage(<OpenTables onCreate={onCreate} />)
    expect(await screen.findByRole('alert')).toHaveTextContent('Não deu para carregar as mesas.')
    fail = false
    await userEvent.click(screen.getByRole('button', { name: 'Tentar de novo' }))
    expect(await screen.findByText('Mesa A')).toBeInTheDocument()
    expect(screen.queryByRole('alert')).not.toBeInTheDocument()
  })

  it('asks again by itself, in less than 5 s', async () => {
    vi.useFakeTimers()
    let tables = [table({})]
    mockFetch(() => ({ body: { tables } }))
    renderPage(<OpenTables onCreate={onCreate} />)
    await vi.advanceTimersByTimeAsync(100)
    expect(screen.getByText('Mesa A')).toBeInTheDocument()
    tables = [FULL]
    await vi.advanceTimersByTimeAsync(4000)
    expect(screen.getByText('Mesa B')).toBeInTheDocument()
    expect(screen.queryByText('Mesa A')).not.toBeInTheDocument()
  })

  it('marks the tables only for accounts', async () => {
    setup([
      table({ name: 'Mesa A' }),
      table({ code: 'DDDDDDDD', name: 'Mesa D', chipKind: 'wallet' }),
    ])
    const [common, wallet] = await screen.findAllByRole('listitem')
    expect(common).not.toHaveTextContent('Só contas')
    expect(wallet).toHaveTextContent('Só contas')
  })
})
