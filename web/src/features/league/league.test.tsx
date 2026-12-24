import { act, fireEvent, screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, describe, expect, it, vi } from 'vitest'
import type { Guest, League, LeagueMatch, LeagueResult, Me } from '../../generated/messages'
import { ME } from '../../test/account'
import { mockFetch, renderPage } from '../../test/render'
import { LeagueInvitePage } from './LeagueInvitePage'
import { LeaguePage } from './LeaguePage'
import { LeagueResultPage } from './LeagueResultPage'
import { LeaguesPage } from './LeaguesPage'

/** An instant in the time of whoever runs the test. */
const local = (day: number, hour: number, minute = 0) =>
  new Date(2026, 11, day, hour, minute).toISOString()

const MATCH: LeagueMatch = {
  id: 9,
  startsAt: local(29, 21),
  waitsUntil: null,
  code: '',
  confirmed: ['Bia', 'Duda'],
  seats: 6,
  isGoing: false,
}

const LEAGUE: League = {
  id: 7,
  name: 'Liga dos Bagres',
  inviteCode: '7K2QM9XA',
  isOrganizer: false,
  season: 2,
  winBonus: 3,
  seasonMatches: 8,
  played: 5,
  isOver: false,
  canSchedule: true,
  champions: [],
  missedAt: null,
  members: [
    { id: 1, nickname: 'Bia', isOrganizer: true, isYou: false },
    { id: 2, nickname: 'Traíra', isOrganizer: false, isYou: true },
  ],
  ranking: [
    { position: 1, nickname: 'Bia', wins: 2, last: [4, 1, 2], points: 25, isYou: false },
    { position: 2, nickname: 'Traíra', wins: 0, last: [], points: 0, isYou: true },
    { position: 2, nickname: '', wins: 0, last: [6], points: 0, isYou: false },
  ],
  matches: [MATCH],
  winners: [{ code: 'ABCDEFGH', playedAt: local(15, 21), nickname: 'Bia' }],
  pastSeasons: [{ number: 1, champions: ['Bia', 'Duda'] }],
}

interface Answers {
  me?: Me | Guest
  [url: string]: unknown
}

/** Answers GETs by address; anything else is a 204, or what `write` says. */
function serve(answers: Answers, write?: { status: number; body: unknown }) {
  return mockFetch((url, init) => {
    if (url === '/api/config') return { body: { accounts: true, googleLogin: true, leagues: true } }
    if (url === '/api/me') return { body: answers.me ?? ME }
    if (init?.method !== 'GET') return write ?? { body: null }
    if (url in answers) return { body: answers[url] }
    return { status: 404, body: { error: 'league_not_found' } }
  })
}

const calls = (fetch: ReturnType<typeof serve>): unknown[][] =>
  fetch.mock.calls
    .filter(([, init]) => init?.method !== 'GET')
    .map(([url, init]) => [
      init?.method,
      url,
      ...(typeof init?.body === 'string' ? [JSON.parse(init.body) as unknown] : []),
    ])

function openLeague(patch: Partial<League> = {}, me: Me = ME) {
  const fetch = serve({ me, '/api/leagues/7': { ...LEAGUE, ...patch } })
  renderPage(<LeaguePage id={7} />)
  return fetch
}

const title = (name: string) => screen.findByRole('heading', { level: 1, name })

afterEach(() => {
  vi.unstubAllGlobals()
  vi.restoreAllMocks()
})

