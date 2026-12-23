import { screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, describe, expect, it, vi } from 'vitest'
import type { TableSummary } from '../../generated/messages'
import { mockFetch, renderPage } from '../../test/render'
import { JoinTablePage } from './JoinTablePage'

const SUMMARY: TableSummary = {
  code: '7K2QM9XA',
  name: 'Mesa de terça',
  smallBlind: 25,
  bigBlind: 50,
  seatCount: 6,
  occupied: 2,
  startingStack: 5000,
  visibility: 'private',
  hostNickname: 'Matheus',
  players: [
    { seat: 0, nickname: 'Matheus', isBot: false },
    { seat: 2, nickname: 'Bia', isBot: false },
  ],
  canSit: true,
  replacesBot: false,
  you: { isHost: false, seated: false, waiting: false, removed: false, lostSeat: false },
}

type Reply = { status?: number; body: unknown }

function setup(summary: Reply, seat: Reply = { body: { seat: 1 } }) {
  const fetch = mockFetch((_url, init) => (init?.method === 'POST' ? seat : summary))
  renderPage(<JoinTablePage code="7K2QM9XA" />, '/m/:code', '/m/7K2QM9XA')
  return fetch
}

afterEach(() => {
  vi.unstubAllGlobals()
})

describe('JoinTablePage', () => {
  it('shows who invited, the table and the starting stack, without Google', async () => {
    setup({ body: SUMMARY })
    expect(await screen.findByText('Tem um lugar para você')).toBeInTheDocument()
    expect(screen.getByText(/Matheus chamou você para a/)).toHaveTextContent(
      'Matheus chamou você para a Mesa de terça. Blinds 25/50, com 2 de 6 lugares ocupados.',
    )
    expect(screen.getByText(/Você recebe 5.000 fichas/)).toBeInTheDocument()
    expect(
      screen.getByRole('img', { name: 'Mesa com 2 de 6 lugares ocupados' }),
    ).toBeInTheDocument()
    expect(screen.queryByText(/Google/)).not.toBeInTheDocument()
  })

  it('says "Você foi chamado" when the host has not sat yet', async () => {
    setup({ body: { ...SUMMARY, hostNickname: null, players: [], occupied: 0 } })
    expect(await screen.findByText(/Você foi chamado para a/)).toBeInTheDocument()
  })

  it('previews the typed nickname on the first free seat', async () => {
    setup({ body: SUMMARY })
    await userEvent.type(await screen.findByLabelText('Como quer aparecer na mesa?'), 'duda')
    expect(screen.getByRole('img', { name: 'Mesa com 3 de 6 lugares ocupados' })).toHaveTextContent(
      'Dvocê',
    )
  })

  it('sends the nickname to sit', async () => {
    const fetch = setup({ body: SUMMARY })
    await userEvent.type(await screen.findByLabelText('Como quer aparecer na mesa?'), 'Duda')
    await userEvent.click(screen.getByRole('button', { name: 'Sentar na mesa' }))
    const call = fetch.mock.calls.find(([, init]) => init?.method === 'POST')
    expect(call?.[0]).toBe('/api/tables/7K2QM9XA/seat')
    expect(JSON.parse(call?.[1]?.body as string)).toEqual({ nickname: 'Duda' })
  })

  it('shows a taken nickname on the field', async () => {
    setup({ body: SUMMARY }, { status: 409, body: { error: 'nickname_taken' } })
    await userEvent.type(await screen.findByLabelText('Como quer aparecer na mesa?'), 'bia')
    await userEvent.click(screen.getByRole('button', { name: 'Sentar na mesa' }))
    expect(await screen.findByRole('alert')).toHaveTextContent('Já tem alguém com esse apelido.')
  })

  it('shows "Mesa cheia" when every seat is taken', async () => {
    setup({ body: { ...SUMMARY, seatCount: 2, occupied: 2, canSit: false } })
    expect(await screen.findByRole('heading', { name: 'Mesa cheia' })).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Sentar na mesa' })).not.toBeInTheDocument()
  })

  it('shows "Mesa cheia" when the server refuses for a full table', async () => {
    setup({ body: SUMMARY }, { status: 409, body: { error: 'table_full' } })
    await userEvent.type(await screen.findByLabelText('Como quer aparecer na mesa?'), 'Duda')
    await userEvent.click(screen.getByRole('button', { name: 'Sentar na mesa' }))
    expect(await screen.findByRole('heading', { name: 'Mesa cheia' })).toBeInTheDocument()
  })

  it('marks the bots on the table', async () => {
    setup({
      body: {
        ...SUMMARY,
        players: [...SUMMARY.players, { seat: 3, nickname: 'Dourado', isBot: true }],
        occupied: 3,
      },
    })
    expect(
      await screen.findByRole('img', { name: 'Mesa com 3 de 6 lugares ocupados' }),
    ).toHaveTextContent('Dourado · bot')
  })

  it('offers the seat of a bot at a full table', async () => {
    const fetch = setup(
      { body: { ...SUMMARY, seatCount: 2, occupied: 2, replacesBot: true } },
      { body: { seat: -1, waiting: true } },
    )
    expect(await screen.findByText(/no lugar de um bot/)).toBeInTheDocument()
    await userEvent.type(screen.getByLabelText('Como quer aparecer na mesa?'), 'Duda')
    await userEvent.click(screen.getByRole('button', { name: 'Sentar na próxima mão' }))
    expect(fetch.mock.calls.some(([, init]) => init?.method === 'POST')).toBe(true)
  })

  it('shows an invalid invite with the way back home', async () => {
    setup({ status: 404, body: { error: 'table_not_found' } })
    expect(
      await screen.findByRole('heading', { name: 'Convite inválido ou mesa fechada' }),
    ).toBeInTheDocument()
    expect(screen.getByRole('link', { name: 'Voltar ao Início' })).toHaveAttribute('href', '/')
  })

  it('shows the final scoreboard of a closed table', async () => {
    setup({
      status: 410,
      body: {
        error: 'table_closed',
        scoreboard: [
          { nickname: 'Bia', buyIns: 1, stack: 0, net: 2000, seated: false },
          { nickname: 'Matheus', buyIns: 2, stack: 0, net: -2000, seated: false },
        ],
      },
    })
    const table = await screen.findByRole('table', { name: 'Placar final' })
    expect(table).toHaveTextContent('+2.000')
    expect(table).toHaveTextContent('−2.000')
  })

  it('refuses a removed browser', async () => {
    setup({ body: { ...SUMMARY, you: { isHost: false, seated: false, removed: true } } })
    expect(
      await screen.findByRole('heading', { name: 'Você foi removido desta mesa' }),
    ).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Sentar na mesa' })).not.toBeInTheDocument()
  })

  describe('at a public table', () => {
    const PUBLIC: TableSummary = { ...SUMMARY, visibility: 'public', hostNickname: null }

    async function trySit(reply: Reply) {
      setup({ body: PUBLIC }, reply)
      await userEvent.type(await screen.findByLabelText('Como quer aparecer na mesa?'), 'Duda')
      await userEvent.click(screen.getByRole('button', { name: 'Sentar na mesa' }))
    }

    it('does not say that someone invited the person', async () => {
      setup({ body: PUBLIC })
      expect(await screen.findByText(/aberta a qualquer pessoa/)).toHaveTextContent('Mesa de terça')
      expect(screen.queryByText(/chamou|chamado/)).not.toBeInTheDocument()
    })

    it('refuses a blocked nickname on the field', async () => {
      await trySit({ status: 400, body: { error: 'blocked_nickname' } })
      expect(await screen.findByRole('alert')).toHaveTextContent('Escolha outro apelido.')
      expect(screen.getByLabelText('Como quer aparecer na mesa?')).toBeInvalid()
    })

    it('leads back to the public table the person is at', async () => {
      await trySit({
        status: 409,
        body: { error: 'seated_elsewhere', table: { code: 'BBBBBBBB', name: 'Mesa B' } },
      })
      expect(await screen.findByRole('alert')).toHaveTextContent('Você já está na Mesa B')
      expect(screen.getByRole('link', { name: 'Voltar para a Mesa B' })).toHaveAttribute(
        'href',
        '/m/BBBBBBBB',
      )
    })

    it('says why the seat was lost, and lets the person sit again', async () => {
      setup({ body: { ...PUBLIC, you: { ...PUBLIC.you, lostSeat: true } } })
      expect(await screen.findByRole('status')).toHaveTextContent(
        'Você ficou ausente e perdeu o lugar',
      )
      expect(screen.getByRole('button', { name: 'Sentar na mesa' })).toBeInTheDocument()
    })

    it('says why the seat was lost at a full table too', async () => {
      setup({ body: { ...PUBLIC, canSit: false, you: { ...PUBLIC.you, lostSeat: true } } })
      expect(await screen.findByRole('heading', { name: 'Mesa cheia' })).toBeInTheDocument()
      expect(screen.getByRole('status')).toHaveTextContent('Você ficou ausente e perdeu o lugar')
    })
  })
})
