import { byTestId, expect, test } from '../../fixtures'

// Contract under test (views/Builder.vue, components/flow/TriggerNode.vue,
// composables/useFlowEditor.ts):
// - the "Add trigger" card beside the trigger adds another trigger, and it
//   starts what the first trigger starts;
// - once there are two, a step's trigger reference reads whichever trigger
//   started the run (the `global` scope), and Save keeps both triggers;
// - where the triggers' lanes meet, the + below the join puts a step that
//   every lane leads into; a lane's own + puts a step only that trigger runs;
// - Run asks which trigger to start from, and the run follows that trigger's
//   lane: the banner names it, the other trigger and its lane stay unlit.
//
// What it would have caught:
// - a second trigger left unconnected, so the server reported an ambiguous
//   entry and the TAQ never registered;
// - a step still naming the first trigger, which fails every run the second
//   trigger starts;
// - a step meant for every trigger hung on one lane, so the other triggers'
//   runs skip it;
// - a builder run that always started from the first trigger, so the second
//   trigger's lane could never be tried.
//
// Three TAQs are made through the API and deleted afterwards. They start off,
// and their steps notify the e2e administrator.

const NAME = 'e2e-builder-triggers'

let automationID = ''
let lanesID = ''
let runsID = ''

const manual = (triggerID: string, short: string) => ({
  triggerID,
  handle: `trigger_${triggerID}`,
  meta: { short },
  enabled: true,
  resourceType: 'compose:record',
  eventType: 'onManual',
  constraints: [],
})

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
          { argumentName: 'description', scope: 'trigger_1', expr: 'record', type: 'String' },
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

  const lanes = await api.automation('ngAutomationCreate', {
    meta: { short: `${NAME}-lanes`, description: '' },
    enabled: false,
    triggers: [manual('1', 'From the list'), manual('4', 'From the record')],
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
      { parentID: '4', childID: '2' },
      { parentID: '2', childID: '3' },
    ],
  })
  lanesID = lanes.automationID

  const users = await api.system('userList', { email: process.env.E2E_USER })
  const me = (users.set || users.response?.set)[0].userID
  const tellMe = (stepID: string, short: string) => ({
    stepID,
    handle: `step_${stepID}`,
    meta: { short },
    kind: 'function',
    ref: 'notificationSend',
    arguments: [
      { argumentName: 'recipient', value: me, type: 'ID' },
      { argumentName: 'title', value: 'Hello', type: 'String' },
    ],
  })
  const runs = await api.automation('ngAutomationCreate', {
    meta: { short: `${NAME}-runs`, description: '' },
    enabled: false,
    triggers: [manual('1', 'From the list'), manual('4', 'From the record')],
    steps: [
      tellMe('2', 'Tell everyone'),
      tellMe('5', 'Tell the record'),
      { stepID: '3', handle: 'step_3', kind: 'termination', ref: 'termination', arguments: [] },
    ],
    paths: [
      { parentID: '1', childID: '2' },
      { parentID: '4', childID: '5' },
      { parentID: '5', childID: '2' },
      { parentID: '2', childID: '3' },
    ],
  })
  runsID = runs.automationID
})

test.afterAll(async ({ api }) => {
  if (automationID) await api.automation('ngAutomationDelete', { automationID })
  if (lanesID) await api.automation('ngAutomationDelete', { automationID: lanesID })
  if (runsID) await api.automation('ngAutomationDelete', { automationID: runsID })
})

async function pickNotification(page: import('@playwright/test').Page) {
  const picker = page.getByRole('dialog')
  await picker.locator('input').first().fill('Send Notification')
  await picker.getByText('Send Notification', { exact: true }).first().click()
  await expect(picker).toBeHidden()
}

