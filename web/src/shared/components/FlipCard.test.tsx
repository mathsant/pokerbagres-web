import { render, screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { FlipCard } from './FlipCard'

describe('FlipCard', () => {
  it('draws only the back when the card is not known', () => {
    render(<FlipCard turning width={50} />)
    expect(screen.getAllByRole('img').map((el) => el.getAttribute('aria-label'))).toEqual([
      'Carta virada',
    ])
  })

  it('while turning, has both sides but reads only the face', () => {
    const { container } = render(<FlipCard card="As" turning width={50} />)
    expect(container.querySelector('[data-flip]')).not.toBeNull()
    expect(screen.getAllByRole('img').map((el) => el.getAttribute('aria-label'))).toEqual([
      'A de espadas',
    ])
  })
})
