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

/** The ways in that are on: Google, and email with a password (RF-004). */
export function SignInButtons({ returnTo, googleText = 'Entrar com Google', ...look }: Props) {
  const { pathname } = useLocation()
  const config = useConfig().data
  const back = returnTo ?? pathname
  return (
    <>
      {config?.googleLogin && (
        <GoogleButton returnTo={back} {...look}>
          {googleText}
        </GoogleButton>
      )}
      {config?.passwordLogin && (
        <Button
          to={withReturnTo('/login', back)}
          {...look}
          variant={config.googleLogin ? 'secondary' : (look.variant ?? 'secondary')}
        >
          Entrar com e-mail e senha
        </Button>
      )}
    </>
  )
}
