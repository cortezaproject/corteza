import type { Page } from '@playwright/test'
import { expect, test } from '../../fixtures'

// The page builder's preview of the block being configured: a card beside the
// block's settings, drawn from the unsaved settings, with View and Edit on a
// record page; look-only, hidden until shown and then as this browser last
// chose, and as tall as its content needs within the card. Everything is created here and removed again in `afterAll`.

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
      fields: [
        { name: 'title', kind: 'String', label: 'Title' },
        { name: 'status', kind: 'String', label: 'Status' },
      ],
    })
    // One slice for every task, so a click in the middle of the pie lands on it.
    const chart = await api.compose('chartCreate', {
      namespaceID,
      name: 'By status',
      handle: 'e2e_by_status',
      config: {
        reports: [
          {
            moduleID: task.moduleID,
            filter: '',
            dimensions: [{ field: 'status', modifier: '(no grouping / buckets)', conditions: {} }],
            metrics: [{ field: 'count', type: 'pie' }],
          },
        ],
      },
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
          options: { body: '<p>Saved body <a href="/compose">Saved link</a></p>' },
        },
        {
          kind: 'RecordList',
          title: 'Tasks',
          xywh: [24, 0, 24, 14],
          options: { moduleID: task.moduleID, fields: ['title'], perPage: 20 },
        },
        {
          kind: 'Chart',
          title: 'Tasks by status',
          xywh: [0, 20, 48, 20],
          options: {
            chartID: chart.chartID,
            drillDown: { enabled: true, recordListOptions: { fields: ['title'] } },
          },
        },
      ],
    })
    dashboardID = dash.pageID
    for (let i = 1; i <= 12; i++) {
      await api.compose('recordCreate', {
        namespaceID,
        moduleID: task.moduleID,
        values: [
          { name: 'title', value: `Task ${String(i).padStart(2, '0')}` },
          { name: 'status', value: 'Open' },
        ],
      })
    }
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

  async function openBlockSettings(page: Page, pageID: string, nth = 0) {
    await page.goto(`/compose/namespace/${SLUG}/admin/pages/${pageID}/builder`)
    await page
      .locator('button[title]')
      .filter({ has: page.locator('.pi-pencil') })
      .nth(nth)
      .click()
    await page.locator('[role=dialog]').first().waitFor()
  }

  // The preview is hidden until shown; Show preview slides it open, done once the card and the dialog are equally wide.
  async function showPreview(page: Page) {
    await page.locator('[data-test-id="block-preview-show"]').click()
    const card = page.locator('[data-test-id="block-preview"]')
    await expect(card).toBeVisible()
    await expect
      .poll(async () => {
        const d = await page.locator('[role=dialog]').first().boundingBox()
        const c = await page.locator('.block-preview-slot').boundingBox()
        return d && c ? Math.abs(d.width - c.width) : Infinity
      })
      .toBeLessThanOrEqual(1)
  }

  test('the card beside the settings follows the unsaved title', async ({ page }) => {
    await page.setViewportSize({ width: 1440, height: 900 })
    await openBlockSettings(page, dashboardID)
    await showPreview(page)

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

  test('on a wide screen both halves grow, and clicks in the card stay in the builder', async ({
    page,
  }) => {
    await page.setViewportSize({ width: 1920, height: 1080 })
    await openBlockSettings(page, dashboardID)
    await showPreview(page)

    const card = page.locator('[data-test-id="block-preview"]')
    await expect(card.getByText('Saved body')).toBeVisible()
    const dialogBox = await page.locator('[role=dialog]').first().boundingBox()
    const cardBox = await card.boundingBox()
    expect(Math.abs(cardBox!.width - dialogBox!.width)).toBeLessThanOrEqual(1)
    expect(cardBox!.width).toBeGreaterThan(900)
    await expect(card.locator('footer')).toHaveCount(0)

    const builderURL = page.url()
    await card.getByText('Saved link').click()
    await page.waitForTimeout(500)
    expect(page.url()).toBe(builderURL)
  })

  test('a chart drills down in the card, into a list that only reads', async ({ page }) => {
    await page.setViewportSize({ width: 1440, height: 900 })
    await openBlockSettings(page, dashboardID, 2)
    await showPreview(page)
    const builderURL = page.url()

    const canvas = page.locator('[data-test-id="block-preview"] canvas').first()
    await expect(canvas).toBeVisible()
    // the pie draws in after its animation
    await page.waitForTimeout(1200)
    await canvas.click()

    const drill = page.getByRole('dialog', { name: 'Tasks by status - "Open"' })
    await expect(drill).toBeVisible()
    await expect(drill.getByText('Task 01')).toBeVisible()
    await expect(drill.locator('input[type="checkbox"]')).toHaveCount(0)
    await expect(drill.locator('.pi-trash')).toHaveCount(0)

    await drill.getByText('Task 01').click()
    await page.waitForTimeout(500)
    expect(page.url()).toBe(builderURL)
  })

  test('a list in the card sorts, and a click on a row stays in the builder', async ({ page }) => {
    await page.setViewportSize({ width: 1440, height: 900 })
    await openBlockSettings(page, dashboardID, 1)
    await showPreview(page)
    const builderURL = page.url()

    const card = page.locator('[data-test-id="block-preview"]')
    const firstTitle = () => card.locator('tbody tr').first().innerText()
    await expect(card.getByText('Task 12')).toBeAttached()
    await card.getByRole('columnheader', { name: 'Title' }).click()
    await expect.poll(firstTitle).toContain('Task 01')
    await card.getByRole('columnheader', { name: 'Title' }).click()
    await expect.poll(firstTitle).toContain('Task 12')

    await card.getByText('Task 05').click()
    await page.waitForTimeout(500)
    expect(page.url()).toBe(builderURL)
    await expect(page.locator('[role=dialog]').first()).toBeVisible()
  })

  test('the card starts hidden on every open of the configurator', async ({ page }) => {
    await page.setViewportSize({ width: 1440, height: 900 })
    await openBlockSettings(page, dashboardID)

    const dialog = page.locator('[role=dialog]').first()
    const card = page.locator('[data-test-id="block-preview"]')
    const show = page.locator('[data-test-id="block-preview-show"]')
    await expect(show).toBeVisible()
    await expect(card).toHaveCount(0)

    // one button in the dialog's header shows and hides it
    const hide = page.locator('[data-test-id="block-preview-hide"]')
    await show.click()
    await expect(card).toBeVisible()
    await expect(show).toHaveCount(0)
    await expect(dialog.locator('[data-test-id="block-preview-hide"]')).toHaveText('Hide preview')
    await expect(card.locator('[data-test-id="block-preview-hide"]')).toHaveCount(0)
    await hide.click()
    await expect(card).toHaveCount(0)
    await expect(show).toBeVisible()
    await show.click()
    await expect(card).toBeVisible()

    // closed and opened again on the same page: hidden
    await page.keyboard.press('Escape')
    await expect(dialog).toBeHidden()
    await page
      .locator('button[title]')
      .filter({ has: page.locator('.pi-pencil') })
      .first()
      .click()
    await expect(show).toBeVisible()
    await expect(card).toHaveCount(0)

    // shown, then a fresh load of the builder: hidden
    await show.click()
    await expect(card).toBeVisible()
    await openBlockSettings(page, dashboardID)
    await expect(show).toBeVisible()
    await expect(card).toHaveCount(0)
  })

  test('a block whose content does not fit its page height grows to show it', async ({ page }) => {
    await page.setViewportSize({ width: 1440, height: 900 })
    await openBlockSettings(page, dashboardID, 1)
    await showPreview(page)

    const content = page.locator('[data-test-id="block-preview"] .block-content')
    await expect(content.getByText('Task 12')).toBeAttached()
    // fourteen rows tall on the page (140px); twelve records need more
    await expect.poll(async () => (await content.boundingBox())!.height).toBeGreaterThan(400)
    await expect(content.getByText('Task 12')).toBeInViewport()
    const card = await page.locator('[data-test-id="block-preview"]').boundingBox()
    expect(card!.y + card!.height).toBeLessThanOrEqual(900)
  })

  test('on a record page the card shows the block as viewed or as edited', async ({ page }) => {
    await page.setViewportSize({ width: 1440, height: 900 })
    await openBlockSettings(page, recordPageID)
    await showPreview(page)

    const card = page.locator('[data-test-id="block-preview"]')
    await expect(card.getByText('Title', { exact: true })).toBeVisible()
    await expect(card.locator('input')).toHaveCount(0)

    await card.getByRole('radio', { name: 'Edit' }).click()
    // one input for each field: title and status
    await expect(card.locator('input')).toHaveCount(2)

    await card.getByRole('radio', { name: 'View' }).click()
    await expect(card.locator('input')).toHaveCount(0)
  })

  test('on a screen without room for both there is no preview', async ({ page }) => {
    await page.setViewportSize({ width: 1100, height: 900 })
    await openBlockSettings(page, dashboardID)

    await expect(
      page.locator('[role=dialog]').first().getByRole('tab', { name: 'General' }),
    ).toBeVisible()
    await expect(page.locator('[data-test-id="block-preview"]')).toHaveCount(0)
    await expect(page.locator('[data-test-id="block-preview-show"]')).toHaveCount(0)
  })
})
