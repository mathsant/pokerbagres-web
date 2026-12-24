import type { Page } from '@playwright/test'

/** The first part of the home page, where "Criar mesa" is the main action. */
export function opening(page: Page) {
  return page.getByRole('region', { name: 'Poker com os amigos, sem valer dinheiro' })
}

/** Goes from the home page to the window that creates a table. */
export async function openCreateTable(page: Page) {
  await opening(page).getByRole('link', { name: 'Criar mesa' }).click()
}

/** Confirms in the window. The page behind it has a button of the same name. */
export async function confirmCreateTable(page: Page) {
  await page.getByRole('dialog').getByRole('button', { name: 'Criar mesa' }).click()
}
