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
})
