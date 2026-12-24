import { cleanup, screen, waitFor } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import type { Guest, Me } from '../../generated/messages'
import { ME } from '../../test/account'
import { mockFetch, renderPage } from '../../test/render'
import { TopBar } from './TopBar'

function setup(accounts: boolean, me: Me | Guest) {
  const fetch = mockFetch((url) => (url === '/api/config' ? { body: { accounts } } : { body: me }))
  renderPage(<TopBar />)
  return fetch
}

afterEach(() => {
  vi.unstubAllGlobals()
})

describe('TopBar', () => {
  it('shows the balance, which leads to the wallet', async () => {
    setup(true, { ...ME, balance: 18200 })
    const link = await screen.findByRole('link', { name: 'Carteira: 18.200 fichas' })
    expect(link).toHaveAttribute('href', '/wallet')
    expect(link).toHaveTextContent('18.200')
    expect(screen.queryByRole('link', { name: 'Sit & Go' })).not.toBeInTheDocument()
    expect(screen.queryByText('Entrar com Google')).not.toBeInTheDocument()
  })

  it('offers Google and the privacy notice to a guest, without a balance', async () => {
    setup(true, { account: null })
    expect(await screen.findByRole('link', { name: 'Entrar com Google' })).toBeInTheDocument()
    expect(screen.getByRole('link', { name: 'Privacidade' })).toHaveAttribute('href', '/privacy')
    expect(screen.queryByRole('link', { name: /Carteira/ })).not.toBeInTheDocument()
  })

  it('leads to the tables, and marks the tab only there', async () => {
    setup(true, ME)
    const tab = await screen.findByRole('link', { name: 'Mesas' })
    expect(tab).toHaveAttribute('href', '/tables')
    expect(tab).not.toHaveAttribute('aria-current')
    cleanup()
    renderPage(<TopBar active="tables" />)
    expect(screen.getByRole('link', { name: 'Mesas' })).toHaveAttribute('aria-current', 'page')
  })

  it('has the Sit & Go tab only when it is on', async () => {
    mockFetch((url) => ({
      body: url === '/api/config' ? { accounts: true, googleLogin: true, sitAndGo: true } : ME,
    }))
    renderPage(<TopBar active="sitAndGo" />)
    expect(await screen.findByRole('link', { name: 'Sit & Go' })).toHaveAttribute(
      'aria-current',
      'page',
    )
  })

  it('has the league tab only when it is on', async () => {
    mockFetch((url) => ({
      body: url === '/api/config' ? { accounts: true, googleLogin: true, leagues: true } : ME,
    }))
    renderPage(<TopBar active="league" />)
    expect(await screen.findByRole('link', { name: 'Liga' })).toHaveAttribute(
      'aria-current',
      'page',
    )
    expect(screen.queryByRole('link', { name: 'Sit & Go' })).not.toBeInTheDocument()
  })

  it('does not lose the invite on the pages of the way in', async () => {
    mockFetch((url) => ({
      body:
        url === '/api/config'
          ? { accounts: true, googleLogin: true, passwordLogin: true, emailConfirmation: true }
          : { account: null },
    }))
    renderPage(<TopBar />, '/register', '/register?returnTo=%2Fm%2F7K2QM9XA')
    expect(await screen.findByRole('link', { name: 'Entrar' })).toHaveAttribute(
      'href',
      '/login?returnTo=%2Fm%2F7K2QM9XA',
    )
  })

  it('leads to both ways in when email is on', async () => {
    mockFetch((url) => ({
      body:
        url === '/api/config'
          ? { accounts: true, googleLogin: true, passwordLogin: true, emailConfirmation: true }
          : { account: null },
    }))
    renderPage(<TopBar />, '/new', '/new')
    expect(await screen.findByRole('link', { name: 'Entrar' })).toHaveAttribute(
      'href',
      '/login?returnTo=%2Fnew',
    )
    expect(screen.queryByText('Entrar com Google')).not.toBeInTheDocument()
  })

  it('shows nothing of accounts, and asks nothing, with them off', async () => {
    const fetch = setup(false, ME)
    await waitFor(() => {
      expect(fetch).toHaveBeenCalled()
    })
    await new Promise((r) => setTimeout(r, 50))
    expect(fetch.mock.calls.map(([url]) => url)).toEqual(['/api/config'])
    expect(screen.queryByText(/Google|Privacidade/)).not.toBeInTheDocument()
  })
})
