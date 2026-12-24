import { screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { ME } from '../../test/account'
import { mockFetch, renderPage } from '../../test/render'
import { SignupPage } from './SignupPage'

type Reply = { status?: number; body: unknown }

function setup(create: Reply, at = '/signup?returnTo=%2Fm%2F7K2QM9XA') {
  const fetch = mockFetch((url) => {
    if (url === '/api/config') return { body: { accounts: true, googleLogin: true } }
    if (url === '/api/account') return create
    return { body: { account: null } }
  })
  renderPage(<SignupPage />, '/signup', at)
  return fetch
}

async function choose(nickname: string) {
  await userEvent.type(await screen.findByLabelText('Apelido da conta'), nickname)
  await userEvent.click(screen.getByRole('button', { name: 'Criar conta' }))
}

afterEach(() => {
  vi.unstubAllGlobals()
})

describe('SignupPage', () => {
  it('creates the account with the nickname and goes back to the invite', async () => {
    const fetch = setup({ status: 201, body: ME })
    expect(await screen.findByRole('link', { name: 'o que fica guardado' })).toHaveAttribute(
      'href',
      '/privacy',
    )
    await choose('Traíra')
    expect(await screen.findByText('table route')).toBeInTheDocument()
    const call = fetch.mock.calls.find(([url]) => url === '/api/account')
    expect(call?.[1]?.method).toBe('POST')
    expect(JSON.parse(call?.[1]?.body as string)).toEqual({ nickname: 'Traíra' })
  })

  it.each([
    ['nickname_in_use', 409, 'Esse apelido já é de outra conta.'],
    ['blocked_nickname', 400, 'Escolha outro apelido.'],
    ['invalid_nickname', 400, 'Use um apelido de 1 a 12 caracteres.'],
  ])('shows %s on the field', async (error, status, text) => {
    setup({ status, body: { error } })
    await choose('Bagre')
    expect(await screen.findByRole('alert')).toHaveTextContent(text)
    expect(screen.getByLabelText('Apelido da conta')).toBeInvalid()
  })

  it('offers Google again when the sign-up expired, with the same way back', async () => {
    setup({ status: 401, body: { error: 'signup_expired' } })
    await choose('Bagre')
    expect(await screen.findByRole('alert')).toHaveTextContent('O tempo para escolher')
    const links = screen.getAllByRole('link', { name: 'Entrar com Google' })
    expect(links.at(-1)).toHaveAttribute('href', '/api/auth/google?returnTo=%2Fm%2F7K2QM9XA')
    expect(screen.queryByRole('button', { name: 'Criar conta' })).not.toBeInTheDocument()
  })

  it.each(['//evil.example', 'https://evil.example', '/m/../x', '/api/me'])(
    'does not go to %s after signing up',
    async (to) => {
      setup({ status: 201, body: ME }, `/signup?returnTo=${encodeURIComponent(to)}`)
      await choose('Bagre')
      expect(await screen.findByText('other route')).toBeInTheDocument()
    },
  )
})
