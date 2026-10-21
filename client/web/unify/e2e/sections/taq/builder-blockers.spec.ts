import type { Page } from '@playwright/test'
import { byTestId, expect, test } from '../../fixtures'

// Contract under test (views/Builder.vue, composables/useFlowEditor.ts,
// lib/vue useUnsavedGuard):
// - a TAQ that cannot be opened shows the server's reason and nothing to edit;
// - opening another TAQ from the sidebar asks before unsaved edits are lost;
// - a step picker dismissed from Replace leaves the next Add an add.
//
// What each would have caught:
// - a missing TAQ opened as a blank "New TAQ" whose Save created a new one;
// - a sidebar switch dropped unsaved edits without a word;
// - the next step picked after an Escaped Replace replaced the old step.
//
// Two TAQs are made through the API and deleted afterwards. Both start off,
// and their step notifies the e2e administrator.

const NAMES = ['e2e-builder-blockers-a', 'e2e-builder-blockers-b']

const ids: string[] = []

const taq = (name: string) => ({
  meta: { short: name, description: '' },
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

test.beforeAll(async ({ api }) => {
  for (const name of NAMES) {
    ids.push((await api.automation('ngAutomationCreate', taq(name))).automationID)
  }
})

test.afterAll(async ({ api }) => {
  for (const automationID of ids) await api.automation('ngAutomationDelete', { automationID })
})

async function openBuilder(page: Page) {
  await page.goto(`/taq/builder/${ids[0]}`)
  await expect(page.locator('.vue-flow__node-step')).toHaveCount(1, { timeout: 30000 })
}

test('a TAQ that cannot be opened shows why and offers nothing to edit', async ({ page }) => {
  await page.goto('/taq/builder/999999999999999999')

  const panel = byTestId(page, 'taq-load-error')
  await expect(panel).toBeVisible({ timeout: 30000 })
  await expect(panel).toContainText(/doesn't exist|has been deleted/)
  await expect(page.locator('#topbar-title')).not.toContainText('New TAQ')
  await expect(byTestId(page, 'taq-save')).toHaveCount(0)
  await expect(page.locator('.vue-flow')).toHaveCount(0)
})

test('opening another TAQ from the sidebar asks about unsaved edits', async ({ page }) => {
  await openBuilder(page)
  await page.locator('#taq-enabled').click()

  const asked: string[] = []
  let answer = false
  page.on('dialog', dialog => {
    asked.push(dialog.message())
    void (answer ? dialog.accept() : dialog.dismiss())
  })

  await page.locator('header button').first().click()
  const other = page.locator('.p-drawer').getByText(NAMES[1])
  await other.click()
  await expect.poll(() => asked.length).toBe(1)
  await expect(page).toHaveURL(new RegExp(ids[0]))
  await expect(page.locator('#taq-enabled')).toBeChecked()

  answer = true
  if (!(await other.isVisible())) await page.locator('header button').first().click()
  await other.click()
  await expect(page).toHaveURL(new RegExp(ids[1]))
  await expect(page.locator('#topbar-title')).toContainText(NAMES[1])
})

test('a dismissed Replace leaves the next step an addition', async ({ page }) => {
  await openBuilder(page)
  const steps = page.locator('.vue-flow__node-step')
  const picker = page.getByRole('dialog')

  await steps.first().locator('button').first().click()
  await page.getByRole('menuitem', { name: 'Replace' }).click()
  await expect(picker).toBeVisible()
  await page.keyboard.press('Escape')
  await expect(picker).toBeHidden()

  await page.locator('.edge-button button').last().click()
  await expect(picker).toBeVisible()
  await picker.locator('input').first().fill('notification')
  await picker.getByText('Send Notification').first().click()
  await expect(picker).toBeHidden()

  await expect(steps).toHaveCount(2)
  await expect(steps.filter({ hasText: 'Tell nobody' })).toHaveCount(1)
})
