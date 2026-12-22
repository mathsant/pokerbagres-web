import { render, screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { PotDisplay } from './PotDisplay'

describe('PotDisplay', () => {
  it('shows the total and no list for a single pot', () => {
    render(
      <PotDisplay
        mode="desk"
        amount={3375}
        chipsAmount={3375}
        pots={[{ amount: 3375, eligible: [0, 1] }]}
      />,
    )
    expect(screen.getByText('3.375')).toBeInTheDocument()
    expect(screen.queryByRole('list', { name: 'Potes' })).not.toBeInTheDocument()
  })

  it('lists side pots', () => {
    render(
      <PotDisplay
        mode="mob"
        amount={900}
        chipsAmount={900}
        pots={[
          { amount: 600, eligible: [0, 1, 2] },
          { amount: 300, eligible: [1, 2] },
        ]}
      />,
    )
    expect(screen.getByRole('list', { name: 'Potes' })).toHaveTextContent(
      'Principal: 600Paralelo 1: 300',
    )
  })
})