describe('LeaguePage', () => {
  it('shows the season, the ranking, the next match and the winners', async () => {
    openLeague()
    await title('Liga dos Bagres')
    expect(screen.getByText('Temporada 2, com 5 de 8 partidas jogadas.')).toBeInTheDocument()
    const rows = within(screen.getByRole('table', { name: 'Ranking da temporada' }))
      .getAllByRole('row')
      .slice(1)
      .map((r) => [...r.children].map((c) => c.textContent))
    expect(rows).toEqual([
      ['1', 'Bia', '2', '4º 1º 2º', '25'],
      ['2', 'Você', '0', '–', '0'],
      ['2', 'Conta apagada', '0', '6º', '0'],
    ])
    expect(screen.getByText(/Vencer vale 3 a mais/)).toBeInTheDocument()
    expect(screen.getByText('Terça, 29 de dezembro, às 21h')).toBeInTheDocument()
    expect(
      screen.getByText('2 de 6 confirmados. Não gasta fichas da carteira.'),
    ).toBeInTheDocument()
    expect(screen.getByRole('link', { name: '15 dez' })).toHaveAttribute(
      'href',
      '/league/result/ABCDEFGH',
    )
    expect(screen.getByText('Bia e Duda')).toBeInTheDocument()
    // Nothing of the organizer.
    expect(screen.queryByRole('heading', { name: 'Organizar' })).not.toBeInTheDocument()
    expect(screen.queryByRole('button', { name: /Desmarcar|Remover/ })).not.toBeInTheDocument()
  })

  it('confirms and takes back the presence', async () => {
    const fetch = openLeague()
    const going = await screen.findByRole('button', { name: 'Vou jogar' })
    expect(going).toHaveAttribute('aria-pressed', 'false')
    await userEvent.click(going)
    expect(calls(fetch)).toEqual([['PUT', '/api/leagues/7/matches/9/presence']])
  })

  it('shows a confirmed presence, and undoes it', async () => {
    const fetch = openLeague({ matches: [{ ...MATCH, isGoing: true }] })
    const going = await screen.findByRole('button', { name: 'Presença confirmada' })
    expect(going).toHaveAttribute('aria-pressed', 'true')
    await userEvent.click(going)
    expect(calls(fetch)).toEqual([['DELETE', '/api/leagues/7/matches/9/presence']])
  })

  it('says who it waits for, that it is full, and that one did not happen', async () => {
    openLeague({
      missedAt: local(22, 21),
      matches: [
        { ...MATCH, isGoing: true, waitsUntil: local(29, 21, 10) },
        { ...MATCH, id: 10, confirmed: ['A', 'B', 'C', 'D', 'E', 'F'] },
      ],
    })
    expect(await screen.findByText(/Esperando quem falta até 21h10/)).toBeInTheDocument()
    expect(screen.getByText('Os lugares acabaram.')).toBeInTheDocument()
    expect(screen.getByText(/A partida de 22 dez não aconteceu/)).toBeInTheDocument()
  })

  it.each([
    ['who plays', '7K2QM9XA', 'Ir para a partida', '/m/7K2QM9XA'],
    ['who does not', 'ABCDEFGH', 'Acompanhar', '/league/result/7K2QM9XA'],
  ])('leads %s to a match being played', async (_who, code, name, href) => {
    openLeague(
      { matches: [{ ...MATCH, code: '7K2QM9XA' }] },
      { ...ME, leagueMatch: { code, league: 'Liga dos Bagres' } },
    )
    await waitFor(() => {
      expect(screen.getByRole('link', { name })).toHaveAttribute('href', href)
    })
  })

  it('copies the invite, or shows it when the browser refuses', async () => {
    const user = userEvent.setup()
    openLeague()
    await user.click(await screen.findByRole('button', { name: 'Convidar para a liga' }))
    expect(await screen.findByText(/Link copiado/)).toBeInTheDocument()
    expect(await navigator.clipboard.readText()).toBe(
      `${window.location.origin}/league/invite/7K2QM9XA`,
    )
    vi.spyOn(navigator.clipboard, 'writeText').mockRejectedValue(new Error('no'))
    await user.click(screen.getByRole('button', { name: 'Convidar para a liga' }))
    expect(await screen.findByText(/league\/invite\/7K2QM9XA/)).toBeInTheDocument()
  })

  it('lets the organizer schedule in their own time', async () => {
    const fetch = openLeague({ isOrganizer: true })
    fireEvent.change(await screen.findByLabelText('Dia e hora da partida'), {
      target: { value: '2026-12-30T20:30' },
    })
    await userEvent.click(screen.getByRole('button', { name: 'Marcar partida' }))
    expect(calls(fetch)).toEqual([
      ['POST', '/api/leagues/7/matches', { startsAt: local(30, 20, 30) }],
    ])
    await waitFor(() => {
      expect(screen.getByLabelText('Dia e hora da partida')).toHaveValue('')
    })
  })

  it.each([
    ['Desmarcar', 'Desmarcar', ['DELETE', '/api/leagues/7/matches/9']],
    ['Trocar o link de convite', 'Trocar', ['POST', '/api/leagues/7/invite']],
    ['Encerrar a temporada', 'Encerrar', ['DELETE', '/api/leagues/7/seasons/current']],
    ['Remover Bia', 'Remover', ['DELETE', '/api/leagues/7/members/1']],
    ['Sair da liga', 'Sair da liga', ['DELETE', '/api/leagues/7/members/2']],
  ])('asks before "%s"', async (open, yes, call) => {
    const fetch = openLeague({ isOrganizer: true })
    await userEvent.click(await screen.findByRole('button', { name: open }))
    expect(calls(fetch)).toEqual([])
    const dialog = screen.getByRole('dialog')
    await userEvent.click(within(dialog).getByRole('button', { name: yes }))
    expect(calls(fetch)).toEqual([call])
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument()
  })

  it('has the champion of a season that ended, and the organizer starts another', async () => {
    const fetch = openLeague({
      isOrganizer: true,
      isOver: true,
      canSchedule: false,
      matches: [],
      champions: ['Bia', 'Duda'],
    })
    expect(await screen.findByText('Campeões: Bia e Duda')).toBeInTheDocument()
    const matches = screen.getByLabelText('Partidas na temporada')
    await userEvent.clear(matches)
    await userEvent.type(matches, '12')
    await userEvent.click(screen.getByRole('button', { name: 'Começar nova temporada' }))
    expect(calls(fetch)).toEqual([['POST', '/api/leagues/7/seasons', { matches: 12 }]])
  })

  it('says why something was refused', async () => {
    serve({ '/api/leagues/7': LEAGUE }, { status: 409, body: { error: 'match_full' } })
    renderPage(<LeaguePage id={7} />)
    await userEvent.click(await screen.findByRole('button', { name: 'Vou jogar' }))
    expect(await screen.findByRole('alert')).toHaveTextContent('todos os lugares confirmados')
  })

  it('does not open to a stranger', async () => {
    serve({})
    renderPage(<LeaguePage id={7} />)
    await title('Não deu para abrir a liga')
    expect(screen.queryByRole('button', { name: 'Tentar de novo' })).not.toBeInTheDocument()
  })
})

