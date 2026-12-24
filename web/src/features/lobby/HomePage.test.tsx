import { screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { mockFetch, renderPage } from '../../test/render'
import { HomePage } from './HomePage'

type Reply = { status?: number; body: unknown }

function renderHome(publicTables = false, list: Reply = { body: { tables: [] } }) {
  const fetch = mockFetch((url) => (url === '/api/config' ? { body: { publicTables } } : list))
  renderPage(<HomePage />)
  return fetch
}

afterEach(() => {
  vi.unstubAllGlobals()
})

describe('HomePage', () => {
  it('goes to the join page from a pasted link', async () => {
    renderHome()
    await userEvent.type(
      screen.getByLabelText('Recebeu um convite?'),
      'https://pokerbagres.example/m/7K2Q-M9XA',
    )
    await userEvent.click(screen.getByRole('button', { name: 'Entrar' }))
    expect(screen.getByText('table route')).toBeInTheDocument()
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
    expect(screen.getByText(/Para maiores de 18 anos/)).toBeInTheDocument()
  })

  it('never asks for the list with public tables off', async () => {
    const fetch = renderHome()
    await vi.waitFor(() => {
      expect(fetch).toHaveBeenCalledWith('/api/config', expect.anything())
    })
    await new Promise((r) => setTimeout(r, 50))
    expect(screen.queryByText('Mesas abertas')).not.toBeInTheDocument()
    expect(fetch).toHaveBeenCalledTimes(1)
  })

  it('shows the open tables with public tables on', async () => {
    renderHome(true)
    expect(await screen.findByRole('heading', { name: 'Mesas abertas' })).toBeInTheDocument()
  })

  it('still takes an invite when the list fails', async () => {
    renderHome(true, { status: 500, body: { error: 'internal_error' } })
    expect(await screen.findByRole('button', { name: 'Tentar de novo' })).toBeInTheDocument()
    expect(screen.getByRole('link', { name: 'Criar mesa' })).toBeInTheDocument()
    await userEvent.type(screen.getByLabelText('Recebeu um convite?'), '7K2QM9XA')
    await userEvent.click(screen.getByRole('button', { name: 'Entrar' }))
    expect(screen.getByText('table route')).toBeInTheDocument()
  })
})
