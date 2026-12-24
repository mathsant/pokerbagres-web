import { expect, test, type Page } from '@playwright/test'

// Accounts stay in the database: each run has its own people.
const stamp = String(Date.now() % 10_000_000)

/** Signs up from the page where it is, and comes back to it. */
async function signUp(page: Page, person: string, nickname: string) {
  await page.getByRole('main').getByRole('link', { name: 'Entrar com Google' }).click()
  await page.getByLabel('Person').fill(`${person}-${stamp}`)
  await page.getByRole('button', { name: 'Sign in' }).click()
  await page.getByLabel('Apelido da conta').fill(nickname)
  await page.getByRole('button', { name: 'Criar conta' }).click()
}

const topBalance = (page: Page) => page.getByRole('link', { name: /^Carteira: / })
const ranking = (page: Page) =>
  page.getByRole('table', { name: 'Ranking da temporada' }).locator('tbody tr')

/** The next minute, as the field of the page wants it, in the browser's time. */
function nextMinute(page: Page) {
  return page.evaluate(() => {
    const d = new Date(Date.now() + 65_000)
    const two = (n: number) => String(n).padStart(2, '0')
    return `${d.getFullYear()}-${two(d.getMonth() + 1)}-${two(d.getDate())}T${two(d.getHours())}:${two(d.getMinutes())}`
  })
}

test('two accounts play a league from the invite to the champion', async ({
  page: ana,
  browser,
}) => {
  test.setTimeout(240_000) // the match waits for the turn of a minute
  ana.setDefaultTimeout(15_000)
  const errors: string[] = []
  ana.on('pageerror', (e) => errors.push(e.message))
  await ana.goto('/league')
  await signUp(ana, 'lg-ana', `Ana${stamp}`)
  await ana.getByLabel('Nome da liga').fill('Liga dos Bagres')
  await ana.getByLabel('Partidas na temporada').fill('1')
  await ana.getByRole('button', { name: 'Criar liga' }).click()
  await expect(ana.getByRole('heading', { level: 1, name: 'Liga dos Bagres' })).toBeVisible()
  await ana.context().grantPermissions(['clipboard-read', 'clipboard-write'])
  await ana.getByRole('button', { name: 'Convidar para a liga' }).click()
  await expect(ana.getByText(/^Link copiado/)).toBeVisible()
  const invite = await ana.evaluate(() => navigator.clipboard.readText())

  // Bia, on a phone, opens the link without an account and comes back to it.
  const context = await browser.newContext({
    viewport: { width: 390, height: 844 },
    isMobile: true,
    hasTouch: true,
  })
  const bia = await context.newPage()
  bia.setDefaultTimeout(15_000)
  bia.on('pageerror', (e) => errors.push(e.message))
  await bia.goto(invite)
  await expect(bia.getByRole('heading', { level: 1, name: 'Liga dos Bagres' })).toBeVisible()
  await signUp(bia, 'lg-bia', `Bia${stamp}`)
  await bia.getByRole('button', { name: 'Entrar na liga' }).click()
  await expect(ranking(bia)).toHaveCount(2)
  const league = bia.url()

  await ana.getByLabel('Dia e hora da partida').fill(await nextMinute(ana))
  await ana.getByRole('button', { name: 'Marcar partida' }).click()
  await ana.getByRole('button', { name: 'Vou jogar' }).click()
  await expect(ana.getByRole('button', { name: 'Presença confirmada' })).toBeVisible()
  await bia.getByRole('button', { name: 'Vou jogar' }).click()
  await expect(bia.getByText(/^2 de 6 confirmados/)).toBeVisible()

  // When the time comes the table opens by itself, wherever they are.
  await topBalance(ana).click()
  for (const p of [ana, bia]) {
    await expect(p).toHaveURL(/\/m\/[0-9A-Z]{8}$/, { timeout: 90_000 })
    await expect(p.getByRole('region', { name: 'Torneio' })).toContainText('Vale pontos na liga')
  }
  const table = ana.url()

  // All-in hand after hand, until one has every chip.
  await expect(async () => {
    for (const p of [ana, bia]) {
      for (const label of ['All-in', /^All-in \d/, /^Pagar /]) {
        const b = p.getByRole('button', { name: label, exact: true })
        if (await b.isVisible()) await b.click({ timeout: 500 }).catch(() => undefined)
      }
    }
    await expect(ana).toHaveURL(/\/league\/result\//, { timeout: 100 })
    await expect(bia).toHaveURL(/\/league\/result\//, { timeout: 100 })
  }).toPass({ timeout: 90_000, intervals: [100] })

  await expect(ana.getByRole('heading', { level: 1 })).toHaveText(/^Você (venceu!|ficou em 2º)$/)
  const won = (await ana.getByRole('heading', { level: 1 }).textContent()) === 'Você venceu!'
  const [winner, loser] = won ? [ana, bia] : [bia, ana]
  await expect(winner.getByText('4 pontos no ranking.')).toBeVisible()
  await expect(loser.getByText('0 pontos no ranking.')).toBeVisible()

  // The old link of the table leads to the result.
  await loser.goto(table)
  await expect(loser.getByRole('heading', { name: 'Você ficou em 2º' })).toBeVisible()

  await winner.getByRole('link', { name: 'Ver o ranking' }).click()
  await expect(winner.getByText('Temporada encerrada')).toBeVisible()
  await expect(winner.getByText(`Campeão: ${won ? 'Ana' : 'Bia'}${stamp}`)).toBeVisible()
  await expect(ranking(winner).first()).toHaveText('1Você11º4')

  // The league is only for its members, and no wallet changed.
  const stranger = await (await browser.newContext()).newPage()
  await stranger.goto(league)
  await expect(stranger.getByRole('heading', { name: 'Não deu para abrir a liga' })).toBeVisible()
  for (const p of [ana, bia]) await expect(topBalance(p)).toHaveText('15.000')
  expect(errors).toEqual([])
})
