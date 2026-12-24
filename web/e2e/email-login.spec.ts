import { expect, test, type Page } from '@playwright/test'
import { confirmCreateTable } from './home'

const MAIL = 'http://127.0.0.1:8092'
// Accounts stay in the database: each run has its own people.
const stamp = String(Date.now() % 10_000_000)

interface Mail {
  To: string
  Text: string
}

const mailsTo = async (page: Page, to: string) =>
  ((await (await page.request.get(MAIL)).json()) as Mail[]).filter((m) => m.To === to)

/** Waits for the nth email to an address and returns its code. */
async function code(page: Page, to: string, nth: number): Promise<string> {
  await expect.poll(async () => (await mailsTo(page, to)).length).toBe(nth)
  const text = (await mailsTo(page, to)).at(-1)?.Text ?? ''
  return /^\d{6}$/m.exec(text)?.[0] ?? ''
}

const topBalance = (page: Page) => page.getByRole('link', { name: /^Carteira: / })

async function login(page: Page, email: string, password: string) {
  await page.getByLabel('E-mail').fill(email)
  await page.getByLabel('Senha', { exact: true }).fill(password)
  await page.getByRole('button', { name: 'Entrar', exact: true }).click()
}

async function signOut(page: Page) {
  await page.goto('/wallet')
  await page.getByRole('button', { name: 'Sair da conta' }).click()
  await expect(page.getByRole('heading', { name: 'Entre para ver suas fichas' })).toBeVisible()
}

test('an account by email: sign up from an invite, forget the password, add Google', async ({
  page: host,
  browser,
}) => {
  const errors: string[] = []
  host.on('pageerror', (e) => errors.push(e.message))
  // The fake Google gives <person>@example.com.
  const person = `caio-${stamp}`
  const email = `${person}@example.com`
  const nickname = `Caio${stamp}`

  // A guest creates an ordinary table and sends the link.
  await host.goto('/new')
  await host.getByLabel('Nome da mesa').fill(`Convite ${stamp}`)
  await confirmCreateTable(host)
  await host.getByRole('link', { name: 'Ir para a mesa' }).click()
  await expect(host.getByRole('button', { name: 'Sentar na mesa' })).toBeVisible()
  const invite = host.url()

  // Caio (phone) opens it and signs up by email.
  const context = await browser.newContext({
    viewport: { width: 390, height: 844 },
    isMobile: true,
    hasTouch: true,
  })
  const page = await context.newPage()
  page.on('pageerror', (e) => errors.push(e.message))
  await page.goto(invite)
  await page.getByRole('link', { name: 'Entrar com e-mail e senha' }).click()
  await page.getByRole('link', { name: 'Criar conta' }).click()
  // The page before has fields with the same names.
  await expect(page.getByRole('heading', { name: 'Criar conta' })).toBeVisible()
  await page.getByLabel('E-mail').fill(email)
  await page.getByLabel('Senha', { exact: true }).fill('12345678')
  await page.getByRole('button', { name: 'Receber o código' }).click()
  await expect(page.getByRole('alert')).toHaveText(/fácil de adivinhar/)
  await page.getByLabel('Senha', { exact: true }).fill('quatro bagres no rio')
  await page.getByRole('button', { name: 'Receber o código' }).click()
  await expect(page.getByRole('heading', { name: 'Confirme seu e-mail' })).toBeVisible()

  // A reload does not lose the way, and the code opens the nickname.
  const first = await code(page, email, 1)
  await page.reload()
  await page.getByLabel('Código').fill(first === '000000' ? '000001' : '000000')
  await page.getByRole('button', { name: 'Confirmar' }).click()
  await expect(page.getByRole('alert')).toHaveText(/Código incorreto/)
  await page.getByLabel('Código').fill(first)
  await page.getByRole('button', { name: 'Confirmar' }).click()
  await page.getByLabel('Apelido da conta').fill(nickname)
  await page.getByRole('button', { name: 'Criar conta' }).click()
  await expect(topBalance(page)).toHaveText('15.000')
  expect(page.url()).toBe(invite)

  // Out, and in again; the wrong password is refused.
  await signOut(page)
  await page.goto('/login?returnTo=%2Fwallet')
  await login(page, email, 'outra senha')
  await expect(page.getByRole('alert')).toHaveText('E-mail ou senha incorretos.')
  await login(page, email.toUpperCase(), 'quatro bagres no rio')
  await expect(page.getByText('Você pode entrar com e-mail e senha.')).toBeVisible()

  // Forgets the password and chooses another.
  await signOut(page)
  await page.goto('/login?returnTo=%2Fwallet')
  await page.getByRole('link', { name: 'Esqueci minha senha' }).click()
  await expect(page.getByRole('heading', { name: 'Esqueci minha senha' })).toBeVisible()
  await page.getByLabel('E-mail').fill(email)
  await page.getByRole('button', { name: 'Receber o código' }).click()
  await expect(page.getByText(/Se houver uma conta com/)).toBeVisible()
  await page.getByLabel('Código').fill(await code(page, email, 2))
  await page.getByLabel('Nova senha').fill('cinco bagres no lago')
  await page.getByRole('button', { name: 'Trocar a senha e entrar' }).click()
  await expect(page.getByText('Você pode entrar com e-mail e senha.')).toBeVisible()
  await signOut(page)
  await page.goto('/login?returnTo=%2Fwallet')
  await login(page, email, 'quatro bagres no rio')
  await expect(page.getByRole('alert')).toHaveText('E-mail ou senha incorretos.')
  await login(page, email, 'cinco bagres no lago')
  await expect(topBalance(page)).toHaveText('15.000')

  // Google with the same email opens the same account, with the same chips.
  await signOut(page)
  await page.getByRole('main').getByRole('link', { name: 'Entrar com Google' }).click()
  await page.getByLabel('Person').fill(person)
  await page.getByRole('button', { name: 'Sign in' }).click()
  await expect(page.getByText('Você pode entrar com o Google ou com e-mail e senha.')).toBeVisible()
  await expect(page.getByLabel('Apelido da conta')).toHaveValue(nickname)
  await expect(topBalance(page)).toHaveText('15.000')
  await expect(page.getByText('Boas-vindas')).toHaveCount(1)
  expect(await mailsTo(page, email)).toHaveLength(2)

  // The phone fits: nothing scrolls sideways.
  for (const path of ['/wallet', '/privacy']) {
    await page.goto(path)
    expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(390)
  }

  expect(errors).toEqual([])
  await context.close()
})
