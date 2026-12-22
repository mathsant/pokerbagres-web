import { render } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { ChipStack } from './ChipStack'
import { chipStackColumn } from './chipSplit'

describe('chipStackColumn', () => {
  it.each([
    [81, [25, 25, 25, 5, 1]],
    [675, [500, 100, 25, 25, 25]],
    [3375, [1000, 1000, 1000, 100, 100, 100, 25, 25, 25]],
    [17600, [5000, 5000, 5000, 1000, 1000, 500, 100]],
    [0, []],
  ])('splits %i', (amount, chips) => {
    expect(chipStackColumn(amount)).toEqual(chips)
  })

  it('never draws more than 12 chips', () => {
    expect(chipStackColumn(99999)).toHaveLength(12)
    expect(chipStackColumn(4)).toEqual([1, 1, 1, 1])
  })
})

describe('ChipStack', () => {
  it('is decorative and draws one group per chip', () => {
    const { container } = render(<ChipStack amount={675} width={54} />)
    const svg = container.querySelector('svg')
    expect(svg).toHaveAttribute('aria-hidden', 'true')
    expect(svg?.querySelectorAll(':scope > g')).toHaveLength(5)
  })
})
