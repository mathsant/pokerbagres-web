import { expect, test, type Browser, type Page, type WebSocketRoute } from '@playwright/test'
import { openCreateTable } from './home'

const RESULT = / leva |venceu |O pote é seu/

async function createTable(page: Page, name: string): Promise<string> {
  await page.goto('/')
  await openCreateTable(page)
  await page.getByLabel('Nome da mesa').fill(name)
  await page.getByRole('button', { name: 'Criar mesa' }).click()
  await expect(page.getByText('Mesa pronta. Chame o pessoal')).toBeVisible()
  const link = await page.getByLabel('Link da mesa').inputValue()
  await page.getByRole('link', { name: 'Ir para a mesa' }).click()
  return link
}

async function sit(page: Page, nickname: string) {
  await page.getByLabel('Como quer aparecer na mesa?').fill(nickname)
  await page.getByRole('button', { name: 'Sentar na mesa' }).click()
}

/**
 * Network switch for the table socket. Chromium's setOffline does not cut a
 * WebSocket that is already open, so the test sits in front of it.
 */
interface Network {
  offline: boolean
  sockets: WebSocketRoute[]
}

async function mobilePage(browser: Browser, net: Network): Promise<Page> {
  const context = await browser.newContext({
    viewport: { width: 390, height: 844 },
    isMobile: true,
    hasTouch: true,
  })
  await context.routeWebSocket(/\/ws\/tables\//, (ws) => {
    if (net.offline) {
      void ws.close({ code: 1001 })
      return
    }
    ws.connectToServer()
    net.sockets.push(ws)
  })
  return context.newPage()
}

async function setOffline(net: Network, offline: boolean) {
  net.offline = offline
  if (offline) {
    await Promise.all(net.sockets.map((ws) => ws.close({ code: 1001 })))
    net.sockets = []
  }
}

/** Clicks check or call on whichever page has the turn, until a hand ends. */
async function playHand(pages: Page[]) {
  for (let i = 0; i < 200; i++) {
    for (const p of pages) {
      const check = p.getByRole('button', { name: 'Passar', exact: true })
      const call = p.getByRole('button', { name: /^Pagar / })
      if (await check.isVisible()) await check.click().catch(() => undefined)
      else if (await call.isVisible()) await call.click().catch(() => undefined)
    }
    for (const p of pages) {
      if (await p.getByText(RESULT).isVisible()) return
    }
    await pages[0]?.waitForTimeout(100)
  }
  throw new Error('hand did not end')
}

/** Waits until one of the players has the turn and returns their nickname. */
async function waitForTurn(players: Record<string, Page>): Promise<string> {
  for (let i = 0; i < 200; i++) {
    for (const [name, p] of Object.entries(players)) {
      if (await p.getByRole('group', { name: 'Sua vez' }).isVisible()) return name
    }
    await new Promise((r) => setTimeout(r, 100))
  }
  throw new Error('nobody got the turn')
}

async function scoreboardNets(page: Page): Promise<number[]> {
  await page.getByRole('button', { name: 'Placar' }).click()
  const table = page.getByRole('table', { name: 'Placar da mesa' })
  const cells = await table.locator('tbody tr td:last-child').allTextContents()
  await page.getByRole('button', { name: 'Fechar', exact: true }).click()
  return cells.map((t) => Number(t.replace('−', '-').replace('+', '').replaceAll('.', '')))
}

