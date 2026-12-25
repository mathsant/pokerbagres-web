import { fireEvent, render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { useSoundStore } from '../sound'
import { SoundButton } from './SoundButton'

const button = () => screen.getByRole('button', { name: /Mudar o volume$/ })
const slider = () => screen.getByRole('slider', { name: 'Volume' })
const panel = () => screen.queryByRole('group', { name: 'Volume do som' })

describe('SoundButton', () => {
  beforeEach(() => {
    window.localStorage.clear()
    useSoundStore.setState({ volume: 30, muted: false })
  })

  it('opens the slider, which changes the volume at once', async () => {
    render(<SoundButton />)
    expect(button()).toHaveTextContent('Som')
    expect(panel()).toBeNull()
    await userEvent.click(button())
    expect(slider()).toHaveFocus()
    expect(slider()).toHaveValue('30')
    fireEvent.change(slider(), { target: { value: '65' } })
    expect(useSoundStore.getState().volume).toBe(65)
    expect(panel()).toHaveTextContent('65')
  })

  it('mutes by the icon and goes back to the volume', async () => {
    render(<SoundButton />)
    await userEvent.click(button())
    await userEvent.click(screen.getByRole('button', { name: 'Silenciar' }))
    expect(button()).toHaveTextContent('Mudo')
    expect(slider()).toHaveValue('0')
    await userEvent.click(screen.getByRole('button', { name: 'Ligar o som' }))
    expect(button()).toHaveTextContent('Som')
    expect(slider()).toHaveValue('30')
  })

  it('after a drag to zero, goes back to the volume from before the drag', async () => {
    render(<SoundButton />)
    await userEvent.click(button())
    fireEvent.pointerDown(slider())
    for (const value of ['12', '1', '0']) fireEvent.change(slider(), { target: { value } })
    expect(button()).toHaveTextContent('Mudo')
    await userEvent.click(screen.getByRole('button', { name: 'Ligar o som' }))
    expect(slider()).toHaveValue('30')
  })

  it('closes by Escape or a touch outside, and keeps its keys to itself', async () => {
    const onKeyDown = vi.fn()
    render(
      <div onKeyDown={onKeyDown}>
        <SoundButton />
        <p>mesa</p>
      </div>,
    )
    await userEvent.click(button())
    await userEvent.keyboard('{ArrowRight}{Escape}')
    expect(onKeyDown).not.toHaveBeenCalled()
    expect(panel()).toBeNull()
    expect(button()).toHaveFocus()
    await userEvent.click(button())
    await userEvent.click(screen.getByText('mesa'))
    expect(panel()).toBeNull()
  })
})
