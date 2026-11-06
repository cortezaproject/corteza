import type { Page } from '@playwright/test'
import { appReady, expect, test } from '../../fixtures'

// The user's own home application: picked from a tile's menu in the app
// selector, badged on its tile, opened on entry at `/` and by the topbar's home button without a
// reload; with none picked, the landing stays at `/` under the app topbar
// (contract: sections/home/home.intent.md).

// Moves within the booted app, the way an in-app link does.
const routeTo = async (page: Page, path: string) => {
  await appReady(page)
  await page.evaluate(
    path =>
      (document.querySelector('#app') as any).__vue_app__.config.globalProperties.$router.push(
        path,
      ),
    path,
  )
}

// The person reads as having closed the setup guide, whatever the database
// holds, so the guide does not open over the tiles. Only the read is changed.
const setupClosed = (page: Page) =>
  page.route(/\/api\/system\/users\/\d+$/, async route => {
    if (route.request().method() !== 'GET') return route.continue()
    const res = await route.fetch()
    const body = await res.json()
    const at = new Date().toISOString()
    if (body.response?.meta)
      body.response.meta.onboarding = {
        wizardClosedAt: at,
        welcomeDismissedAt: at,
        checklistHiddenAt: at,
      }
    await route.fulfill({ response: res, json: body })
  })

test('own home application opens on entry', async ({ page }) => {
  // Three full page loads, each through the auth flow.
  test.setTimeout(120000)
  await setupClosed(page)

  const row = page.locator('[data-test-id="home-sidebar"] [data-nav-item]', {
    hasText: 'Automation (TAQ)',
  })
  const tile = page.locator('.right-sidebar [data-drag-item]', { hasText: 'Automation (TAQ)' })
  const openSelector = async () => {
    if (!(await tile.isVisible())) await page.locator('[data-test-id="app-selector"]').click()
    await expect(tile).toBeVisible({ timeout: 20000 })
  }

  const pick = async (label: RegExp) => {
    await openSelector()
    await tile.hover()
    await tile.getByRole('button', { name: 'Application options' }).click()
    const saved = page.waitForResponse(
      r => r.request().method() === 'PUT' && /\/system\/users\/\d+$/.test(r.url()),
    )
    await page.getByRole('menuitem', { name: label }).click()
    expect((await saved).ok()).toBe(true)
    await expect(page.locator('.p-toast-message')).toBeVisible()
  }

  // A query keeps the entry redirect out of the way, whatever an earlier run left.
  await page.goto('/?stay=1')
  await expect(row).toBeVisible({ timeout: 20000 })
  await pick(/Set as Home/)
  await expect(tile.locator('[data-test-id="app-tile-home"]')).toBeVisible()

  try {
    await page.goto('/')
    await expect(page).toHaveURL(/\/taq/, { timeout: 20000 })

    // A marker a page load would wipe proves the home button routes in place.
    await routeTo(page, '/agentic/')
    await expect(page).toHaveURL(/\/agentic/)
    await page.evaluate(() => ((window as any).__noReload = true))
    await page.locator('header a:has(.pi-home)').click()
    await expect(page).toHaveURL(/\/taq/)
    expect(await page.evaluate(() => (window as any).__noReload)).toBe(true)
  } finally {
    await routeTo(page, '/?stay=1').catch(() => page.goto('/?stay=1'))
    await expect(row).toBeVisible({ timeout: 20000 })
    await pick(/Remove as Home/)
  }

  await page.goto('/')
  await expect(row).toBeVisible({ timeout: 20000 })
  await expect(page).toHaveURL(/\/$/)
  await expect(page.locator('header')).toBeVisible()
})
