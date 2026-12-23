import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { MemoryRouter } from 'react-router'
import { describe, expect, it, vi } from 'vitest'
import { ClosedNotice } from './ClosedNotice'
import { CloseTableDialog, RemovePlayerDialog } from './HostSeatDialog'
import { RebuyPanel } from './RebuyPanel'
import { ScoreboardPanel } from './ScoreboardPanel'
import { SitOutBanner } from './SitOutBanner'

const ROWS = [
  { nickname: 'Bia', buyIns: 1, stack: 7000, net: 2000, seated: true, isBot: false },
  { nickname: 'Rafa', buyIns: 2, stack: 0, net: -500, seated: false, isBot: false },
  { nickname: 'Você', buyIns: 1, stack: 3500, net: -1500, seated: true, isBot: false },
]

describe('table panels', () => {
  it('scoreboard highlights the player and marks who left', () => {
    render(<ScoreboardPanel rows={ROWS} me="Você" onClose={vi.fn()} />)
    const table = screen.getByRole('table', { name: 'Placar da mesa' })
    expect(table).toHaveTextContent('Rafa (saiu)')
    expect(table).toHaveTextContent('+2.000')
    expect(screen.getByRole('rowheader', { name: 'Você' }).closest('tr')).toHaveClass('highlight')
  })

  it('scoreboard marks the bots', () => {
    const rows = [
      ...ROWS,
      { nickname: 'Dourado', buyIns: 2, stack: 4000, net: -6000, seated: true, isBot: true },
    ]
    render(<ScoreboardPanel rows={rows} me="Você" onClose={vi.fn()} />)
    const header = screen.getByRole('rowheader', { name: 'Dourado bot' })
    expect(header).toHaveTextContent('Dourado')
    expect(screen.getByRole('rowheader', { name: 'Bia' })).not.toHaveTextContent('bot')
  })

  it('remove dialog sends the removal', async () => {
    const onRemove = vi.fn()
    const onToggleMuted = vi.fn()
    render(
      <RemovePlayerDialog
        nickname="Rafa"
        muted={false}
        onToggleMuted={onToggleMuted}
        onRemove={onRemove}
        onClose={vi.fn()}
      />,
    )
    await userEvent.click(screen.getByRole('button', { name: 'Tirar da mesa' }))
    expect(onRemove).toHaveBeenCalledOnce()
    await userEvent.click(screen.getByRole('button', { name: 'Silenciar reações' }))
    expect(onToggleMuted).toHaveBeenCalledOnce()
  })

  it('close dialog asks before closing', async () => {
    const onCloseTable = vi.fn()
    const onClose = vi.fn()
    render(<CloseTableDialog onCloseTable={onCloseTable} onClose={onClose} />)
    await userEvent.click(screen.getByRole('button', { name: 'Cancelar' }))
    expect(onCloseTable).not.toHaveBeenCalled()
    await userEvent.click(screen.getByRole('button', { name: 'Fechar mesa' }))
    expect(onCloseTable).toHaveBeenCalledOnce()
  })

  it('rebuy and sit back call their commands', async () => {
    const onRebuy = vi.fn()
    const onSitBack = vi.fn()
    render(
      <>
        <RebuyPanel amount={5000} onRebuy={onRebuy} />
        <SitOutBanner onSitBack={onSitBack} />
      </>,
    )
    await userEvent.click(screen.getByRole('button', { name: 'Pegar mais 5.000 fichas' }))
    await userEvent.click(screen.getByRole('button', { name: 'Voltar ao jogo' }))
    expect(onRebuy).toHaveBeenCalledOnce()
    expect(onSitBack).toHaveBeenCalledOnce()
  })

  it('closed notice shows the final scoreboard', () => {
    render(
      <MemoryRouter>
        <ClosedNotice kind="closed" scoreboard={ROWS} />
      </MemoryRouter>,
    )
    expect(screen.getByRole('heading', { name: 'Mesa fechada' })).toBeInTheDocument()
    expect(screen.getByRole('table', { name: 'Placar final' })).toBeInTheDocument()
  })
})
