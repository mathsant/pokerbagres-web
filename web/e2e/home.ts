import type { Page } from '@playwright/test'

/** The first part of the home page, where "Criar mesa" is the main action. */
export function opening(page: Page) {
  return page.getByRole('region', { name: 'Poker com os amigos, sem valer dinheiro' })
}

export async function openCreateTable(page: Page) {
  await opening(page).getByRole('link', { name: 'Criar mesa' }).click()
}
