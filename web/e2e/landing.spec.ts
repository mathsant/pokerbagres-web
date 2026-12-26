import { expect, test, type Page } from '@playwright/test'
import { opening } from './home'

/** Opens the home page as in production, with every option off. */
async function openPlain(page: Page) {
  await page.route('**/api/config', async (route) => {
    const response = await route.fetch()
    const config = (await response.json()) as Record<string, unknown>
    await route.fulfill({
      response,
      json: { ...config, accounts: false, sitAndGo: false, leagues: false, publicTables: false },
    })
  })
  await page.goto('/')
  await page.evaluate(() => document.fonts.ready)
}

for (const size of [
  { width: 1280, height: 720 },
  { width: 390, height: 844 },
]) {
  test(`both ways in show without scrolling at ${size.width}x${size.height}`, async ({ page }) => {
    await page.setViewportSize(size)
    await openPlain(page)
    for (const control of [
      opening(page).getByRole('link', { name: 'Criar mesa' }),
      opening(page).getByLabel('Recebeu um convite?'),
      opening(page).getByRole('button', { name: 'Entrar' }),
    ]) {
      await expect(control).toBeInViewport({ ratio: 1 })
    }
  })
}

test('nothing scrolls sideways or gets too small to touch', async ({ page }) => {
  await openPlain(page)
  for (const width of [320, 360, 390, 600, 760, 768, 1024, 1280, 1920]) {
    await page.setViewportSize({ width, height: 800 })
    const found = await page.evaluate(() => {
      const size = document.documentElement.clientWidth
      const outside = [...document.querySelectorAll('h1, h2, h3, p, dt, dd, a, button, input')]
        .filter((el) => !el.closest('[inert]'))
        .filter((el) => {
          const box = el.getBoundingClientRect()
          return box.left < 0 || box.right > size + 0.5
        })
      const small = [...document.querySelectorAll('a, button, input')].filter(
        (el) => el.getBoundingClientRect().height < 44,
      )
      return {
        scroll: document.documentElement.scrollWidth - size,
        outside: outside.map((el) => el.textContent),
        small: small.map((el) => el.outerHTML),
      }
    })
    expect(found, `at ${width}px`).toEqual({ scroll: 0, outside: [], small: [] })
  }
})

test('the keyboard goes only through what works, with the amber ring', async ({ page }) => {
  await openPlain(page)
  for (const name of [
    'PokerBagres',
    'Criar mesa',
    'Criar mesa',
    'Recebeu um convite?',
    'Entrar',
    'Ver o show',
    'Criar mesa',
    'Privacidade',
  ]) {
    await page.keyboard.press('Tab')
    const focused = page.locator(':focus')
    await expect(focused).toHaveAccessibleName(name)
    await expect(focused).toHaveCSS('outline', '3px solid rgb(255, 185, 56)')
  }
})

test('the show of the recap plays with a made-up night', async ({ page }) => {
  await openPlain(page)
  await page.getByRole('button', { name: 'Ver o show' }).click()
  const show = page.getByRole('dialog', { name: 'Show da resenha' })
  await expect(show.getByRole('img', { name: 'Prêmio 1 de 6' })).toBeVisible()
  await expect(show.getByRole('heading', { name: 'Caixa eletrônico' })).toBeVisible()
  await show.getByRole('button', { name: 'Pular' }).click()
  await expect(show).toHaveCount(0)
  await expect(page.getByRole('heading', { name: 'A noite acaba em resenha' })).toBeVisible()
})

test('nothing moves for who asked for less motion', async ({ page }) => {
  await page.emulateMedia({ reducedMotion: 'reduce' })
  await openPlain(page)
  expect(await page.evaluate(() => document.getAnimations().length)).toBe(0)
})

test('the preview of a link has an image and nothing about the table', async ({ request }) => {
  const home = await (await request.get('/')).text()
  expect(home).toContain('property="og:title"')
  expect(home).toContain('content="https://pokerbagres.example/og.jpg"')
  expect(await (await request.get('/m/7K2QM9XA')).text()).toBe(home)
})

test('the browser takes the icons and the manifest', async ({ page, request }) => {
  await openPlain(page)
  const cdp = await page.context().newCDPSession(page)
  const manifest = await cdp.send('Page.getAppManifest')
  expect(manifest.errors).toEqual([])
  const { name, icons } = JSON.parse(manifest.data ?? '{}') as {
    name: string
    icons: { src: string }[]
  }
  expect(name).toBe('PokerBagres')
  for (const src of [...icons.map((i) => i.src), '/favicon.svg', '/apple-touch-icon.png']) {
    const response = await request.get(src)
    expect(response.headers()['content-type'], src).toMatch(/^image\//)
  }
})
