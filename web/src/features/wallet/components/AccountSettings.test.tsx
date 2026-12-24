import { screen, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, describe, expect, it, vi, type Mock } from 'vitest'
import { ME } from '../../../test/account'
import { mockFetch, renderPage } from '../../../test/render'
import { AccountSettings } from './AccountSettings'

const SEATED = { error: 'seated', table: { code: '7K2QM9XA', name: 'Mesa de terça' } }

function setup(reply: { status?: number; body: unknown }) {
  const requests = vi.fn()
  mockFetch((url, init) => {
    if (url === '/api/config')
      return { body: { accounts: true, googleLogin: true, passwordLogin: false } }
    requests(url, init)
    return reply
  })
  renderPage(<AccountSettings account={ME.account} />)
  return requests as Mock<(url: string, init?: RequestInit) => void>
}

const field = () => screen.getByLabelText('Apelido da conta')

afterEach(() => {
  vi.unstubAllGlobals()
})

describe('AccountSettings', () => {
  it('changes the nickname', async () => {
    const fetch = setup({ body: { ...ME, account: { ...ME.account, nickname: 'Bagre' } } })
    expect(screen.getByRole('button', { name: 'Salvar' })).toBeDisabled()
    await userEvent.clear(field())
    await userEvent.type(field(), ' Bagre ')
    await userEvent.click(screen.getByRole('button', { name: 'Salvar' }))
    expect(await screen.findByRole('status')).toHaveTextContent('Apelido salvo.')
    expect(field()).toHaveValue('Bagre')
    expect(fetch.mock.calls[0]?.[1]?.method).toBe('PATCH')
  })

  it('refuses a new nickname at a table, with the way to it', async () => {
    setup({ status: 409, body: SEATED })
    await userEvent.type(field(), '2')
    await userEvent.click(screen.getByRole('button', { name: 'Salvar' }))
    expect(await screen.findByRole('alert')).toHaveTextContent('Você está sentado na Mesa de terça')
    expect(screen.getByRole('link', { name: 'Ir para a Mesa de terça' })).toHaveAttribute(
      'href',
      '/m/7K2QM9XA',
    )
  })

  it('signs out', async () => {
    const fetch = setup({ body: {} })
    await userEvent.click(screen.getByRole('button', { name: 'Sair da conta' }))
    expect(fetch).toHaveBeenCalledWith(
      '/api/auth/logout',
      expect.objectContaining({ method: 'POST' }),
    )
  })

  it('deletes only after the warning is confirmed', async () => {
    const fetch = setup({ body: {} })
    await userEvent.click(screen.getByRole('button', { name: 'Apagar conta' }))
    const dialog = screen.getByRole('dialog', { name: 'Apagar a conta?' })
    expect(dialog).toHaveTextContent('o saldo se perde. Não há volta.')
    await userEvent.click(within(dialog).getByRole('button', { name: 'Cancelar' }))
    expect(fetch).not.toHaveBeenCalled()

    await userEvent.click(screen.getByRole('button', { name: 'Apagar conta' }))
    await userEvent.click(screen.getByRole('button', { name: 'Apagar para sempre' }))
    const init = fetch.mock.calls[0]?.[1]
    expect(init?.method).toBe('DELETE')
    expect(JSON.parse(init?.body as string)).toEqual({ confirm: true })
  })

  it('refuses to delete at a table, with the way to it', async () => {
    setup({ status: 409, body: SEATED })
    await userEvent.click(screen.getByRole('button', { name: 'Apagar conta' }))
    await userEvent.click(screen.getByRole('button', { name: 'Apagar para sempre' }))
    const alert = await screen.findByRole('alert')
    expect(within(alert).getByRole('link')).toHaveAttribute('href', '/m/7K2QM9XA')
  })
})
