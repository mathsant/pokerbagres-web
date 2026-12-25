import { screen, waitFor, fireEvent, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, describe, expect, it, vi } from 'vitest'
import type { Guest, Me } from '../../../generated/messages'
import { ME } from '../../../test/account'
import { mockFetch, renderPage } from '../../../test/render'
import { TopBar } from '../../../shared/components/TopBar'
import { CreateTableForm } from './CreateTableForm'

const CONFIG = {
  blindOptions: [
    { small: 10, big: 20 },
    { small: 25, big: 50 },
    { small: 50, big: 100 },
    { small: 100, big: 200 },
  ],
  minSeats: 2,
  maxSeats: 6,
  startingStackBB: 100,
  botLevels: ['easy', 'medium', 'hard'],
  botStackBB: 100,
  noRebuyLevelMs: 300_000,
}

function setup(
  create: { status?: number; body: unknown } = {
    body: { code: '7K2QM9XA', inviteUrl: 'http://x/m/7K2QM9XA' },
  },
  publicTables = false,
) {
  const fetch = mockFetch((url) =>
    url === '/api/config' ? { body: { ...CONFIG, publicTables } } : create,
  )
  renderPage(<CreateTableForm />)
  return fetch
}

afterEach(() => {
  vi.unstubAllGlobals()
})

