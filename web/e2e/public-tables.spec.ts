import { expect, test, type Page } from '@playwright/test'
import { openCreateTable } from './home'

const RESULT = / leva |venceu /

/** The row of a table in "Mesas abertas". */
function row(page: Page, name: string) {
  return page.getByRole('listitem').filter({ hasText: name })
}

async function sit(page: Page, nickname: string) {
  await page.getByLabel('Como quer aparecer na mesa?').fill(nickname)
  await page.getByRole('button', { name: /^Sentar na/ }).click()
  await expect(page.getByRole('group', { name: `${nickname}, você` })).toBeVisible({
    timeout: 30_000,
  })
}

test('a stranger finds an open table, plays, inherits the bots and loses the seat', async ({
  page: ana,
  browser,
}) => {
  const errors: string[] = []
  ana.on('pageerror', (e) => errors.push(e.message))
  const name = `Aberta ${Date.now() % 1_000_000}`

  // Ana (computer) opens a table to anyone, with a bot.
  await ana.goto('/')
  await expect(ana.getByRole('heading', { name: 'Mesas abertas' })).toBeVisible()
  await openCreateTable(ana)
  await ana.getByLabel('Nome da mesa').fill(name)
  await expect(ana.getByRole('button', { name: 'Só com o link' })).toHaveAttribute(
    'aria-pressed',
    'true',
  )
  await ana.getByRole('button', { name: 'Qualquer pessoa' }).click()
  await ana.getByRole('slider', { name: 'Lugares' }).fill('3')
  await ana.getByRole('button', { name: 'Mais um bot' }).click()
  await ana.getByRole('button', { name: 'Criar mesa' }).click()
  await ana.getByRole('link', { name: 'Ir para a mesa' }).click()

  // Bia (phone) has no invite. The table shows only once Ana sits.
  const context = await browser.newContext({
    viewport: { width: 390, height: 844 },
    isMobile: true,
    hasTouch: true,
  })
  const bia = await context.newPage()
  bia.on('pageerror', (e) => errors.push(e.message))
  await bia.goto('/')
  await expect(bia.getByRole('heading', { name: 'Mesas abertas' })).toBeVisible()
  await expect(bia.getByText('Carregando as mesas…')).toHaveCount(0)
  await expect(row(bia, name)).toHaveCount(0)
  await sit(ana, 'Ana')
  await expect(row(bia, name)).toContainText('1 pessoa e 1 bot em 3 lugares', { timeout: 5000 })
  await bia.getByRole('checkbox', { name: 'Só com lugar vago' }).check()
  await row(bia, name)
    .getByRole('link', { name: `Sentar na ${name}` })
    .click()

  // A blocked nickname is refused; another one sits.
  await expect(bia.getByText(/está aberta a qualquer pessoa/)).toBeVisible()
  await expect(bia.getByText(/chamou você|foi chamado/)).toHaveCount(0)
  await bia.getByLabel('Como quer aparecer na mesa?').fill('P.U.T.4')
  await bia.getByRole('button', { name: 'Sentar na mesa' }).click()
  await expect(bia.getByRole('alert')).toHaveText('Escolha outro apelido.')
  await sit(bia, 'Bia')

  // Ana rules the bots only.
  await expect(ana.getByRole('button', { name: /^Bia.*Silenciar reações$/ })).toBeVisible()
  await expect(ana.getByRole('button', { name: 'Fechar mesa' })).toHaveCount(0)
  await expect(ana.getByRole('button', { name: /bot nível.*Mudar ou remover$/ })).toBeVisible()
  await expect(bia.getByRole('button', { name: /Mudar ou remover$/ })).toHaveCount(0)

  // They play a hand to its end, with Bia in it.
  await expect(bia.getByRole('group', { name: 'Suas cartas' })).toBeVisible({ timeout: 30_000 })
  await expect(async () => {
    for (const p of [ana, bia]) {
      for (const label of ['Passar', /^Pagar /] as const) {
        const b = p.getByRole('button', { name: label, exact: true })
        if (await b.isVisible()) await b.click({ timeout: 500 }).catch(() => undefined)
      }
    }
    await expect(bia.getByText(RESULT)).toBeVisible({ timeout: 100 })
  }).toPass({ timeout: 40_000, intervals: [50] })

  // Ana leaves: the bots are now Bia's.
  await ana.getByRole('button', { name: 'Sair da mesa' }).click()
  await expect(ana.getByRole('button', { name: /^Sentar na/ })).toBeVisible({ timeout: 30_000 })
  await expect(bia.getByText('Agora você cuida dos bots desta mesa')).toBeVisible()
  await bia.getByRole('button', { name: 'Entendi' }).click()
  await expect(bia.getByRole('button', { name: /bot nível.*Mudar ou remover$/ })).toBeVisible()

  // Bia closes the table without leaving: it goes off the list at once, and
  // the seat is lost a while later.
  await ana.goto('/')
  await expect(row(ana, name)).toContainText('1 pessoa e 1 bot', { timeout: 5000 })
  const url = bia.url()
  await bia.goto('/')
  await expect(row(ana, name)).toHaveCount(0, { timeout: 5000 })
  await bia.waitForTimeout(7000) // PUBLIC_ABSENCE_LIMIT is 6 s
  await bia.goto(url)
  await expect(bia.getByText(/Você ficou ausente e perdeu o lugar/)).toBeVisible()
  await expect(bia.getByRole('button', { name: 'Sentar na mesa' })).toBeVisible()

  // Nobody is left: the table closes by itself.
  await expect(async () => {
    await bia.reload()
    await expect(
      bia.getByRole('heading', { name: 'Convite inválido ou mesa fechada' }),
    ).toBeVisible({ timeout: 1000 })
  }).toPass({ timeout: 20_000 })

  expect(errors).toEqual([])
  await context.close()
})
