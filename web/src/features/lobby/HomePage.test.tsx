import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { MemoryRouter, Route, Routes } from 'react-router'
import { describe, expect, it } from 'vitest'
import { HomePage } from './HomePage'

function renderHome() {
  render(
    <MemoryRouter initialEntries={['/']}>
      <Routes>
        <Route path="/" element={<HomePage />} />
        <Route path="/m/:code" element={<p>join page</p>} />
      </Routes>
    </MemoryRouter>,
  )
}

describe('HomePage', () => {
  it('goes to the join page from a pasted link', async () => {
    renderHome()
    await userEvent.type(
      screen.getByLabelText('Recebeu um convite?'),
      'https://pokerbagres.example/m/7K2Q-M9XA',
    )
    await userEvent.click(screen.getByRole('button', { name: 'Entrar' }))
    expect(screen.getByText('join page')).toBeInTheDocument()
  })

  it('refuses text that is not an invite', async () => {
    renderHome()
    await userEvent.type(screen.getByLabelText('Recebeu um convite?'), 'oi')
    await userEvent.click(screen.getByRole('button', { name: 'Entrar' }))
    expect(screen.getByRole('alert')).toHaveTextContent('Não reconhecemos')
  })

  it('links to create a table and has no open tables list', () => {
    renderHome()
    expect(screen.getByRole('link', { name: 'Criar mesa' })).toHaveAttribute('href', '/new')
    expect(screen.queryByText('Mesas abertas')).not.toBeInTheDocument()
  })
})
