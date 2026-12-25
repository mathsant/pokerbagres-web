import { useId } from 'react'
import { FlatChip } from '../../../shared/components/ChipStack'
import { chipStackColumn } from '../../../shared/components/chipSplit'
import { POT_RATIO } from '../layout'
import { potPaint } from '../themes/pots'

interface Props {
  /** Id of the table, which says the paint. */
  table: string
  /** Chips already collected; none draws the pot empty. */
  chipsAmount: number
  width: number
}

const BODY = 'M6 27C6 52 24 71 42 71H78C96 71 114 52 114 27A54 18 0 0 1 6 27z'
const CHIP_SCALE = 0.44
/** Piles inside the mouth, in the order they get chips: front, left, right, back. */
const PILES = [
  [60, 30],
  [37, 26],
  [83, 26],
  [60, 21],
] as const
/** From the back to the front. */
const DRAW = [3, 1, 2, 0] as const

/**
 * The pot in the middle of the table, with the chips inside. No player has
 * anything of this shape. Decorative: the total in text goes next to it.
 */
export function PotVessel({ table, chipsAmount, width }: Props) {
  const id = useId()
  const paint = potPaint(table)
  const chips = chipStackColumn(chipsAmount)
  return (
    <svg
      aria-hidden="true"
      width={width}
      height={width * POT_RATIO}
      viewBox="0 0 120 74"
      style={{ display: 'block', flex: 'none', overflow: 'visible' }}
      data-pot={table}
      data-chips={chips.join(',')}
    >
      <defs>
        <linearGradient id={`${id}b`}>
          <stop offset="0" stopColor={paint.body[1]} />
          <stop offset=".42" stopColor={paint.body[0]} />
          <stop offset="1" stopColor={paint.body[1]} />
        </linearGradient>
        <clipPath id={`${id}c`}>
          <path d={BODY} />
        </clipPath>
        {/* Open above, closed by the front of the mouth below. */}
        <clipPath id={`${id}m`}>
          <path d="M13 -20H107V27A47 13.5 0 0 1 13 27z" />
        </clipPath>
      </defs>
      <ellipse cx="60" cy="69" rx="44" ry="7" fill="#000" fillOpacity=".4" />
      <path d={BODY} fill="none" stroke={paint.outline} strokeWidth="5" strokeLinejoin="round" />
      <ellipse cx="60" cy="27" rx="54" ry="18" fill={paint.rim} />
      <ellipse
        cx="60"
        cy="27"
        rx="54"
        ry="18"
        fill="none"
        stroke={paint.outline}
        strokeWidth="2.5"
      />
      <ellipse cx="60" cy="27" rx="47" ry="13.5" fill="#120B0D" />
      <g clipPath={`url(#${id}m)`}>
        {DRAW.map((pile) => {
          const [x, y] = PILES[pile]
          return chips
            .filter((_, i) => i % PILES.length === pile)
            .map((value, level) => (
              <g
                key={`${pile}-${level}`}
                transform={`translate(${x} ${y - level * 8 * CHIP_SCALE}) scale(${CHIP_SCALE})`}
              >
                <FlatChip value={value} />
              </g>
            ))
        })}
      </g>
      <path d={BODY} fill={`url(#${id}b)`} />
      <g clipPath={`url(#${id}c)`}>{paint.motif}</g>
      <path
        d="M6 27A54 18 0 0 0 114 27A47 13.5 0 0 1 107 27A47 13.5 0 0 1 13 27z"
        fill={paint.rim}
      />
      <path d="M6 27A54 18 0 0 0 114 27" fill="none" stroke="#000" strokeOpacity=".35" />
    </svg>
  )
}
