import { expect, test, type Locator, type Page } from '@playwright/test'
import { openCreateTable } from './home'

/**
 * Keeps the people playing: check or call on their turn, a new stack when
 * busted, back in when sitting out. A paused page is left alone.
 */
class AutoPlay {
  private stopped = false
  private readonly paused = new Set<Page>()
  private readonly loops: Promise<void>[] = []

  add(page: Page) {
    this.loops.push(this.loop(page))
  }

  pause(page: Page) {
    this.paused.add(page)
  }

  resume(page: Page) {
    this.paused.delete(page)
  }

  async stop() {
    this.stopped = true
    await Promise.all(this.loops)
  }

  private async loop(page: Page) {
    while (!this.stopped) {
      if (!this.paused.has(page)) {
        for (const name of ['Passar', /^Pagar /, /^Pegar mais/, 'Voltar ao jogo'] as const) {
          const b = page.getByRole('button', { name, exact: typeof name === 'string' })
          if (await b.isVisible().catch(() => false)) {
            await b.click({ timeout: 1000 }).catch(() => undefined)
            break
          }
        }
      }
      await page.waitForTimeout(100).catch(() => undefined)
    }
  }
}

/** Waits until it is the page's turn: the hand stands still until it acts. */
async function myTurn(page: Page) {
  await expect(page.getByRole('group', { name: 'Sua vez' })).toBeVisible({ timeout: 30_000 })
}

/** Name of the bot on a plate whose label starts with "<name>, bot nível". */
async function botName(plate: Locator): Promise<string> {
  const label = (await plate.getAttribute('aria-label')) ?? ''
  return label.split(',')[0] ?? ''
}

