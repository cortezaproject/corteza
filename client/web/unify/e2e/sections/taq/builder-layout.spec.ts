import { byTestId, expect, test } from '../../fixtures'

// Contract under test (utils/taq-parser.ts applyDagreLayout,
// composables/useFlowEditor.ts setNodeHeights, views/Builder.vue,
// components/flow/StepNode.vue):
// - a step's long name wraps in full rather than ending in an ellipsis;
// - the step below a tall one keeps the gap a short one would have;
// - a step with no description has its name centred on its icon;
// - laying out by rendered height leaves the TAQ saved.
//
// What each would have caught:
// - names were cut off with an ellipsis;
// - a wrapped node crowded or covered the node under it;
// - a name with no description under it sat above the icon's centre;
// - the second layout pass counted as an edit and lit up Undo.
//
// One TAQ is made through the API and deleted afterwards. It is off, its
// trigger is manual, and its first step has a name long enough to wrap.

const NAME = 'e2e-builder-layout'
const LONG = 'Tell the on-call engineer and the account owner that a customer escalated this ticket'

let id = ''

const step = (stepID: string, short: string) => ({
  stepID,
  handle: `step_${stepID}`,
  meta: { short },
  kind: 'function',
  ref: 'notificationSend',
  arguments: [],
})

test.beforeAll(async ({ api }) => {
  const created = await api.automation('ngAutomationCreate', {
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
      step('2', LONG),
      step('3', 'Short'),
      { stepID: '4', handle: 'step_4', kind: 'termination', ref: 'termination', arguments: [] },
    ],
    paths: [
      { parentID: '1', childID: '2' },
      { parentID: '2', childID: '3' },
      { parentID: '3', childID: '4' },
    ],
  })
  id = created.automationID
})

test.afterAll(async ({ api }) => {
  if (id) await api.automation('ngAutomationDelete', { automationID: id })
})

test('a long step name wraps and the step below keeps its gap', async ({ page }) => {
  await page.goto(`/taq/builder/${id}`)
  const steps = page.locator('.vue-flow__node-step')
  await expect(steps).toHaveCount(2, { timeout: 30000 })

  const tall = steps.filter({ hasText: 'on-call engineer' })
  const short = steps.filter({ hasText: 'Short' })
  await expect(tall).toContainText(LONG)

  // The tall node is laid out by its own height: the gap below it matches the
  // gap above it, under a node of ordinary height.
  const gaps = async () => {
    const [t, a, b] = await Promise.all([
      page.locator('.vue-flow__node-trigger').boundingBox(),
      tall.boundingBox(),
      short.boundingBox(),
    ])
    return { above: a!.y - (t!.y + t!.height), below: b!.y - (a!.y + a!.height) }
  }
  await expect
    .poll(async () => {
      const { above, below } = await gaps()
      return above > 0 && Math.abs(above - below) <= 2
    })
    .toBe(true)
  expect((await tall.boundingBox())!.height).toBeGreaterThan((await short.boundingBox())!.height)

  await expect(byTestId(page, 'taq-undo')).toBeDisabled()
})

test('a step with no description has its name centred on its icon', async ({ page }) => {
  await page.goto(`/taq/builder/${id}`)
  const short = page.locator('.vue-flow__node-step').filter({ hasText: 'Short' })
  await expect(short).toBeVisible({ timeout: 30000 })

  const middle = async (part: string) => {
    const box = (await short.locator(`[data-node-part="${part}"]`).boundingBox())!
    return box.y + box.height / 2
  }
  await expect
    .poll(async () => Math.abs((await middle('name')) - (await middle('icon'))))
    .toBeLessThanOrEqual(1)
})
