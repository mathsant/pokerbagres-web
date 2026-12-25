import type { ReactNode } from 'react'
import { DEFAULT_THEME } from './catalog'

/**
 * How the pot of each table is painted. The shape is always the same
 * (PotVessel.tsx), so it is known on any table; only these change.
 */
export interface PotPaint {
  /** Lit middle and dark sides of the body. */
  body: readonly [string, string]
  rim: string
  /** Around everything: at least 3:1 with every tone of the felt. */
  outline: string
  /** Over the body, in its 120 × 74 box; what goes outside of it is cut. */
  motif: ReactNode
}

const repeat = (xs: readonly number[], draw: (x: number) => ReactNode) =>
  xs.map((x) => <g key={x}>{draw(x)}</g>)

export const POT_PAINTS: Readonly<Record<string, PotPaint>> = {
  classic: {
    body: ['#A33F48', '#54191F'],
    rim: '#E9C98F',
    outline: '#FFF1D6',
    motif: (
      <>
        <path d="M0 47Q60 65 120 47" fill="none" stroke="#E9C98F" strokeWidth="2.5" />
        <path
          d="M60 44c-3 5-9 7-9 12a4.6 4.6 0 0 0 7.6 3.5l-1.6 4.5h6l-1.6-4.5a4.6 4.6 0 0 0 7.6-3.5c0-5-6-7-9-12z"
          fill="#FFF1D6"
        />
      </>
    ),
  },
  snooker: {
    body: ['#A5673A', '#4F2912'],
    rim: '#D9A566',
    outline: '#FFF1D6',
    motif: (
      <>
        <circle cx="38" cy="54" r="7" fill="#C22F2A" />
        <circle cx="60" cy="58" r="7" fill="#F4C430" />
        <circle cx="82" cy="54" r="7" fill="#23262E" />
        <g fill="#fff" fillOpacity=".75">
          <circle cx="36" cy="51" r="1.8" />
          <circle cx="58" cy="55" r="1.8" />
          <circle cx="80" cy="51" r="1.8" />
        </g>
      </>
    ),
  },
  tin: {
    body: ['#EEF2F4', '#8D989F'],
    rim: '#C9D1D6',
    outline: '#FFFFFF',
    motif: (
      <>
        <path d="M0 45Q60 63 120 45V54Q60 72 0 54z" fill="#C5372C" />
        <path d="M0 45Q60 63 120 45M0 54Q60 72 120 54" fill="none" stroke="#7A1C16" />
      </>
    ),
  },
  cane: {
    body: ['#E3BD7C', '#94672F'],
    rim: '#6B3D1C',
    outline: '#FFF1D6',
    motif: (
      <path
        d="M0 34L40 74M16 34L56 74M32 34L72 74M48 34L88 74M64 34L104 74M80 34L120 74M120 34L80 74M104 34L64 74M88 34L48 74M72 34L32 74M56 34L16 74M40 34L0 74"
        fill="none"
        stroke="#6B3D1C"
        strokeOpacity=".7"
        strokeWidth="2.2"
      />
    ),
  },
  'portuguese-stone': {
    body: ['#F3F0E8', '#A9A69C'],
    rim: '#2B2E31',
    outline: '#FFFFFF',
    motif: (
      <path
        d="M0 46q10-9 20 0t20 0 20 0 20 0 20 0 20 0v8q-10 9-20 0t-20 0-20 0-20 0-20 0-20 0z"
        fill="#2B2E31"
      />
    ),
  },
  chita: {
    body: ['#E0307B', '#8A1148'],
    rim: '#F7C52B',
    outline: '#FFF1D6',
    motif: repeat([30, 60, 90], (x) => {
      const y = x === 60 ? 57 : 51
      return (
        <>
          <path d={`M${x - 14} ${y + 3}q7-7 14-3q7-4 14 3q-7 4-14 0q-7 4-14 0z`} fill="#2F9E57" />
          {[0, 72, 144, 216, 288].map((turn) => (
            <circle
              key={turn}
              cx={x}
              cy={y - 4.5}
              r="3.8"
              fill="#FFF3E2"
              transform={`rotate(${turn} ${x} ${y})`}
            />
          ))}
          <circle cx={x} cy={y} r="2.8" fill="#F7C52B" />
        </>
      )
    }),
  },
  azulejo: {
    body: ['#FFFFFF', '#B4C3D3'],
    rim: '#2A5FA8',
    outline: '#FFFFFF',
    motif: repeat([18, 39, 60, 81, 102], (x) => {
      const y = 57 - Math.abs(x - 60) * 0.18
      return (
        <>
          <path d={`M${x} ${y - 9}l9 9-9 9-9-9z`} fill="none" stroke="#2A5FA8" strokeWidth="2.2" />
          <path d={`M${x} ${y - 4}l4 4-4 4-4-4z`} fill="#2A5FA8" />
        </>
      )
    }),
  },
  leather: {
    body: ['#6E3A1C', '#2E1508'],
    rim: '#D8A468',
    outline: '#FFF1D6',
    motif: (
      <>
        <path
          d="M0 45Q60 63 120 45M0 52Q60 70 120 52"
          fill="none"
          stroke="#F0CF9A"
          strokeWidth="2"
          strokeDasharray="5 3.5"
        />
        <path d="M60 50l6 7-6 7-6-7z" fill="#D8A468" stroke="#2E1508" />
      </>
    ),
  },
}

/** The pot of a table; the classic one for any other id. */
export function potPaint(table: string): PotPaint {
  const paint = POT_PAINTS[table] ?? POT_PAINTS[DEFAULT_THEME.table]
  if (!paint) throw new Error('no pot for the default table')
  return paint
}
