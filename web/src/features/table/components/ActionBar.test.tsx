import { fireEvent, render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import type { ActionType, Legal } from '../../../generated/messages'
import { ActionBar } from './ActionBar'

function setup(legal: Legal, potTotal = 300, mode: 'desk' | 'mob' = 'desk') {
  const onAction = vi.fn()
  render(<ActionBar legal={legal} potTotal={potTotal} mode={mode} onAction={onAction} />)
  return onAction
}

const names = () => screen.getAllByRole('button').map((b) => b.textContent)

describe('ActionBar', () => {
  it.each<[ActionType[], string[]]>([
    [
      ['fold', 'check', 'bet', 'all_in'],
      ['Desistir', 'Passar', 'Apostar 100'],
    ],
    [
      ['fold', 'call', 'raise', 'all_in'],
      ['Desistir', 'Pagar 200', 'Aumentar para 400'],
    ],
    [
      ['fold', 'all_in'],
      ['Desistir', 'All-in 900'],
    ],
    [['check'], ['Passar']],
  ])('shows only the buttons of %j', (types, buttons) => {
    setup({ types, callAmount: 200, minTo: types.includes('bet') ? 100 : 400, maxTo: 900 })
    const action = names().filter((n) => !['Meio pote', 'Pote', 'All-in'].includes(n))
    expect(action).toEqual(buttons)
    if (!types.includes('bet') && !types.includes('raise')) {
      expect(screen.queryByRole('slider')).not.toBeInTheDocument()
      expect(screen.queryByRole('textbox')).not.toBeInTheDocument()
    }
  })

  it('sends the chosen raise with its amount', async () => {
    const onAction = setup({
      types: ['fold', 'call', 'raise', 'all_in'],
      callAmount: 200,
      minTo: 400,
      maxTo: 900,
    })
    fireEvent.change(screen.getByRole('slider', { name: 'Valor do aumento' }), {
      target: { value: '650' },
    })
    await userEvent.click(screen.getByRole('button', { name: 'Aumentar para 650' }))
    expect(onAction).toHaveBeenCalledWith('raise', 650)
  })

  it('turns the raise into all-in at the top of the slider', async () => {
    const onAction = setup({
      types: ['fold', 'call', 'raise', 'all_in'],
      callAmount: 200,
      minTo: 400,
      maxTo: 900,
    })
    fireEvent.change(screen.getByRole('slider'), { target: { value: '900' } })
    await userEvent.click(screen.getByRole('button', { name: 'All-in 900' }))
    expect(onAction).toHaveBeenCalledWith('all_in', undefined)
  })

  it('keeps the shortcuts inside the server range', async () => {
    setup(
      { types: ['fold', 'call', 'raise', 'all_in'], callAmount: 200, minTo: 400, maxTo: 900 },
      300,
    )
    await userEvent.click(screen.getByRole('button', { name: 'Meio pote' }))
    expect(screen.getByRole('slider')).toHaveValue('400')
    await userEvent.click(screen.getByRole('button', { name: 'Pote' }))
    expect(screen.getByRole('slider')).toHaveValue('400')
  })

  it('calls and folds without an amount', async () => {
    const onAction = setup({ types: ['fold', 'call'], callAmount: 200, minTo: 0, maxTo: 0 })
    await userEvent.click(screen.getByRole('button', { name: 'Pagar 200' }))
    await userEvent.click(screen.getByRole('button', { name: 'Desistir' }))
    expect(onAction.mock.calls).toEqual([['call'], ['fold']])
  })

  it('has no "All-in" shortcut on the phone', () => {
    setup(
      { types: ['fold', 'call', 'raise', 'all_in'], callAmount: 200, minTo: 400, maxTo: 900 },
      300,
      'mob',
    )
    expect(names()).not.toContain('All-in')
  })

  describe('typed amount', () => {
    const raising: Legal = {
      types: ['fold', 'call', 'raise', 'all_in'],
      callAmount: 200,
      minTo: 400,
      maxTo: 9000,
    }
    const field = () => screen.getByRole('textbox', { name: 'Digitar o valor' })
    const slider = () => screen.getByRole('slider', { name: 'Valor do aumento' })

    it('starts at the minimum, and typing replaces it', async () => {
      setup(raising)
      expect(field()).toHaveValue('400')
      await userEvent.click(field())
      await userEvent.keyboard('1350')
      expect(field()).toHaveValue('1350')
      expect(slider()).toHaveValue('1350')
      expect(screen.getByRole('button', { name: 'Aumentar para 1.350' })).toBeEnabled()
    })

    it('follows the slider and the shortcuts', async () => {
      setup(raising, 1500)
      fireEvent.change(slider(), { target: { value: '650' } })
      expect(field()).toHaveValue('650')
      await userEvent.click(screen.getByRole('button', { name: 'Pote' }))
      expect(field()).toHaveValue('1500')
      await userEvent.click(screen.getByRole('button', { name: 'All-in' }))
      expect(field()).toHaveValue('9000')
    })

    it.each<[string, Legal, string, unknown[]]>([
      ['a raise', raising, '1.350', ['raise', 1350]],
      ['a bet', { ...raising, types: ['fold', 'check', 'bet', 'all_in'] }, '401', ['bet', 401]],
      ['all-in', raising, '9000', ['all_in', undefined]],
    ])('sends %s with Enter, like the button', async (_, legal, text, call) => {
      const onAction = setup(legal)
      await userEvent.click(field())
      await userEvent.keyboard(`${text}{Enter}`)
      expect(onAction.mock.calls).toEqual([call])
    })

    it.each(['', 'abc', '-500', '500.5', '399', '9001'])('never bets %j', async (text) => {
      const onAction = setup(raising)
      await userEvent.clear(field())
      if (text) await userEvent.type(field(), text)
      expect(field()).toBeInvalid()
      expect(field()).toHaveAccessibleDescription('Escolha de 400 a 9.000 fichas.')
      const bet = screen.getByRole('button', { name: 'De 400 a 9.000' })
      expect(bet).toBeDisabled()
      await userEvent.type(field(), '{Enter}')
      await userEvent.click(bet)
      expect(onAction).not.toHaveBeenCalled()

      // The other actions do not depend on the amount.
      await userEvent.click(screen.getByRole('button', { name: 'Pagar 200' }))
      await userEvent.click(screen.getByRole('button', { name: 'Desistir' }))
      expect(onAction.mock.calls).toEqual([['call'], ['fold']])
    })

    it('is valid again after the slider or a shortcut', async () => {
      setup(raising, 1500)
      await userEvent.clear(field())
      await userEvent.click(screen.getByRole('button', { name: 'Pote' }))
      expect(field()).toBeValid()
      expect(screen.getByRole('button', { name: 'Aumentar para 1.500' })).toBeEnabled()
    })
  })
})
