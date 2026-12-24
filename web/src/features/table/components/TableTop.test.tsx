import { render } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { TABLES, pick } from '../themes/catalog'
import { TableTop } from './TableTop'

const show = (mode: 'desk' | 'mob', table?: string) =>
  render(
    <TableTop mode={mode} board={['As']} winning={new Set()} dealer={0} table={table} />,
  ).container.querySelector<HTMLElement>('[data-table]')

describe('TableTop', () => {
  it('draws the classic table without any art', () => {
    expect(show('desk')).toBeNull()
    expect(show('mob', 'classic')).toBeNull()
  })

  it('lays the art of the theme, standing up on the phone', () => {
    const tin = pick(TABLES, 'tin')
    expect(show('desk', 'tin')?.style.backgroundImage).toContain(tin.art)
    expect(show('mob', 'tin')?.style.backgroundImage).toContain(tin.portrait)
  })
})