test('private table from creation to close', async ({ page: host, browser }) => {
  const invite = await createTable(host, 'Mesa e2e')

  // The host picks a nickname on the join page.
  await expect(host.getByRole('heading', { name: 'Tem um lugar para você' })).toBeVisible()
  await expect(host.getByText(/Você criou a/)).toBeVisible()
  await sit(host, 'Ana')
  await expect(host.getByText('Adicione um bot para jogar')).toBeVisible()

  // The guest comes in by the link, on a phone; a repeated nickname is refused.
  const net: Network = { offline: false, sockets: [] }
  const guest = await mobilePage(browser, net)
  await guest.goto(invite)
  await expect(guest.getByText(/Ana chamou você para a/)).toBeVisible()
  await sit(guest, ' ána ')
  await expect(guest.getByRole('alert')).toHaveText('Já tem alguém com esse apelido.')
  await sit(guest, 'Beto')

  // A hand starts by itself and is played to the end.
  await expect(guest.getByRole('group', { name: 'Suas cartas' })).toBeVisible()
  await expect(host.getByRole('group', { name: 'Suas cartas' })).toBeVisible()
  await expect(
    host.getByRole('group', { name: 'Cartas de Beto' }).getByRole('img', { name: 'Carta virada' }),
  ).toHaveCount(2)
  await playHand([host, guest])

  // The next one starts alone after the pause.
  await expect(host.getByText(RESULT)).toBeHidden({ timeout: 10_000 })
  await expect(host.getByRole('group', { name: 'Suas cartas' })).toBeVisible()

  // An action from an old state is refused (a second tab of the host).
  const staleTab = await host.context().newPage()
  await staleTab.goto('/')
  const stale = await staleTab.evaluate(
    async (url) => {
      const ws = new WebSocket(url)
      const states: { stateSeq: number }[] = []
      const replies: unknown[] = []
      ws.onmessage = (ev: MessageEvent<string>) => {
        const msg = JSON.parse(ev.data) as { type: string; stateSeq: number }
        if (msg.type === 'table_state') states.push(msg)
        else replies.push(msg)
      }
      while (states.length === 0) await new Promise((r) => setTimeout(r, 50))
      ws.send(JSON.stringify({ type: 'leave', actionSeq: (states[0]?.stateSeq ?? 0) - 1 }))
      while (replies.length === 0) await new Promise((r) => setTimeout(r, 50))
      ws.close()
      return replies[0]
    },
    invite.replace(/^http/, 'ws').replace('/m/', '/ws/tables/'),
  )
  expect(stale).toMatchObject({ type: 'action_rejected', reason: 'stale' })
  await staleTab.close()

  // Going offline in the middle of the hand gives back the same seat and state.
  await setOffline(net, true)
  await expect(guest.getByText('Reconectando…')).toBeVisible({ timeout: 30_000 })
  await setOffline(net, false)
  await expect(guest.getByText('Reconectando…')).toBeHidden({ timeout: 15_000 })
  await expect(guest.getByRole('group', { name: 'Beto, você' })).toBeVisible()

  // Closing the tab and coming back by the link returns to the seat.
  await guest.close()
  const back = await guest.context().newPage()
  await back.goto(invite)
  await expect(back.getByRole('group', { name: 'Beto, você' })).toBeVisible()

  // Nobody acts: the clock passes or folds for them.
  const who = await waitForTurn({ Ana: host, Beto: back })
  await expect(host.getByRole('list', { name: 'Últimas ações' })).toContainText(
    new RegExp(`${who} (passou|desistiu)`),
    { timeout: 20_000 },
  )
  await playHand([host, back])

  // The scoreboard sums to zero.
  const nets = await scoreboardNets(host)
  expect(nets).toHaveLength(2)
  expect(nets.reduce((a, b) => a + b, 0)).toBe(0)

  // The host closes the table and everybody sees the final scoreboard.
  await host.getByRole('button', { name: 'Fechar mesa' }).click()
  await host.getByRole('dialog').getByRole('button', { name: 'Fechar mesa' }).click()
  await expect(host.getByRole('heading', { name: 'Mesa fechada' })).toBeVisible()
  await expect(back.getByRole('heading', { name: 'Mesa fechada' })).toBeVisible()
  await expect(back.getByRole('table', { name: 'Placar final' })).toBeVisible()

  // The invite stops working.
  await back.goto(invite)
  await expect(
    back.getByRole('heading', { name: 'Convite inválido ou mesa fechada' }),
  ).toBeVisible()
})
