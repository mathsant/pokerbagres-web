import { expect, test, type Page } from '@playwright/test'

// Accounts stay in the database: each run has its own people.
const stamp = String(Date.now() % 10_000_000)

async function signUp(page: Page, person: string, nickname: string) {
  await page.goto('/sit-and-go')
  await page.getByRole('main').getByRole('link', { name: 'Entrar com Google' }).click()
  await page.getByLabel('Person').fill(`${person}-${stamp}`)
  await page.getByRole('button', { name: 'Sign in' }).click()
  await page.getByLabel('Apelido da conta').fill(nickname)
  await page.getByRole('button', { name: 'Criar conta' }).click()
  await expect(page.getByRole('heading', { level: 1, name: 'Sit & Go' })).toBeVisible()
}

const topBalance = (page: Page) => page.getByRole('link', { name: /^Carteira: / })
const join = (page: Page) =>
  page.getByRole('button', { name: 'Entrar na partida de 1.000 com 2 lugares' })
const leaveQueue = (page: Page) =>
  page.getByRole('button', { name: 'Sair da fila de 1.000 com 2 lugares' })

/** What the statement says, newest first: description and amount. */
async function entries(page: Page): Promise<string[][]> {
  await page.goto('/wallet')
  const rows = page.getByRole('table', { name: 'Movimentos da carteira' }).locator('tbody tr')
  await expect(rows.first()).toBeVisible()
  return rows.evaluateAll((trs) =>
    trs.map((tr) => [tr.children[0]?.textContent ?? '', tr.children[2]?.textContent ?? '']),
  )
}

test('two accounts play a Sit & Go from the queue to the prize', async ({ page: ana, browser }) => {
  const errors: string[] = []
  ana.on('pageerror', (e) => errors.push(e.message))
  await signUp(ana, 'sng-ana', `Ana${stamp}`)

  // Leaving the queue gives the whole buy-in back.
  await join(ana).click()
  await expect(topBalance(ana)).toHaveText('14.000')
  await leaveQueue(ana).click()
  await expect(topBalance(ana)).toHaveText('15.000')

  // In the queue, Ana goes around the site.
  await join(ana).click()
  await expect(leaveQueue(ana)).toBeVisible()
  await ana.getByRole('link', { name: /^Carteira: / }).click()
  await expect(ana.getByRole('heading', { name: 'Na fila do Sit & Go' })).toBeVisible()

  // Bia, on a phone, takes the last seat: the table opens for both.
  const context = await browser.newContext({
    viewport: { width: 390, height: 844 },
    isMobile: true,
    hasTouch: true,
  })
  const bia = await context.newPage()
  bia.on('pageerror', (e) => errors.push(e.message))
  await signUp(bia, 'sng-bia', `Bia${stamp}`)
  await join(bia).click()
  for (const p of [ana, bia]) {
    await expect(p).toHaveURL(/\/m\/[0-9A-Z]{8}$/)
    await expect(p.getByText(/^A partida começa em \d s$/)).toBeVisible()
    await expect(p.getByRole('region', { name: 'Torneio' })).toContainText('2 de 2 no jogo')
  }
  const table = ana.url()

  // A person from outside cannot sit.
  const stranger = await (await browser.newContext()).newPage()
  await stranger.goto(table)
  await expect(stranger.getByRole('heading', { name: 'Esta partida já começou' })).toBeVisible()

  // Coming back to the page is coming back to the seat.
  await ana.reload()
  await expect(ana.getByRole('group', { name: `Ana${stamp}, você` })).toBeVisible()

  // All-in hand after hand, until one has every chip.
  await expect(async () => {
    for (const p of [ana, bia]) {
      for (const label of ['All-in', /^All-in \d/, /^Pagar /]) {
        const b = p.getByRole('button', { name: label, exact: true })
        if (await b.isVisible()) await b.click({ timeout: 500 }).catch(() => undefined)
      }
    }
    await expect(ana).toHaveURL(/\/sit-and-go\//, { timeout: 100 })
    await expect(bia).toHaveURL(/\/sit-and-go\//, { timeout: 100 })
  }).toPass({ timeout: 90_000, intervals: [100] })

  await expect(ana.getByRole('heading', { level: 1 })).toHaveText(/^Você (venceu!|ficou em 2º)$/)
  const won = (await ana.getByRole('heading', { level: 1 }).textContent()) === 'Você venceu!'
  const [winner, loser] = won ? [ana, bia] : [bia, ana]
  await expect(winner.getByRole('heading', { name: 'Você venceu!' })).toBeVisible()
  await expect(winner.getByText('Prêmio de 2.000 fichas, já na carteira.')).toBeVisible()
  await expect(loser.getByRole('heading', { name: 'Você ficou em 2º' })).toBeVisible()
  // Whoever won took the last pot, at least.
  const result = winner.getByRole('table', { name: 'Classificação' })
  await expect(result.getByRole('columnheader', { name: 'Mãos ganhas' })).toBeVisible()
  await expect(result.getByRole('row', { name: /^1º Você [1-9]/ })).toBeVisible()
  await expect(topBalance(winner)).toHaveText('16.000')
  await expect(topBalance(loser)).toHaveText('14.000')

  // The old link leads to the result, and nobody else opens it.
  await loser.goto(table)
  await expect(loser.getByRole('heading', { name: 'Você ficou em 2º' })).toBeVisible()

  const queue = [
    ['Entrada no Sit & Go', '−1.000'],
    ['Boas-vindas', '+15.000'],
  ]
  expect((await entries(winner)).slice(0, 2)).toEqual([
    ['Prêmio do Sit & Go', '+2.000'],
    ['Entrada no Sit & Go', '−1.000'],
  ])
  expect(await entries(bia)).toEqual(won ? queue : [['Prêmio do Sit & Go', '+2.000'], ...queue])
  await winner.getByRole('link', { name: 'Prêmio do Sit & Go' }).click()
  await expect(winner.getByRole('heading', { name: 'Você venceu!' })).toBeVisible()

  expect(errors).toEqual([])
})
