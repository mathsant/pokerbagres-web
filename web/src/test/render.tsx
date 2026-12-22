import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { render } from '@testing-library/react'
import type { ReactNode } from 'react'
import { MemoryRouter, Route, Routes } from 'react-router'
import { vi } from 'vitest'

/** Renders a page with a fresh query client and the routes it may go to. */
export function renderPage(ui: ReactNode, path = '/', at = '/') {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } })
  return render(
    <QueryClientProvider client={client}>
      <MemoryRouter initialEntries={[at]}>
        <Routes>
          <Route path={path} element={ui} />
          <Route path="/m/:code" element={<p>table route</p>} />
          <Route path="*" element={<p>other route</p>} />
        </Routes>
      </MemoryRouter>
    </QueryClientProvider>,
  )
}

type Handler = (url: string, init?: RequestInit) => { status?: number; body: unknown }

/** Replaces fetch with a handler; returns the mock to check the calls. */
export function mockFetch(handler: Handler) {
  const fn = vi.fn((url: string, init?: RequestInit) => {
    const { status = 200, body } = handler(url, init)
    return Promise.resolve(
      new Response(JSON.stringify(body), {
        status,
        headers: { 'Content-Type': 'application/json' },
      }),
    )
  })
  vi.stubGlobal('fetch', fn)
  return fn
}
