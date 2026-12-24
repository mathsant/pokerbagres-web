import { expect, test, type Page } from '@playwright/test'
import { openCreateTable } from './home'

const RESULT = / leva |venceu /
// Accounts stay in the database: each run has its own people.
const stamp = String(Date.now() % 10_000_000)

/** From the page of the fake Google to the end of the sign-in. */
async function google(page: Page, person: string) {
  await page.getByLabel('Person').fill(`${person}-${stamp}`)
  await page.getByRole('button', { name: 'Sign in' }).click()
}

async function signUp(page: Page, person: string, nickname: string) {
  await google(page, person)
  await expect(page.getByRole('heading', { name: 'Escolha seu apelido' })).toBeVisible()
  await page.getByLabel('Apelido da conta').fill(nickname)
  await page.getByRole('button', { name: 'Criar conta' }).click()
}

const topBalance = (page: Page) => page.getByRole('link', { name: /^Carteira: / })

async function balance(page: Page): Promise<number> {
  const text = (await topBalance(page).textContent()) ?? ''
  return Number(text.replaceAll('.', ''))
}

async function sit(page: Page, amount: string, nickname: string) {
  await page.getByLabel('Quanto levar para a mesa').fill(amount)
  await page.getByRole('button', { name: 'Sentar na mesa' }).click()
  await expect(page.getByRole('group', { name: `${nickname}, você` })).toBeVisible({
    timeout: 30_000,
  })
}

/** What the statement says, newest first: description and amount. */
async function entries(page: Page): Promise<string[][]> {
  const rows = page.getByRole('table', { name: 'Movimentos da carteira' }).locator('tbody tr')
  await expect(rows.first()).toBeVisible()
  return rows.evaluateAll((trs) =>
    trs.map((tr) => [tr.children[0]?.textContent ?? '', tr.children[2]?.textContent ?? '']),
  )
}

