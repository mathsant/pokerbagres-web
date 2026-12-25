import { expect, test, type Page } from '@playwright/test'
import { confirmCreateTable, openCreateTable } from './home'

const RESULT = / leva |venceu /

async function sit(page: Page, nickname: string) {
  await page.getByLabel('Como quer aparecer na mesa?').fill(nickname)
  await page.getByRole('button', { name: 'Sentar na mesa' }).click()
  await expect(page.getByRole('group', { name: `${nickname}, você` })).toBeVisible()
}

async function openHands(page: Page) {
  const menu = page.getByRole('button', { name: 'Menu' })
  if (await menu.isVisible()) await menu.click()
  await page.getByRole('button', { name: 'Últimas mãos' }).click()
}

/** Accessible names of the cards in a group. */
async function cardsIn(page: Page, group: string): Promise<string[]> {
  const cards = page.getByRole('group', { name: group }).getByRole('img', { name: / de / })
  await expect(cards).toHaveCount(2)
  return cards.evaluateAll((els) => els.map((el) => el.getAttribute('aria-label') ?? ''))
}

test('animated hand, reactions, sound and last hands', async ({ page: host, browser }) => {
  const errors: string[] = []
  host.on('pageerror', (e) => errors.push(e.message))
  await host.goto('/')
  await openCreateTable(host)
  await host.getByLabel('Nome da mesa').fill('Mesa viva')
  await confirmCreateTable(host)
  const invite = await host.getByLabel('Link da mesa').inputValue()
  await host.getByRole('link', { name: 'Ir para a mesa' }).click()
  await sit(host, 'Ana')

  // The guest is on a phone that asks for less movement.
  const context = await browser.newContext({
    viewport: { width: 390, height: 844 },
    isMobile: true,
    hasTouch: true,
    reducedMotion: 'reduce',
  })
  const guest = await context.newPage()
  guest.on('pageerror', (e) => errors.push(e.message))
  await guest.goto(invite)
  await sit(guest, 'Beto')

  // Play a hand to the showdown; both screens get to the result.
  const mine = await cardsIn(host, 'Suas cartas')
  const theirs = await cardsIn(guest, 'Suas cartas')
  await expect(async () => {
    for (const p of [host, guest]) {
      for (const name of ['Passar', /^Pagar /] as const) {
        const b = p.getByRole('button', { name, exact: true })
        if (await b.isVisible()) await b.click({ timeout: 500 }).catch(() => undefined)
      }
    }
    await expect(host.getByText(RESULT)).toBeVisible({ timeout: 100 })
  }).toPass({ timeout: 40_000, intervals: [50] })
  await expect(guest.getByText(RESULT)).toBeVisible()
  // The other hand is open, and the same as its owner saw.
  expect((await cardsIn(host, 'Cartas de Beto')).sort()).toEqual([...theirs].sort())

  // "Últimas mãos" has it on both sides, with zero sum.
  await openHands(host)
  const row = host.getByRole('list', { name: 'Mãos terminadas' }).getByRole('listitem').last()
  await expect(row).toContainText('Mão 1')
  for (const c of [...mine, ...theirs]) {
    await expect(row.getByRole('img', { name: c, exact: true })).toBeVisible()
  }
  await host.keyboard.press('Escape')
  await openHands(guest)
  await expect(guest.getByRole('listitem').filter({ hasText: 'Mão 1' })).toBeVisible()
  await guest.keyboard.press('Escape')

  // A reaction crosses the table, and the button waits.
  await guest.getByRole('button', { name: 'Reagir' }).click()
  await guest.getByRole('button', { name: 'Peixe' }).click()
  await expect(guest.getByRole('button', { name: 'Reagir' })).toBeDisabled()
  await expect(host.getByText('Beto reagiu: Peixe')).toBeAttached()
  await expect(host.getByRole('button', { name: /^Beto, / })).toContainText('🐟')
  await expect(guest.getByRole('button', { name: 'Reagir' })).toBeEnabled()

  // Muted: still so after loading the page again, and so is the sound.
  await host.getByRole('button', { name: /^Beto, / }).click()
  await host.getByRole('button', { name: 'Silenciar reações' }).click()
  await host.getByRole('button', { name: /^Som/ }).click()
  await host.getByRole('button', { name: 'Silenciar', exact: true }).click()
  await host.reload()
  await expect(host.getByRole('button', { name: /^Mudo/ })).toBeVisible()
  await guest.getByRole('button', { name: 'Reagir' }).click()
  await guest.getByRole('button', { name: 'Fogo' }).click()
  await expect(guest.getByText('Beto reagiu: Fogo')).toBeAttached()
  await host.getByRole('button', { name: 'Reagir' }).click()
  await host.getByRole('button', { name: 'Palmas' }).click()
  // The own one came after the muted one: nothing of Beto was shown.
  await expect(host.getByText('Ana reagiu: Palmas')).toBeAttached()
  await expect(host.getByText(/Beto reagiu/)).toHaveCount(0)

  expect(errors).toEqual([])
  await context.close()
})
