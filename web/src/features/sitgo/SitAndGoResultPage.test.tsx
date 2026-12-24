import { screen, within } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import type { ResultPlayer, SitAndGoResult } from '../../generated/messages'
import { ME } from '../../test/account'
import { mockFetch, renderPage } from '../../test/render'
import { SitAndGoResultPage } from './SitAndGoResultPage'
import { resultSummary } from './resultText'

const player = (
  nickname: string,
  position: number,
  prize = 0,
  patch: Partial<ResultPlayer> = {},
): ResultPlayer => ({
  nickname,
  position,
  prize,
  refund: 0,
  isDeleted: false,
  isYou: false,
  ...patch,
})

const FINISHED: SitAndGoResult = {
  code: '7K2QM9XA',
  buyIn: 1000,
  seats: 6,
  status: 'finished',
  prizes: [3000, 1800, 1200],
  winningHand: { category: 'straight', ranks: ['K'] },
  players: [
    player('Duda', 1, 3000),
    player('Traíra', 2, 1800, { isYou: true }),
    player('Caio', 3, 1200),
    player('', 4, 0, { isDeleted: true }),
  ],
}

function open(result: SitAndGoResult | { error: string }, status = 200) {
  mockFetch((url) => {
    if (url === '/api/config')
      return { body: { accounts: true, googleLogin: true, sitAndGo: true } }
    if (url.startsWith('/api/sit-and-go/results/')) return { status, body: result }
    return { body: ME }
  })
  renderPage(<SitAndGoResultPage code="7K2QM9XA" />)
}

afterEach(() => {
  vi.unstubAllGlobals()
})

describe('resultSummary', () => {
  const as = (me: ResultPlayer, others: ResultPlayer[], patch: Partial<SitAndGoResult> = {}) =>
    resultSummary({ ...FINISHED, players: [me, ...others], ...patch })
  const you = { isYou: true }

  it('tells the champion', () => {
    expect(as(player('Eu', 1, 3000, you), [])).toEqual({
      title: 'Você venceu!',
      lines: [
        'Prêmio de 3.000 fichas, já na carteira.',
        'A última mão foi sua com sequência até o rei.',
      ],
    })
  })

  it('tells who has no prize, and leaves out a hand nobody saw', () => {
    expect(as(player('Eu', 4, 0, you), [player('Duda', 1)], { winningHand: null })).toEqual({
      title: 'Você ficou em 4º',
      lines: ['Essa posição não tem prêmio.', 'Duda venceu a final.'],
    })
  })

  it('tells a tie', () => {
    const { title, lines } = as(player('Eu', 2, 1500, you), [
      player('Duda', 1),
      player('Caio', 2, 1500),
    ])
    expect(title).toBe('Você empatou em 2º')
    expect(lines[0]).toBe('Você dividiu o 2º lugar com Caio.')
  })

  it('tells who is out while the others play', () => {
    const { lines } = as(player('Eu', 5, 0, you), [player('Duda', 0)], { status: 'playing' })
    expect(lines).toEqual(['Essa posição não tem prêmio.', 'A partida continua.'])
  })

  it('tells what came back from a cancelled tournament', () => {
    const { title, lines } = as(player('Eu', 0, 0, { ...you, refund: 2000 }), [], {
      status: 'cancelled',
    })
    expect(title).toBe('Partida cancelada')
    expect(lines[0]).toBe('2.000 fichas voltaram para a sua carteira.')
  })
})

describe('SitAndGoResultPage', () => {
  it('shows the podium and the standings, with the own row as "Você"', async () => {
    open(FINISHED)
    expect(await screen.findByRole('heading', { name: 'Você ficou em 2º' })).toBeInTheDocument()
    expect(screen.getByText('Duda venceu a final com sequência até o rei.')).toBeInTheDocument()
    const steps = within(screen.getByRole('list', { name: 'Pódio' })).getAllByRole('listitem')
    expect(steps.map((s) => s.textContent)).toEqual(['2ºTraíra1.800', '1ºDuda3.000', '3ºCaio1.200'])
    const rows = within(screen.getByRole('table', { name: 'Classificação' })).getAllByRole('row')
    expect(rows.slice(2).map((r) => r.textContent)).toEqual([
      '2ºVocê1.800',
      '3ºCaio1.200',
      '4ºConta apagada–',
    ])
    expect(screen.getByRole('link', { name: 'Jogar outro' })).toHaveAttribute('href', '/sit-and-go')
    expect(screen.queryByRole('link', { name: 'Assistir' })).not.toBeInTheDocument()
  })

  it('leads who is out to watch the rest', async () => {
    open({
      ...FINISHED,
      status: 'playing',
      winningHand: null,
      players: [player('Duda', 0), player('Caio', 0), player('Traíra', 3, 1200, { isYou: true })],
    })
    expect(await screen.findByRole('link', { name: 'Assistir' })).toHaveAttribute(
      'href',
      '/m/7K2QM9XA?watch',
    )
    expect(screen.getAllByText('Em jogo')).toHaveLength(4)
  })

  it('does not show a result of others', async () => {
    open({ error: 'result_not_found' }, 404)
    expect(await screen.findByRole('alert')).toHaveTextContent('Só quem jogou pode abrir')
    expect(screen.queryByRole('table')).not.toBeInTheDocument()
  })
})
