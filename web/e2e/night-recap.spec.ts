import { readFile } from 'node:fs/promises'
import { expect, test, type Page } from '@playwright/test'
import { confirmCreateTable, openCreateTable } from './home'

/** Checks, calls and buys in again until the table closes. */
async function play(page: Page, until: () => boolean) {
  while (!until()) {
    for (const name of ['Passar', /^Pagar /, /^Pegar mais/, 'Voltar ao jogo'] as const) {
      const b = page.getByRole('button', { name, exact: typeof name === 'string' })
      if (await b.isVisible().catch(() => false)) {
        await b.click({ timeout: 1000 }).catch(() => undefined)
        break
      }
    }
    await page.waitForTimeout(100)
  }
}

async function sit(page: Page, nickname: string) {
  await page.getByLabel('Como quer aparecer na mesa?').fill(nickname)
  await page.getByRole('button', { name: 'Sentar na mesa' }).click()
  await expect(page.getByRole('group', { name: `${nickname}, você` })).toBeVisible()
}

const show = (page: Page) => page.getByRole('dialog', { name: 'Show da resenha' })

// The order of the show (spec 018, RF-005).
const ORDER = [
  'Caixa eletrônico',
  'Rei do all-in',
  'Maior pote',
  'Pior azar',
  'Tubarão',
  'Bagre da noite',
]

/** Goes through the whole show by taps and returns the awards it had. */
async function watch(page: Page): Promise<string[]> {
  const seen: string[] = []
  const title = show(page).getByRole('heading', { level: 2 })
  await expect(title).toBeVisible()
  const total = Number(
    /de (\d)$/.exec(
      (await show(page)
        .getByRole('img', { name: /^Prêmio 1 de/ })
        .getAttribute('aria-label')) ?? '',
    )?.[1],
  )
  for (let i = 1; i <= total; i++) {
    await expect(show(page).getByRole('img', { name: `Prêmio ${i} de ${total}` })).toBeVisible()
    seen.push(await title.innerText())
    // The clock of the scene may reveal the winner before the tap does.
    const reveal = show(page).getByRole('button', { name: 'Revelar quem ganhou' })
    await reveal.click({ timeout: 2000 }).catch(() => undefined)
    await show(page)
      .getByRole('button', { name: i === total ? 'Ir para a resenha' : 'Próximo prêmio' })
      .click()
  }
  await expect(show(page)).toHaveCount(0)
  return seen
}

const awards = (page: Page) => page.getByRole('list', { name: 'Prêmios da noite' })

test('the night ends with its recap, an image to share, and the same recap by the link', async ({
  page: host,
  browser,
}) => {
  // No share menu: the image is saved, which a test can see.
  await host.addInitScript(() => {
    Object.defineProperty(Navigator.prototype, 'canShare', { value: undefined })
  })
  let handSeq = 0
  host.on('websocket', (ws) => {
    ws.on('framereceived', ({ payload }) => {
      const msg = JSON.parse(payload.toString()) as { table?: { handSeq: number } }
      handSeq = msg.table?.handSeq ?? handSeq
    })
  })
  await host.goto('/')
  await openCreateTable(host)
  await host.getByLabel('Nome da mesa').fill('Mesa de terça')
  await confirmCreateTable(host)
  const invite = await host.getByLabel('Link da mesa').inputValue()
  await host.getByRole('link', { name: 'Ir para a mesa' }).click()
  await sit(host, 'Matheus')
  const bia = await browser.newPage()
  await bia.goto(invite)
  await sit(bia, 'Bia')

  // The config of the tests asks for 4 hands that ended; the 5th is annulled.
  let over = false
  const playing = [play(host, () => over), play(bia, () => over)]
  await expect.poll(() => handSeq, { timeout: 90_000 }).toBe(5)
  over = true
  await Promise.all(playing)
  await host.getByRole('button', { name: 'Fechar mesa' }).click()
  await host.getByRole('dialog').getByRole('button', { name: 'Fechar mesa' }).click()

  // The show comes first, on both. Bia skips it.
  await expect(show(bia)).toBeVisible()
  await show(bia).getByRole('button', { name: 'Pular' }).click()
  await expect(show(bia)).toHaveCount(0)
  const inShow = await watch(host)
  const onPage = await awards(host).getByRole('heading', { level: 2 }).allInnerTexts()
  expect(inShow).toEqual(ORDER.filter((a) => onPage.includes(a)))
  expect(inShow).toHaveLength(onPage.length)

  for (const page of [host, bia]) {
    await expect(page.getByRole('heading', { level: 1, name: 'Resenha da noite' })).toBeVisible()
    await expect(page.getByText(/^Mesa de terça · .* · 4 mãos$/)).toBeVisible()
    await expect(awards(page).getByRole('heading', { name: 'Maior pote' })).toBeVisible()
    await expect(page.getByRole('table', { name: 'Placar final' })).toBeVisible()
  }

  const saved = host.waitForEvent('download')
  await host.getByRole('button', { name: 'Compartilhar imagem' }).click()
  const file = await saved
  expect(file.suggestedFilename()).toBe('resenha-da-noite.png')
  const png = await readFile(await file.path())
  expect(png.subarray(1, 4).toString()).toBe('PNG')
  expect(png.readUInt32BE(16)).toBe(1080)
  await expect(host.getByRole('status').filter({ hasText: 'Imagem baixada.' })).toBeVisible()

  // The link goes straight to the page now, and the button plays it again.
  await host.goto(invite)
  await expect(awards(host)).toBeVisible()
  await expect(show(host)).toHaveCount(0)
  await host.getByRole('button', { name: 'Rever o show' }).click()
  expect(await watch(host)).toEqual(inShow)

  // Someone who was not there opens the link, and it is the first time there.
  const context = await browser.newContext()
  const visitor = await context.newPage()
  await visitor.goto(invite)
  await expect(show(visitor)).toBeVisible()
  await visitor.keyboard.press('Escape')
  await expect(show(visitor)).toHaveCount(0)
  await expect(visitor.getByRole('heading', { level: 1, name: 'Resenha da noite' })).toBeVisible()
  expect(await awards(visitor).innerText()).toBe(await awards(host).innerText())
  await context.close()

  // Whoever asked for less motion decides whether to watch.
  const calm = await browser.newContext({ reducedMotion: 'reduce' })
  const quiet = await calm.newPage()
  await quiet.goto(invite)
  await expect(quiet.getByRole('button', { name: 'Ver o show' })).toBeVisible()
  await expect(show(quiet)).toHaveCount(0)
  await calm.close()
  await bia.close()
})
