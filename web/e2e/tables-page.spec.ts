import { expect, test, type Page } from '@playwright/test'
import { openCreateTable } from './home'

const createWindow = (page: Page) => page.getByRole('dialog', { name: 'Criar mesa' })

for (const size of [
  { width: 390, height: 844 },
  { width: 1280, height: 720 },
]) {
  test(`creates from the home page and sits from the list at ${size.width}px`, async ({
    page: ana,
    browser,
  }) => {
    const errors: string[] = []
    ana.on('pageerror', (e) => errors.push(e.message))
    const name = `Lista ${Date.now() % 1_000_000}`
    await ana.setViewportSize(size)
    await ana.goto('/')
    await expect(ana.getByRole('heading', { name: 'Mesas abertas' })).toHaveCount(0)
    await openCreateTable(ana)
    await expect(ana).toHaveURL('/new')
    const box = createWindow(ana)
    await box.getByLabel('Nome da mesa').fill(name)
    await box.getByRole('button', { name: 'Qualquer pessoa' }).click()
    await box.getByRole('button', { name: 'Criar mesa' }).click()
    await expect(box.getByRole('button', { name: 'Copiar link' })).toBeInViewport({ ratio: 1 })
    const go = box.getByRole('link', { name: 'Ir para a mesa' })
    await expect(go).toBeInViewport({ ratio: 1 })
    await go.click()
    await ana.getByLabel('Como quer aparecer na mesa?').fill('Ana')
    await ana.getByRole('button', { name: 'Sentar na mesa' }).click()
    await expect(ana.getByRole('group', { name: 'Ana, você' })).toBeVisible()

    const context = await browser.newContext({ viewport: size })
    const bia = await context.newPage()
    bia.on('pageerror', (e) => errors.push(e.message))
    await bia.goto('/')
    await bia.getByRole('link', { name: 'Mesas', exact: true }).click()
    await expect(bia).toHaveURL('/tables')
    await expect(bia.getByRole('button', { name: 'Criar mesa' })).toBeInViewport({ ratio: 1 })
    await bia.getByRole('link', { name: `Sentar na ${name}` }).click()
    await bia.getByLabel('Como quer aparecer na mesa?').fill('Bia')
    await bia.getByRole('button', { name: 'Sentar na mesa' }).click()
    await expect(bia.getByRole('group', { name: 'Bia, você' })).toBeVisible()
    expect(errors).toEqual([])
    await context.close()
  })
}

test('the window keeps the focus, closes with Escape and gives it back', async ({ page }) => {
  await page.goto('/tables')
  const opener = page.getByRole('button', { name: 'Criar mesa' })
  await opener.click()
  const box = createWindow(page)
  await expect(box).toBeFocused()
  await expect(box.getByLabel('Nome da mesa')).toBeVisible()
  // More than a full turn: the focus is in the window or, between turns, out
  // of the page.
  let inside = 0
  for (let i = 0; i < 40; i++) {
    await page.keyboard.press('Tab')
    const where = await page.evaluate(() => {
      const el = document.activeElement
      if (!el || el === document.body) return 'out'
      return el.closest('[role="dialog"]') ? 'window' : el.outerHTML
    })
    expect(['window', 'out']).toContain(where)
    if (where === 'window') inside++
  }
  expect(inside).toBeGreaterThan(20)

  await page.mouse.click(4, 4)
  await expect(box).toBeVisible()
  await page.keyboard.press('Escape')
  await expect(box).toHaveCount(0)
  await expect(page).toHaveURL('/tables')
  await expect(opener).toBeFocused()
})

test('back from the window leads to where it was opened', async ({ page }) => {
  await page.goto('/')
  await openCreateTable(page)
  await expect(createWindow(page)).toBeVisible()
  await page.goBack()
  await expect(page).toHaveURL('/')
  await page.goto('/tables')
  await page.getByRole('button', { name: 'Criar mesa' }).click()
  await page.reload()
  await expect(createWindow(page)).toBeVisible()
  await page.goBack()
  await expect(page).toHaveURL('/tables')
  await expect(createWindow(page)).toHaveCount(0)
})

test('nothing scrolls sideways or gets too small to touch', async ({ page }) => {
  for (const path of ['/tables', '/new']) {
    await page.goto(path)
    await expect(
      page.getByRole('heading', { name: 'Mesas abertas', includeHidden: true }),
    ).toBeAttached()
    if (path === '/new')
      await createWindow(page).getByRole('button', { name: 'Mais um bot' }).click()
    for (const width of [320, 390, 768, 1280]) {
      await page.setViewportSize({ width, height: 640 })
      const found = await page.evaluate(() => {
        const visible = [...document.querySelectorAll('a, button, input:not([type="checkbox"])')]
          .filter((el) => !el.closest('[inert]'))
          .map((el) => ({ el, box: el.getBoundingClientRect() }))
        const wide = [document.documentElement, ...document.querySelectorAll('[role="dialog"] *')]
        return {
          scroll: wide
            .filter((el) => /auto|scroll/.test(getComputedStyle(el).overflowX) || el === wide[0])
            .filter((el) => el.scrollWidth > el.clientWidth)
            .map((el) => el.className),
          outside: visible
            .filter(({ box }) => box.left < 0 || box.right > document.documentElement.clientWidth)
            .map(({ el }) => el.outerHTML),
          small: visible.filter(({ box }) => box.height < 44).map(({ el }) => el.outerHTML),
        }
      })
      expect(found, `${path} at ${width}px`).toEqual({ scroll: [], outside: [], small: [] })
      if (path === '/new') {
        await expect(createWindow(page).getByRole('button', { name: 'Fechar' })).toBeInViewport({
          ratio: 1,
        })
      }
    }
  }
})

test('signing in from the window comes back to it', async ({ page }) => {
  await page.goto('/new')
  const box = createWindow(page)
  await box.getByRole('button', { name: 'Só contas' }).click()
  await box.getByRole('link', { name: 'Entrar com Google' }).click()
  await page.getByRole('button', { name: 'Cancel' }).click()
  await expect(page).toHaveURL(/\/new\?login=cancelled$/)
  await expect(box.getByText('Você cancelou a entrada com o Google')).toBeVisible()

  await box.getByRole('button', { name: 'Só contas' }).click()
  await box.getByRole('link', { name: 'Entrar com Google' }).click()
  const stamp = Date.now() % 10_000_000
  await page.getByLabel('Person').fill(`dora-${stamp}`)
  await page.getByRole('button', { name: 'Sign in' }).click()
  await page.getByLabel('Apelido da conta').fill(`Dora${stamp}`)
  await page.getByRole('button', { name: 'Criar conta' }).click()
  await expect(page).toHaveURL('/new')
  await expect(box).toBeVisible()
})