test('an added trigger starts the same flow and is saved with the first', async ({ page, api }) => {
  await page.goto(`/taq/builder/${automationID}`)
  await expect(page.locator('.vue-flow__node-trigger')).toHaveCount(1, { timeout: 30000 })

  await byTestId(page, 'taq-add-trigger').click()
  const picker = page.getByRole('dialog')
  await picker.locator('input').first().fill('Manual')
  await picker.getByText('Manual', { exact: true }).first().click()

  await expect(page.locator('.vue-flow__node-trigger')).toHaveCount(2)
  // both triggers lead into the step: two edges end at it
  await expect(page.locator('.vue-flow__edge[data-id$="_step_2"]')).toHaveCount(2)

  await byTestId(page, 'taq-save').click()

  await expect
    .poll(async () => {
      const saved = await api.automation('ngAutomationRead', { automationID })
      return {
        triggers: saved.triggers?.length,
        intoStep: saved.paths?.filter((p: { childID: string }) => p.childID === '2').length,
        scope: saved.steps
          ?.find((s: { stepID: string }) => s.stepID === '2')
          ?.arguments?.find((a: { argumentName: string }) => a.argumentName === 'description')
          ?.scope,
        issues: saved.issues?.length ?? 0,
      }
    })
    .toEqual({ triggers: 2, intoStep: 2, scope: 'global', issues: 0 })

  await page.reload()
  await expect(page.locator('.vue-flow__node-trigger')).toHaveCount(2, { timeout: 30000 })
})

test('a step for every trigger goes where the lanes meet, a lane step on one trigger', async ({
  page,
  api,
}) => {
  await page.goto(`/taq/builder/${lanesID}`)
  await expect(page.locator('.vue-flow__node-trigger')).toHaveCount(2, { timeout: 30000 })
  await expect(byTestId(page, 'taq-lane-add')).toHaveCount(2)

  // one trigger: the "From the record" lane gets a step of its own
  await page.getByRole('button', { name: /only for From the record/ }).click()
  await pickNotification(page)

  // every trigger: both lanes now lead into the new step, and it into step 2
  await byTestId(page, 'taq-add-for-every-trigger').click()
  await pickNotification(page)

  await byTestId(page, 'taq-save').click()

  await expect
    .poll(async () => {
      const saved = await api.automation('ngAutomationRead', { automationID: lanesID })
      return saved.steps?.length
    })
    .toBe(4)

  const saved = await api.automation('ngAutomationRead', { automationID: lanesID })
  const parents = (id: string) =>
    saved.paths
      .filter((p: { childID: string }) => p.childID === id)
      .map((p: { parentID: string }) => p.parentID)
      .sort()

  // step 2 follows one new step, the join; trigger 1 runs straight into it,
  // trigger 4 through a step of its own
  const [join] = parents('2')
  expect(parents('2')).toHaveLength(1)
  const lane = parents(join).find((id: string) => id !== '1')!
  expect(parents(join)).toEqual(['1', lane].sort())
  expect(parents(lane)).toEqual(['4'])

  await page.reload()
  await expect(page.locator('.vue-flow__node-step')).toHaveCount(3, { timeout: 30000 })
  await expect(byTestId(page, 'taq-add-for-every-trigger')).toHaveCount(1)
})

test('Run starts from the picked trigger and lights only its lane', async ({ page, api }) => {
  await page.goto(`/taq/builder/${runsID}`)
  const triggers = page.locator('.vue-flow__node-trigger')
  await expect(triggers).toHaveCount(2, { timeout: 30000 })

  await byTestId(page, 'taq-run').click()
  const scope = page.getByRole('dialog')
  await expect(scope.locator('[data-test-id="taq-run-start-from"]')).toBeVisible({ timeout: 30000 })
  await expect(scope.locator('#taq-run-start-trigger_1')).toBeChecked()
  await scope.getByText('From the record', { exact: true }).click()
  await scope.getByRole('button', { name: 'Run', exact: true }).click()

  const status = byTestId(page, 'taq-trace-status')
  await expect(status).toContainText('Completed', { timeout: 30000 })
  await expect(byTestId(page, 'taq-trace-started-by')).toHaveText('Started by From the record')

  const node = (text: string) => page.locator('.vue-flow__node').filter({ hasText: text })
  await expect(node('From the list').locator('.flow-node')).toHaveClass(/opacity-40/)
  await expect(node('From the record').locator('.flow-node')).not.toHaveClass(/opacity-40/)
  await expect(node('Tell the record').locator('.flow-node')).not.toHaveClass(/opacity-40/)
  await expect(node('Tell everyone').locator('.flow-node')).not.toHaveClass(/opacity-40/)

  const executions = await api.automation('ngAutomationExecutions', { automationID: runsID })
  const latest = (executions.response || executions)[0]
  expect(latest.entryPoint).toBe('trigger_4')
})
