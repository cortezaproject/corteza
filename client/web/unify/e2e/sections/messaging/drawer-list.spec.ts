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

  // The chat is as wide as the pointer is from the window's end edge.
  await expect
    .poll(async () => Math.abs((await drawer.boundingBox())!.width - (1440 - (x - 100))))
    .toBeLessThanOrEqual(SLACK)
  expect((await drawer.boundingBox())!.width).toBeGreaterThan(before.width + 100 - SLACK)
  await expect.poll(seam).toBeLessThanOrEqual(SLACK)
  expect((await list.boundingBox())!.width).toBeCloseTo(listWidth, 0)
})
