import type { CSSProperties, ReactNode } from 'react'

interface Props {
  className?: string | undefined
  style?: CSSProperties
  children: ReactNode
}

/** A piece of the game shown only as a picture: no focus, no action, not read. */
export function Sample({ className, style, children }: Props) {
  return (
    <div aria-hidden="true" inert className={className} style={style}>
      {children}
    </div>
  )
}