describe('LeaguesPage', () => {
  it('lists the leagues and creates one', async () => {
    const leagues = [
      { id: 7, name: 'Liga dos Bagres', members: 6, nextMatchAt: local(29, 21, 30) },
      { id: 8, name: 'Outra', members: 1, nextMatchAt: null },
    ]
    const fetch = serve({ '/api/leagues': { leagues } }, { status: 201, body: { id: 9 } })
    renderPage(<LeaguesPage />)
    expect(await screen.findByRole('link', { name: 'Liga dos Bagres' })).toHaveAttribute(
      'href',
      '/league/7',
    )
    expect(
      screen.getByText('6 membros. Próxima partida: Terça, 29 de dezembro, às 21h30.'),
    ).toBeInTheDocument()
    expect(screen.getByText('1 membro. Nenhuma partida marcada.')).toBeInTheDocument()
    await userEvent.type(screen.getByLabelText('Nome da liga'), 'Nova')
    await userEvent.click(screen.getByRole('button', { name: 'Criar liga' }))
    expect(await screen.findByText('other route')).toBeInTheDocument()
    expect(calls(fetch)).toEqual([['POST', '/api/leagues', { name: 'Nova', matches: 8 }]])
  })

  it('asks a guest to sign in, and asks nothing of the server', async () => {
    const fetch = serve({ me: { account: null } })
    renderPage(<LeaguesPage />)
    const main = await screen.findByRole('main')
    expect(await within(main).findByRole('link', { name: 'Entrar com Google' })).toBeInTheDocument()
    expect(fetch.mock.calls.map(([url]) => url)).not.toContain('/api/leagues')
  })

  it('goes home while the leagues are off', async () => {
    mockFetch((url) => ({
      body: url === '/api/config' ? { accounts: true, googleLogin: true } : ME,
    }))
    renderPage(<LeaguesPage />, '/league', '/league')
    expect(await screen.findByText('other route')).toBeInTheDocument()
  })
})

