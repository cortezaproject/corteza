import type { Page } from '@playwright/test'
import { byTestId, expect, test } from '../../fixtures'

// Contract under test (components/builder/form/inputs/registry.ts and the
// Script input it maps):
// - the scriptRun step's `source` argument is a `Script` input: the step's form
//   shows the first lines of the source and an Edit script button;
// - the script editor opens clean, tests the draft as a dry run and shows how
//   it ended, its log lines and its result;
// - Apply writes the draft into the step's `source`, which Save stores and a
//   reload reads back.
//
// What each would have caught:
// - an unmapped `Script` type falls back to a plain text box, and the step
//   loses its editor;
// - a dialog that writes the template into the step on opening starts dirty;
// - a test whose answer is read as an HTTP error never shows the run's logs;
// - an applied script the form does not emit is gone after a save.
//
// One TAQ is made through the API and deleted afterwards. It starts off, with
// one manual trigger and nothing but the end after it.

const NAME = 'e2e-script-step'
const STEP = 'Run script'
const LOG_LINE = 'hello from the e2e script'
const SCRIPT = [
  'async function exec (args, ctx) {',
  `  ctx.log.info('${LOG_LINE}')`,
  '  return { ok: true }',
  '}',
].join('\n')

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
        resourceType: 'system',
        eventType: 'onManual',
        constraints: [],
      },
    ],
    steps: [
      { stepID: '2', handle: 'step_2', kind: 'termination', ref: 'termination', arguments: [] },
    ],
    paths: [{ parentID: '1', childID: '2' }],
  })
  automationID = taq.automationID
})

test.afterAll(async ({ api }) => {
  if (automationID) await api.automation('ngAutomationDelete', { automationID })
})

/** The Script step in the picker, or why it cannot be added on this stack. */
async function addScriptStep(page: Page): Promise<string> {
  await page.locator('.edge-button button').first().click()
  const picker = page.getByRole('dialog')
  await expect(picker.locator('.node-item').first()).toBeVisible({ timeout: 30000 })

  await picker.getByRole('textbox').fill(STEP)
  const step = picker.locator('.node-item').filter({ hasText: STEP })
  if ((await step.count()) === 0) {
    return 'the construct catalog has no Run script step — this server registers no scriptRun'
  }

  await picker.getByText(STEP, { exact: true }).first().click()
  await expect(picker).toBeHidden()
  return ''
}

test('a script written and tested in the editor is applied to the step and saved', async ({
  page,
  api,
}) => {
  await page.goto(`/taq/builder/${automationID}`)
  await expect(page.locator('.vue-flow__node-trigger')).toHaveCount(1, { timeout: 30000 })

  const unavailable = await addScriptStep(page)
  test.skip(!!unavailable, unavailable)

  // An empty step: a hint and the button to the editor
  const input = byTestId(page, 'taq-script-input')
  await expect(input).toBeVisible({ timeout: 30000 })
  await expect(byTestId(page, 'taq-script-input-empty')).toBeVisible()

  await byTestId(page, 'taq-script-edit').click()
  const dialog = byTestId(page, 'taq-script-dialog')
  await expect(dialog).toBeVisible()
  const inDialog = (id: string) => dialog.locator(`[data-test-id="${id}"]`)

  // The template is in the editor, and opening it changed nothing
  const editor = inDialog('taq-script-editor').locator('.cm-content')
  await expect(editor).toContainText('async function exec (args, ctx)')
  await expect(inDialog('taq-script-apply')).toBeDisabled()

  // The helpers name what a script can call
  await inDialog('taq-script-tab-helpers').click()
  await expect(inDialog('taq-script-helpers')).toContainText('ctx.Compose.findRecords')
  await inDialog('taq-script-tab-script').click()

  await editor.click()
  await page.keyboard.press('ControlOrMeta+A')
  await page.keyboard.insertText(SCRIPT)
  await expect(inDialog('taq-script-apply')).toBeEnabled()

  // A dry run of the draft: how it ended, what it logged and returned
  await expect(inDialog('taq-script-test')).toContainText('nothing was saved')
  await inDialog('taq-script-test-run').click()
  await expect(inDialog('taq-script-test-status')).toHaveText('Completed', {
    timeout: 30000,
  })
  await expect(inDialog('taq-script-test-logs')).toContainText(LOG_LINE)
  await expect(inDialog('taq-script-test-result')).toContainText('"ok": true')

  await inDialog('taq-script-apply').click()
  await expect(dialog).toBeHidden()

  // The step's form shows the code it now runs
  const preview = byTestId(page, 'taq-script-input-preview')
  await expect(preview).toContainText(`ctx.log.info('${LOG_LINE}')`)
  await expect(preview).toContainText('return { ok: true }')

  await byTestId(page, 'taq-save').click()
  await expect
    .poll(
      async () => {
        const saved = await api.automation('ngAutomationRead', { automationID })
        const step = saved.steps?.find((s: { ref: string }) => s.ref === 'scriptRun')
        return step?.arguments?.find((a: { argumentName: string }) => a.argumentName === 'source')
          ?.value
      },
      { timeout: 30000 },
    )
    .toBe(SCRIPT)

  // Read back after a reload
  await page.reload()
  await page.locator('.vue-flow__node').filter({ hasText: STEP }).first().click()
  await expect(byTestId(page, 'taq-script-input-preview')).toContainText(
    `ctx.log.info('${LOG_LINE}')`,
    { timeout: 30000 },
  )
})
