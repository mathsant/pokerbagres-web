import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { act, render, screen, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { createMemoryRouter, RouterProvider } from 'react-router'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { routes } from '../../app/router'
import { mockFetch } from '../../test/render'

const CONFIG = {
  blindOptions: [{ small: 25, big: 50 }],
  minSeats: 2,
  maxSeats: 6,
  startingStackBB: 100,
  botLevels: ['easy'],
}

type Reply = { status?: number; body: unknown }

/** The real routes: the window is an address of the page. */
function setup(
  at: string,
  { publicTables = true, config }: { publicTables?: boolean; config?: Reply } = {},
) {
  const fetch = mockFetch((url) =>
    url === '/api/config'
      ? (config ?? { body: { ...CONFIG, publicTables } })
      : { body: { tables: [] } },
  )
  const router = createMemoryRouter(routes, { initialEntries: ['/', at], initialIndex: 1 })
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } })
  render(
    <QueryClientProvider client={client}>
      <RouterProvider router={router} />
    </QueryClientProvider>,
  )
  return { router, fetch }
}

const dialog = () => screen.queryByRole('dialog', { name: 'Criar mesa' })
const button = (name: string) => screen.getByRole('button', { name })

afterEach(() => {
  vi.unstubAllGlobals()
})

describe('TablesPage', () => {
  it('lists the open tables under its tab, with no window', async () => {
    setup('/tables')
    expect(screen.getByRole('heading', { level: 1, name: 'Mesas' })).toBeInTheDocument()
    expect(await screen.findByRole('heading', { name: 'Mesas abertas' })).toBeInTheDocument()
    expect(screen.getByRole('link', { name: 'Mesas' })).toHaveAttribute('aria-current', 'page')
    expect(dialog()).not.toBeInTheDocument()
  })

  it('only creates with public tables off', async () => {
    const { fetch } = setup('/tables', { publicTables: false })
    await vi.waitFor(() => {
      expect(fetch).toHaveBeenCalled()
    })
    await new Promise((r) => setTimeout(r, 50))
    expect(screen.queryByText('Mesas abertas')).not.toBeInTheDocument()
    expect(screen.queryByRole('checkbox')).not.toBeInTheDocument()
    expect(fetch.mock.calls.map(([url]) => url)).toEqual(['/api/config'])
    await userEvent.click(button('Criar mesa'))
    expect(dialog()).toBeInTheDocument()
  })

  it.each(['Criar mesa', 'Crie a sua'])(
    'opens from "%s" and gives the focus back',
    async (name) => {
      const { router } = setup('/tables')
      const opener = await screen.findByRole('button', { name })
      await userEvent.click(opener)
      expect(router.state.location.pathname).toBe('/new')
      expect(dialog()).toHaveFocus()
      expect(opener.closest('[inert]')).not.toBeNull()
      await userEvent.keyboard('{Escape}')
      await vi.waitFor(() => {
        expect(dialog()).not.toBeInTheDocument()
      })
      expect(router.state.location.pathname).toBe('/tables')
      expect(opener).toHaveFocus()
      expect(opener.closest('[inert]')).toBeNull()
    },
  )

  it('closes with the button, never with a click outside', async () => {
    setup('/tables')
    await userEvent.click(button('Criar mesa'))
    const box = dialog() as HTMLElement
    await userEvent.click(box.parentElement as HTMLElement)
    expect(dialog()).toBeInTheDocument()
    await userEvent.click(within(box).getByRole('button', { name: 'Fechar' }))
    await vi.waitFor(() => {
      expect(dialog()).not.toBeInTheDocument()
    })
  })

  it('opens at /new, and closing does not leave it in the history', async () => {
    const { router } = setup('/new')
    expect(dialog()).toHaveFocus()
    await userEvent.keyboard('{Escape}')
    expect(dialog()).not.toBeInTheDocument()
    expect(router.state.location.pathname).toBe('/tables')
    expect(button('Criar mesa')).toHaveFocus()
    await act(() => router.navigate(-1))
    expect(router.state.location.pathname).toBe('/')
  })

  it('goes back to where the person was', async () => {
    const { router } = setup('/new')
    await act(() => router.navigate(-1))
    expect(router.state.location.pathname).toBe('/')
  })

  it('starts over when it opens again', async () => {
    setup('/new')
    await userEvent.type(await screen.findByLabelText('Nome da mesa'), 'Mesa')
    await userEvent.keyboard('{Escape}')
    await userEvent.click(button('Criar mesa'))
    expect(await screen.findByLabelText('Nome da mesa')).toHaveValue('')
  })

  it('says once, in the window, what came of the try with Google', () => {
    setup('/new?login=failed')
    expect(
      within(dialog() as HTMLElement).getByText(/Não deu para entrar com o Google/),
    ).toBeInTheDocument()
    expect(screen.getAllByText(/Não deu para entrar com o Google/)).toHaveLength(1)
  })

  it('can be closed when the options do not load', async () => {
    setup('/new', { config: { status: 500, body: { error: 'internal_error' } } })
    expect(await within(dialog() as HTMLElement).findByRole('alert')).toBeInTheDocument()
    await userEvent.click(button('Fechar'))
    expect(dialog()).not.toBeInTheDocument()
  })
})
