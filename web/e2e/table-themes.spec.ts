import { expect, test, type Page } from '@playwright/test'
import { openCreateTable } from './home'

const ART = /\/assets\/[\w-]+\.svg$/

/** Every file of the themes that the page asked for, by the name it had in the source. */
function watchArt(page: Page): Set<string> {
  const asked = new Set<string>()
  page.on('request', (r) => {
    const { pathname } = new URL(r.url())
    if (ART.test(pathname)) asked.add(pathname.replace(/^.*\/|-[\w-]{8}\.svg$/g, ''))
  })
  return asked
}

async function sit(page: Page, nickname: string) {
  await page.getByLabel('Como quer aparecer na mesa?').fill(nickname)
  await page.getByRole('button', { name: 'Sentar na mesa' }).click()
  await expect(page.getByRole('group', { name: `${nickname}, você` })).toBeVisible()
}

async function createTable(page: Page): Promise<string> {
  await page.goto('/')
  await openCreateTable(page)
  await page.getByLabel('Nome da mesa').fill('Mesa enfeitada')
  await page.getByRole('button', { name: 'Criar mesa' }).click()
  const invite = await page.getByLabel('Link da mesa').inputValue()
  await page.getByRole('link', { name: 'Ir para a mesa' }).click()
  await sit(page, 'Ana')
  return invite
}

/** Opens the screen, and gives the button that gets the focus back when it closes. */
async function customize(page: Page) {
  const menu = page.getByRole('button', { name: 'Menu' })
  const phone = await menu.isVisible()
  if (phone) await menu.click()
  const opener = page.getByRole('button', { name: 'Personalizar' })
  await opener.click()
  return phone ? menu : opener
}

/** The table of the page, not the one of the preview: its background and table art. */
const look = (page: Page) =>
  page.evaluate(() => ({
    scene: getComputedStyle(document.querySelector('[data-look]') ?? document.body).backgroundImage,
    table: document.querySelector('[data-look] [data-table]')?.getAttribute('data-table') ?? null,
  }))

for (const width of [1440, 390]) {
  test(`choosing a look at ${width} px`, async ({ browser }) => {
    const phone = width === 390
    const context = await browser.newContext({
      viewport: { width, height: phone ? 844 : 900 },
      isMobile: phone,
      hasTouch: phone,
    })
    const ana = await context.newPage()
    const errors: string[] = []
    ana.on('pageerror', (e) => errors.push(e.message))
    const art = watchArt(ana)
    const invite = await createTable(ana)

    // The default needs no art, and the others only come with the screen.
    const plain = await look(ana)
    expect(plain.table).toBeNull()
    expect(plain.scene).not.toContain('url(')
    expect([...art]).toEqual([])

    // Choosing and leaving changes nothing.
    let opener = await customize(ana)
    const screen = ana.getByRole('dialog', { name: 'Personalizar mesa' })
    await expect(screen).toBeVisible()
    if (phone) await screen.getByRole('button', { name: 'Mesa', exact: true }).click()
    else await screen.getByRole('button', { name: 'Verso' }).click()
    await screen.getByRole('button', { name: phone ? 'Sinuca' : 'Cordel' }).click()
    await screen.getByRole('button', { name: 'Fechar' }).click()
    await expect(screen).toBeHidden()
    await expect(opener).toBeFocused()
    expect(await look(ana)).toEqual(plain)

    // A preset, used; the screen stays until it is closed.
    opener = await customize(ana)
    const presets = screen.getByRole('group', { name: 'Combinações prontas' })
    await presets.getByRole('button', { name: 'Boteco' }).click()
    expect(await look(ana)).toEqual(plain)
    await screen.getByRole('button', { name: 'Usar na mesa' }).click()
    await expect(screen.getByRole('button', { name: 'Pronto, já está na mesa' })).toBeVisible()
    await ana.keyboard.press('Escape')
    await expect(opener).toBeFocused()
    const bar = await look(ana)
    expect(bar.table).toBe('tin')
    expect(bar.scene).toContain('corner-bar')

    // Someone else at the same table keeps the default.
    const other = await browser.newContext()
    const beto = await other.newPage()
    const theirs = watchArt(beto)
    await beto.goto(invite)
    await sit(beto, 'Beto')
    await expect(beto.getByRole('group', { name: 'Suas cartas' })).toBeVisible()
    expect((await look(beto)).table).toBeNull()
    expect([...theirs]).toEqual([])

    // It is still there after loading again, and only the art in use comes.
    art.clear()
    await ana.reload()
    await expect(ana.getByRole('group', { name: 'Suas cartas' })).toBeVisible()
    expect(await look(ana)).toEqual(bar)
    await expect(() => {
      expect([...art].sort()).toEqual(['azulejo', 'corner-bar', 'tin'])
    }).toPass()

    // The texts over the art have a color behind them.
    const behind = await ana
      .getByText('Pote', { exact: true })
      .first()
      .evaluate((el) => {
        return getComputedStyle(el.parentElement ?? el).backgroundColor
      })
    expect(behind).not.toBe('rgba(0, 0, 0, 0)')

    expect(errors).toEqual([])
    await context.close()
    await other.close()
  })
}

test('the turn comes while choosing', async ({ page: ana, browser }) => {
  await ana.setViewportSize({ width: 390, height: 664 })
  const invite = await createTable(ana)
  await customize(ana)
  const screen = ana.getByRole('dialog', { name: 'Personalizar mesa' })
  await expect(screen).toBeVisible()

  const other = await browser.newContext()
  const beto = await other.newPage()
  await beto.goto(invite)
  await sit(beto, 'Beto')

  // Both act in every hand, so the turn gets here whoever starts.
  const back = screen.getByRole('button', { name: 'Voltar à mesa' })
  await expect(async () => {
    const check = beto.getByRole('button', { name: /^(Passar|Pagar .*)$/ })
    if (await check.isVisible()) await check.click({ timeout: 500 }).catch(() => undefined)
    await expect(back).toBeInViewport({ ratio: 1, timeout: 100 })
  }).toPass({ timeout: 30_000, intervals: [50] })
  await expect(screen.getByText('Sua vez')).toBeVisible()
  await expect(screen.getByRole('button', { name: 'Usar na mesa' })).toBeInViewport({ ratio: 1 })
  await expect(screen.getByRole('button', { name: 'Fechar' })).toBeInViewport({ ratio: 1 })
  await back.click()
  await expect(screen).toBeHidden()
  await ana.getByRole('button', { name: /^(Passar|Pagar .*)$/ }).click()
  await other.close()
})
