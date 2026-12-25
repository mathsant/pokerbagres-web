import { screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, describe, expect, it, vi } from 'vitest'
import type { TableSummary } from '../../generated/messages'
import { ME } from '../../test/account'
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
  chipKind: 'table',
  hostNickname: 'Matheus',
  players: [
    { seat: 0, nickname: 'Matheus', isBot: false },
    { seat: 2, nickname: 'Bia', isBot: false },
  ],
  canSit: true,
  replacesBot: false,
  revealHands: false,
  noRebuy: false,
  matchStarted: false,
  canStart: false,
  you: {
    isHost: false,
    seated: false,
    waiting: false,
    removed: false,
    lostSeat: false,
    position: 0,
  },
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
    expect(screen.queryByText(/cartas de todos/)).not.toBeInTheDocument()
  })

  it('tells the rules of a table without rebuy before sitting', async () => {
    setup({ body: { ...SUMMARY, noRebuy: true } })
    expect(await screen.findByText(/Mesa sem reentrada/)).toHaveTextContent(
      'quem fica sem fichas sai do jogo',
    )
    expect(screen.getByText(/Mesa sem reentrada/)).toHaveTextContent('ninguém mais entra')
    expect(screen.queryByRole('button', { name: /Começar/ })).not.toBeInTheDocument()
  })

  it('lets no one in after the match started', async () => {
    setup({ body: { ...SUMMARY, noRebuy: true, matchStarted: true, canSit: false } })
    expect(
      await screen.findByRole('heading', { name: 'Esta partida já começou' }),
    ).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Sentar na mesa' })).not.toBeInTheDocument()
  })

  it('starts the match for a host with no seat, also at a full table', async () => {
    const fetch = setup({
      body: {
        ...SUMMARY,
        noRebuy: true,
        canSit: false,
        canStart: true,
        you: { ...SUMMARY.you, isHost: true },
      },
    })
    await userEvent.click(
      await screen.findByRole('button', { name: 'Começar a partida sem jogar' }),
    )
    expect(fetch.mock.calls.find(([, init]) => init?.method === 'POST')?.[0]).toBe(
      '/api/tables/7K2QM9XA/start',
    )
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

  it('tells that the hands are revealed, before sitting', async () => {
    setup({ body: { ...SUMMARY, revealHands: true } })
    expect(
      await screen.findByText(/no fim de cada mão, as cartas de todos abrem/i),
    ).toBeInTheDocument()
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

  describe('with accounts on', () => {
    const WALLET: TableSummary = {
      ...SUMMARY,
      smallBlind: 50,
      bigBlind: 100,
      chipKind: 'wallet',
      buyIn: { min: 4000, max: 10000, returnForMs: 0 },
    }

    function draw(
      summary: TableSummary,
      me: Reply,
      seat: Reply = { body: { seat: 1 } },
      at = '/m/7K2QM9XA',
    ) {
      const fetch = mockFetch((url, init) => {
        if (init?.method === 'POST') return seat
        if (url === '/api/config') return { body: { accounts: true, googleLogin: true } }
        return url === '/api/me' ? me : { body: summary }
      })
      renderPage(<JoinTablePage code="7K2QM9XA" />, '/m/:code', at)
      return () =>
        fetch.mock.calls
          .filter(([, init]) => init?.method === 'POST')
          .map(([, init]) => JSON.parse(init?.body as string) as unknown)
    }

    it('fills in the nickname of the account at a common table, and lets it change', async () => {
      const sent = draw(SUMMARY, { body: ME })
      const field = await screen.findByLabelText('Como quer aparecer na mesa?')
      await screen.findByDisplayValue('Traíra')
      expect(screen.queryByText(/Já tenho conta/)).not.toBeInTheDocument()
      await userEvent.clear(field)
      expect(field).toHaveValue('')
      await userEvent.type(field, 'Outro')
      await userEvent.click(screen.getByRole('button', { name: 'Sentar na mesa' }))
      expect(sent()).toEqual([{ nickname: 'Outro' }])
    })

    it('offers Google to a guest, who can still play the common table', async () => {
      draw(SUMMARY, { body: { account: null } }, undefined, '/m/7K2QM9XA?login=failed')
      expect(
        await screen.findByRole('link', { name: 'Já tenho conta: entrar com Google' }),
      ).toHaveAttribute('href', '/api/auth/google?returnTo=%2Fm%2F7K2QM9XA')
      expect(screen.getByRole('status')).toHaveTextContent('Não deu para entrar com o Google')
      expect(screen.getByRole('button', { name: 'Sentar na mesa' })).toBeEnabled()
    })

    it('asks how much to bring at a wallet table, with the nickname fixed', async () => {
      const sent = draw(WALLET, { body: ME })
      const field = await screen.findByLabelText('Quanto levar para a mesa')
      expect(screen.getByText('Traíra')).toBeInTheDocument()
      expect(screen.queryByLabelText('Como quer aparecer na mesa?')).not.toBeInTheDocument()
      expect(screen.queryByText(/Não precisa de conta/)).not.toBeInTheDocument()
      await userEvent.clear(field)
      expect(screen.getByRole('button', { name: 'Sentar na mesa' })).toBeDisabled()
      await userEvent.type(field, '5000')
      await userEvent.click(screen.getByRole('button', { name: 'Sentar na mesa' }))
      expect(sent()).toEqual([{ amount: 5000 }])
    })

    it('has only Google for a guest at a wallet table', async () => {
      draw(WALLET, { body: { account: null } })
      expect(await screen.findByText(/Esta mesa é só para contas/)).toBeInTheDocument()
      expect(screen.queryByRole('textbox')).not.toBeInTheDocument()
      expect(screen.queryByRole('button', { name: /Sentar/ })).not.toBeInTheDocument()
    })

    it('leads to the wallet when the balance is short', async () => {
      draw(WALLET, { body: { ...ME, balance: 100 } })
      expect(await screen.findByText('Faltam 3.900 fichas.')).toBeInTheDocument()
      expect(screen.getByRole('link', { name: 'Ir para a Carteira' })).toHaveAttribute(
        'href',
        '/wallet',
      )
    })

    it('does not guess a balance when it does not load', async () => {
      draw(WALLET, { status: 500, body: { error: 'internal_error' } })
      expect(await screen.findByRole('alert')).toHaveTextContent('Não deu para carregar seu saldo')
      expect(screen.getByRole('button', { name: 'Tentar de novo' })).toBeInTheDocument()
      expect(screen.queryByText(/Entrar com Google/)).not.toBeInTheDocument()
    })

    it.each([
      [
        409,
        { error: 'seated_elsewhere', table: { code: 'AAAAAAAA', name: 'Mesa A' } },
        'Você já está na Mesa A. Saia dela antes de sentar aqui.',
      ],
      [503, { error: 'try_again' }, 'A mesa ainda não confirmou.'],
      [409, { error: 'insufficient_funds' }, 'Seu saldo não chega a esse valor.'],
      [409, { error: 'return_stack', min: 12000, forMs: 900000 }, 'Você saiu desta mesa há pouco'],
    ])('explains a refusal (%s %o)', async (status, body, text) => {
      draw(WALLET, { body: ME }, { status, body })
      await userEvent.click(await screen.findByRole('button', { name: 'Sentar na mesa' }))
      expect(await screen.findByRole('alert')).toHaveTextContent(text)
    })
  })

  it('names who deleted the account in the final scoreboard', async () => {
    const row = { buyIns: 1, stack: 0, net: 0, seated: false, isBot: false }
    setup({
      status: 410,
      body: { error: 'table_closed', scoreboard: [{ ...row, nickname: '', isDeleted: true }] },
    })
    expect(await screen.findByRole('rowheader', { name: 'Conta apagada' })).toBeInTheDocument()
  })
})
