import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import { AddBotDialog } from './AddBotDialog'
import { BotDialog } from './BotDialog'

describe('AddBotDialog', () => {
  it('picks a level and says the stack', async () => {
    const onAdd = vi.fn()
    const onClose = vi.fn()
    render(<AddBotDialog stack={10000} onAdd={onAdd} onClose={onClose} />)
    expect(screen.getByRole('dialog', { name: 'Adicionar bot' })).toHaveTextContent(
      'Ele entra na próxima mão, com 10.000 fichas.',
    )
    await userEvent.click(screen.getByRole('button', { name: 'Difícil' }))
    expect(onAdd).toHaveBeenCalledWith('hard')
    expect(onClose).toHaveBeenCalled()
  })

  it('cancels', async () => {
    const onAdd = vi.fn()
    const onClose = vi.fn()
    render(<AddBotDialog stack={undefined} onAdd={onAdd} onClose={onClose} />)
    await userEvent.click(screen.getByRole('button', { name: 'Cancelar' }))
    expect(onAdd).not.toHaveBeenCalled()
    expect(onClose).toHaveBeenCalled()
  })
})

describe('BotDialog', () => {
  const props = () => ({
    nickname: 'Dourado',
    level: 'medium' as const,
    leaving: false,
    onLevel: vi.fn(),
    onRemove: vi.fn(),
    onKeep: vi.fn(),
    onClose: vi.fn(),
  })

  it('changes the level from the next hand', async () => {
    const p = props()
    render(<BotDialog {...p} />)
    const dialog = screen.getByRole('dialog', { name: 'Dourado' })
    expect(dialog).toHaveTextContent('Nível atual: Médio')
    expect(dialog).toHaveTextContent('A mudança vale a partir da próxima mão.')
    expect(screen.queryByRole('button', { name: 'Mudar para Médio' })).toBeNull()
    await userEvent.click(screen.getByRole('button', { name: 'Mudar para Fácil' }))
    expect(p.onLevel).toHaveBeenCalledWith('easy')
    expect(p.onClose).toHaveBeenCalled()
  })

  it('removes, or keeps a bot that is leaving', async () => {
    const p = props()
    const { unmount } = render(<BotDialog {...p} />)
    await userEvent.click(screen.getByRole('button', { name: 'Remover da mesa' }))
    expect(p.onRemove).toHaveBeenCalledOnce()
    unmount()
    render(<BotDialog {...p} leaving />)
    expect(screen.queryByRole('button', { name: 'Remover da mesa' })).toBeNull()
    await userEvent.click(screen.getByRole('button', { name: 'Manter na mesa' }))
    expect(p.onKeep).toHaveBeenCalledOnce()
  })
})
