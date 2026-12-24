import { screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { ME } from '../../../test/account'
import { mockFetch, renderPage } from '../../../test/render'
import { PasswordSettings } from './PasswordSettings'

const NONE = { purpose: '', email: '', confirmed: false, resendInMs: 0 }

function setup(
  ways: { hasGoogle: boolean; hasPassword: boolean },
  replies: Record<string, { status?: number; body: unknown }> = {},
  passwordLogin = true,
) {
  const fetch = mockFetch((url, init) => {
    const reply = replies[`${init?.method ?? 'GET'} ${url}`]
    if (reply) return reply
    if (url === '/api/config')
      return { body: { accounts: true, googleLogin: true, passwordLogin, emailConfirmation: true } }
    return { body: url === '/api/me' ? ME : NONE }
  })
  renderPage(<PasswordSettings account={{ ...ME.account, ...ways }} />)
  return fetch
}

const GOOGLE = { hasGoogle: true, hasPassword: false }
const BOTH = { hasGoogle: true, hasPassword: true }

afterEach(() => {
  vi.unstubAllGlobals()
})

describe('PasswordSettings', () => {
  it('creates a password with a code', async () => {
    const step = { purpose: 'create_password', email: 'ana@example.com', confirmed: false }
    const fetch = setup(GOOGLE, {
      'POST /api/auth/email/create-password': { body: { ...step, resendInMs: 60_000 } },
      'POST /api/auth/email/confirm': { body: { me: ME } },
    })
    expect(await screen.findByText('Você pode entrar com o Google.')).toBeInTheDocument()
    await userEvent.click(screen.getByRole('button', { name: 'Criar uma senha' }))
    await userEvent.type(await screen.findByLabelText('Código'), '012345')
    await userEvent.type(screen.getByLabelText('Nova senha'), 'quatro bagres')
    await userEvent.click(screen.getByRole('button', { name: 'Criar senha' }))
    expect(await screen.findByRole('button', { name: 'Criar uma senha' })).toBeInTheDocument()
    const call = fetch.mock.calls.find(([url]) => url === '/api/auth/email/confirm')
    expect(JSON.parse(call?.[1]?.body as string)).toEqual({
      code: '012345',
      password: 'quatro bagres',
    })
  })

  it('changes the password', async () => {
    const fetch = setup(BOTH, { 'PUT /api/account/password': { body: ME } })
    expect(
      await screen.findByText('Você pode entrar com o Google ou com e-mail e senha.'),
    ).toBeInTheDocument()
    await userEvent.click(screen.getByRole('button', { name: 'Trocar a senha' }))
    await userEvent.type(screen.getByLabelText('Senha atual'), 'quatro bagres')
    await userEvent.type(screen.getByLabelText('Nova senha'), 'cinco bagres')
    await userEvent.click(screen.getByRole('button', { name: 'Salvar a senha' }))
    expect(await screen.findByRole('status')).toHaveTextContent('Senha trocada.')
    expect(screen.queryByLabelText('Senha atual')).not.toBeInTheDocument()
    const call = fetch.mock.calls.find(([url]) => url === '/api/account/password')
    expect(JSON.parse(call?.[1]?.body as string)).toEqual({
      current: 'quatro bagres',
      password: 'cinco bagres',
    })
  })

  it.each([
    ['wrong_password', 'Senha atual'],
    ['common_password', 'Nova senha'],
  ])('shows %s on its field', async (error, label) => {
    setup(BOTH, { 'PUT /api/account/password': { status: 400, body: { error } } })
    await userEvent.click(await screen.findByRole('button', { name: 'Trocar a senha' }))
    await userEvent.type(screen.getByLabelText('Senha atual'), 'x')
    await userEvent.type(screen.getByLabelText('Nova senha'), 'y')
    await userEvent.click(screen.getByRole('button', { name: 'Salvar a senha' }))
    await screen.findByRole('alert')
    expect(screen.getByLabelText(label)).toBeInvalid()
  })

  it('is not there with email turned off', async () => {
    const fetch = setup(BOTH, {}, false)
    await vi.waitFor(() => {
      expect(fetch).toHaveBeenCalled()
    })
    await new Promise((r) => setTimeout(r, 20))
    expect(screen.queryByText(/Você pode entrar/)).not.toBeInTheDocument()
  })
})