describe('CreateTableForm', () => {
  it('shows name, blinds, seats and bots, with the starting stack of the blind', async () => {
    setup()
    expect(await screen.findByLabelText('Nome da mesa')).toHaveAttribute('maxLength', '24')
    expect(screen.getByText('Só com o link')).toBeInTheDocument()
    expect(screen.getByText('Cada um começa com 5.000 fichas.')).toBeInTheDocument()
    await userEvent.click(screen.getByRole('button', { name: '100/200' }))
    expect(screen.getByText('Cada um começa com 20.000 fichas.')).toBeInTheDocument()
    expect(screen.getByText('Bots para completar')).toBeInTheDocument()
    expect(screen.queryByText('Nível dos bots')).not.toBeInTheDocument()
    expect(screen.queryByText('Qualquer pessoa')).not.toBeInTheDocument()
    expect(screen.queryByText('Só contas')).not.toBeInTheDocument()
  })

  it('creates the table and shows the ready panel', async () => {
    const fetch = setup()
    await userEvent.type(await screen.findByLabelText('Nome da mesa'), '  Mesa de terça ')
    fireEvent.change(screen.getByLabelText('Lugares'), { target: { value: '4' } })
    await userEvent.click(screen.getByRole('button', { name: 'Criar mesa' }))

    expect(await screen.findByText('Mesa pronta. Chame o pessoal')).toBeInTheDocument()
    expect(screen.getByLabelText('Link da mesa')).toHaveValue('http://x/m/7K2QM9XA')
    expect(screen.getByRole('link', { name: 'Ir para a mesa' })).toHaveAttribute(
      'href',
      '/m/7K2QM9XA',
    )

    const call = fetch.mock.calls.find(([url]) => url === '/api/tables')
    expect(JSON.parse(call?.[1]?.body as string)).toEqual({
      name: 'Mesa de terça',
      smallBlind: 25,
      bigBlind: 50,
      seats: 4,
    })
  })

  it('adds bots up to seats − 1, with their level, and sends them', async () => {
    const fetch = setup()
    await userEvent.type(await screen.findByLabelText('Nome da mesa'), 'Mesa')
    const more = screen.getByRole('button', { name: 'Mais um bot' })
    const less = screen.getByRole('button', { name: 'Menos um bot' })
    expect(less).toBeDisabled()
    for (let i = 0; i < 6; i++) await userEvent.click(more)
    expect(screen.getByRole('status', { name: 'Bots para completar' })).toHaveTextContent('5')
    expect(more).toBeDisabled()
    expect(screen.getByRole('img', { name: 'Mesa com 6 de 6 lugares ocupados' })).toHaveTextContent(
      'bot',
    )
    fireEvent.change(screen.getByLabelText('Lugares'), { target: { value: '3' } })
    expect(screen.getByRole('status', { name: 'Bots para completar' })).toHaveTextContent('2')
    expect(screen.getByRole('button', { name: 'Médio' })).toHaveAttribute('aria-pressed', 'true')
    await userEvent.click(screen.getByRole('button', { name: 'Difícil' }))
    await userEvent.click(screen.getByRole('button', { name: 'Criar mesa' }))
    await screen.findByText('Mesa pronta. Chame o pessoal')
    const call = fetch.mock.calls.find(([url]) => url === '/api/tables')
    expect(JSON.parse(call?.[1]?.body as string)).toEqual({
      name: 'Mesa',
      smallBlind: 25,
      bigBlind: 50,
      seats: 3,
      bots: 2,
      botLevel: 'hard',
    })
  })

  it('creates once, and hands the focus to the link', async () => {
    const fetch = setup()
    await userEvent.type(await screen.findByLabelText('Nome da mesa'), 'Mesa')
    await userEvent.dblClick(screen.getByRole('button', { name: 'Criar mesa' }))
    expect(await screen.findByRole('group', { name: 'Mesa pronta. Chame o pessoal' })).toHaveFocus()
    await userEvent.type(screen.getByLabelText('Link da mesa'), '{Enter}')
    expect(fetch.mock.calls.filter(([url]) => url === '/api/tables')).toHaveLength(1)
  })

  it('keeps the choices when the server refuses', async () => {
    setup({ status: 400, body: { error: 'blocked_name' } })
    await userEvent.type(await screen.findByLabelText('Nome da mesa'), 'Mesa')
    await userEvent.click(screen.getByRole('button', { name: '50/100' }))
    await userEvent.click(screen.getByRole('button', { name: 'Criar mesa' }))
    await screen.findByRole('alert')
    expect(screen.getByLabelText('Nome da mesa')).toHaveValue('Mesa')
    expect(screen.getByRole('button', { name: '50/100' })).toHaveAttribute('aria-pressed', 'true')
  })

  it('copies the link and goes back to the draft when an option changes', async () => {
    const writeText = vi.fn(() => Promise.resolve())
    Object.defineProperty(navigator, 'clipboard', { value: { writeText }, configurable: true })
    setup()
    await userEvent.type(await screen.findByLabelText('Nome da mesa'), 'Mesa')
    await userEvent.click(screen.getByRole('button', { name: 'Criar mesa' }))
    await userEvent.click(await screen.findByRole('button', { name: 'Copiar link' }))
    expect(writeText).toHaveBeenCalledWith('http://x/m/7K2QM9XA')
    expect(await screen.findByRole('button', { name: 'Copiado' })).toBeInTheDocument()

    await userEvent.click(screen.getByRole('button', { name: '10/20' }))
    await waitFor(() => {
      expect(screen.queryByText('Mesa pronta. Chame o pessoal')).not.toBeInTheDocument()
    })
    expect(screen.getByRole('button', { name: 'Criar mesa' })).toBeInTheDocument()
  })

  it('shows the server refusal in pt-BR', async () => {
    setup({ status: 400, body: { error: 'invalid_name' } })
    await userEvent.click(await screen.findByRole('button', { name: 'Criar mesa' }))
    expect(await screen.findByRole('alert')).toHaveTextContent(
      'Dê à mesa um nome de 1 a 24 caracteres.',
    )
  })

  it('opens the table to anyone, when public tables are on', async () => {
    const fetch = setup(undefined, true)
    await userEvent.type(await screen.findByLabelText('Nome da mesa'), 'Mesa')
    const group = screen.getByRole('group', { name: 'Quem pode entrar' })
    expect(group).toHaveTextContent('Só com o linkQualquer pessoa')
    expect(screen.getByRole('button', { name: 'Só com o link' })).toHaveAttribute(
      'aria-pressed',
      'true',
    )
    expect(screen.queryByText('Só contas')).not.toBeInTheDocument()
    await userEvent.click(screen.getByRole('button', { name: 'Qualquer pessoa' }))
    expect(screen.getByText(/aparece em Mesas .*não pode remover pessoas/)).toBeInTheDocument()
    await userEvent.click(screen.getByRole('button', { name: 'Criar mesa' }))
    await screen.findByText('Mesa pronta. Chame o pessoal')
    const call = fetch.mock.calls.find(([url]) => url === '/api/tables')
    expect(JSON.parse(call?.[1]?.body as string)).toMatchObject({ visibility: 'public' })
  })

  it('makes a table without rebuy only when asked, for anyone', async () => {
    const fetch = setup(undefined, true)
    await userEvent.click(await screen.findByRole('button', { name: 'Qualquer pessoa' }))
    const group = screen.getByRole('group', { name: 'Sem reentrada' })
    expect(within(group).getByRole('button', { name: 'Não' })).toHaveAttribute(
      'aria-pressed',
      'true',
    )
    expect(group).toHaveTextContent('quem fica sem fichas sai')
    await userEvent.click(within(group).getByRole('button', { name: 'Sim' }))
    expect(group).toHaveTextContent('os blinds sobem a cada 5min')
    await userEvent.type(screen.getByLabelText('Nome da mesa'), 'Copa')
    await userEvent.click(screen.getByRole('button', { name: 'Criar mesa' }))
    const post = fetch.mock.calls.find(([, init]) => init?.method === 'POST')
    expect(JSON.parse(post?.[1]?.body as string)).toMatchObject({
      noRebuy: true,
      visibility: 'public',
    })
  })

  it('reveals the hands only when asked, and only by the link', async () => {
    const fetch = setup(undefined, true)
    await userEvent.type(await screen.findByLabelText('Nome da mesa'), 'Mesa')
    const group = screen.getByRole('group', { name: 'Revelar as mãos no fim' })
    expect(within(group).getByRole('button', { name: 'Não' })).toHaveAttribute(
      'aria-pressed',
      'true',
    )
    await userEvent.click(within(group).getByRole('button', { name: 'Sim' }))
    expect(group).toHaveTextContent('inclusive de quem desistiu')

    const sent = async () => {
      await userEvent.click(screen.getByRole('button', { name: 'Criar mesa' }))
      await screen.findByText('Mesa pronta. Chame o pessoal')
      const calls = fetch.mock.calls.filter(([url]) => url === '/api/tables')
      return JSON.parse(calls.at(-1)?.[1]?.body as string) as Record<string, unknown>
    }
    expect(await sent()).toMatchObject({ revealHands: true })
    await userEvent.click(screen.getByRole('button', { name: 'Qualquer pessoa' }))
    expect(screen.queryByText('Revelar as mãos no fim')).not.toBeInTheDocument()
    expect(await sent()).not.toHaveProperty('revealHands')
  })

  it.each([
    ['blocked_name', 400, 'Escolha outro nome para a mesa.'],
    ['guest_table_limit', 409, /Você já tem uma mesa pública aberta/],
    ['address_table_limit', 429, /mesas públicas demais abertas da sua rede/],
    ['public_tables_disabled', 403, /mesas públicas estão desligadas/],
    ['private_table_limit', 429, /mesas demais na sua rede na última hora/],
  ])('explains %s', async (error, status, text) => {
    setup({ status, body: { error } }, true)
    await userEvent.type(await screen.findByLabelText('Nome da mesa'), 'Mesa')
    await userEvent.click(screen.getByRole('button', { name: 'Qualquer pessoa' }))
    await userEvent.click(screen.getByRole('button', { name: 'Criar mesa' }))
    expect(await screen.findByRole('alert')).toHaveTextContent(text)
  })

  describe('Só contas', () => {
    function draw(publicTables: boolean, me: Me | Guest) {
      const fetch = mockFetch((url) => {
        if (url === '/api/config')
          return { body: { ...CONFIG, publicTables, accounts: true, googleLogin: true } }
        if (url === '/api/me') return { body: me }
        return { body: { code: '7K2QM9XA', inviteUrl: 'http://x/m/7K2QM9XA' } }
      })
      renderPage(
        <>
          <TopBar />
          <CreateTableForm />
        </>,
        '/new',
        '/new',
      )
      return () => {
        const call = fetch.mock.calls.find(([url]) => url === '/api/tables')
        return JSON.parse(call?.[1]?.body as string) as unknown
      }
    }
    const pick = async (name: string) => {
      await userEvent.click(await screen.findByRole('button', { name }))
    }

    it('trades the bots for the notice and creates by the link', async () => {
      const sent = draw(false, ME)
      await screen.findByRole('link', { name: /Carteira/ })
      await pick('Mais um bot')
      expect(screen.queryByRole('button', { name: 'Qualquer pessoa' })).not.toBeInTheDocument()
      await pick('Só contas')
      expect(
        screen.getByText('Mesas só para contas usam as fichas da carteira e não aceitam bots.'),
      ).toBeInTheDocument()
      expect(screen.queryByText('Bots para completar')).not.toBeInTheDocument()
      expect(screen.queryByText('Nível dos bots')).not.toBeInTheDocument()
      expect(screen.queryByText(/Cada um começa com/)).not.toBeInTheDocument()
      expect(screen.queryByRole('button', { name: 'Em Mesas abertas' })).not.toBeInTheDocument()
      await pick('Criar mesa')
      await screen.findByText('Mesa pronta. Chame o pessoal')
      expect(sent()).toEqual({
        name: '',
        smallBlind: 25,
        bigBlind: 50,
        seats: 6,
        chipKind: 'wallet',
      })
    })

    it('can be listed when public tables are on', async () => {
      const sent = draw(true, ME)
      await screen.findByRole('link', { name: /Carteira/ })
      await pick('Só contas')
      await pick('Em Mesas abertas')
      await pick('Criar mesa')
      await screen.findByText('Mesa pronta. Chame o pessoal')
      expect(sent()).toMatchObject({ chipKind: 'wallet', visibility: 'public' })
    })

    it('forgets the list when the choice goes back to the link', async () => {
      const sent = draw(true, ME)
      await screen.findByRole('link', { name: /Carteira/ })
      await pick('Só contas')
      await pick('Em Mesas abertas')
      await pick('Só com o link')
      await pick('Criar mesa')
      await screen.findByText('Mesa pronta. Chame o pessoal')
      expect(sent()).not.toHaveProperty('visibility')
      expect(sent()).not.toHaveProperty('chipKind')
    })

    it('sends a guest to Google, and back here', async () => {
      draw(false, { account: null })
      await pick('Só contas')
      expect(screen.getByText(/entre com a sua/)).toBeInTheDocument()
      expect(screen.queryByRole('button', { name: 'Criar mesa' })).not.toBeInTheDocument()
      for (const link of screen.getAllByRole('link', { name: 'Entrar com Google' })) {
        expect(link).toHaveAttribute('href', '/api/auth/google?returnTo=%2Fnew')
      }
    })
  })
})
