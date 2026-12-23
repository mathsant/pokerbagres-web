import { act, fireEvent, screen } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { ME } from '../../../test/account'
import { mockFetch, renderPage } from '../../../test/render'
import { RefillPanel } from './RefillPanel'

const HOUR = 3600_000
const draw = (availableInMs: number) =>
  renderPage(
    <RefillPanel
      refill={{ amount: 15000, availableInMs, intervalMs: 4 * HOUR }}
      receivedAt={Date.now()}
    />,
  )

beforeEach(() => {
  vi.useFakeTimers()
  vi.setSystemTime(new Date(2026, 11, 23, 13, 31))
})

afterEach(() => {
  vi.useRealTimers()
  vi.unstubAllGlobals()
})

describe('RefillPanel', () => {
  it('waits with the time left, the local time and no button', () => {
    draw(4 * HOUR - 60_000)
    expect(screen.getByRole('heading', { name: 'Próxima recarga em 3h 59min' })).toBeInTheDocument()
    expect(screen.getByText('Mais 15.000 fichas às 17h30.')).toBeInTheDocument()
    expect(screen.queryByRole('button')).not.toBeInTheDocument()
  })

  it('turns into the button when the wait ends, without a reload', () => {
    draw(90_000)
    expect(screen.getByRole('heading')).toHaveTextContent('Próxima recarga em 2min')
    act(() => {
      vi.advanceTimersByTime(89_000)
    })
    expect(screen.queryByRole('button')).not.toBeInTheDocument()
    act(() => {
      vi.advanceTimersByTime(1000)
    })
    expect(screen.getByRole('heading')).toHaveTextContent('Sua recarga chegou')
    expect(
      screen.getByText('São 15.000 fichas a cada 4 horas. Elas não acumulam.'),
    ).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Coletar 15.000' })).toBeEnabled()
  })

  it('does not trust the clock of the device', () => {
    vi.setSystemTime(new Date(2040, 0, 1))
    draw(HOUR)
    expect(screen.getByRole('heading')).toHaveTextContent('Próxima recarga em 1h')
    expect(screen.queryByRole('button')).not.toBeInTheDocument()
  })

  it('asks the server to collect', async () => {
    const fetch = mockFetch(() => ({ body: ME }))
    draw(0)
    fireEvent.click(screen.getByRole('button', { name: 'Coletar 15.000' }))
    await act(() => vi.advanceTimersByTimeAsync(10))
    expect(fetch).toHaveBeenCalledWith(
      '/api/wallet/refill',
      expect.objectContaining({ method: 'POST' }),
    )
  })

  it('says when the refill was not ready', async () => {
    mockFetch(() => ({ status: 409, body: { error: 'refill_not_ready' } }))
    draw(0)
    fireEvent.click(screen.getByRole('button', { name: 'Coletar 15.000' }))
    await act(() => vi.advanceTimersByTimeAsync(10))
    expect(screen.getByRole('alert')).toHaveTextContent('A recarga ainda não está pronta.')
  })
})
