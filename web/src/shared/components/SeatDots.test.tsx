import { render, screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { SeatDots } from './SeatDots'

describe('SeatDots', () => {
  it('lights the taken seats and says it in text', () => {
    const { container } = render(<SeatDots taken={4} total={6} />)
    expect(screen.getByText('4 de 6')).toBeInTheDocument()
    expect(container.querySelectorAll('[data-dot]')).toHaveLength(6)
    expect(container.querySelectorAll('[data-dot="taken"]')).toHaveLength(4)
    expect(container.querySelector('[aria-hidden="true"]')).not.toBeNull()
  })

  it('takes another text', () => {
    render(<SeatDots taken={1} total={3} label="1 pessoa em 3 lugares" />)
    expect(screen.getByText('1 pessoa em 3 lugares')).toBeInTheDocument()
    expect(screen.queryByText('1 de 3')).not.toBeInTheDocument()
  })
})
