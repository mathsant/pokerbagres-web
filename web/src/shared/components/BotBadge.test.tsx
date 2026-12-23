import { render, screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { BotBadge } from './BotBadge'

describe('BotBadge', () => {
  it('says "bot"', () => {
    render(<BotBadge />)
    expect(screen.getByText('bot')).toHaveClass('badge')
  })
})
