import { act, fireEvent, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import type { ReactNode } from 'react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import type { EmailStep } from '../../generated/messages'
import { ME } from '../../test/account'
import { mockFetch, renderPage } from '../../test/render'
import { ForgotPasswordPage } from './ForgotPasswordPage'
import { LoginPage } from './LoginPage'
import { PrivacyPage } from './PrivacyPage'
import { RegisterPage } from './RegisterPage'
import { SignupPage } from './SignupPage'

type Reply = { status?: number; body: unknown }

const NONE: EmailStep = { purpose: '', email: '', confirmed: false, resendInMs: 0 }
const SENT: EmailStep = {
  purpose: 'signup',
  email: 'ana@example.com',
  confirmed: false,
  resendInMs: 60_000,
}
const INVITE = '?returnTo=%2Fm%2F7K2QM9XA'

/** `replies` has what each "METHOD path" answers; the rest is the usual. */
function setup(page: ReactNode, replies: Record<string, Reply> = {}, step = NONE) {
  const fetch = mockFetch((url, init) => {
    const reply = replies[`${init?.method ?? 'GET'} ${url}`]
    if (reply) return reply
    if (url === '/api/config')
      return {
        body: { accounts: true, googleLogin: true, passwordLogin: true, emailConfirmation: true },
      }
    if (url === '/api/auth/email') return { body: step }
    return { body: { account: null } }
  })
  renderPage(page, '/page', `/page${INVITE}`)
  const sent = (path: string) => {
    const call = fetch.mock.calls.find(([url, init]) => url === path && init?.method !== 'GET')
    return call && (JSON.parse((call[1]?.body as string | undefined) ?? 'null') as unknown)
  }
  return { fetch, sent }
}

const type = async (label: string, text: string) => {
  await userEvent.type(await screen.findByLabelText(label), text)
}
const press = (name: string) => userEvent.click(screen.getByRole('button', { name }))

afterEach(() => {
  vi.useRealTimers()
  vi.unstubAllGlobals()
})

describe('LoginPage', () => {
  it('signs in and goes back to the invite', async () => {
    const { sent } = setup(<LoginPage />, { 'POST /api/auth/password': { body: ME } })
    await type('E-mail', 'ana@example.com')
    await type('Senha', 'quatro bagres')
    await press('Entrar')
    expect(await screen.findByText('table route')).toBeInTheDocument()
    expect(sent('/api/auth/password')).toEqual({
      email: 'ana@example.com',
      password: 'quatro bagres',
    })
  })

  it('leads to the other ways, all of which come back to the invite', async () => {
    setup(<LoginPage />)
    const google = await screen.findByRole('link', { name: 'Entrar com Google' })
    expect(google).toHaveAttribute('href', `/api/auth/google${INVITE}`)
    expect(screen.getByRole('link', { name: 'Criar conta' })).toHaveAttribute(
      'href',
      `/register${INVITE}`,
    )
    expect(screen.getByRole('link', { name: 'Esqueci minha senha' })).toHaveAttribute(
      'href',
      `/forgot-password${INVITE}`,
    )
    expect(screen.getByRole('link', { name: 'o que fica guardado' })).toHaveAttribute(
      'href',
      '/privacy',
    )
  })

  it.each([
    [401, { error: 'wrong_credentials' }, 'E-mail ou senha incorretos.'],
    [429, { error: 'login_locked', forMs: 840_000 }, /Tente de novo em 14min/],
  ])('says why it refused (%s)', async (status, body, text) => {
    setup(<LoginPage />, { 'POST /api/auth/password': { status, body } })
    await type('E-mail', 'ana@example.com')
    await type('Senha', 'errada')
    await press('Entrar')
    expect(await screen.findByRole('alert')).toHaveTextContent(text)
  })

  it('is not there with email turned off, nor for who is signed in', async () => {
    setup(<LoginPage />, {
      'GET /api/config': { body: { accounts: true, googleLogin: true, passwordLogin: false } },
    })
    expect(await screen.findByText('other route')).toBeInTheDocument()
    setup(<LoginPage />, { 'GET /api/me': { body: ME } })
    expect(await screen.findByText('table route')).toBeInTheDocument()
  })
})

describe('RegisterPage', () => {
  it('asks for the code, and then for the nickname', async () => {
    const { sent } = setup(<RegisterPage />, {
      'POST /api/auth/email/signup': { body: SENT },
      'POST /api/auth/email/confirm': { body: { me: null } },
    })
    await type('E-mail', 'ana@example.com')
    await type('Senha', 'quatro bagres')
    await press('Receber o código')
    expect(await screen.findByRole('heading', { name: 'Confirme seu e-mail' })).toBeInTheDocument()
    expect(screen.getByText('ana@example.com')).toBeInTheDocument()
    expect(screen.queryByLabelText('Nova senha')).not.toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Confirmar' })).toBeDisabled()
    await type('Código', '012 345')
    await press('Confirmar')
    expect(await screen.findByText('other route')).toBeInTheDocument() // /signup
    expect(sent('/api/auth/email/confirm')).toEqual({ code: '012345' })
  })

  it('opens the account that the email already has', async () => {
    setup(<RegisterPage />, { 'POST /api/auth/email/confirm': { body: { me: ME } } }, SENT)
    await type('Código', '012345')
    await press('Confirmar')
    expect(await screen.findByText('table route')).toBeInTheDocument()
  })

  it.each([
    ['invalid_email', 'E-mail'],
    ['invalid_password', 'Senha'],
    ['common_password', 'Senha'],
  ])('shows %s on its field', async (error, label) => {
    setup(<RegisterPage />, { 'POST /api/auth/email/signup': { status: 400, body: { error } } })
    await type('E-mail', 'ana@example.com')
    await type('Senha', '12345678')
    await press('Receber o código')
    await screen.findByRole('alert')
    expect(screen.getByLabelText(label)).toBeInvalid()
  })

  it('shows what is not about a field', async () => {
    const reply = { status: 429, body: { error: 'signup_limit' } }
    setup(<RegisterPage />, { 'POST /api/auth/email/signup': reply })
    await type('E-mail', 'ana@example.com')
    await type('Senha', 'quatro bagres')
    await press('Receber o código')
    expect(await screen.findByRole('alert')).toHaveTextContent('contas demais nesta rede')
  })

  it('stays at the code after a reload, and shows a wrong one', async () => {
    const reply = { status: 400, body: { error: 'invalid_code' } }
    setup(<RegisterPage />, { 'POST /api/auth/email/confirm': reply }, SENT)
    await type('Código', '999999')
    await press('Confirmar')
    expect(await screen.findByRole('alert')).toHaveTextContent('Código incorreto')
    expect(screen.getByLabelText('Código')).toBeInvalid()
  })

  it('waits before another code, and goes back for another email', async () => {
    vi.useFakeTimers({ shouldAdvanceTime: true })
    const { fetch } = setup(
      <RegisterPage />,
      { 'POST /api/auth/email/resend': { body: SENT }, 'DELETE /api/auth/email': { body: {} } },
      SENT,
    )
    expect(await screen.findByRole('button', { name: /^Enviar outro código em/ })).toBeDisabled()
    act(() => {
      vi.advanceTimersByTime(61_000)
    })
    fireEvent.click(screen.getByRole('button', { name: 'Enviar outro código' }))
    expect(await screen.findByRole('status')).toHaveTextContent('O anterior não vale mais')
    expect(fetch).toHaveBeenCalledWith('/api/auth/email/resend', expect.anything())
    fireEvent.click(screen.getByRole('button', { name: 'Usar outro e-mail' }))
    expect(await screen.findByRole('heading', { name: 'Criar conta' })).toBeInTheDocument()
  })

  it('goes back to the start when the request expired', async () => {
    let gone = false
    mockFetch((url, init) => {
      if (url === '/api/config')
        return {
          body: { accounts: true, googleLogin: true, passwordLogin: true, emailConfirmation: true },
        }
      if (url === '/api/auth/email/confirm') {
        gone = true
        return { status: 401, body: { error: 'email_flow_expired' } }
      }
      if (url === '/api/auth/email' && init?.method === 'GET') return { body: gone ? NONE : SENT }
      return { body: { account: null } }
    })
    renderPage(<RegisterPage />)
    await type('Código', '012345')
    await press('Confirmar')
    expect(await screen.findByRole('heading', { name: 'Criar conta' })).toBeInTheDocument()
  })
})

describe('ForgotPasswordPage', () => {
  const RESET: EmailStep = { ...SENT, purpose: 'reset_password' }

  it('does not say whether there is an account, and enters with the new password', async () => {
    const { sent } = setup(<ForgotPasswordPage />, {
      'POST /api/auth/email/reset': { body: RESET },
      'POST /api/auth/email/confirm': { body: { me: ME } },
    })
    await type('E-mail', 'ana@example.com')
    await press('Receber o código')
    expect(await screen.findByText(/Se houver uma conta com/)).toBeInTheDocument()
    await type('Código', '012345')
    await type('Nova senha', 'cinco bagres')
    await press('Trocar a senha e entrar')
    expect(await screen.findByText('table route')).toBeInTheDocument()
    expect(sent('/api/auth/email/confirm')).toEqual({ code: '012345', password: 'cinco bagres' })
  })

  it('shows a refused password on its field', async () => {
    const reply = { status: 400, body: { error: 'common_password' } }
    setup(<ForgotPasswordPage />, { 'POST /api/auth/email/confirm': reply }, RESET)
    await type('Código', '012345')
    await type('Nova senha', '12345678')
    await press('Trocar a senha e entrar')
    expect(await screen.findByRole('alert')).toHaveTextContent('fácil de adivinhar')
    expect(screen.getByLabelText('Nova senha')).toBeInvalid()
    expect(screen.getByLabelText('Código')).toBeValid()
  })
})

describe('with Google turned off', () => {
  it.each([
    ['LoginPage', <LoginPage key="l" />, 'Entrar na sua conta'],
    ['RegisterPage', <RegisterPage key="r" />, 'Criar conta'],
    ['SignupPage', <SignupPage key="s" />, 'Escolha seu apelido'],
    ['PrivacyPage', <PrivacyPage key="p" />, 'Entrada com e-mail e senha'],
  ])('%s does not mention it', async (_, page, heading) => {
    setup(page, {
      'GET /api/config': {
        body: { accounts: true, googleLogin: false, passwordLogin: true, emailConfirmation: true },
      },
    })
    expect(await screen.findByRole('heading', { name: heading })).toBeInTheDocument()
    expect(screen.queryByText(/Google/)).not.toBeInTheDocument()
  })
})

describe('with the confirmation by email turned off', () => {
  const OFF = {
    'GET /api/config': {
      body: { accounts: true, googleLogin: false, passwordLogin: true, emailConfirmation: false },
    },
  }

  it('goes from the sign-up straight to the nickname', async () => {
    setup(<RegisterPage />, {
      ...OFF,
      'POST /api/auth/email/signup': { body: { ...SENT, confirmed: true, resendInMs: 0 } },
    })
    await type('E-mail', 'ana@example.com')
    await type('Senha', 'quatro bagres')
    expect(screen.queryByText(/código/)).not.toBeInTheDocument()
    expect(screen.getByText(/não dá para recuperar a senha/)).toBeInTheDocument()
    await press('Continuar')
    expect(await screen.findByText('other route')).toBeInTheDocument()
  })

  it('says that the email already has an account', async () => {
    setup(<RegisterPage />, {
      ...OFF,
      'POST /api/auth/email/signup': { status: 409, body: { error: 'email_in_use' } },
    })
    await type('E-mail', 'ana@example.com')
    await type('Senha', 'quatro bagres')
    await press('Continuar')
    expect(await screen.findByText(/Já existe uma conta com esse e-mail/)).toBeInTheDocument()
  })

  it('does not offer a new password', async () => {
    setup(<LoginPage />, OFF)
    expect(await screen.findByRole('link', { name: 'Criar conta' })).toBeInTheDocument()
    expect(screen.queryByText('Esqueci minha senha')).not.toBeInTheDocument()
    setup(<ForgotPasswordPage />, OFF)
    expect(await screen.findByText('other route')).toBeInTheDocument()
  })

  it('has no mail service in the privacy notice', async () => {
    setup(<PrivacyPage />, OFF)
    expect(await screen.findByText(/não enviamos e-mail/)).toBeInTheDocument()
    expect(screen.queryByText(/serviço de e-mail/)).not.toBeInTheDocument()
  })
})
