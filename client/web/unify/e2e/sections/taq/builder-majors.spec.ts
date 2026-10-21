import type { Page } from '@playwright/test'
import { byTestId, expect, test } from '../../fixtures'

// Contract under test (views/Builder.vue, composables/useFlowEditor.ts,
// components/builder/TracePanel.vue, components/builder/form/FunctionForm.vue):
// - selecting a saved step leaves the TAQ saved;
// - Delete/Backspace removes a step only from the canvas, never from a field;
// - the run banner says Running until the run settles;
// - in a failed run only the step that failed reads as failed;
// - another TAQ opens without the last run's trace;
// - a run the server refuses says why;
// - a TAQ never saved offers no Run.
//
// What each would have caught:
// - the step form wrote its inputs' defaults on open, so Undo lit up;
// - Backspace in the step form's select deleted the step;
// - "Completed" showed while the run was still going;
// - every step of a failed run showed the run's error;
// - the trace of one TAQ tinted the next one opened from the sidebar;
// - a refused run toasted a generic message;
// - Run sat on a new TAQ whose ID was still '0'.
//
// Three TAQs are made through the API and deleted afterwards. All start off;
// their steps notify the e2e administrator, and in the first one a second
// step notifies a user that does not exist, so its run fails at that step.

const NAMES = ['e2e-builder-majors-a', 'e2e-builder-majors-b', 'e2e-builder-majors-c']

const ids: string[] = []
let me = ''

const notify = (stepID: string, name: string, recipient: string, ref = 'notificationSend') => ({
  stepID,
  handle: `step_${stepID}`,
  meta: { short: name },
  kind: 'function',
  ref,
  arguments: [
    { argumentName: 'recipient', value: recipient, type: 'ID' },
    { argumentName: 'title', value: 'Hello', type: 'String' },
  ],
})

const taq = (name: string, second: ReturnType<typeof notify>) => ({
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
    notify('2', 'Tell me', me),
    second,
    { stepID: '4', handle: 'step_4', kind: 'termination', ref: 'termination', arguments: [] },
  ],
  paths: [
    { parentID: '1', childID: '2' },
    { parentID: '2', childID: '3' },
    { parentID: '3', childID: '4' },
  ],
})

test.beforeAll(async ({ api }) => {
  const users = await api.system('userList', { email: process.env.E2E_USER })
  me = (users.set || users.response?.set)[0].userID
  const taqs = [
    taq(NAMES[0], notify('3', 'Tell nobody', '1')),
    taq(NAMES[1], notify('3', 'Tell me again', me)),
    // notificationSendRecord has inputs with defaults that the step does not store.
    taq(NAMES[2], notify('3', 'Tell me about a record', me, 'notificationSendRecord')),
  ]
  for (const t of taqs) ids.push((await api.automation('ngAutomationCreate', t)).automationID)
})

test.afterAll(async ({ api }) => {
  for (const automationID of ids) await api.automation('ngAutomationDelete', { automationID })
})

const steps = (page: Page) => page.locator('.vue-flow__node-step')

async function open(page: Page, i = 0) {
  await page.goto(`/taq/builder/${ids[i]}`)
  await expect(steps(page)).toHaveCount(2, { timeout: 30000 })
}

async function startRun(page: Page) {
  await byTestId(page, 'taq-run').click()
  const scope = page.getByRole('dialog')
  const status = byTestId(page, 'taq-trace-status')
  await expect(scope.or(status)).toBeVisible({ timeout: 30000 })
  if (await scope.isVisible()) await scope.getByRole('button', { name: 'Run', exact: true }).click()
}

test('selecting a saved step leaves the TAQ saved', async ({ page }) => {
  await open(page, 2)
  await steps(page).filter({ hasText: 'Tell me about a record' }).click()
  // The default shows without being written.
  await expect(page.locator('.right-sidebar').getByText('Same Tab')).toBeVisible()
  await expect(byTestId(page, 'taq-undo')).toBeDisabled()
})

