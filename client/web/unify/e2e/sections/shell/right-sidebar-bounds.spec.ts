import type { Page } from '@playwright/test'
import { appReady, expect, test } from '../../fixtures'

// Where a right sidebar sits: 0.75rem from the window's bottom edge, the same
// above a screen's bottom toolbar where it has one, and the whole screen on a
// phone (lib/vue/src/composables/useTheme.ts, `.right-sidebar`).

// Edges land on sub-pixels and the toolbar's height on the buttons in it.
const SLACK = 1.5

const openBell = async (page: Page, path: string) => {
  await page.goto(path)
  await expect(page.getByTestId('app-topbar')).toBeVisible({ timeout: 30_000 })
  await appReady(page)
  await page.getByTestId('notification-bell').click()
  const drawer = page.locator('.right-sidebar')
  await expect(drawer).toBeVisible()
  const gap = await page.evaluate(
    () => parseFloat(getComputedStyle(document.documentElement).fontSize) * 0.75,
  )
  // The drawer slides in: each check polls until it has come to rest.
  const box = async () => (await drawer.boundingBox())!
  return { box, gap }
}

test('a screen without a bottom toolbar lets the sidebar run to the bottom', async ({ page }) => {
  await page.setViewportSize({ width: 1440, height: 900 })
  const { box, gap } = await openBell(page, '/admin/dashboard')
  await expect
    .poll(async () => {
      const b = await box()
      return Math.abs(900 - gap - (b.y + b.height))
    })
    .toBeLessThanOrEqual(SLACK)
})

test('a screen with a bottom toolbar keeps the sidebar the same gap above it', async ({ page }) => {
  await page.setViewportSize({ width: 1440, height: 900 })
  const { box, gap } = await openBell(page, '/taq/builder')
  const toolbar = (await page.locator('[data-bottom-toolbar]').boundingBox())!
  await expect
    .poll(async () => {
      const b = await box()
      return Math.abs(toolbar.y - gap - (b.y + b.height))
    })
    .toBeLessThanOrEqual(SLACK)
})

test('on a phone the sidebar is the whole screen', async ({ page }) => {
  await page.setViewportSize({ width: 390, height: 844 })
  const { box } = await openBell(page, '/admin/dashboard')
  await expect.poll(box).toEqual({ x: 0, y: 0, width: 390, height: 844 })
})
