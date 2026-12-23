import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { expect, it } from 'vitest'
import { PasswordInput } from './PasswordInput'

it('hides the password until asked, and takes a pasted one', async () => {
  render(<PasswordInput label="Senha" autoComplete="current-password" />)
  const field = screen.getByLabelText('Senha')
  expect(field).toHaveAttribute('type', 'password')
  expect(field).toHaveAttribute('autocomplete', 'current-password')
  await userEvent.click(field)
  await userEvent.paste(' com espaços ')
  const toggle = screen.getByRole('button', { name: 'Mostrar senha' })
  await userEvent.click(toggle)
  expect(toggle).toHaveAttribute('aria-pressed', 'true')
  expect(field).toHaveAttribute('type', 'text')
  expect(field).toHaveValue(' com espaços ')
})
