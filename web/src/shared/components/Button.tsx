import type { ButtonHTMLAttributes, ReactNode, Ref } from 'react'
import { Link } from 'react-router'
import styles from './Button.module.css'

type Variant = 'primary' | 'light' | 'secondary'
type Size = 'sm' | 'md' | 'lg' | 'xl' | 'square'

interface Props extends ButtonHTMLAttributes<HTMLButtonElement> {
  variant?: Variant
  size?: Size
  fullWidth?: boolean
  /** Renders a link that looks like the button. */
  to?: string
  /** Like `to`, for an address outside the pages of the app. */
  href?: string
  /** Of the button; the links have none. */
  ref?: Ref<HTMLButtonElement>
  children: ReactNode
}

/** Button of the pages (design/components.md#button). The table has its own. */
export function Button({
  variant = 'primary',
  size = 'lg',
  fullWidth = false,
  to,
  href,
  className,
  children,
  type = 'button',
  ...rest
}: Props) {
  const cls = [styles.button, styles[variant], styles[size], fullWidth && styles.full, className]
    .filter(Boolean)
    .join(' ')
  if (to !== undefined) {
    return (
      <Link to={to} className={cls}>
        {children}
      </Link>
    )
  }
  if (href !== undefined) {
    return (
      <a href={href} className={cls}>
        {children}
      </a>
    )
  }
  return (
    <button type={type} className={cls} {...rest}>
      {children}
    </button>
  )
}
