import type { Page } from '@playwright/test'
import { byTestId, expect, test } from '../../fixtures'

// Contract under test (views/Builder.vue, composables/useFlowEditor.ts):
// - Enabled is an edit like any change to the graph: it undoes, and reaches
//   the server only through Save;
// - Apply in the settings dialog saves the settings alone — name,
//   description, run as, labels, icon, colour — and leaves the canvas's
//   unsaved edits unsaved;
// - Run is offered on a TAQ that is turned off, as a traced test run;
// - the step picker's search lists matches from every group at once;
// - both Run as pickers, on the canvas and in the settings dialog, are named
//   by their label.
//
// What each would have caught:
// - Enabled flipped outside the undo history, so leaving the page dropped it
//   with no warning;
// - renaming in the settings dialog saved the whole graph, unsaved edits
//   included, or needed a second Save to reach the server;
// - Run greyed out on every TAQ not yet enabled;
// - a search for a step showed only the first group with a match;
// - the Run as pickers named by their placeholder, "Default (invoker)".
//
// One TAQ is made through the API and deleted afterwards. It starts off, and
// its step notifies the e2e administrator.

const NAME = 'e2e-builder-edits'

let automationID = ''

test.beforeAll(async ({ api }) => {
  const taq = await api.automation('ngAutomationCreate', {
    meta: { short: NAME, description: '' },
    enabled: false,
    triggers: [
      {
        triggerID: '1',
        handle: 'trigger_1',
        meta: { short: 'Manual' },
        enabled: true,
        resourceType: 'compose:record',
        eventType: 'onManual',
        constraints: [],
      },
    ],
    steps: [
      {
        stepID: '2',
        handle: 'step_2',
        meta: { short: 'Tell nobody' },
        kind: 'function',
        ref: 'notificationSend',
        arguments: [
          { argumentName: 'recipient', value: '1', type: 'ID' },
          { argumentName: 'title', value: 'Hello', type: 'String' },
        ],
      },
      { stepID: '3', handle: 'step_3', kind: 'termination', ref: 'termination', arguments: [] },
    ],
    paths: [
      { parentID: '1', childID: '2' },
      { parentID: '2', childID: '3' },
    ],
  })
  automationID = taq.automationID
})

test.afterAll(async ({ api }) => {
  if (automationID) await api.automation('ngAutomationDelete', { automationID })
})

async function openBuilder(page: Page) {
  await page.goto(`/taq/builder/${automationID}`)
  await expect(page.locator('.vue-flow__node-step')).toHaveCount(1, { timeout: 30000 })
}

test('flipping Enabled is an edit that undo takes back', async ({ page }) => {
  await openBuilder(page)
  const undo = byTestId(page, 'taq-undo')
  await expect(undo).toBeDisabled()

  await page.locator('#taq-enabled').click()
  await expect(page.locator('#taq-enabled')).toBeChecked()
  await expect(undo).toBeEnabled()

  await undo.click()
  await expect(page.locator('#taq-enabled')).not.toBeChecked()
  await expect(undo).toBeDisabled()
})

test('renaming in the settings dialog saves the settings alone', async ({ page, api }) => {
  await openBuilder(page)

  // An unsaved edit on the canvas, which the settings save must leave alone.
  await page.locator('#taq-enabled').click()
  await expect(byTestId(page, 'taq-undo')).toBeEnabled()

  const writes: string[] = []
  page.on('request', r => {
    if (r.method() !== 'GET' && r.url().includes('/ng-automation/')) writes.push(r.url())
  })

  await expect(page.getByRole('combobox', { name: 'Run as' })).toBeVisible()

  await page.locator('#topbar-title').click()
  const dialog = page.getByRole('dialog')
  await expect(dialog.getByRole('combobox', { name: 'Run as' })).toBeVisible()
  await dialog.locator('input').first().fill(`${NAME} renamed`)
  await dialog.getByRole('button', { name: 'Apply' }).click()

  await expect(page.locator('#topbar-title')).toContainText(`${NAME} renamed`)
  await expect
    .poll(async () => (await api.automation('ngAutomationRead', { automationID })).meta.short)
    .toBe(`${NAME} renamed`)
  expect(writes).toHaveLength(1)
  const saved = await api.automation('ngAutomationRead', { automationID })
  expect(saved.enabled).toBe(false)
  await expect(page.locator('#taq-enabled')).toBeChecked()
  await expect(byTestId(page, 'taq-undo')).toBeEnabled()

  // The rename stays when the canvas edit is undone.
  await byTestId(page, 'taq-undo').click()
  await expect(page.locator('#taq-enabled')).not.toBeChecked()
  await expect(page.locator('#topbar-title')).toContainText(`${NAME} renamed`)
})

test('a TAQ that is off still test-runs', async ({ page }) => {
  await openBuilder(page)
  await expect(page.locator('#taq-enabled')).not.toBeChecked()

  const run = byTestId(page, 'taq-run')
  await expect(run).toBeEnabled()
  await run.click()
  // A record trigger asks for a scope first; running with none is fine here.
  const scope = page.getByRole('dialog')
  const status = byTestId(page, 'taq-trace-status')
  await expect(scope.or(status)).toBeVisible({ timeout: 30000 })
  if (await scope.isVisible()) {
    await scope.getByRole('button', { name: 'Run', exact: true }).click()
  }

  await expect(status).toContainText('Failed', { timeout: 30000 })
})

test('searching the step picker lists matches from every group', async ({ page }) => {
  await openBuilder(page)

  await page.locator('.edge-button button').first().click()
  const picker = page.getByRole('dialog')
  await expect(picker.locator('.node-item').first()).toBeVisible({ timeout: 30000 })

  // "send" names a notification step and an email step, which live in two
  // different groups.
  await picker.getByRole('textbox').fill('send')
  const items = picker.locator('.node-item')
  await expect(items.filter({ hasText: 'Notification' }).first()).toBeVisible()
  await expect(items.filter({ hasText: /email/i }).first()).toBeVisible()
})