test('Backspace in a step field does not delete the step', async ({ page }) => {
  await open(page, 2)
  await steps(page).filter({ hasText: 'Tell me about a record' }).click()
  const select = page.locator('.right-sidebar [role=combobox]').first()
  await select.click()
  await page.keyboard.press('Escape')
  await expect(select).toBeFocused()
  await page.keyboard.press('Backspace')
  await expect(steps(page)).toHaveCount(2)
})

test('a failed run: running banner, the failing step alone, and a clean next TAQ', async ({
  page,
}) => {
  await open(page)
  let release!: () => void
  const held = new Promise<void>(resolve => (release = resolve))
  await page.route('**/ng-automation/*/exec**', async route => {
    await held
    await route.continue()
  })

  await startRun(page)
  const status = byTestId(page, 'taq-trace-status')
  await expect(status).toContainText('Running')
  await expect(status).not.toContainText('Completed')
  release()
  await expect(status).toContainText('Failed', { timeout: 30000 })

  await steps(page).filter({ hasText: 'Tell me' }).first().click()
  const panel = page.locator('h4', { hasText: 'Tell me' }).locator('xpath=../../..')
  await expect(panel).toContainText('Completed')
  await steps(page).filter({ hasText: 'Tell nobody' }).click()
  const failing = page.locator('h4', { hasText: 'Tell nobody' }).locator('xpath=../../..')
  await expect(failing).toContainText('Failed')

  await page.locator('header button').first().click()
  await page.locator('.p-drawer').getByText(NAMES[1]).click()
  await expect(page.locator('#topbar-title')).toContainText(NAMES[1], { timeout: 30000 })
  await expect(status).toBeHidden()
})

test('a run the server refuses says why', async ({ page }) => {
  await open(page, 1)
  await page.route('**/ng-automation/*/exec**', route =>
    route.fulfill({
      status: 200,
      contentType: 'application/json',
      body: JSON.stringify({ error: { message: 'You are not allowed to run this TAQ' } }),
    }),
  )
  await startRun(page)
  await expect(page.getByText('You are not allowed to run this TAQ')).toBeVisible()
})

test('a TAQ never saved offers no Run', async ({ page }) => {
  await page.goto('/taq/builder')
  await expect(page.getByText('Start by adding a trigger')).toBeVisible({ timeout: 30000 })
  await page.getByRole('button', { name: 'Add Trigger' }).click()
  const picker = page.getByRole('dialog')
  await picker.locator('input').first().fill('manual')
  await picker
    .getByText(/manual/i)
    .nth(1)
    .click()
  await expect(page.locator('.vue-flow__node-trigger')).toHaveCount(1)
  await expect(byTestId(page, 'taq-run')).toHaveCount(0)
})

test('a TAQ of a published project version can be read and run, not edited', async ({ page }) => {
  // The TAQ reads as belonging to project 100, whose version is published.
  await page.route(`**/ng-automation/${ids[1]}`, async route => {
    if (route.request().method() !== 'GET') return route.continue()
    const response = await route.fetch()
    const body = await response.json()
    body.response.projectID = '100'
    await route.fulfill({ response, json: body })
  })
  await page.route('**/system/projects/100', route =>
    route.fulfill({ json: { response: { projectID: '100', status: 'published', name: 'P' } } }),
  )

  await open(page, 1)
  await expect(byTestId(page, 'taq-read-only')).toBeVisible()
  await expect(byTestId(page, 'taq-run')).toBeVisible()
  await expect(page.locator('.edge-button')).toHaveCount(0)
  await expect(steps(page).locator('.pi-ellipsis-v')).toHaveCount(0)
  await expect(byTestId(page, 'taq-undo')).toHaveCount(0)
  await expect(page.locator('label[for="taq-run-as"] ~ .p-select')).toHaveClass(/p-disabled/)

  await steps(page).filter({ hasText: 'Tell me again' }).click()
  await expect(byTestId(page, 'taq-step-settings')).toHaveAttribute('inert', '')
  await expect(page.getByRole('button', { name: 'Delete Step' })).toHaveCount(0)

  await page.locator('#topbar-title').click()
  const settings = page.getByRole('dialog')
  await expect(settings).toBeVisible()
  await expect(settings.getByRole('button', { name: 'Apply' })).toHaveCount(0)
})
