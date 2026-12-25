import { act, render, screen } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { playTimeText, WallClock } from './WallClock'

describe('WallClock', () => {
  beforeEach(() => {
    vi.useFakeTimers()
  })
  afterEach(() => {
    vi.useRealTimers()
  })

  it.each([
    [0, '0:00'],
    [59_999, '0:59'],
    [245_000, '4:05'],
    [3_600_000, '1:00:00'],
    [6_130_000, '1:42:10'],
    [90_600_000, '25:10:00'],
  ])('writes %i ms as %s', (ms, text) => {
    expect(playTimeText(ms)).toBe(text)
  })

  const clock = (playTimeMs: number | null, playTimeRunning: boolean) => (
    <WallClock mode="desk" table={{ playTimeMs, playTimeRunning }} receivedAt={performance.now()} />
  )
  const pass = (ms: number) => {
    act(() => {
      vi.advanceTimersByTime(ms)
    })
  }

  it('goes on from the time of the server, and stops when it does', () => {
    const { rerender } = render(clock(58_000, true))
    const timer = screen.getByRole('timer', { name: 'Tempo de jogo' })
    expect(timer).toHaveTextContent('0:58')
    pass(3000)
    expect(timer).toHaveTextContent('1:01')
    rerender(clock(62_000, false))
    pass(5000)
    expect(timer).toHaveTextContent('1:02')
  })

  it('waits at zero, and is not there when the server did not count', () => {
    const { rerender } = render(clock(0, false))
    pass(5000)
    expect(screen.getByRole('timer')).toHaveTextContent('0:00')
    rerender(clock(null, false))
    expect(screen.queryByRole('timer')).toBeNull()
  })
})
