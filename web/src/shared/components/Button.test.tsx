import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { MemoryRouter } from 'react-router'
import { describe, expect, it, vi } from 'vitest'
import { Button } from './Button'

describe('Button', () => {
  it('renders a button with the variant class and calls onClick', async () => {
    const onClick = vi.fn()
    render(
      <Button variant="light" onClick={onClick}>
        Entrar
      </Button>,
    )
    const btn = screen.getByRole('button', { name: 'Entrar' })
    expect(btn).toHaveClass('light')
    expect(btn).toHaveAttribute('type', 'button')
    await userEvent.click(btn)
    expect(onClick).toHaveBeenCalledOnce()
  })

  it('renders a link when "to" is given', () => {
    render(
      <MemoryRouter>
        <Button to="/new">Criar mesa</Button>
      </MemoryRouter>,
    )
    expect(screen.getByRole('link', { name: 'Criar mesa' })).toHaveAttribute('href', '/new')
  })

  it('has a square variant', () => {
    render(
      <Button size="square" aria-label="Mais">
        +
      </Button>,
    )
    expect(screen.getByRole('button', { name: 'Mais' })).toHaveClass('square')
  })
})
