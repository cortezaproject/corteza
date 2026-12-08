import { appReady, expect, test } from '../../fixtures'

// The drawer's conversation list is one card with it: flush against its start
// edge, and the line between them resizes the chat while the list keeps its
// width (lib/vue/src/components/messaging/CMessagingSidebar.vue).

const SLACK = 1.5

test('the list meets the drawer, and the line between them resizes the chat', async ({ page }) => {
  await page.setViewportSize({ width: 1440, height: 900 })
  await page.goto('/admin/dashboard')
  await expect(page.getByTestId('app-topbar')).toBeVisible({ timeout: 30_000 })
  await appReady(page)
  await page.getByTestId('messaging-button').click()

  const drawer = page.getByTestId('messaging-sidebar')
  const list = page.getByTestId('messaging-list-panel')
  await expect(list).toBeVisible()
  await expect(drawer).toHaveClass(/right-sidebar-joined/)

  const seam = async () => {
    const d = (await drawer.boundingBox())!
    const l = (await list.boundingBox())!
    return Math.abs(l.x + l.width - d.x)
  }
  await expect.poll(seam).toBeLessThanOrEqual(SLACK)

  const before = (await drawer.boundingBox())!
  const listWidth = (await list.boundingBox())!.width

  // Drag the line 100px towards the page.
  const line = drawer.locator('.resize-handle')
  const grip = (await line.boundingBox())!
  const x = grip.x + grip.width / 2
  const y = grip.y + grip.height / 2
  await page.mouse.move(x, y)
  await page.mouse.down()
  await page.mouse.move(x - 50, y, { steps: 5 })
  await page.mouse.move(x - 100, y, { steps: 5 })
  await page.mouse.up()

  // The chat grows by exactly the drag: the line stays under the pointer.
  await expect
    .poll(async () => Math.abs((await drawer.boundingBox())!.width - (before.width + 100)))
    .toBeLessThanOrEqual(SLACK)
  await expect.poll(seam).toBeLessThanOrEqual(SLACK)
  expect((await list.boundingBox())!.width).toBeCloseTo(listWidth, 0)
})

// Dragged to the page's edge the drawer fills the page beside the docked
// navigation, its margins kept; the list then takes its room from the drawer
// and hands it back once folded, and closing the navigation gives the rest.
test('dragged to the edge the drawer fills the page and makes room for the list', async ({
  page,
}) => {
  await page.setViewportSize({ width: 1440, height: 900 })
  await page.goto('/admin/dashboard')
  await expect(page.getByTestId('app-topbar')).toBeVisible({ timeout: 30_000 })
  await appReady(page)
  const nav = page.getByTestId('app-sidebar')
  await expect(nav).toBeVisible()
  await page.getByTestId('messaging-button').click()

  const drawer = page.getByTestId('messaging-sidebar')
  const list = page.getByTestId('messaging-list-panel')
  await expect(list).toBeVisible()
  const gap = await page.evaluate(
    () => parseFloat(getComputedStyle(document.documentElement).fontSize) * 0.75,
  )
  const navWidth = (await nav.boundingBox())!.width
  const full = 1440 - 2 * gap - navWidth
  const listWidth = (await list.boundingBox())!.width

  // Fold the list, then drag the edge across the navigation.
  await page.getByTestId('messaging-list-collapse').click()
  await expect(list).toBeHidden()
  const grip = (await drawer.locator('.resize-handle').boundingBox())!
  const y = grip.y + grip.height / 2
  await page.mouse.move(grip.x + grip.width / 2, y)
  await page.mouse.down()
  await page.mouse.move(600, y, { steps: 5 })
  await page.mouse.move(40, y, { steps: 5 })
  await page.mouse.up()

  const width = async () => (await drawer.boundingBox())!.width
  await expect.poll(async () => Math.abs((await width()) - full)).toBeLessThanOrEqual(SLACK)

  // Open beside it, the list starts a margin from the navigation and meets the drawer.
  await page.getByTestId('messaging-list-toggle').click()
  await expect(list).toBeVisible()
  await expect
    .poll(async () => Math.abs((await width()) - (full - listWidth)))
    .toBeLessThanOrEqual(SLACK)
  await expect
    .poll(async () => {
      const l = (await list.boundingBox())!
      const d = (await drawer.boundingBox())!
      return Math.max(Math.abs(l.x - navWidth - gap), Math.abs(l.x + l.width - d.x))
    })
    .toBeLessThanOrEqual(SLACK)

  // Folded again, the drawer has the page's width back.
  await page.getByTestId('messaging-list-collapse').click()
  await expect(list).toBeHidden()
  await expect.poll(async () => Math.abs((await width()) - full)).toBeLessThanOrEqual(SLACK)

  // With the navigation closed, the width it took is the drawer's too.
  await nav.locator('.p-drawer-close-button').click()
  await expect(nav).toBeHidden()
  await expect
    .poll(async () => Math.abs((await width()) - (1440 - 2 * gap)))
    .toBeLessThanOrEqual(SLACK)
})
