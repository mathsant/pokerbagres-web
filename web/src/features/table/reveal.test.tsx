import { render, screen } from '@testing-library/react'
import { MemoryRouter } from 'react-router'
import { afterEach, describe, expect, it, vi } from 'vitest'
import type { TableStateMessage } from '../../generated/messages'
import { foldedOut, revealedFold, seatOf } from '../../test/tableStates'
import { TableScreen } from './TablePage'

function draw(view: TableStateMessage) {
  render(
    <MemoryRouter>
      <TableScreen
        code="7K2QM9XA"
        view={view}
        status="open"
        rejected={null}
        receivedAt={0}
        clockTotals={null}
        startingStack={5000}
        botStack={5000}
        send={vi.fn()}
      />
    </MemoryRouter>,
  )
}

const cardsOf = (group: HTMLElement) =>
  [...group.querySelectorAll('[role=img]')].map((el) => el.getAttribute('aria-label'))

afterEach(() => {
  vi.unstubAllGlobals()
})

describe('revealed hands', () => {
  it('reminds of the option while the hand runs, and shows no card before the end', () => {
    draw(revealedFold().prev)
    expect(screen.getByText('Mãos reveladas no fim')).toBeInTheDocument()
    expect(cardsOf(screen.getByRole('group', { name: 'Cartas de Caio' }))).toEqual([
      'Carta virada',
      'Carta virada',
    ])
    expect(screen.queryByRole('group', { name: /Cartas de Bia/ })).not.toBeInTheDocument()
  })

  it('opens every hand at the end, with its name and who folded, even of who left', () => {
    draw(revealedFold().next)
    const bia = screen.getByRole('group', { name: 'Cartas de Bia, desistiu: um par de reis' })
    expect(cardsOf(bia)).toEqual(['K de paus', 'K de copas'])
    const caio = screen.getByRole('group', { name: 'Cartas de Caio, desistiu: um par de valetes' })
    expect(cardsOf(caio)).toEqual(['J de paus', 'J de copas'])
    expect(screen.getByRole('group', { name: 'Suas cartas' })).toBeInTheDocument()
    expect(screen.getByText('Você: um par de ases')).toBeInTheDocument()
    // Bia has no plate anymore: the label says whose cards those are.
    expect(screen.getByText('Bia desistiu')).toBeInTheDocument()
    expect(screen.getByText('Desistiu')).toBeInTheDocument()
  })

  it('shows the own cards again to who folded', () => {
    const { next } = revealedFold()
    const mine = next.hand?.result?.revealed?.[0]
    if (mine) mine.folded = true
    next.seats[0] = seatOf(0, { inHand: false, lastAction: 'fold' })
    draw(next)
    expect(cardsOf(screen.getByRole('group', { name: 'Suas cartas' }))).toEqual([
      'A de espadas',
      'A de ouros',
    ])
    expect(screen.getByText('Desistiu: um par de ases')).toBeInTheDocument()
  })

  it('does not call the cards of who left mine, after sitting in their place', () => {
    const { next } = revealedFold()
    next.you = { seat: 1, status: 'active', isHost: false }
    next.seats[1] = seatOf(1, { nickname: 'Nova', inHand: false })
    draw(next)
    expect(screen.queryByRole('group', { name: 'Suas cartas' })).not.toBeInTheDocument()
    expect(
      screen.getByRole('group', { name: 'Cartas de Bia, desistiu: um par de reis' }),
    ).toBeInTheDocument()
    expect(screen.getByText('Bia desistiu: um par de reis')).toBeInTheDocument()
  })

  it('shows only the cards when the hand ended before the flop', () => {
    const { next } = revealedFold()
    if (next.hand) next.hand.board = []
    for (const r of next.hand?.result?.revealed ?? []) r.rank = null
    draw(next)
    expect(screen.getByRole('group', { name: 'Cartas de Caio, desistiu' })).toBeInTheDocument()
    expect(screen.queryByText(/um par/)).not.toBeInTheDocument()
  })

  it('changes nothing at a table without the option', () => {
    draw(foldedOut().next)
    expect(screen.queryByText('Mãos reveladas no fim')).not.toBeInTheDocument()
    expect(screen.queryByRole('group', { name: /Cartas de/ })).not.toBeInTheDocument()
  })
})
