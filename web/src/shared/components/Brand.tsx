import { BODY, FACE, NAME, WHISKER } from './catfish'

/**
 * The brand: the catfish of spades and the name (design/components.md#brand).
 * The class sets the height; the width follows.
 */
export function Brand({ className }: { className?: string | undefined }) {
  return (
    <svg role="img" aria-label="PokerBagres" viewBox="0 0 505 110" className={className}>
      <g transform="translate(3 0) scale(.196)" style={{ fill: 'var(--card-back-line)' }}>
        <path d={WHISKER} />
        <path d={WHISKER} transform="matrix(-1 0 0 1 512 0)" />
        <path fillRule="evenodd" d={BODY + FACE} />
      </g>
      <path d={NAME} transform="translate(118 85)" style={{ fill: 'var(--color-text)' }} />
    </svg>
  )
}