describe('LeagueInvitePage', () => {
  const url = '/api/leagues/invites/7K2QM9XA'
  const invite = { name: 'Liga dos Bagres', members: 3, leagueId: 0 }
  const open = () =>
    renderPage(
      <LeagueInvitePage code="7K2QM9XA" />,
      '/league/invite/7K2QM9XA',
      '/league/invite/7K2QM9XA',
    )

  it('joins the league', async () => {
    const fetch = serve({ [url]: invite }, { status: 200, body: { id: 7 } })
    open()
    await title('Liga dos Bagres')
    await userEvent.click(await screen.findByRole('button', { name: 'Entrar na liga' }))
    expect(await screen.findByText('other route')).toBeInTheDocument()
    expect(calls(fetch)).toEqual([['POST', url]])
  })

  it('brings a guest back after signing in', async () => {
    serve({ me: { account: null }, [url]: invite })
    open()
    const main = screen.getByRole('main')
    expect(await within(main).findByRole('link', { name: 'Entrar com Google' })).toHaveAttribute(
      'href',
      expect.stringContaining(encodeURIComponent('/league/invite/7K2QM9XA')),
    )
  })

  it('takes a member to the league', async () => {
    serve({ [url]: { ...invite, leagueId: 7 } })
    open()
    expect(await screen.findByText('other route')).toBeInTheDocument()
  })
})

describe('LeagueResultPage', () => {
  const RESULT: LeagueResult = {
    code: '7K2QM9XA',
    leagueId: 7,
    league: 'Liga dos Bagres',
    startsAt: local(29, 21),
    status: 'finished',
    winningHand: { category: 'one_pair', ranks: ['A'] },
    players: [
      { nickname: 'Bia', position: 1, points: 5, isYou: false },
      { nickname: 'Traíra', position: 2, points: 1, isYou: true },
      { nickname: '', position: 3, points: 0, isYou: false },
    ],
    absent: ['Caio', 'Duda'],
  }
  const open = async (patch: Partial<LeagueResult>) => {
    serve({ '/api/leagues/results/7K2QM9XA': { ...RESULT, ...patch } })
    renderPage(<LeagueResultPage code="7K2QM9XA" />)
    await screen.findByRole('table')
    await act(() => Promise.resolve())
  }
  const heading = () => screen.getByRole('heading', { level: 1 }).textContent
  const rows = () =>
    within(screen.getByRole('table'))
      .getAllByRole('row')
      .slice(1)
      .map((r) => r.textContent)

  it('has positions, points and who did not come', async () => {
    await open({})
    expect(heading()).toBe('Você ficou em 2º')
    expect(screen.getByText('1 ponto no ranking.')).toBeInTheDocument()
    expect(screen.getByText(/^Bia venceu a final com /)).toBeInTheDocument()
    expect(screen.getByText('Faltaram: Caio e Duda.')).toBeInTheDocument()
    expect(rows()).toEqual(['1ºBia5', '2ºVocê1', '3ºConta apagada0'])
    expect(screen.getByRole('link', { name: 'Ver o ranking' })).toHaveAttribute('href', '/league/7')
  })

  it('leads back to a match still being played', async () => {
    await open({
      status: 'playing',
      winningHand: null,
      absent: [],
      players: RESULT.players.map((p) => ({ ...p, position: 0, points: 0 })),
    })
    expect(heading()).toBe('Você ainda está no jogo')
    expect(rows()[1]).toBe('Em jogoVocê–')
    expect(screen.getByRole('link', { name: 'Voltar para a mesa' })).toHaveAttribute(
      'href',
      '/m/7K2QM9XA',
    )
  })

  it('gives no points when it was cancelled', async () => {
    await open({
      status: 'cancelled',
      winningHand: null,
      players: RESULT.players.map((p) => ({ ...p, points: 0 })),
    })
    expect(heading()).toBe('Partida cancelada')
    expect(rows()[1]).toBe('2ºVocê–')
  })

  it('does not lead to a table who did not play', async () => {
    await open({
      status: 'playing',
      winningHand: null,
      players: [{ nickname: 'Bia', position: 0, points: 0, isYou: false }],
    })
    expect(heading()).toBe('Partida em andamento')
    expect(screen.queryByRole('link', { name: 'Assistir' })).not.toBeInTheDocument()
  })
})
