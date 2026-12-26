import { readFile } from 'node:fs/promises'
import { devices, expect, test, type Page } from '@playwright/test'
import { confirmCreateTable, openCreateTable } from './home'

async function sit(page: Page, nickname: string) {
  await page.getByLabel('Como quer aparecer na mesa?').fill(nickname)
  await page.getByRole('button', { name: 'Sentar na mesa' }).click()
  await expect(page.getByRole('group', { name: `${nickname}, você` })).toBeVisible()
}

const clock = (page: Page) => page.getByRole('timer', { name: 'Tempo de jogo' })

/** Seconds on the wall. */
async function seconds(page: Page): Promise<number> {
  const [m = 0, s = 0] = (await clock(page).innerText()).split(':').map(Number)
  return m * 60 + s
}

/** The hands won by each player, in a table of the page. */
async function handsWon(page: Page, table: string): Promise<Record<string, number>> {
  const t = page.getByRole('table', { name: table })
  await expect(t).toBeVisible()
  const labels = await t.getByRole('columnheader').allInnerTexts()
  const column = labels.indexOf('Mãos ganhas')
  expect(column).toBeGreaterThan(0)
  const rows = await t.locator('tbody tr').all()
  const out: Record<string, number> = {}
  for (const r of rows) {
    const cells = await r.locator('th, td').allInnerTexts()
    // Who left the table has it after the name.
    out[(cells[0] ?? '').replace(' (saiu)', '')] = Number(cells[column])
  }
  return out
}

async function savesPng(page: Page) {
  const saved = page.waitForEvent('download')
  await page.getByRole('button', { name: 'Baixar imagem' }).click()
  const png = await readFile(await (await saved).path())
  expect(png.subarray(1, 4).toString()).toBe('PNG')
}

test('volume, clock, hands won and the image, on a computer and on a phone', async ({
  page: ana,
  browser,
}) => {
  await ana.goto('/')
  await openCreateTable(ana)
  await ana.getByLabel('Nome da mesa').fill('Mesa de sexta')
  await confirmCreateTable(ana)
  const invite = await ana.getByLabel('Link da mesa').inputValue()
  await ana.getByRole('link', { name: 'Ir para a mesa' }).click()
  await sit(ana, 'Ana')
  await expect(clock(ana)).toHaveText('0:00')

  const context = await browser.newContext(devices['Pixel 7'])
  // The share menu is of the system: the test only sees that it was asked for.
  await context.addInitScript(() => {
    Object.assign(Navigator.prototype, {
      canShare: () => true,
      share: ({ files }: { files: File[] }) => {
        document.title = `shared ${files[0]?.name ?? ''}`
        return Promise.resolve()
      },
    })
  })
  const beto = await context.newPage()
  await beto.goto(invite)
  await sit(beto, 'Beto')

  // The volume, by the keyboard and by touch, stays for the next visit.
  await ana.getByRole('button', { name: 'Som em 100. Mudar o volume' }).click()
  for (let i = 0; i < 3; i++) await ana.keyboard.press('ArrowLeft')
  await ana.keyboard.press('Escape')
  await expect(ana.getByRole('button', { name: 'Som em 97. Mudar o volume' })).toBeFocused()
  await beto.getByRole('button', { name: /^Som/ }).tap()
  const slider = beto.getByRole('slider', { name: 'Volume' })
  const box = await slider.boundingBox()
  const width = beto.viewportSize()?.width ?? 0
  expect(box && box.x > 0 && box.x + box.width < width).toBe(true)
  await slider.tap({ position: { x: (box?.width ?? 0) * 0.3, y: 10 } })
  const level = Number(await slider.inputValue())
  expect(level).toBeGreaterThan(20)
  expect(level).toBeLessThan(40)
  await beto.getByRole('button', { name: 'Silenciar', exact: true }).tap()
  await beto.reload()
  await beto.getByRole('button', { name: /^Mudo/ }).tap()
  await beto.getByRole('button', { name: 'Ligar o som', exact: true }).tap()
  await expect(slider).toHaveValue(String(level))
  await beto.keyboard.press('Escape')

  // Each hand ends with a fold, and the other one wins it. Four make a recap.
  const won = { Ana: 0, Beto: 0 }
  while (won.Ana + won.Beto < 4) {
    for (const [page, other] of [
      [ana, 'Beto'],
      [beto, 'Ana'],
    ] as const) {
      const fold = page.getByRole('button', { name: 'Desistir' })
      if (!(await fold.isVisible())) continue
      await fold.click()
      await expect(fold).toHaveCount(0)
      won[other]++
      break
    }
    await ana.waitForTimeout(100)
  }
  await ana.getByRole('button', { name: 'Placar' }).click()
  await expect.poll(() => handsWon(ana, 'Placar da mesa'), { intervals: [100] }).toMatchObject(won)
  await ana.getByRole('button', { name: 'Fechar', exact: true }).click()

  const [a, b] = await Promise.all([seconds(ana), seconds(beto)])
  expect(a).toBeGreaterThan(3)
  expect(Math.abs(a - b)).toBeLessThanOrEqual(1)

  await ana.getByRole('button', { name: 'Fechar mesa' }).click()
  await ana.getByRole('dialog').getByRole('button', { name: 'Fechar mesa' }).click()
  await ana.getByRole('button', { name: 'Pular' }).click()
  await beto.getByRole('button', { name: 'Pular' }).click()
  // A fifth hand may have been running when the table closed, and it counts.
  const final = await handsWon(ana, 'Placar final')
  const { Ana = 0, Beto = 0 } = final
  expect(Ana).toBeGreaterThanOrEqual(won.Ana)
  expect(Beto).toBeGreaterThanOrEqual(won.Beto)
  expect(Ana + Beto).toBeLessThanOrEqual(5)
  expect(await handsWon(beto, 'Placar final')).toEqual(final)

  await expect(ana.getByRole('button', { name: 'Compartilhar imagem' })).toHaveCount(0)
  await savesPng(ana)
  await beto.getByRole('button', { name: 'Compartilhar imagem' }).tap()
  await expect(beto).toHaveTitle('shared resenha-da-noite.png')
  await savesPng(beto)
  await context.close()
})
