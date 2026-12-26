import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { act, fireEvent, render, screen, within } from '@testing-library/react'
import { MemoryRouter } from 'react-router'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { TableStateMessage } from '../../generated/messages'
import { after, allInRunout, dealt, entry, foldedOut } from '../../test/tableStates'
import { TIMES } from './scene'
import { playSound } from './sound'
import { TablePage } from './TablePage'
import { useTableStore } from './tableStore'

vi.mock('./useTableSocket', () => ({ useTableSocket: () => undefined }))
vi.mock('./sound', async (original) => ({
  ...(await original<typeof import('./sound')>()),
  playSound: vi.fn(),
}))

const store = () => useTableStore.getState()
const receive = (msg: TableStateMessage) => {
  act(() => {
    store().receive(msg)
  })
}
const pass = (ms: number) => {
  act(() => {
    vi.advanceTimersByTime(ms)
  })
}
const sounds = () => vi.mocked(playSound).mock.calls.map(([kind]) => kind)
const running = () => document.querySelector('[data-scene]') !== null
const faces = () =>
  screen
    .queryAllByRole('img')
    .map((el) => el.getAttribute('aria-label') ?? '')
    .filter((l) => / de (espadas|copas|ouros|paus)$/.test(l))

function resizeTo(w: number, h: number) {
  act(() => {
    window.innerWidth = w
    window.innerHeight = h
    window.dispatchEvent(new Event('resize'))
  })
}

beforeEach(() => {
  vi.useFakeTimers()
  vi.stubGlobal('fetch', () => new Promise(() => undefined))
  window.innerWidth = 1440
  window.innerHeight = 900
  window.localStorage.clear()
  vi.mocked(playSound).mockClear()
  render(
    <QueryClientProvider client={new QueryClient()}>
      <MemoryRouter>
        <TablePage code="7K2QM9XA" />
      </MemoryRouter>
    </QueryClientProvider>,
  )
  act(() => {
    store().reset()
    store().setStatus('open')
  })
})

afterEach(() => {
  vi.useRealTimers()
  vi.unstubAllGlobals()
  vi.restoreAllMocks()
})

describe('scenes on the table', () => {
  it('deals face down, turns only the own cards and ends on the state', () => {
    receive(dealt(3, 1))
    expect(running()).toBe(false)
    receive(dealt(3, 2))
    expect(screen.queryByRole('group', { name: 'Suas cartas' })).toBeNull()
    pass(TIMES.bet)
    expect(screen.getAllByRole('img', { name: 'Carta virada' })).toHaveLength(6)
    expect(faces()).toEqual([])
    pass(5 * TIMES.dealStep + TIMES.deal)
    expect(faces()).toEqual(['A de espadas', 'A de ouros'])
    pass(TIMES.flip)
    expect(running()).toBe(false)
    expect(faces()).toEqual(['A de espadas', 'A de ouros'])
    expect(sounds().filter((k) => k === 'card')).toHaveLength(6)
  })

  it('all-in: nothing on the page tells the end before the last card', () => {
    const { prev, next } = allInRunout(3)
    receive(prev)
    receive(next)
    const me = screen.getByRole('group', { name: 'Ana, você' })
    const frames = store().scene?.frames ?? []
    for (const f of frames.slice(0, -2)) {
      expect(document.body.textContent).not.toMatch(/venceu|leva|Sem fichas|Pegar mais/)
      expect(document.querySelector('.glow, .dim')).toBeNull()
      expect(me).toHaveTextContent('All-in')
      if (f === frames[frames.length - 3]) pass(f.ms - 1)
      else pass(f.ms)
    }
    fireEvent.click(screen.getByRole('button', { name: 'Últimas mãos' }))
    expect(screen.getByText('As mãos aparecem aqui quando terminam.')).toBeInTheDocument()
    pass(1)
    expect(screen.getByRole('list', { name: 'Mãos terminadas' })).toHaveTextContent('+10.000')
    fireEvent.click(screen.getByRole('button', { name: 'Fechar' }))
    expect(screen.getByText('Você venceu 15.000 com um par de ases')).toBeInTheDocument()
    expect(screen.getByRole('img', { name: 'K de paus' })).toHaveClass('dim')
    expect(screen.getByRole('img', { name: 'Q de espadas' })).toHaveClass('glow')
    // The chips only count after they arrive.
    expect(me).not.toHaveTextContent('15.000')
    pass(TIMES.showdownResult)
    expect(sounds()).toContain('win')
    expect(me).not.toHaveTextContent('15.000')
    pass(TIMES.pay)
    expect(running()).toBe(false)
    expect(me).toHaveTextContent('15.000')
  })

  it('shows the buttons during the scene, and acting ends it', () => {
    const send = vi.fn()
    store().setSender(send)
    const start = dealt(3)
    const flop = after(start, entry(0, 'call', 50), {
      hand: { street: 'flop', board: ['2c', '7d', 'Qs'] },
      you: { legal: { types: ['check', 'bet'], callAmount: 0, minTo: 50, maxTo: 4950 } },
    })
    receive(start)
    receive(flop)
    expect(running()).toBe(true)
    fireEvent.click(screen.getByRole('button', { name: 'Passar' }))
    expect(send).toHaveBeenCalledWith(expect.objectContaining({ action: 'check' }))
    expect(running()).toBe(false)
    expect(faces()).toContain('Q de espadas')
  })

  it.each([
    [
      'the page is hidden',
      () => {
        vi.spyOn(document, 'hidden', 'get').mockReturnValue(true)
        act(() => {
          document.dispatchEvent(new Event('visibilitychange'))
        })
      },
    ],
    [
      'the layout changes',
      () => {
        resizeTo(390, 844)
      },
    ],
  ])('goes to the last state when %s', (_, cut) => {
    const { prev, next } = foldedOut()
    receive(prev)
    receive(next)
    pass(100)
    expect(running()).toBe(true)
    cut()
    expect(running()).toBe(false)
    expect(screen.getByRole('group', { name: 'Ana, você' })).toHaveTextContent('5.075')
    expect(
      [...document.querySelectorAll<HTMLElement>('[data-motion]')].every(
        (el) => !el.style.transform,
      ),
    ).toBe(true)
    const before = sounds().length
    pass(10_000)
    expect(sounds()).toHaveLength(before)
  })

  it('with "reduzir movimento", keeps the order and the times but moves nothing', () => {
    vi.stubGlobal('matchMedia', () => ({ matches: true }))
    const { prev, next } = allInRunout(3)
    receive(prev)
    receive(next)
    let most = 0
    for (const f of store().scene?.frames ?? []) {
      const moving = [...document.querySelectorAll<HTMLElement>('[data-motion], [data-flip]')]
      expect(moving.every((el) => !el.style.transform)).toBe(true)
      const board = within(screen.getByRole('group', { name: 'Cartas da mesa' }))
      const up = board
        .queryAllByRole('img')
        .filter((el) => el.getAttribute('aria-label') !== 'Carta virada').length
      expect(up).toBeGreaterThanOrEqual(most)
      expect(up - most).toBeLessThanOrEqual(3)
      most = up
      pass(f.ms)
    }
    expect(most).toBe(5)
    expect(running()).toBe(false)
  })

  it('plays "sua vez" once per turn', () => {
    const mine = dealt(3)
    mine.clock = {
      seat: 0,
      graceRemainingMs: 2500,
      turnRemainingMs: 20000,
      reserveRemainingMs: 30000,
      usingReserve: false,
    }
    receive(mine)
    receive({ ...mine, stateSeq: mine.stateSeq + 1, waitingCount: 1 })
    expect(sounds()).toEqual(['turn'])
  })
})

