import { cleanup, fireEvent, render, screen, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import { ME } from '../../../test/account'
import { mockFetch, renderPage } from '../../../test/render'
import { ClosedNotice } from './ClosedNotice'
import { CloseTableDialog, RemovePlayerDialog } from './HostSeatDialog'
import { RebuyPanel, WalletRebuyPanel } from './RebuyPanel'
import { ScoreboardPanel } from './ScoreboardPanel'
import { SitOutBanner } from './SitOutBanner'

const ROWS = [
  {
    nickname: 'Bia',
    buyIns: 1,
    stack: 7000,
    net: 2000,
    seated: true,
    isBot: false,
    isDeleted: false,
    position: 0,
  },
  {
    nickname: 'Rafa',
    buyIns: 2,
    stack: 0,
    net: -500,
    seated: false,
    isBot: false,
    isDeleted: false,
    position: 0,
  },
  {
    nickname: 'Você',
    buyIns: 1,
    stack: 3500,
    net: -1500,
    seated: true,
    isBot: false,
    isDeleted: false,
    position: 0,
  },
]

describe('table panels', () => {
  it('scoreboard highlights the player and marks who left', () => {
    render(<ScoreboardPanel rows={ROWS} me="Você" onClose={vi.fn()} />)
    const table = screen.getByRole('table', { name: 'Placar da mesa' })
    expect(table).toHaveTextContent('Rafa (saiu)')
    expect(table).toHaveTextContent('+2.000')
    expect(screen.getByRole('rowheader', { name: 'Você' }).closest('tr')).toHaveClass('highlight')
  })

  it('scoreboard has the hands won only when all of them were counted', () => {
    const counted = ROWS.map((r, i) => ({ ...r, handsWon: i * 7 }))
    const { rerender } = render(<ScoreboardPanel rows={counted} me="Você" onClose={vi.fn()} />)
    expect(screen.getByRole('columnheader', { name: 'Mãos ganhas' })).toBeInTheDocument()
    const cells = () =>
      within(screen.getByRole('row', { name: /^Você/ }))
        .getAllByRole('cell')
        .map((c) => c.textContent)
    expect(cells()).toEqual(['1', '14', '3.500', '−1.500'])
    rerender(<ScoreboardPanel rows={ROWS} me="Você" onClose={vi.fn()} />)
    expect(screen.queryByRole('columnheader', { name: 'Mãos ganhas' })).toBeNull()
    expect(cells()).toHaveLength(3)
  })

  it('scoreboard marks the bots', () => {
    const rows = [
      ...ROWS,
      {
        nickname: 'Dourado',
        buyIns: 2,
        stack: 4000,
        net: -6000,
        seated: true,
        isBot: true,
        isDeleted: false,
        position: 0,
      },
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
    mockFetch(() => ({ body: {} }))
    renderPage(<ClosedNotice kind="closed" code="7K2QM9XA" scoreboard={ROWS} />)
    expect(screen.getByRole('heading', { name: 'Mesa fechada' })).toBeInTheDocument()
    expect(screen.getByRole('table', { name: 'Placar final' })).toBeInTheDocument()
  })

  it('closed notice of a wallet table says where the chips went', () => {
    mockFetch(() => ({ body: {} }))
    renderPage(<ClosedNotice kind="closed" code="7K2QM9XA" scoreboard={ROWS} wallet />)
    expect(screen.getByText(/Cada pilha voltou para a carteira/)).toBeInTheDocument()
    expect(screen.queryByText(/deixaram de existir/)).not.toBeInTheDocument()
  })

  it('closed notice of a match names the champion and the places (spec 017)', () => {
    mockFetch(() => ({ body: {} }))
    const [a, b] = ROWS
    if (!a || !b) throw new Error('two rows')
    const rows = [
      { ...a, nickname: 'Duda', position: 1, seated: false },
      { ...b, nickname: 'Traíra', isBot: true, position: 2, seated: false },
    ]
    renderPage(<ClosedNotice kind="closed" code="7K2QM9XA" scoreboard={rows} />)
    expect(screen.getByRole('heading', { name: 'Duda venceu!' })).toBeInTheDocument()
    const table = screen.getByRole('table', { name: 'Classificação' })
    expect(within(table).getByRole('columnheader', { name: 'Posição' })).toBeInTheDocument()
    expect(within(table).getAllByRole('row')[2]).toHaveTextContent('Traíra bot2º')
  })

  it('scoreboard names who deleted the account', () => {
    const gone = {
      nickname: '',
      buyIns: 1,
      stack: 0,
      net: 1500,
      seated: false,
      isBot: false,
      position: 0,
    }
    render(
      <ScoreboardPanel
        rows={[...ROWS, { ...gone, isDeleted: true }]}
        me="Você"
        onClose={vi.fn()}
      />,
    )
    expect(screen.getByRole('rowheader', { name: 'Conta apagada' })).toBeInTheDocument()
  })

  it('a wallet table lets the hand end before removing or closing', () => {
    render(<CloseTableDialog wallet onCloseTable={vi.fn()} onClose={vi.fn()} />)
    expect(screen.getByRole('dialog')).toHaveTextContent('A mão em andamento vai até o fim.')
    cleanup()
    render(
      <RemovePlayerDialog
        nickname="Rafa"
        muted={false}
        wallet
        onToggleMuted={vi.fn()}
        onRemove={vi.fn()}
        onClose={vi.fn()}
      />,
    )
    expect(screen.getByRole('dialog')).toHaveTextContent('joga até o fim dela')
  })

  it('wallet rebuy takes the amount picked, up to the balance', async () => {
    mockFetch((url) => {
      if (url === '/api/config') return { body: { accounts: true, googleLogin: true } }
      if (url === '/api/me') return { body: { ...ME, balance: 6000 } }
      return { body: { bigBlind: 100, buyIn: { min: 4000, max: 10000, returnForMs: 0 } } }
    })
    const onRebuy = vi.fn()
    renderPage(<WalletRebuyPanel code="7K2QM9XA" onRebuy={onRebuy} />)
    fireEvent.change(await screen.findByRole('slider'), { target: { value: '20' } })
    await userEvent.click(screen.getByRole('button', { name: 'Levar mais fichas' }))
    expect(onRebuy).toHaveBeenCalledWith(6000)
  })
})
