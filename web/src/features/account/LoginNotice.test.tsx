import { screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { renderPage } from '../../test/render'
import { LoginNotice } from './LoginNotice'

describe('LoginNotice', () => {
  it.each([
    ['cancelled', /Você cancelou/],
    ['failed', /Não deu para entrar com o Google/],
  ])('tells that the sign-in was %s', (login, text) => {
    renderPage(<LoginNotice />, '/', `/?login=${login}`)
    expect(screen.getByRole('status')).toHaveTextContent(text)
  })

  it.each(['/', '/?login=x', '/?login=<b>'])('says nothing at %s', (at) => {
    renderPage(<LoginNotice />, '/', at)
    expect(screen.queryByRole('status')).not.toBeInTheDocument()
  })
})
