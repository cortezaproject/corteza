import type { Page } from '@playwright/test'
import { byTestId, expect, test } from '../../fixtures'

// Contract under test (views/Builder.vue, components/flow/IssueBadge.vue,
// utils/taq-issues.ts, views/List.vue):
// - a TAQ with issues says how many in the builder's toolbar;
// - the list behind it names the step each issue is on, and picking a row
//   selects that step;
// - the step an issue is on carries a badge;
// - the TAQ list says the TAQ has issues.
//
// What each would have caught:
// - the builder said nothing about a TAQ the server refuses to run;
// - an issue's row named no step, or picking it opened nothing;
// - no node told which step was broken;
// - only Admin's TAQ list showed the issues, not the section's own.
//
// One TAQ is made through the API and deleted afterwards. It is on, so the
// list's default filter shows it, its trigger is manual, and its one step
// calls a function that does not exist.

const NAME = 'e2e-builder-issues'

let id = ''

test.beforeAll(async ({ api }) => {
  const created = await api.automation('ngAutomationCreate', {
    meta: { short: NAME, description: '' },
    enabled: true,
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
        meta: { short: 'Look it up' },
        kind: 'function',
        ref: 'noSuchFunction',
        arguments: [],
      },
      { stepID: '3', handle: 'step_3', kind: 'termination', ref: 'termination', arguments: [] },
    ],
    paths: [
      { parentID: '1', childID: '2' },
      { parentID: '2', childID: '3' },
    ],
  })
  id = created.automationID
})

test.afterAll(async ({ api }) => {
  if (id) await api.automation('ngAutomationDelete', { automationID: id })
})

const steps = (page: Page) => page.locator('.vue-flow__node-step')

test('the builder shows the issues and the step they are on', async ({ page }) => {
  await page.goto(`/taq/builder/${id}`)
  await expect(steps(page)).toHaveCount(1, { timeout: 30000 })

  const pill = byTestId(page, 'taq-issues')
  await expect(pill).toContainText('1 issue')

  await expect(steps(page).locator('[data-test-id="taq-node-issues"]')).toBeVisible()

  await pill.click()
  const list = byTestId(page, 'taq-issues-list')
  const row = list.getByRole('button', { name: /Look it up/ })
  await expect(row).toContainText('noSuchFunction')
  await row.click()
  await expect(steps(page)).toHaveClass(/selected/)
  await expect(page.locator('.right-sidebar')).toBeVisible()
})

test('the TAQ list says the TAQ has issues', async ({ page }) => {
  await page.goto('/taq')
  const row = page.getByRole('row').filter({ hasText: NAME })
  await expect(row.locator('[data-test-id="taq-list-issues"]')).toContainText('1 issue', {
    timeout: 30000,
  })
})
