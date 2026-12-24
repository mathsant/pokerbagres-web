import { expect, test, type Page } from '@playwright/test'
import { openCreateTable } from './home'

async function sit(page: Page, nickname: string) {
  await expect(page.getByText(/no fim de cada mão, as cartas de todos abrem/)).toBeVisible()
  await page.getByLabel('Como quer aparecer na mesa?').fill(nickname)
  await page.getByRole('button', { name: 'Sentar na mesa' }).click()
  await expect(page.getByRole('group', { name: `${nickname}, você` })).toBeVisible()
  await expect(page.getByText('Mãos reveladas no fim')).toBeVisible()
}

/** Names of the two open cards of a group. */
async function cardsIn(page: Page, group: RegExp): Promise<string[]> {
  const cards = page.getByRole('group', { name: group }).getByRole('img', { name: / de / })
  await expect(cards).toHaveCount(2)
  return (
    await cards.evaluateAll((els) => els.map((e) => e.getAttribute('aria-label') ?? ''))
  ).sort()
}

test('a table that reveals the hands opens the cards of who folded', async ({
  page: host,
  browser,
}) => {
  await host.goto('/')
  await openCreateTable(host)
  await host.getByLabel('Nome da mesa').fill('Mesa de aprender')
  await host
    .getByRole('group', { name: 'Revelar as mãos no fim' })
    .getByRole('button', { name: 'Sim' })
    .click()
  await host.getByRole('button', { name: 'Criar mesa' }).click()
  const invite = await host.getByLabel('Link da mesa').inputValue()
  await host.getByRole('link', { name: 'Ir para a mesa' }).click()
  await sit(host, 'Ana')

  const context = await browser.newContext({ viewport: { width: 390, height: 844 } })
  const guest = await context.newPage()
  await guest.goto(invite)
  await sit(guest, 'Beto')

  const ana = await cardsIn(host, /^Suas cartas$/)
  const beto = await cardsIn(guest, /^Suas cartas$/)
  // Nothing of the other is open while the hand runs.
  await expect(
    host.getByRole('group', { name: 'Cartas de Beto' }).getByRole('img', { name: 'Carta virada' }),
  ).toHaveCount(2)

  // One of them folds before the flop: no showdown, and all the cards open.
  await expect(async () => {
    for (const p of [host, guest]) {
      const fold = p.getByRole('button', { name: 'Desistir' })
      if (await fold.isVisible()) await fold.click({ timeout: 500 })
    }
    await expect(host.getByText(/leva o pote|O pote é seu/)).toBeVisible({ timeout: 200 })
  }).toPass({ timeout: 15_000, intervals: [100] })
  const [ofBeto, ofAna, mine] = await Promise.all([
    cardsIn(host, /^Cartas de Beto/),
    cardsIn(guest, /^Cartas de Ana/),
    cardsIn(host, /^Suas cartas$/),
  ])
  expect(ofBeto).toEqual(beto)
  expect(ofAna).toEqual(ana)
  expect(mine).toEqual(ana)

  // "Últimas mãos" has them too, on both sides, and says who folded.
  await host.getByRole('button', { name: 'Últimas mãos' }).click()
  await guest.getByRole('button', { name: 'Menu' }).click()
  await guest.getByRole('button', { name: 'Últimas mãos' }).click()
  const texts: string[] = []
  for (const p of [host, guest]) {
    const row = p
      .getByRole('list', { name: 'Mãos terminadas' })
      .getByRole('listitem')
      .filter({ hasText: 'Mão 1' })
    for (const c of [...ana, ...beto]) {
      await expect(row.getByRole('img', { name: c, exact: true })).toBeVisible()
    }
    texts.push(await row.innerText())
  }
  expect(texts.filter((t) => / desistiu/.test(t))).toHaveLength(1)
  await context.close()
})
