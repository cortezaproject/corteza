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

// Every drawer's header is one height, so a drawer's header line meets the line
// under the conversation list beside it.
test('the drawers share one header height, and the list beside one meets it', async ({ page }) => {
  await page.setViewportSize({ width: 1440, height: 900 })
  await page.goto('/')
  await expect(page.getByTestId('app-topbar')).toBeVisible({ timeout: 30_000 })
  await appReady(page)

  // The header is the first full-width row with a line under it.
  const header = (testid: string | null, list = false) =>
    page.evaluate(
      ({ testid, list }) => {
        const roots = [
          ...document.querySelectorAll(list ? '.right-sidebar-list' : '.right-sidebar'),
        ]
        const root = testid
          ? roots.find(r => r.getAttribute('data-testid') === testid)
          : roots.find(r => r.getBoundingClientRect().width > 0)
        if (!root) return null
        const w = root.getBoundingClientRect().width
        const row = [...root.querySelectorAll('*')].find(
          e =>
            parseFloat(getComputedStyle(e).borderBottomWidth) > 0 &&
            e.getBoundingClientRect().width > w * 0.6,
        )
        const r = row?.getBoundingClientRect()
        return r ? { height: Math.round(r.height), bottom: Math.round(r.bottom) } : null
      },
      { testid, list },
    )

  await page.getByTestId('messaging-button').click()
  await expect(page.getByTestId('messaging-list-panel')).toBeVisible()
  await expect.poll(() => header('messaging-sidebar')).toMatchObject({ height: 48 })
  const thread = (await header('messaging-sidebar'))!
  await expect
    .poll(async () => (await header('messaging-list-panel', true))?.bottom)
    .toBe(thread.bottom)
  expect((await header('messaging-list-panel', true))!.height).toBe(48)
  await page.getByTestId('messaging-sidebar-close').click()
  await expect(page.getByTestId('messaging-sidebar')).toBeHidden()

  await page.getByTestId('notification-bell').click()
  await expect.poll(() => header(null)).toMatchObject({ height: 48 })
  await page.getByTestId('notification-bell').click()
  await expect(page.locator('.right-sidebar')).toHaveCount(0)

  await page.locator('[data-test-id="app-selector"]').click()
  await expect.poll(() => header(null)).toMatchObject({ height: 48 })
})
