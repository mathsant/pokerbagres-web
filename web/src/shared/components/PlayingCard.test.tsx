import { render, screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { CardBackArt } from './cardBack'
import { PlayingCard, parseCard } from './PlayingCard'

describe('PlayingCard', () => {
  it.each([
    ['As', 'A de espadas'],
    ['Td', '10 de ouros'],
    ['Kh', 'K de copas'],
    ['2c', '2 de paus'],
  ])('draws %s face up', (card, label) => {
    render(<PlayingCard card={card} width={50} />)
    expect(screen.getByRole('img', { name: label })).toBeInTheDocument()
  })

  it('draws the back without a card', () => {
    render(<PlayingCard width={35} />)
    const back = screen.getByRole('img', { name: 'Carta virada' })
    expect(back.textContent).toBe('')
  })

  it('draws the back of the theme, still without telling the card', () => {
    const { container } = render(
      <CardBackArt value="/back.svg">
        <PlayingCard width={35} />
        <PlayingCard card="As" width={35} />
      </CardBackArt>,
    )
    expect(screen.getByRole('img', { name: 'Carta virada' })).toBeInTheDocument()
    expect(container.querySelectorAll('img')).toHaveLength(1)
    expect(container.querySelector('img')).toHaveAttribute('src', '/back.svg')
  })

  it('sizes in em from the width', () => {
    render(<PlayingCard card="Qd" width={100} />)
    const el = screen.getByRole('img', { name: 'Q de ouros' })
    expect(el.style.width).toBe('100px')
    expect(el.style.height).toBe('140px')
    expect(el.style.fontSize).toBe('10px')
  })

  it('marks the winning cards and darkens the others', () => {
    render(
      <>
        <PlayingCard card="Qd" glow />
        <PlayingCard card="2c" dim />
      </>,
    )
    expect(screen.getByRole('img', { name: 'Q de ouros' })).toHaveClass('glow')
    expect(screen.getByRole('img', { name: '2 de paus' })).toHaveClass('dim')
  })

  it('refuses anything that is not a card', () => {
    expect(parseCard('Xs')).toBeNull()
    expect(parseCard('A')).toBeNull()
    expect(parseCard('Ah')).toEqual({ rank: 'A', suit: 'h' })
  })
})
