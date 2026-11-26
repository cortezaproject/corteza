import type { Locator, Page } from '@playwright/test'

// Opens an item's ⋮ on its card or list row and picks one of its items by key
// (duplicate, permissions, delete…). On a card the ⋮ shows on hover.
export async function menuItem(page: Page, item: Locator, key: string) {
  await item.hover()
  const button = item.locator('[aria-haspopup="true"][data-test-id*="menu-"]').first()
  await button.click()
  const id = await button.getAttribute('data-test-id')
  await page.locator(`[data-test-id="${id}-${key}"]`).click()
}
