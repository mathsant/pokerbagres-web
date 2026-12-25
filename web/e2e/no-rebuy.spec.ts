import { expect, test, type Page } from '@playwright/test'
import { confirmCreateTable, openCreateTable } from './home'

async function sit(page: Page, nickname: string) {
  await expect(page.getByText(/Mesa sem reentrada/)).toBeVisible()
  await page.getByLabel('Como quer aparecer na mesa?').fill(nickname)
  await page.getByRole('button', { name: 'Sentar na mesa' }).click()
  await expect(page.getByRole('group', { name: `${nickname}, você` })).toBeVisible()
}

const ALL_IN = ['All-in', /^All-in \d/, /^Pagar /]
const PASSIVE = ['Passar', /^Pagar /]

/** Plays with the first of the buttons there is, hand after hand, until `done`. */
async function playUntil(
  pages: Page[],
  buttons: (string | RegExp)[],
  done: () => Promise<boolean>,
) {
  await expect(async () => {
    for (const p of pages) {
      for (const label of buttons) {
        const button = p.getByRole('button', { name: label, exact: typeof label === 'string' })
        if (await button.isVisible()) await button.click({ timeout: 1000 }).catch(() => undefined)
      }
    }
    expect(await done()).toBe(true)
  }).toPass({ timeout: 90_000, intervals: [200] })
}

test('a match without rebuy goes from the start to the champion', async ({
  page: host,
  browser,
}) => {
  await host.goto('/')
  await openCreateTable(host)
  await host.getByLabel('Nome da mesa').fill('Copa dos bagres')
  await host
    .getByRole('group', { name: 'Sem reentrada' })
    .getByRole('button', { name: 'Sim' })
    .click()
  await confirmCreateTable(host)
  const invite = await host.getByLabel('Link da mesa').inputValue()
  await host.getByRole('link', { name: 'Ir para a mesa' }).click()
  await sit(host, 'Ana')
  await expect(host.getByRole('button', { name: 'Começar' })).toHaveCount(0)

  const pages: Page[] = [host]
  // Caio is on a phone.
  for (const [nickname, viewport] of [
    ['Beto', { width: 1280, height: 720 }],
    ['Caio', { width: 390, height: 844 }],
  ] as const) {
    const context = await browser.newContext({ viewport })
    const page = await context.newPage()
    await page.goto(invite)
    await sit(page, nickname)
    pages.push(page)
  }
  const [, beto, caio] = pages as [Page, Page, Page]
  await expect(beto.getByText('Esperando quem cuida da mesa começar a partida')).toBeVisible()
  await host.getByRole('button', { name: 'Começar' }).click()
  await expect(beto.getByRole('region', { name: 'Partida' })).toContainText('3 de 3 no jogo')
  await expect(caio.getByRole('button', { name: 'Convidar' })).toHaveCount(0)

  // Whoever was not there stays out.
  const late = await (await browser.newContext()).newPage()
  await late.goto(invite)
  await expect(late.getByRole('heading', { name: 'Esta partida já começou' })).toBeVisible()

  // Caio leaves for good, and watches. No one else may run out of chips in the
  // same hand, or the third place would not be Caio's.
  await caio.getByRole('button', { name: 'Menu' }).click()
  await caio.getByRole('button', { name: 'Sair da mesa' }).click()
  await caio.getByRole('button', { name: 'Sair da partida' }).click()
  await playUntil([host, beto], PASSIVE, () =>
    caio.getByText('Você terminou em 3º lugar e está assistindo').isVisible(),
  )
  await caio.reload()

  // A heading, or a line over the recap when there were hands enough for one.
  await playUntil([host, beto], ALL_IN, () => host.getByText(/^(Ana|Beto) venceu!$/).isVisible())
  for (const p of pages) {
    const rows = p.getByRole('table', { name: 'Classificação' }).getByRole('row')
    await expect(rows).toHaveCount(4)
    await expect(rows.nth(1)).toContainText('1º')
    await expect(rows.nth(3)).toContainText('Caio')
  }
  for (const p of [beto, caio, late]) await p.context().close()
})
