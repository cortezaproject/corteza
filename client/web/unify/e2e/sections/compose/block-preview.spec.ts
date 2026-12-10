import type { Page } from '@playwright/test'
import { expect, test } from '../../fixtures'

// The page builder's preview of the block being configured: a card beside the
// block's settings, drawn from the unsaved settings, with View and Edit on a
// record page. Everything is created here and removed again in `afterAll`.

const STAMP = Date.now()
const SLUG = `e2e_block_preview_${STAMP}`

test.describe('block preview in the page builder', () => {
  let namespaceID = ''
  let dashboardID = ''
  let recordPageID = ''

  test.beforeAll(async ({ api }) => {
    const ns = await api.compose('namespaceCreate', {
      name: SLUG,
      slug: SLUG,
      enabled: true,
      meta: {},
    })
    namespaceID = ns.namespaceID
    const task = await api.compose('moduleCreate', {
      namespaceID,
      name: 'Task',
      handle: 'e2e_task',
      meta: {},
      fields: [{ name: 'title', kind: 'String', label: 'Title' }],
    })
    const dash = await api.compose('pageCreate', {
      namespaceID,
      title: 'Dashboard',
      handle: 'dashboard',
      visible: true,
      blocks: [
        {
          kind: 'Content',
          title: 'Notes',
          xywh: [0, 0, 24, 20],
          options: { body: '<p>Saved body</p>' },
        },
      ],
    })
    dashboardID = dash.pageID
    const rec = await api.compose('pageCreate', {
      namespaceID,
      title: 'Task',
      handle: 'task_record',
      moduleID: task.moduleID,
      visible: true,
      blocks: [{ kind: 'Record', title: 'Task', xywh: [0, 0, 48, 20], options: { fields: [] } }],
    })
    recordPageID = rec.pageID
  })

  test.afterAll(async ({ api }) => {
    if (namespaceID) await api.compose('namespaceDelete', { namespaceID }).catch(() => {})
  })

  async function openBlockSettings(page: Page, pageID: string) {
    await page.goto(`/compose/namespace/${SLUG}/admin/pages/${pageID}/builder`)
    await page
      .locator('button[title]')
      .filter({ has: page.locator('.pi-pencil') })
      .first()
      .click()
    await page.locator('[role=dialog]').first().waitFor()
  }

  test('the card beside the settings follows the unsaved title', async ({ page }) => {
    await page.setViewportSize({ width: 1440, height: 900 })
    await openBlockSettings(page, dashboardID)

    const card = page.locator('[data-test-id="block-preview"]')
    await expect(card).toBeVisible()
    await expect(page.locator('[role=dialog] [data-test-id="block-preview"]')).toHaveCount(0)
    await expect(card.getByText('Saved body')).toBeVisible()
    await expect(card.locator('[data-test-id="block-preview-unsaved"]')).toHaveCount(0)

    // the settings and the card share the window as equal halves
    const dialogBox = await page.locator('[role=dialog]').first().boundingBox()
    const cardBox = await card.boundingBox()
    expect(Math.abs(cardBox!.width - dialogBox!.width)).toBeLessThanOrEqual(1)
    expect(cardBox!.width).toBeGreaterThan(600)

    const dialog = page.locator('[role=dialog]').first()
    await dialog.getByRole('tab', { name: 'General' }).click()
    const title = dialog.locator('.cm-content').first()
    await title.click()
    await page.keyboard.press('Control+End')
    await page.keyboard.type(' draft')

    await expect(card.getByText('Notes draft')).toBeVisible()
    await expect(card.locator('[data-test-id="block-preview-unsaved"]')).toBeVisible()
    // the canvas keeps what is saved until the settings are
    await expect(page.locator('.builder-grid-item').getByText('Notes draft')).toHaveCount(0)

    await dialog.getByRole('button', { name: 'Cancel' }).click()
    await expect(card).toHaveCount(0)
    await expect(
      page.locator('.builder-grid-item').getByText('Notes', { exact: true }),
    ).toBeVisible()
  })

  test('on a record page the card shows the block as viewed or as edited', async ({ page }) => {
    await page.setViewportSize({ width: 1440, height: 900 })
    await openBlockSettings(page, recordPageID)

    const card = page.locator('[data-test-id="block-preview"]')
    await expect(card.getByText('Title', { exact: true })).toBeVisible()
    await expect(card.locator('input')).toHaveCount(0)

    await card.getByRole('radio', { name: 'Edit' }).click()
    await expect(card.locator('input')).toHaveCount(1)

    await card.getByRole('radio', { name: 'View' }).click()
    await expect(card.locator('input')).toHaveCount(0)
  })

  test('on a narrower screen the card is a strip above the tabs', async ({ page }) => {
    await page.setViewportSize({ width: 1100, height: 900 })
    await openBlockSettings(page, dashboardID)

    await expect(page.locator('[role=dialog] [data-test-id="block-preview"]')).toBeVisible()
  })
})