test('two accounts play with the chips of the wallet', async ({ page: ana, browser }) => {
  const errors: string[] = []
  ana.on('pageerror', (e) => errors.push(e.message))
  const anaName = `Ana${stamp}`
  const biaName = `Bia${stamp}`
  const table = `Contas ${stamp}`

  // Ana (computer) signs up from the home page and gets the welcome chips.
  await ana.goto('/')
  await ana.getByRole('link', { name: 'Entrar', exact: true }).click()
  await ana.getByRole('link', { name: 'Entrar com Google' }).click()
  await signUp(ana, 'ana', anaName)
  await expect(topBalance(ana)).toHaveText('15.000')

  // She creates a table only for accounts, by the link.
  await openCreateTable(ana)
  await ana.getByLabel('Nome da mesa').fill(table)
  await ana.getByRole('button', { name: 'Só contas' }).click()
  await expect(ana.getByText('Bots para completar')).toHaveCount(0)
  await ana.getByRole('button', { name: '50/100' }).click()
  await ana.getByRole('button', { name: 'Criar mesa' }).click()
  await ana.getByRole('link', { name: 'Ir para a mesa' }).click()
  await expect(ana.getByRole('button', { name: 'Sentar na mesa' })).toBeVisible()
  const invite = ana.url()
  await sit(ana, '5000', anaName)

  // Bia (phone) opens the invite as a guest: only Google, and the server
  // refuses to sit her.
  const context = await browser.newContext({
    viewport: { width: 390, height: 844 },
    isMobile: true,
    hasTouch: true,
  })
  const bia = await context.newPage()
  bia.on('pageerror', (e) => errors.push(e.message))
  await bia.goto(invite)
  await expect(bia.getByText(/Esta mesa é só para contas/)).toBeVisible()
  await expect(bia.getByRole('textbox')).toHaveCount(0)
  const code = invite.split('/').at(-1) ?? ''
  const refused = await bia.request.post(`/api/tables/${code}/seat`, { data: { amount: 5000 } })
  expect(refused.status()).toBe(401)

  // She cancels, comes back to the invite, and then signs up, with a nickname
  // of her own: the one of Ana is taken.
  const enter = bia.getByRole('main').getByRole('link', { name: 'Entrar com Google' })
  await enter.click()
  await bia.getByRole('button', { name: 'Cancel' }).click()
  await expect(bia.getByText('Você cancelou a entrada com o Google')).toBeVisible()
  await enter.click()
  await signUp(bia, 'bia', anaName.toLowerCase())
  await expect(bia.getByRole('alert')).toHaveText('Esse apelido já é de outra conta.')
  await bia.getByLabel('Apelido da conta').fill(biaName)
  await bia.getByRole('button', { name: 'Criar conta' }).click()
  await sit(bia, '10000', biaName)

  // They play a hand to its end.
  await expect(async () => {
    for (const p of [ana, bia]) {
      for (const label of ['Passar', /^Pagar /] as const) {
        const b = p.getByRole('button', { name: label, exact: true })
        if (await b.isVisible()) await b.click({ timeout: 500 }).catch(() => undefined)
      }
    }
    await expect(bia.getByText(RESULT)).toBeVisible({ timeout: 100 })
  }).toPass({ timeout: 40_000, intervals: [50] })

  // Ana signs out and has no way in; signing in again gives the seat back.
  await ana.goto('/wallet')
  await expect(ana.getByRole('heading', { name: 'Fichas em jogo' })).toBeVisible()
  await expect(topBalance(ana)).toHaveText('10.000')
  await ana.getByRole('button', { name: 'Sair da conta' }).click()
  await expect(ana.getByRole('heading', { name: 'Entre para ver suas fichas' })).toBeVisible()
  await ana.goto(invite)
  await ana.getByRole('main').getByRole('link', { name: 'Entrar com Google' }).click()
  await google(ana, 'ana')
  await expect(ana.getByRole('group', { name: `${anaName}, você` })).toBeVisible()

  // Both leave: every chip is back in a wallet.
  await ana.getByRole('button', { name: 'Sair da mesa' }).click()
  await expect(ana.getByRole('button', { name: 'Sentar na mesa' })).toBeVisible({ timeout: 30_000 })
  await bia.getByRole('button', { name: 'Menu' }).click()
  await bia.getByRole('button', { name: 'Sair da mesa' }).click()
  await expect(topBalance(bia)).toBeVisible({ timeout: 30_000 })
  for (const p of [ana, bia]) await p.goto('/wallet')
  await expect(topBalance(ana)).toBeVisible()
  await expect(topBalance(bia)).toBeVisible()
  const [a, b] = [await balance(ana), await balance(bia)]
  expect(a + b).toBe(30_000)
  for (const [p, buyIn, total] of [
    [ana, 5000, a],
    [bia, 10_000, b],
  ] as const) {
    const back = total - 15_000 + buyIn
    expect(await entries(p)).toEqual([
      [`Saída da ${table}`, `+${back.toLocaleString('pt-BR')}`],
      [`Entrada na ${table}`, `−${buyIn.toLocaleString('pt-BR')}`],
      ['Boas-vindas', '+15.000'],
    ])
  }

  // The refill, asked at the same time in two tabs, comes once (REFILL_INTERVAL
  // is 20 s).
  const other = await ana.context().newPage()
  await other.goto('/wallet')
  const tabs = [ana, other]
  for (const p of tabs) {
    await expect(p.getByRole('button', { name: 'Coletar 15.000' })).toBeVisible({ timeout: 30_000 })
  }
  await Promise.all(tabs.map((p) => p.getByRole('button', { name: 'Coletar 15.000' }).click()))
  for (const p of tabs) {
    await expect(topBalance(p)).toHaveText((a + 15_000).toLocaleString('pt-BR'))
    await expect(p.getByRole('heading', { name: /^Próxima recarga em/ })).toBeVisible()
    await expect(p.getByText('Recarga', { exact: true })).toHaveCount(1)
  }

  expect(errors).toEqual([])
  await context.close()
})