describe.each([
  ['desktop', 1440, 900],
  ['phone', 390, 844],
])('reactions on the %s', (_, w, h) => {
  it('sends one, waits, and shows the one of others over the plate', () => {
    resizeTo(w, h)
    const send = vi.fn()
    store().setSender(send)
    receive(dealt(3))
    const button = screen.getByRole('button', { name: 'Reagir' })
    fireEvent.click(button)
    expect(
      within(screen.getByRole('group', { name: 'Reações' }))
        .getAllByRole('button')
        .map((b) => b.getAttribute('aria-label')),
    ).toEqual(['Palmas', 'Risada', 'Surpresa', 'Choro', 'Fogo', 'Peixe'])
    fireEvent.click(screen.getByRole('button', { name: 'Peixe' }))
    expect(send).toHaveBeenCalledWith(expect.objectContaining({ type: 'react', reaction: 'fish' }))
    expect(button).toBeDisabled()
    pass(3000)
    expect(button).toBeEnabled()

    act(() => {
      store().receive({ type: 'reaction', seat: 1, reaction: 'clap' })
    })
    expect(screen.getByRole('button', { name: /^Bia, / })).toHaveTextContent('👏')
    expect(screen.getByText('Bia reagiu: Palmas')).toHaveAttribute('aria-live', 'polite')
    pass(2500)
    expect(screen.queryByText('👏')).toBeNull()
  })

  it('mutes a person from the plate', () => {
    resizeTo(w, h)
    receive(dealt(3))
    fireEvent.click(screen.getByRole('button', { name: /^Bia, / }))
    fireEvent.click(screen.getByRole('button', { name: 'Silenciar reações' }))
    act(() => {
      store().receive({ type: 'reaction', seat: 1, reaction: 'clap' })
    })
    expect(screen.queryByText('👏')).toBeNull()
    fireEvent.click(screen.getByRole('button', { name: /^Bia, / }))
    expect(screen.getByRole('button', { name: 'Voltar a mostrar reações' })).toBeInTheDocument()
  })

  it('has "Som" and "Últimas mãos" at hand, and the list warns of the turn', () => {
    resizeTo(w, h)
    const mine = dealt(3)
    receive(mine)
    fireEvent.click(screen.getByRole('button', { name: /^Som/ }))
    fireEvent.click(screen.getByRole('button', { name: 'Silenciar' }))
    expect(screen.getByRole('button', { name: /^Mudo/ })).toBeInTheDocument()
    fireEvent.click(screen.getByRole('button', { name: 'Ligar o som' }))
    if (w < 860) fireEvent.click(screen.getByRole('button', { name: 'Menu' }))
    fireEvent.click(screen.getByRole('button', { name: 'Últimas mãos' }))
    expect(screen.queryByText('Sua vez de jogar')).toBeNull()
    receive(
      after(mine, entry(2, 'check', 50), {
        you: { legal: { types: ['check'], callAmount: 0, minTo: 0, maxTo: 0 } },
      }),
    )
    expect(screen.getByText('Sua vez de jogar')).toBeInTheDocument()
  })
})
