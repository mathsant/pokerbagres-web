import { act, render, screen } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { TurnClock } from './TurnClock'

beforeEach(() => {
  vi.useFakeTimers()
})

afterEach(() => {
  vi.useRealTimers()
})

describe('TurnClock', () => {
  it('drains and turns to the reserve color without a new message', () => {
    const clock = {
      seat: 0,
      graceRemainingMs: 0,
      turnRemainingMs: 1000,
      reserveRemainingMs: 30000,
      usingReserve: false,
    }
    render(
      <TurnClock
        clock={clock}
        totals={{ key: 'k', turn: 20000, reserve: 30000 }}
        receivedAt={performance.now()}
      />,
    )
    const bar = screen.getByRole('progressbar', { name: 'Tempo da vez' })
    expect(bar).toHaveAttribute('aria-valuenow', '5')
    act(() => {
      vi.advanceTimersByTime(4000)
    })
    const reserve = screen.getByRole('progressbar', { name: 'Tempo de reserva' })
    expect(reserve).toHaveAttribute('data-phase', 'reserve')
    expect(reserve).toHaveAttribute('aria-valuetext', '27 s')
  })
})
