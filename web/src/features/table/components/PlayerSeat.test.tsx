import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import type { Seat } from '../../../generated/messages'
import { PlayerSeat } from './PlayerSeat'
import { EmptySeat } from './EmptySeat'

const seat = (patch: Partial<Seat> = {}): Seat => ({
  seat: 1,
  nickname: 'Duda',
  stack: 4850,
  status: 'active',
  connected: true,
  inHand: true,
  allIn: false,
  streetBet: 150,
  lastAction: 'raise',
  holeCards: null,
  leavingAfterHand: false,
  ...patch,
})

describe('PlayerSeat', () => {
  it('shows name, stack and the last action tag', () => {
    render(<PlayerSeat seat={seat()} position={1} mode="desk" />)
    const plate = screen.getByRole('group', { name: 'Duda, 4.850 fichas' })
    expect(plate).toHaveTextContent('Aumentou para 150')
    expect(plate).toHaveTextContent('D')
  })

  it('shows "All-in" instead of the stack', () => {
    render(
      <PlayerSeat
        seat={seat({ allIn: true, stack: 0, lastAction: 'all_in' })}
        position={2}
        mode="mob"
      />,
    )
    expect(screen.getByRole('group', { name: 'Duda, all-in' })).toBeInTheDocument()
  })

  it.each([
    [{ status: 'sitting_out' as const, inHand: false }, 'De fora'],
    [{ leavingAfterHand: true }, 'Sai após a mão'],
    [{ connected: false }, 'Desconectado'],
  ])('shows the badge %j', (patch, text) => {
    render(<PlayerSeat seat={seat(patch)} position={3} mode="desk" />)
    expect(screen.getByText(text)).toBeInTheDocument()
  })

  it('has the turn ring and the clock for whoever has the turn', () => {
    render(
      <PlayerSeat
        seat={seat()}
        position={1}
        mode="desk"
        turn={{
          clock: {
            seat: 1,
            turnRemainingMs: 20000,
            reserveRemainingMs: 30000,
            usingReserve: false,
          },
          totals: { key: 'k', turn: 20000, reserve: 30000 },
          receivedAt: performance.now(),
        }}
      />,
    )
    expect(screen.getByRole('group')).toHaveClass('turn')
    expect(screen.getByRole('progressbar', { name: 'Tempo da vez' })).toBeInTheDocument()
  })

  it('is a button for the host', async () => {
    const onSelect = vi.fn()
    render(<PlayerSeat seat={seat()} position={1} mode="desk" onSelect={onSelect} />)
    await userEvent.click(screen.getByRole('button', { name: /Tirar da mesa/ }))
    expect(onSelect).toHaveBeenCalledOnce()
  })
})

describe('EmptySeat', () => {
  it('says "Lugar vago" and copies the invite', async () => {
    const onCopy = vi.fn()
    render(<EmptySeat position={4} mode="desk" copied={false} onCopy={onCopy} />)
    await userEvent.click(screen.getByRole('button', { name: 'Lugar vago. Copiar convite' }))
    expect(onCopy).toHaveBeenCalledOnce()
  })
})
