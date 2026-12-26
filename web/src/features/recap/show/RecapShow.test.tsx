import { act, fireEvent, render, screen, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { StrictMode } from 'react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { Award, AwardKind, NightRecap as Recap } from '../../../generated/messages'
import { useSoundStore } from '../../table/sound'
import { NightRecap } from '../NightRecap'
import { markShowSeen, wasShowSeen } from './seenShow'
import { createStage, type Stage, type StageEvents } from './stage'
import { has3D, prefersReducedMotion } from './support'

vi.mock('../recapImage', () => ({ recapImage: vi.fn(() => Promise.resolve(new File([], 'x'))) }))
vi.mock('./support', () => ({ has3D: vi.fn(), prefersReducedMotion: vi.fn() }))
vi.mock('./stage', () => ({ createStage: vi.fn() }))

const player = (nickname: string, isBot = false) => ({ nickname, isBot, isDeleted: false })
const award = (kind: AwardKind, value: number, ...players: Award['players']): Award => ({
  kind,
  value,
  players,
})
const RECAP: Recap = {
  tableName: 'Mesa de terça',
  startedAt: '2026-12-22T15:00:00Z',
  hands: 61,
  awards: [
    award('shark', 8200, player('Piaba', true)),
    award('catfish', -5000, player('Rafa')),
    award('all_in_king', 7, player('Bia'), player('Duda')),
  ],
}

/** Stands for the 3D: jsdom has none. The test moves the clock by the events. */
let events: StageEvents
let stage: { [K in keyof Stage]: ReturnType<typeof vi.fn> }

describe('the show of the recap', () => {
  beforeEach(() => {
    localStorage.clear()
    vi.mocked(has3D).mockReturnValue(true)
    vi.mocked(prefersReducedMotion).mockReturnValue(false)
    stage = {
      play: vi.fn(),
      reveal: vi.fn(() => {
        events.onReveal()
      }),
      dispose: vi.fn(),
    }
    vi.mocked(createStage)
      .mockReset()
      .mockImplementation((_, __, e) => {
        events = e
        return Promise.resolve(stage as unknown as Stage)
      })
  })

  const open = (recap = RECAP) => render(<NightRecap code="AAAA" recap={recap} scoreboard={[]} />)
  const show = () => screen.queryByRole('dialog', { name: 'Show da resenha' })
  const title = (name: string) => within(screen.getByRole('dialog')).findByRole('heading', { name })
  const tap = (name: string) => userEvent.click(screen.getByRole('button', { name }))

  it('starts by itself, reveals at the climax, goes on alone and ends at the page', async () => {
    open()
    expect(await title('Rei do all-in')).toBeInTheDocument()
    expect(vi.mocked(createStage).mock.calls[0]?.[1].map((a) => a.kind)).toEqual([
      'all_in_king',
      'shark',
      'catfish',
    ])
    expect(wasShowSeen('AAAA')).toBe(true)
    const dialog = within(screen.getByRole('dialog'))
    expect(dialog.queryByText('Bia')).not.toBeInTheDocument()
    act(() => {
      events.onReveal()
    })
    // Both of a tie, with the texts of the page.
    expect(dialog.getByText('Bia')).toBeInTheDocument()
    expect(dialog.getByText('Duda')).toBeInTheDocument()
    expect(dialog.getByText('7 mãos')).toBeInTheDocument()
    expect(dialog.getByText('Foram os que mais puseram tudo na mesa.')).toBeInTheDocument()

    act(() => {
      events.onEnd()
    })
    expect(await title('Tubarão')).toBeInTheDocument()
    expect(stage.play).toHaveBeenLastCalledWith(1)
    expect(dialog.queryByText('Piaba')).not.toBeInTheDocument()
    act(() => {
      events.onReveal()
    })
    expect(dialog.getByText('Piaba')).toHaveTextContent('bot')
    act(() => {
      events.onEnd()
    })
    expect(await title('Bagre da noite')).toBeInTheDocument()
    act(() => {
      events.onEnd()
    })
    expect(show()).not.toBeInTheDocument()
    expect(stage.dispose).toHaveBeenCalled()
    expect(screen.getByRole('list', { name: 'Prêmios da noite' })).toBeInTheDocument()
  })

  it('reveals with a tap and goes on with the next, also by the keyboard', async () => {
    open()
    await title('Rei do all-in')
    await userEvent.keyboard('{Enter}')
    expect(within(screen.getByRole('dialog')).getByText('Bia')).toBeInTheDocument()
    await tap('Próximo prêmio')
    expect(await title('Tubarão')).toBeInTheDocument()
    await userEvent.keyboard('{ArrowRight}{ArrowRight}')
    expect(await title('Bagre da noite')).toBeInTheDocument()
    await tap('Revelar quem ganhou')
    await tap('Ir para a resenha')
    expect(show()).not.toBeInTheDocument()
  })

  it('goes to the page with "Pular" or Escape, and does not come back alone', async () => {
    const { unmount } = open()
    await title('Rei do all-in')
    await tap('Pular')
    expect(show()).not.toBeInTheDocument()
    unmount()

    open()
    expect(show()).not.toBeInTheDocument()
    await tap('Rever o show')
    expect(await title('Rei do all-in')).toBeInTheDocument()
    fireEvent(screen.getByRole('dialog'), new Event('cancel', { cancelable: true }))
    expect(show()).not.toBeInTheDocument()
  })

  it('can be skipped before it is ready, and counts as seen', async () => {
    vi.mocked(createStage).mockReturnValue(new Promise(() => undefined))
    open()
    expect(screen.getByText('Preparando o show…')).toBeInTheDocument()
    await tap('Pular')
    expect(show()).not.toBeInTheDocument()
    expect(wasShowSeen('AAAA')).toBe(true)
  })

  it('gives way to the page after 5 seconds, and offers the button', async () => {
    vi.useFakeTimers()
    try {
      let ready: (s: Stage) => void = () => undefined
      vi.mocked(createStage).mockReturnValue(
        new Promise((done) => {
          ready = done
        }),
      )
      open()
      await act(() => vi.advanceTimersByTimeAsync(4900))
      expect(show()).toBeInTheDocument()
      await act(() => vi.advanceTimersByTimeAsync(200))
      expect(show()).not.toBeInTheDocument()
      expect(screen.getByRole('button', { name: 'Ver o show' })).toBeInTheDocument()
      expect(wasShowSeen('AAAA')).toBe(false)
      // Ready too late: it is thrown away, not shown over the page.
      await act(async () => {
        ready(stage as unknown as Stage)
        await Promise.resolve()
      })
      expect(show()).not.toBeInTheDocument()
      expect(stage.dispose).toHaveBeenCalledOnce()
    } finally {
      vi.useRealTimers()
    }
  })

  it('opens the page with no error when the 3D fails, before or during the show', async () => {
    vi.mocked(createStage).mockRejectedValueOnce(new Error('no context'))
    const { unmount } = open()
    await vi.waitFor(() => {
      expect(show()).not.toBeInTheDocument()
    })
    expect(screen.queryByRole('button', { name: /o show$/ })).not.toBeInTheDocument()
    expect(screen.queryByRole('alert')).not.toBeInTheDocument()
    expect(wasShowSeen('AAAA')).toBe(false)
    unmount()

    open()
    await title('Rei do all-in')
    act(() => {
      events.onError()
    })
    expect(show()).not.toBeInTheDocument()
    expect(screen.getByRole('list', { name: 'Prêmios da noite' })).toBeInTheDocument()
  })

  it('has no show and no button without 3D', () => {
    vi.mocked(has3D).mockReturnValue(false)
    open()
    expect(show()).not.toBeInTheDocument()
    expect(screen.queryByRole('button', { name: /o show$/ })).not.toBeInTheDocument()
    expect(createStage).not.toHaveBeenCalled()
  })

  it('waits for the button with reduced motion', async () => {
    vi.mocked(prefersReducedMotion).mockReturnValue(true)
    open()
    expect(show()).not.toBeInTheDocument()
    await tap('Ver o show')
    expect(await title('Rei do all-in')).toBeInTheDocument()
  })

  it('keeps one show per table', async () => {
    markShowSeen('BBBB')
    open()
    expect(await title('Rei do all-in')).toBeInTheDocument()
  })

  it('shares the volume with the table', async () => {
    useSoundStore.setState({ muted: true })
    open()
    await title('Rei do all-in')
    await tap('Mudo. Mudar o volume')
    await tap('Ligar o som')
    expect(useSoundStore.getState().muted).toBe(false)
    // The keys of the slider and the way out of it do not touch the show.
    await userEvent.keyboard('{ArrowRight}{Escape}')
    expect(screen.queryByRole('slider')).toBeNull()
    expect(await title('Rei do all-in')).toBeInTheDocument()
  })

  it('survives the double mount of the strict mode with one stage left', async () => {
    render(
      <StrictMode>
        <NightRecap code="AAAA" recap={RECAP} scoreboard={[]} />
      </StrictMode>,
    )
    await title('Rei do all-in')
    expect(createStage).toHaveBeenCalledOnce()
    expect(stage.dispose).not.toHaveBeenCalled()
  })
})
