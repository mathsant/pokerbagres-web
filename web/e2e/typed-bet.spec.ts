import { expect, test, type Page } from '@playwright/test'
import { openCreateTable } from './home'

async function sit(page: Page, nickname: string) {
  await page.getByLabel('Como quer aparecer na mesa?').fill(nickname)
  await page.getByRole('button', { name: 'Sentar na mesa' }).click()
  await expect(page.getByRole('group', { name: `${nickname}, você` })).toBeVisible()
}

const field = (page: Page) => page.getByRole('textbox', { name: 'Digitar o valor' })

test('the typed amount is the one that is bet, with Enter and with the button', async ({
  page: ana,
  browser,
}) => {
  await ana.goto('/')
  await openCreateTable(ana)
  await ana.getByLabel('Nome da mesa').fill('Mesa do valor')
  await ana.getByRole('button', { name: 'Criar mesa' }).click()
  const invite = await ana.getByLabel('Link da mesa').inputValue()
  await ana.getByRole('link', { name: 'Ir para a mesa' }).click()
  await sit(ana, 'Ana')

  const context = await browser.newContext({ viewport: { width: 390, height: 844 } })
  const beto = await context.newPage()
  await beto.goto(invite)
  await sit(beto, 'Beto')

  // Whoever has the first turn raises to an exact amount.
  let first = ana
  await expect(async () => {
    first = (await field(beto).isVisible()) ? beto : ana
    await expect(field(first)).toBeVisible({ timeout: 100 })
  }).toPass({ timeout: 15_000, intervals: [50] })
  const second = first === ana ? beto : ana
  const nameOf = (page: Page) => (page === ana ? 'Ana' : 'Beto')
  // The log of the table is on the wide screen, Ana's.
  const log = ana.getByRole('list', { name: 'Últimas ações' })

  // Above the stack: Enter does nothing, and the button shows the range.
  await field(first).click()
  await first.keyboard.type('999999')
  await expect(field(first)).toHaveValue('999999')
  await first.keyboard.press('Enter')
  await expect(first.getByRole('button', { name: /^De [\d.]+ a [\d.]+$/ })).toBeDisabled()

  await field(first).fill('337')
  await first.keyboard.press('Enter')
  await expect(log.getByText(`${nameOf(first)} aumentou para 337`)).toBeVisible()

  // The other one raises again, now with the button.
  await field(second).click()
  await second.keyboard.type('1.013')
  await second.getByRole('button', { name: 'Aumentar para 1.013' }).click()
  await expect(log.getByText(`${nameOf(second)} aumentou para 1.013`)).toBeVisible()
  await context.close()
})
