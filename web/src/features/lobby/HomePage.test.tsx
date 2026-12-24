import { screen, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { ME } from '../../test/account'
import { mockFetch, renderPage } from '../../test/render'
import { HomePage } from './HomePage'

type Reply = { status?: number; body: unknown }

/** "Criar mesa" shows more than once on the page: these tests want the main one. */
function opening() {
  return within(screen.getByRole('region', { name: 'Poker com os amigos, sem valer dinheiro' }))
}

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
    expect(opening().getByRole('link', { name: 'Criar mesa' })).toHaveAttribute('href', '/new')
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
    expect(opening().getByRole('link', { name: 'Criar mesa' })).toBeInTheDocument()
    await userEvent.type(screen.getByLabelText('Recebeu um convite?'), '7K2QM9XA')
    await userEvent.click(screen.getByRole('button', { name: 'Entrar' }))
    expect(screen.getByText('table route')).toBeInTheDocument()
  })

  it('explains the game in the order of the design', () => {
    renderHome()
    const titles = screen.getAllByRole('heading', { level: 2 }).map((h) => h.textContent)
    expect(titles).toEqual([
      'Do link à mesa em três passos',
      'O que tem na mesa',
      'Aqui a ficha é de mentira',
      'Perguntas curtas',
      'Todo grupo tem um bagre. Chame o seu',
    ])
    expect(screen.getByRole('link', { name: 'Privacidade' })).toHaveAttribute('href', '/privacy')
    for (const link of screen.getAllByRole('link', { name: 'Criar mesa' })) {
      expect(link).toHaveAttribute('href', '/new')
    }
  })

  it('puts the open tables right after the opening', async () => {
    renderHome(true)
    await screen.findByRole('heading', { name: 'Mesas abertas' })
    const titles = screen.getAllByRole('heading', { level: 2 }).map((h) => h.textContent)
    expect(titles.slice(0, 2)).toEqual(['Mesas abertas', 'Do link à mesa em três passos'])
  })

  it('clears the error of the invite when the text changes', async () => {
    renderHome()
    const field = screen.getByLabelText('Recebeu um convite?')
    await userEvent.type(field, 'oi')
    await userEvent.click(screen.getByRole('button', { name: 'Entrar' }))
    expect(screen.getByRole('alert')).toHaveTextContent('Não reconhecemos esse link ou código.')
    await userEvent.type(field, '!')
    expect(screen.queryByRole('alert')).not.toBeInTheDocument()
  })

  it('has a plain top with nothing else turned on', async () => {
    const fetch = renderHome(true)
    await screen.findByRole('heading', { name: 'Mesas abertas' })
    expect(fetch).toHaveBeenCalledWith('/api/config', expect.anything())
    expect(screen.queryByRole('navigation')).not.toBeInTheDocument()
    expect(
      within(screen.getByRole('banner')).getByRole('link', { name: 'Criar mesa' }),
    ).toBeInTheDocument()
  })

  it.each([
    [{ accounts: true }, ['Mesas']],
    [{ accounts: true, sitAndGo: true }, ['Mesas', 'Sit & Go']],
    [{ accounts: true, leagues: true }, ['Mesas', 'Liga']],
    [{ accounts: true, sitAndGo: true, leagues: true }, ['Mesas', 'Sit & Go', 'Liga']],
  ])('has the bar of the other pages with %o', async (config, tabs) => {
    mockFetch((url) => ({ body: url === '/api/config' ? config : { ...ME, balance: 18200 } }))
    renderPage(<HomePage />)
    const nav = await screen.findByRole('navigation', { name: 'Principal' })
    expect(
      within(nav)
        .getAllByRole('link')
        .map((a) => a.textContent),
    ).toEqual(tabs)
    expect(await screen.findByRole('link', { name: 'Carteira: 18.200 fichas' })).toBeInTheDocument()
    expect(
      within(screen.getByRole('banner')).queryByRole('link', { name: 'Criar mesa' }),
    ).not.toBeInTheDocument()
  })

  it('still tells what came of the try with Google', () => {
    mockFetch(() => ({ body: {} }))
    renderPage(<HomePage />, '/', '/?login=cancelled')
    expect(screen.getByRole('status')).toHaveTextContent('Você cancelou a entrada com o Google.')
  })

  it('keeps the samples away from the keyboard and screen readers', async () => {
    renderHome()
    const samples = [...document.querySelectorAll('[aria-hidden="true"][inert]')]
    expect(samples.length).toBeGreaterThan(0)
    for (const sample of samples) {
      expect(sample.querySelector('a, button, input, select, textarea, [tabindex]')).toBeNull()
    }
    for (const text of ['25/50', 'Tubarão', 'Sentar', 'Traíra', 'Sua vez', 'Pagar 200']) {
      expect(screen.getByText(text).closest('[inert]')).not.toBeNull()
    }
    // Only what works gets the focus.
    const reached: string[] = []
    for (;;) {
      await userEvent.tab()
      const el = document.activeElement
      if (!el || el === document.body) break
      reached.push(
        el.getAttribute('aria-label') ?? el.getAttribute('placeholder') ?? el.textContent,
      )
    }
    expect(reached).toEqual([
      '', // the brand, named by its drawing
      'Criar mesa',
      'Criar mesa',
      'Cole o link ou o código',
      'Entrar',
      'Criar mesa',
      'Privacidade',
    ])
  })

  it('shows the address of this site in the sample link', () => {
    renderHome()
    expect(screen.getByText(`${window.location.host}/m/7K2Q-M9XA`)).toBeInTheDocument()
    expect(document.body).not.toHaveTextContent('SEU DOMÍNIO')
  })

  it('opens no connection to a table', () => {
    const socket = vi.fn()
    vi.stubGlobal('WebSocket', socket)
    renderHome()
    expect(socket).not.toHaveBeenCalled()
  })
})
