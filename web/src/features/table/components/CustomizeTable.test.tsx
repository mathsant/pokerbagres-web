import { render, screen, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, describe, expect, it, vi } from 'vitest'
import type { Mode } from '../layout'
import { DEFAULT_THEME, PRESETS } from '../themes/catalog'
import { useThemeStore } from '../themes/themeStore'
import { CustomizeTable } from './CustomizeTable'
import type { TurnInfo } from './PlayerSeat'

const turn = (patch: Partial<TurnInfo['clock']> = {}): TurnInfo => ({
  clock: {
    seat: 0,
    graceRemainingMs: 0,
    turnRemainingMs: 12_000,
    reserveRemainingMs: 30_000,
    usingReserve: false,
    ...patch,
  },
  totals: { key: 'k', turn: 20_000, reserve: 30_000 },
  receivedAt: performance.now(),
})

function open(mode: Mode = 'desk', props: { turn?: TurnInfo; reconnecting?: boolean } = {}) {
  const onClose = vi.fn()
  const screenOf = (p: typeof props) => (
    <CustomizeTable mode={mode} reconnecting={false} onClose={onClose} {...p} />
  )
  const { rerender } = render(screenOf(props))
  return {
    onClose,
    update: (p: typeof props) => {
      rerender(screenOf(p))
    },
  }
}

const button = (name: string | RegExp) => screen.getByRole('button', { name })
const pressed = (group: string) =>
  within(screen.getByRole('group', { name: group }))
    .queryAllByRole('button', { pressed: true })
    .map((b) => b.textContent)
const preset = (name: string) =>
  within(screen.getByRole('group', { name: 'Combinações prontas' })).getByRole('button', { name })
const theme = () => useThemeStore.getState().theme

afterEach(() => {
  useThemeStore.setState({ theme: DEFAULT_THEME })
  window.localStorage.clear()
})

describe('CustomizeTable', () => {
  it('opens with the theme in use', async () => {
    open()
    expect(screen.getByRole('dialog', { name: 'Personalizar mesa' })).toHaveFocus()
    expect(pressed('Cenário')).toEqual(['Noite de torneio'])
    await userEvent.click(button('Mesa'))
    expect(pressed('Mesa')).toEqual(['Clássica'])
    await userEvent.click(button('Verso'))
    expect(pressed('Verso')).toEqual(['Bagre'])
    expect(pressed('Combinações prontas')).toEqual([])
    expect(screen.getByText('Só você vê. Cada um na mesa escolhe a sua.')).toBeInTheDocument()
  })

  it('changes one part of the preview, and the table only with "Usar na mesa"', async () => {
    open('mob')
    await userEvent.click(button('Mesa'))
    await userEvent.click(button('Chita'))
    expect(document.querySelector('[data-table="chita"]')).not.toBeNull()
    expect(theme()).toEqual(DEFAULT_THEME)
    await userEvent.click(button('Usar na mesa'))
    expect(theme()).toEqual({ ...DEFAULT_THEME, table: 'chita' })
    expect(button('Pronto, já está na mesa')).toBeInTheDocument()
    // Any other choice is again only a preview.
    await userEvent.click(button('Sinuca'))
    expect(button('Usar na mesa')).toBeInTheDocument()
    expect(theme().table).toBe('chita')
  })

  it('takes the three parts of a preset, and leaves it when one changes', async () => {
    open()
    await userEvent.click(button('Arraiá'))
    expect(pressed('Combinações prontas')).toEqual(['Arraiá'])
    expect(pressed('Cenário')).toEqual(['Festa junina'])
    await userEvent.click(button('Verso'))
    expect(pressed('Verso')).toEqual(['Chita'])
    await userEvent.click(button('Cordel'))
    expect(pressed('Combinações prontas')).toEqual([])
    await userEvent.click(button('Usar na mesa'))
    expect(theme()).toEqual({ scene: 'june-festival', table: 'chita', cardBack: 'cordel' })
  })

  it('shows the presets in a tab on the phone, with the names of what is chosen', async () => {
    open('mob')
    expect(button('Prontas')).toHaveAttribute('aria-pressed', 'true')
    for (const { name } of PRESETS) expect(button(name)).toBeInTheDocument()
    await userEvent.click(button('Sertão'))
    for (const name of ['Sertão de cordel', 'Couro de vaqueiro', 'Cordel']) {
      expect(screen.getByText(name)).toBeInTheDocument()
    }
  })

  it('shuffles to three other parts, and goes back to the default', async () => {
    useThemeStore.setState({ theme: { scene: 'rooftop', table: 'tin', cardBack: 'cane' } })
    open()
    for (let i = 0; i < 10; i++) {
      const before = { ...theme() }
      await userEvent.click(button('Sortear'))
      await userEvent.click(button('Usar na mesa'))
      expect(theme().scene).not.toBe(before.scene)
      expect(theme().table).not.toBe(before.table)
      expect(theme().cardBack).not.toBe(before.cardBack)
    }
    const last = theme()
    await userEvent.click(button('Voltar ao padrão'))
    expect(theme()).toEqual(last)
    expect(pressed('Cenário')).toEqual(['Noite de torneio'])
    await userEvent.click(button('Usar na mesa'))
    expect(theme()).toEqual(DEFAULT_THEME)
  })

  it('closes without applying, with the button and with Escape', async () => {
    const { onClose } = open()
    await userEvent.click(preset('Laje'))
    await userEvent.click(button('Fechar'))
    await userEvent.keyboard('{Escape}')
    expect(onClose).toHaveBeenCalledTimes(2)
    expect(theme()).toEqual(DEFAULT_THEME)
  })

  it('tells the turn with its time, until it passes', async () => {
    const { onClose, update } = open('mob')
    expect(screen.queryByText('Sua vez')).toBeNull()
    update({ turn: turn() })
    expect(screen.getByText('Sua vez')).toHaveAttribute('role', 'status')
    expect(screen.getByRole('timer')).toHaveTextContent(/^1[12] s$/)
    await userEvent.click(button('Voltar à mesa'))
    expect(onClose).toHaveBeenCalledOnce()
    update({ turn: turn({ usingReserve: true, turnRemainingMs: 0, reserveRemainingMs: 8000 }) })
    expect(screen.getByRole('timer')).toHaveTextContent(/^Reserva: [78] s$/)
    update({})
    expect(screen.queryByText('Sua vez')).toBeNull()
    expect(screen.getByRole('dialog')).toBeInTheDocument()
  })

  it('tells that the connection fell, and still applies', async () => {
    open('desk', { reconnecting: true })
    expect(screen.getByText('Reconectando…')).toBeInTheDocument()
    await userEvent.click(preset('Boteco'))
    await userEvent.click(button('Usar na mesa'))
    expect(theme().table).toBe('tin')
  })
})
