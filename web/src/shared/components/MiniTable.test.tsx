import { render, screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { MiniTable } from './MiniTable'

describe('MiniTable', () => {
  it('says how many seats are taken', () => {
    render(
      <MiniTable
        seats={[
          { initial: 'M', color: 'red', caption: 'Matheus' },
          null,
          { initial: 'B', color: 'blue' },
          null,
        ]}
      />,
    )
    expect(
      screen.getByRole('img', { name: 'Mesa com 2 de 4 lugares ocupados' }),
    ).toBeInTheDocument()
  })

  it('draws "+" on free seats and captions on taken ones', () => {
    const { container } = render(
      <MiniTable
        seats={[null, { initial: 'R', color: 'red', caption: 'você', captionColor: 'orange' }]}
      />,
    )
    const free = container.querySelector('[data-seat="free"]')
    const taken = container.querySelector('[data-seat="taken"]')
    expect(free?.textContent).toBe('+')
    expect(taken?.textContent).toBe('Rvocê')
  })

  it('draws no piles by default', () => {
    const { container } = render(<MiniTable seats={[null, null]} />)
    expect(container.querySelectorAll('svg')).toHaveLength(1)
  })
})
