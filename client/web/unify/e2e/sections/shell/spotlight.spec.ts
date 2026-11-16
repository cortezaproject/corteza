import type { Page } from '@playwright/test'
import { expect, test } from '../../fixtures'

// The spotlight: Ctrl+K anywhere, type a name, arrow to it, Enter opens it.
//
// Driven from the keyboard throughout, since that is the contract: the box
// keeps focus and the list answers to the arrows. The target is an admin
// screen because the places need no data to exist and no discovery service.

test.describe.configure({ timeout: 90_000 })

const openShell = async (page: Page, path: string) => {
  await page.goto(path)
  await expect(page.getByTestId('app-topbar')).toBeVisible({ timeout: 30_000 })
}

const activeRow = (page: Page) => page.locator('[data-testid="spotlight-row"][data-active="true"]')

test('typing a name, arrowing to it and pressing Enter opens it', async ({ page }) => {
  await openShell(page, '/admin/system/users')

  await page.keyboard.press('Control+k')
  const input = page.getByTestId('spotlight-input')
  await expect(input).toBeFocused()

  await input.fill('Admin › Rol')
  const target = page.getByTestId('spotlight-row').filter({ hasText: 'Admin › Roles' })
  await expect(target).toBeVisible()

  // The first row is the one Enter would open; the arrows move from there.
  await expect(activeRow(page)).toHaveCount(1)
  const rows = await page.getByTestId('spotlight-row').count()
  for (let i = 0; i < rows; i++) {
    if ((await target.getAttribute('data-active')) === 'true') break
    await page.keyboard.press('ArrowDown')
  }
  await expect(target).toHaveAttribute('data-active', 'true')

  await page.keyboard.press('Enter')
  await expect(page).toHaveURL(/\/admin\/system\/roles/)
  await expect(page.getByTestId('spotlight')).toBeHidden()
})

test('the arrows move the row Enter opens, and Tab narrows to a kind', async ({ page }) => {
  await openShell(page, '/admin/system/users')

  await page.keyboard.press('Control+k')
  const input = page.getByTestId('spotlight-input')
  await input.fill('admin')
  await expect(page.getByTestId('spotlight-row').nth(1)).toBeVisible()

  const first = await activeRow(page).textContent()
  await page.keyboard.press('ArrowDown')
  await expect(activeRow(page)).not.toHaveText(first || '')
  await page.keyboard.press('ArrowUp')
  await expect(activeRow(page)).toHaveText(first || '')

  await expect(page.getByTestId('spotlight-kind-all')).toHaveAttribute('aria-selected', 'true')
  await page.keyboard.press('Tab')
  await expect(page.getByTestId('spotlight-kind-places')).toHaveAttribute('aria-selected', 'true')
  await expect(input).toBeFocused()
})
