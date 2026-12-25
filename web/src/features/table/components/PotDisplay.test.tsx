import { render, screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { PotDisplay } from './PotDisplay'

describe('PotDisplay', () => {
  it('shows the total and no list for a single pot', () => {
    render(
      <PotDisplay
        mode="desk"
        table="classic"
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
        table="classic"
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

  const vessel = (container: HTMLElement) => container.querySelector('[data-pot]')

  it('keeps the collected chips inside the pot of the table', () => {
    const { container } = render(
      <PotDisplay mode="mob" table="chita" amount={375} chipsAmount={225} pots={[]} />,
    )
    expect(vessel(container)).toHaveAttribute('data-pot', 'chita')
    expect(vessel(container)).toHaveAttribute('data-chips', '100,100,25')
    expect(vessel(container)).toHaveAttribute('aria-hidden', 'true')
    expect(screen.getByText('375')).toBeInTheDocument()
  })

  it('is empty while only the blinds are out, with the total', () => {
    const { container } = render(
      <PotDisplay mode="desk" table="classic" amount={75} chipsAmount={0} pots={[]} />,
    )
    expect(vessel(container)).toHaveAttribute('data-chips', '')
    expect(screen.getByText('75')).toBeInTheDocument()
  })

  it('has no total once the winner was paid', () => {
    const { container } = render(
      <PotDisplay mode="desk" table="classic" amount={null} chipsAmount={0} pots={[]} />,
    )
    expect(vessel(container)).toBeInTheDocument()
    expect(screen.queryByText('Pote')).not.toBeInTheDocument()
  })
})
