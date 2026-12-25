import { expect, test, type Page, type WebSocketRoute } from '@playwright/test'
import type { TableStateMessage } from '../src/generated/messages'
import { confirmCreateTable, openCreateTable } from './home'

interface Box {
  left: number
  top: number
  right: number
  bottom: number
}

/** The seat across the table from the player. */
const across = (mySeat: number) => (mySeat + 3) % 6

/**
 * Sits at a table full of bots and takes over what the server says, so that
 * the test chooses the bets: they are only drawn, the hand goes on behind.
 */
async function table(page: Page) {
  let socket: WebSocketRoute | undefined
  let last: TableStateMessage | undefined
  let mine = false
  await page.routeWebSocket(/\/ws\/tables\//, (ws) => {
    socket = ws
    const server = ws.connectToServer()
    server.onMessage((data) => {
      const message = JSON.parse(String(data)) as { type: string }
      if (message.type !== 'table_state') {
        ws.send(data)
        return
      }
      const state = message as TableStateMessage
      const { hand } = state
      if (mine) return
      last = state
      if (
        hand &&
        !hand.result &&
        state.you.holeCards &&
        state.seats[across(state.you.seat)]?.inHand
      )
        mine = true
      ws.send(data)
    })
  })
  await page.goto('/')
  await openCreateTable(page)
  await page.getByLabel('Nome da mesa').fill('Mesa do pote')
  const more = page.getByRole('button', { name: 'Mais um bot' })
  for (let i = 0; i < 5; i++) await more.click()
  await confirmCreateTable(page)
  await page.getByRole('link', { name: 'Ir para a mesa' }).click()
  await page.getByLabel('Como quer aparecer na mesa?').fill('Ana')
  await page.getByRole('button', { name: 'Sentar na mesa' }).click()
  await expect.poll(() => mine, { timeout: 30_000 }).toBe(true)

  let seq = last?.stateSeq ?? 0
  return (bet: number, collected: number, sides: number[] = []) => {
    if (!last?.hand || !socket) throw new Error('no hand yet')
    const me = last.you.seat
    // Two actions at once: the table goes straight to the end, without moving.
    seq += 10
    const top = across(me)
    const act = { seat: top, street: 'flop', type: 'bet', amount: bet }
    const state: TableStateMessage = {
      ...last,
      stateSeq: seq,
      clock: null,
      table: { ...last.table, dealerSeat: top },
      seats: last.seats.map((s) => s && { ...s, inHand: true, streetBet: bet, lastAction: 'bet' }),
      hand: {
        ...last.hand,
        street: 'flop',
        board: ['Kd', '7c', '2s'],
        history: [...last.hand.history, act, act, act].slice(0, 200),
        potTotal: collected + bet * 6,
        pots: sides.map((amount) => ({ amount, eligible: [me, top] })),
      },
    }
    socket.send(JSON.stringify(state))
  }
}

/** Where everything is, in px of the screen. */
const places = (page: Page) =>
  page.evaluate(() => {
    const box = (el: Element): Box => {
      const { left, top, right, bottom } = el.getBoundingClientRect()
      return { left, top, right, bottom }
    }
    const all = (selector: string) => [...document.querySelectorAll(selector)].map(box)
    const vessel = document.querySelector('[data-pot]')
    const list = document.querySelector('[aria-label="Potes"]')
    if (!vessel) throw new Error('no pot')
    const bets = all('[data-motion^="bet-"]')
    // The highest one on the screen is the one across the table.
    const highest = Math.min(...bets.map((b) => b.bottom))
    const isTop = (b: Box) => b.bottom === highest
    return {
      vessel: box(vessel),
      total: box(vessel.nextElementSibling ?? vessel),
      list: list && box(list),
      topBet: bets.find(isTop),
      topPlate: all('[data-position="3"]')[0],
      otherBets: bets.filter((b) => !isTop(b)),
      plates: all('[data-position]'),
      cards: all('[data-motion^="hand-"] > div'),
      board: all('[data-motion^="board-"]'),
      dealer: all('[aria-label="Dealer"]')[0],
    }
  })

/** Empty space between two boxes; negative when one is over the other. */
function gap(a: Box | undefined, b: Box | undefined): number {
  if (!a || !b) throw new Error('missing box')
  const x = Math.max(a.left, b.left) - Math.min(a.right, b.right)
  const y = Math.max(a.top, b.top) - Math.min(a.bottom, b.bottom)
  return x > 0 && y > 0 ? Math.hypot(x, y) : Math.max(x, y)
}

for (const { width, height, space } of [
  { width: 390, height: 844, space: 8 },
  { width: 1440, height: 910, space: 16 },
]) {
  test(`the pot is apart from the bet across the table at ${width} px`, async ({ browser }) => {
    const phone = width === 390
    const context = await browser.newContext({
      viewport: { width, height },
      isMobile: phone,
      hasTouch: phone,
    })
    const page = await context.newPage()
    const show = await table(page)

    for (const [bet, collected, sides] of [
      [50, 0, []],
      [150, 225, []],
      [4_999, 9_999, []],
      [19_999, 99_999, []],
      [4_999, 30_000, [18_000, 12_000]],
    ] as const) {
      show(bet, collected, [...sides])
      const total = (collected + bet * 6).toLocaleString('pt-BR')
      await expect(page.locator('[data-pot] + div')).toHaveText(`Pote${total}`)
      const at = await places(page)
      const what = `bet ${bet}, collected ${collected}`

      const pot = [at.vessel, at.total, ...(at.list ? [at.list] : [])]
      for (const part of pot) {
        expect.soft(gap(at.topBet, part), `${what}: space`).toBeGreaterThanOrEqual(space)
      }
      const toPot = Math.min(...pot.map((part) => gap(at.topBet, part)))
      expect.soft(gap(at.topBet, at.topPlate), `${what}: whose bet`).toBeLessThan(toPot)
      expect.soft(gap(at.topBet, at.dealer), `${what}: dealer`).toBeGreaterThan(0)
      for (const part of pot) {
        for (const other of [...at.otherBets, ...at.plates, ...at.cards, ...at.board, at.dealer]) {
          expect.soft(gap(part, other), `${what}: over something`).toBeGreaterThan(0)
        }
      }
    }
    await context.close()
  })
}
