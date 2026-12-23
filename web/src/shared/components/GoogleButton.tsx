import { useLocation } from 'react-router'
import { Button } from './Button'

interface Props {
  size?: 'sm' | 'md' | 'xl'
  variant?: 'primary' | 'light' | 'secondary'
  fullWidth?: boolean
  /** Where to come back to; the current page when missing. */
  returnTo?: string
  children: string
}

/** The way in with Google. It leaves the app and comes back to the same page. */
export function GoogleButton({ returnTo, variant = 'secondary', children, ...rest }: Props) {
  const { pathname } = useLocation()
  return (
    <Button
      href={`/api/auth/google?returnTo=${encodeURIComponent(returnTo ?? pathname)}`}
      variant={variant}
      {...rest}
    >
      {children}
    </Button>
  )
}
