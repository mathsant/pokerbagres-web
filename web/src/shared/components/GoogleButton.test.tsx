import { render, screen } from '@testing-library/react'
import { MemoryRouter } from 'react-router'
import { describe, expect, it } from 'vitest'
import { GoogleButton } from './GoogleButton'

const href = (returnTo?: string) => {
  render(
    <MemoryRouter initialEntries={['/m/7K2QM9XA?login=failed']}>
      <GoogleButton {...(returnTo ? { returnTo } : {})}>Entrar</GoogleButton>
    </MemoryRouter>,
  )
  return screen.getByRole('link', { name: 'Entrar' }).getAttribute('href')
}

describe('GoogleButton', () => {
  it('comes back to the current page, without the notice of the last try', () => {
    expect(href()).toBe('/api/auth/google?returnTo=%2Fm%2F7K2QM9XA')
  })

  it('takes another page to come back to', () => {
    expect(href('/wallet')).toBe('/api/auth/google?returnTo=%2Fwallet')
  })
})