test('bots complete the table', async ({ page: host, browser }) => {
  // Create with 4 "Médio" bots; the preview shows them.
  await host.goto('/')
  await openCreateTable(host)
  await host.getByLabel('Nome da mesa').fill('Mesa com bots')
  for (let i = 0; i < 4; i++) await host.getByRole('button', { name: 'Mais um bot' }).click()
  await expect(host.getByRole('button', { name: 'Médio' })).toHaveAttribute('aria-pressed', 'true')
  await expect(host.getByRole('img', { name: 'Mesa com 5 de 6 lugares ocupados' })).toContainText(
    'bot',
  )
  await host.getByRole('button', { name: 'Criar mesa' }).click()
  const invite = await host.getByLabel('Link da mesa').inputValue()
  await host.getByRole('link', { name: 'Ir para a mesa' }).click()

  // The host sits and plays against the bots.
  await expect(host.getByRole('img', { name: /4 de 6 lugares/ })).toContainText('· bot')
  await host.getByLabel('Como quer aparecer na mesa?').fill('Matheus')
  await host.getByRole('button', { name: 'Sentar na mesa' }).click()
  await expect(host.getByRole('group', { name: 'Suas cartas' })).toBeVisible()
  const plates = host.getByRole('button', { name: /bot nível médio.*Mudar ou remover$/ })
  await expect(plates).toHaveCount(4)
  await expect(plates.first()).toContainText('bot')

  const play = new AutoPlay()
  play.pause(host)
  play.add(host)

  // A guest comes in: badges on the join page, no bot controls at the table.
  const bia = await browser.newPage()
  await bia.goto(invite)
  await expect(bia.getByRole('img', { name: /5 de 6 lugares/ })).toContainText('· bot')
  await bia.getByLabel('Como quer aparecer na mesa?').fill('Bia')
  await bia.getByRole('button', { name: 'Sentar na mesa' }).click()
  await expect(bia.getByRole('group', { name: 'Bia, você' })).toBeVisible()
  await expect(bia.getByRole('group', { name: /bot nível médio/ })).toHaveCount(4)
  await expect(bia.getByRole('button', { name: /Mudar ou remover/ })).toHaveCount(0)
  play.add(bia)

  // In the middle of a hand: the level changes only in the next one.
  await myTurn(host)
  const dourado = await botName(plates.first())
  const plate = host.getByRole('button', { name: new RegExp(`^${dourado}, bot nível`) })
  await plate.click()
  await host.getByRole('button', { name: 'Mudar para Difícil' }).click()
  await expect(plate).toHaveAccessibleName(new RegExp(`^${dourado}, bot nível médio`))
  // Remove, then keep.
  await plate.click()
  await host.getByRole('button', { name: 'Remover da mesa' }).click()
  await expect(plate).toContainText('Sai após a mão')
  await plate.click()
  await host.getByRole('button', { name: 'Manter na mesa' }).click()
  await expect(plate).not.toContainText('Sai após a mão')
  play.resume(host)
  await expect(plate).toHaveAccessibleName(new RegExp(`^${dourado}, bot nível difícil`), {
    timeout: 30_000,
  })

  // Remove another bot for good: its seat frees at the end of the hand.
  play.pause(host)
  await myTurn(host)
  const other = host.getByRole('button', { name: /bot nível médio.*Mudar ou remover$/ }).first()
  const piaba = await botName(other)
  await other.click()
  await host.getByRole('button', { name: 'Remover da mesa' }).click()
  play.resume(host)
  await expect(host.getByRole('button', { name: new RegExp(`^${piaba},`) })).toHaveCount(0, {
    timeout: 30_000,
  })
  // The seat is drawn as free once the animation of the end is over.
  await expect(host.getByRole('button', { name: 'Adicionar bot' })).toBeVisible({ timeout: 30_000 })
  await expect(bia.getByRole('button', { name: 'Lugar vago. Copiar convite' })).toBeVisible()
  await expect(bia.getByRole('button', { name: 'Adicionar bot' })).toHaveCount(0)

  // Add a bot during a hand: it joins the next one.
  play.pause(host)
  await myTurn(host)
  await host.getByRole('button', { name: 'Adicionar bot' }).click()
  await host
    .getByRole('dialog', { name: 'Adicionar bot' })
    .getByRole('button', { name: 'Fácil' })
    .click()
  const added = host.getByRole('button', { name: /bot nível fácil.*entra na próxima/ })
  await expect(added).toBeVisible()
  const lambari = await botName(added)
  play.resume(host)
  const lambariPlate = host.getByRole('button', { name: new RegExp(`^${lambari},`) })
  await expect(lambariPlate).not.toContainText('Entra na próxima', { timeout: 30_000 })

  // The table is full of people and bots, all in the hand: the second guest
  // waits for a bot's seat and takes the one of the last bot in at the end of
  // the hand.
  play.pause(host)
  await myTurn(host)
  const caio = await browser.newPage()
  await caio.goto(invite)
  await caio.getByLabel('Como quer aparecer na mesa?').fill('Caio')
  await caio.getByRole('button', { name: 'Sentar na próxima mão' }).click()
  await expect(caio.getByText('Você entra na próxima mão, no lugar de um bot')).toBeVisible()
  await expect(
    host.getByRole('button', { name: new RegExp(`^${lambari},.*sai após a mão`) }),
  ).toBeVisible()
  play.resume(host)
  play.add(caio)
  await expect(caio.getByRole('group', { name: 'Caio, você' })).toBeVisible({ timeout: 30_000 })
  await expect(host.getByRole('button', { name: new RegExp(`^${lambari},`) })).toHaveCount(0)

  // The scoreboard has a row per bot that played, with the badge.
  play.pause(host)
  await host.getByRole('button', { name: 'Placar' }).click()
  const board = host.getByRole('table', { name: 'Placar da mesa' })
  await expect(
    board.getByRole('rowheader', { name: new RegExp(`^${dourado}.*bot$`) }),
  ).toBeVisible()
  await expect(board.getByRole('rowheader', { name: /^Matheus$/ })).toBeVisible()
  await host.getByRole('button', { name: 'Fechar', exact: true }).click()

  await play.stop()
})
