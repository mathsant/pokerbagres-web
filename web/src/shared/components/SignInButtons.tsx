import { useLocation } from 'react-router'
import { useConfig } from '../api/queries'
import { withReturnTo } from '../returnTo'
import { Button } from './Button'
import { GoogleButton } from './GoogleButton'

interface Props {
  size?: 'md' | 'xl'
  variant?: 'primary' | 'secondary'
  fullWidth?: boolean
  /** Where to come back to; the current page when missing. */
  returnTo?: string
  googleText?: string
}

/** The ways in: Google and, when it is on, email with a password (RF-004). */
export function SignInButtons({ returnTo, googleText = 'Entrar com Google', ...look }: Props) {
  const { pathname } = useLocation()
  const byEmail = useConfig().data?.passwordLogin
  const back = returnTo ?? pathname
  return (
    <>
      <GoogleButton returnTo={back} {...look}>
        {googleText}
      </GoogleButton>
      {byEmail && (
        <Button to={withReturnTo('/login', back)} {...look} variant="secondary">
          Entrar com e-mail e senha
        </Button>
      )}
    </>
  )
}
