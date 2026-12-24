import { render, screen } from '@testing-library/react'
import { expect, it } from 'vitest'
import { Brand } from './Brand'

it('is read as the name of the site', () => {
  render(<Brand className="big" />)
  expect(screen.getByRole('img', { name: 'PokerBagres' })).toHaveClass('big')
})
