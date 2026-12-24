import { screen } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { mockFetch, renderPage } from '../../test/render'
import { SignInButtons } from './SignInButtons'

afterEach(() => {
  vi.unstubAllGlobals()
})

describe('SignInButtons', () => {
  it('offers both ways in, and each comes back to this page', async () => {
    mockFetch(() => ({
      body: { accounts: true, googleLogin: true, passwordLogin: true, emailConfirmation: true },
    }))
    renderPage(<SignInButtons />, '/x/:code', '/x/7K2QM9XA')
    expect(await screen.findByRole('link', { name: 'Entrar com e-mail e senha' })).toHaveAttribute(
      'href',
      '/login?returnTo=%2Fx%2F7K2QM9XA',
    )
    expect(screen.getByRole('link', { name: 'Entrar com Google' })).toHaveAttribute(
      'href',
      '/api/auth/google?returnTo=%2Fx%2F7K2QM9XA',
    )
  })

  it('offers only Google with email turned off', async () => {
    const fetch = mockFetch(() => ({
      body: { accounts: true, googleLogin: true, passwordLogin: false },
    }))
    renderPage(<SignInButtons />)
    await vi.waitFor(() => {
      expect(fetch).toHaveBeenCalled()
    })
    await new Promise((r) => setTimeout(r, 20))
    expect(screen.getAllByRole('link')).toHaveLength(1)
  })

  it('offers only email with Google turned off', async () => {
    mockFetch(() => ({
      body: { accounts: true, googleLogin: false, passwordLogin: true, emailConfirmation: true },
    }))
    renderPage(<SignInButtons variant="primary" />)
    expect(await screen.findByRole('link', { name: 'Entrar com e-mail e senha' })).toHaveClass(
      'primary',
    )
    expect(screen.getAllByRole('link')).toHaveLength(1)
  })
})
