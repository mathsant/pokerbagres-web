import { render, screen, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { NightRecap as Recap } from '../../generated/messages'
import { NightRecap } from './NightRecap'
import { recapImage } from './recapImage'
import { canShareImage, downloadImage, shareImage } from './share'

vi.mock('./recapImage', () => ({ recapImage: vi.fn() }))
vi.mock('./share', () => ({
  canShareImage: vi.fn(),
  downloadImage: vi.fn(),
  shareImage: vi.fn(),
}))

const who = { isBot: false, isDeleted: false }
const RECAP: Recap = {
  tableName: 'Mesa de terça',
  startedAt: '2026-12-22T15:00:00Z',
  hands: 61,
  awards: [
    { kind: 'shark', value: 8200, players: [{ ...who, nickname: 'Piaba', isBot: true }] },
    {
      kind: 'bad_beat',
      value: 0,
      players: [
        {
          ...who,
          nickname: 'Duda',
          holeCards: ['Kh', 'Kd'],
          rank: { category: 'full_house', ranks: ['K', '7'], cards: [] },
        },
      ],
      board: ['Ks', '7d', '7c', '2h', 'As'],
      beatenBy: [
        {
          ...who,
          nickname: 'Bia',
          holeCards: ['7h', '7s'],
          rank: { category: 'four_of_a_kind', ranks: ['7', 'K'], cards: [] },
        },
      ],
    },
  ],
}
const FILE = new File(['x'], 'resenha-da-noite.png')

describe('NightRecap', () => {
  beforeEach(() => {
    vi.mocked(recapImage).mockReset().mockResolvedValue(FILE)
    vi.mocked(shareImage).mockReset().mockResolvedValue('shared')
    vi.mocked(downloadImage).mockReset()
    vi.mocked(canShareImage).mockReturnValue(true)
  })
  const show = () => render(<NightRecap code="7K2QM9XA" recap={RECAP} scoreboard={[]} />)
  const button = () => screen.getByRole('button', { name: 'Compartilhar imagem' })

  it('shows only the awards that came, with the badge of a bot', () => {
    show()
    expect(screen.getByRole('heading', { level: 1, name: 'Resenha da noite' })).toBeInTheDocument()
    expect(screen.getByText('Mesa de terça · 22 dez · 61 mãos')).toBeInTheDocument()
    const items = within(screen.getByRole('list', { name: 'Prêmios da noite' })).getAllByRole(
      'listitem',
    )
    expect(items).toHaveLength(2)
    expect(items[0]).toHaveTextContent(/Tubarão.*Piaba.*bot.*\+8\.200/)
  })

  it('reads the cards of the bad beat', () => {
    show()
    const mine = screen.getByRole('group', { name: 'Cartas de quem perdeu' })
    expect(within(mine).getByRole('img', { name: 'K de copas' })).toBeInTheDocument()
    expect(
      within(screen.getByRole('group', { name: 'Cartas da mesa' })).getAllByRole('img'),
    ).toHaveLength(5)
  })

  it('shares the image made ahead', async () => {
    show()
    await userEvent.click(button())
    expect(shareImage).toHaveBeenCalledWith(FILE)
    expect(recapImage).toHaveBeenCalledOnce()
    expect(screen.getByRole('status')).toBeEmptyDOMElement()
  })

  it('on a phone, saves the image by a button of its own', async () => {
    show()
    await userEvent.click(screen.getByRole('button', { name: 'Baixar imagem' }))
    expect(downloadImage).toHaveBeenCalledWith(FILE)
    expect(shareImage).not.toHaveBeenCalled()
    expect(screen.getByRole('status')).toHaveTextContent('Imagem baixada.')
  })

  it('where there is nothing to share with, only saves the image', async () => {
    vi.mocked(canShareImage).mockReturnValue(false)
    show()
    expect(screen.queryByRole('button', { name: 'Compartilhar imagem' })).toBeNull()
    await userEvent.click(screen.getByRole('button', { name: 'Baixar imagem' }))
    expect(downloadImage).toHaveBeenCalledWith(FILE)
  })

  it('says when it saved the image, and nothing when the menu was closed', async () => {
    show()
    vi.mocked(shareImage).mockResolvedValueOnce('cancelled')
    await userEvent.click(button())
    expect(screen.getByRole('status')).toBeEmptyDOMElement()
    vi.mocked(shareImage).mockResolvedValueOnce('downloaded')
    await userEvent.click(button())
    expect(screen.getByRole('status')).toHaveTextContent('Imagem baixada.')
  })

  it('tells when the image failed, and the button tries again', async () => {
    vi.mocked(recapImage).mockRejectedValueOnce(new Error('no canvas'))
    show()
    await userEvent.click(button())
    expect(screen.getByRole('status')).toHaveTextContent('Não deu para criar a imagem')
    expect(screen.getByRole('list', { name: 'Prêmios da noite' })).toBeInTheDocument()
    await userEvent.click(button())
    expect(shareImage).toHaveBeenCalledWith(FILE)
  })
})
