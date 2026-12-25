import { fireEvent, render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { useState } from 'react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { BuyIn, Me } from '../../../generated/messages'
import { ME } from '../../../test/account'
import { buyInRange, parseBuyIn } from '../buyIn'
import { BuyInField } from './BuyInField'

const NORMAL: BuyIn = { min: 4000, max: 10000, returnForMs: 0 }

function Field({ buyIn, me }: { buyIn: BuyIn; me: Me }) {
  const [value, setValue] = useState<string | null>(null)
  return <BuyInField buyIn={buyIn} bigBlind={100} me={me} value={value} onChange={setValue} />
}

const draw = (buyIn: BuyIn, balance = 15000, refill = ME.refill) =>
  render(<Field buyIn={buyIn} me={{ ...ME, balance, refill }} />)

const field = () => screen.getByLabelText('Quanto levar para a mesa')
const slider = () => screen.getByRole('slider', { name: 'Ajustar quanto levar' })

describe('BuyInField', () => {
  it('starts at the minimum and goes up to the maximum of the server', () => {
    draw(NORMAL)
    expect(field()).toHaveValue('4.000')
    expect(screen.getByText(/Seu saldo é de 15.000 fichas/)).toHaveTextContent('de 4.000 a 10.000')
    fireEvent.change(slider(), { target: { value: '60' } })
    expect(field()).toHaveValue('10.000')
    expect(slider()).toHaveAttribute('aria-valuetext', '10.000 fichas')
  })

  it('stops at the balance, even between two steps', () => {
    draw(NORMAL, 7350)
    expect(slider()).toHaveAttribute('max', '34')
    fireEvent.change(slider(), { target: { value: '34' } })
    expect(field()).toHaveValue('7.350')
  })

  it('takes an exact amount and refuses what is out of the range', async () => {
    draw(NORMAL)
    await userEvent.clear(field())
    await userEvent.type(field(), '5001')
    expect(field()).toBeValid()
    await userEvent.type(field(), '0')
    expect(screen.getByRole('alert')).toHaveTextContent('Escolha de 4.000 a 10.000 fichas.')
  })

  it('asks for the stack of who left a moment ago', () => {
    draw({ min: 12000, max: 12000, returnForMs: 15 * 60_000 })
    expect(field()).toHaveValue('12.000')
    expect(screen.queryByRole('slider')).not.toBeInTheDocument()
    expect(screen.getByText(/Você saiu desta mesa com 12.000 fichas/)).toHaveTextContent(
      'Por mais 15min',
    )
  })

  it('leaves no choice when the entry is the same for everyone', () => {
    draw({ min: 5000, max: 5000, returnForMs: 0 })
    expect(screen.getByText(/A entrada é de/)).toHaveTextContent('5.000 fichas, igual para todos')
    expect(screen.queryByRole('textbox')).not.toBeInTheDocument()
    expect(screen.queryByRole('slider')).not.toBeInTheDocument()
  })

  describe('without enough', () => {
    beforeEach(() => {
      vi.useFakeTimers({ toFake: ['Date'] })
      vi.setSystemTime(new Date(2026, 11, 23, 13, 30))
    })
    afterEach(() => {
      vi.useRealTimers()
    })

    it('says how much is missing and when the refill comes', () => {
      draw(NORMAL, 3000)
      expect(screen.getByRole('status')).toHaveTextContent('Faltam 1.000 fichas.')
      expect(screen.getByRole('status')).toHaveTextContent('chega às 17h30')
      expect(screen.queryByRole('textbox')).not.toBeInTheDocument()
    })

    it('says when a normal buy-in is back, and that a refill is ready', () => {
      draw({ min: 12000, max: 12000, returnForMs: 15 * 60_000 }, 5000, {
        ...ME.refill,
        availableInMs: 0,
      })
      expect(screen.getByRole('status')).toHaveTextContent('A partir das 13h45')
      expect(screen.getByRole('status')).toHaveTextContent('já está na Carteira')
    })
  })
})

describe('parseBuyIn', () => {
  const range = buyInRange(NORMAL, 15000)
  it.each([
    ['4000', 4000],
    ['4.000', 4000],
    [' 10000 ', 10000],
    ['3999', null],
    ['10001', null],
    ['', null],
    ['-5000', null],
    ['5000,5', null],
    ['5e3', null],
  ])('%s', (text, amount) => {
    expect(parseBuyIn(text, range)).toBe(amount)
  })
})
