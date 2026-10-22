import { expect, test } from '../../fixtures'

// Contract under test: sections/admin/views/automation/Session — one list of
// the runs of both engines, filtered from the route, a TAQ run opening its own
// page that names the trigger it started from, and a running TAQ run stopped
// from it.

const STAMP = Date.now()
const NAME = `e2e runs ${STAMP}`

test.describe.serial('automation runs', () => {
  let automationID = ''
  let runID = ''
  let longID = ''

  test.beforeAll(async ({ api }) => {
    const taq = await api.automation('ngAutomationCreate', {
      handle: `e2e_runs_${STAMP}`,
      enabled: true,
      meta: { short: NAME },
      triggers: [
        {
          handle: 'run',
          enabled: true,
          resourceType: 'automation:trigger:agentic',
          eventType: 'onAgentic',
          meta: { short: 'Run' },
        },
      ],
    })
    automationID = taq.automationID

    await api.automation('ngAutomationExec', { automationID })
    const { set } = await api.automation('runList', { automationID })
    expect(set).toHaveLength(1)
    runID = set[0].runID
  })

  test.afterAll(async ({ api }) => {
    if (automationID) await api.automation('ngAutomationDelete', { automationID })
    if (longID) {
      // a run the test left going would count on for minutes
      const { set } = await api.automation('runList', { automationID: longID, status: ['running'] })
      for (const r of set) {
        await api
          .automation('ngAutomationStopExecution', { automationID: longID, executionID: r.runID })
          .catch(() => {})
      }
      await api.automation('ngAutomationDelete', { automationID: longID })
    }
  })

  test('the list filters to one TAQ from the route and names its run', async ({ page }) => {
    await page.goto(`/admin/automation/sessions?kind=taq&automationID=${automationID}`)

    const rows = page.locator('tbody tr')
    await expect(rows).toHaveCount(1, { timeout: 30000 })
    await expect(rows.first()).toContainText(NAME)
    await expect(rows.first()).toContainText('TAQ')
    await expect(rows.first()).toContainText('Completed')
  })

  test('a TAQ run opens its own page', async ({ page }) => {
    await page.goto(`/admin/automation/sessions?kind=taq&automationID=${automationID}`)
    await page.locator('tbody tr').first().locator('td').nth(2).click()

    await expect(page).toHaveURL(new RegExp(`/admin/automation/sessions/taq/${runID}$`))
    await expect(page.getByText(runID)).toBeVisible()
    await expect(page.locator('[data-test-id="taq-run-trigger"]')).toContainText('Run')
    await expect(page.getByRole('link', { name: NAME })).toHaveAttribute(
      'href',
      new RegExp(`/admin/automation/taq/.*${automationID}`),
    )
    await expect(page.getByRole('button', { name: 'Stop run' })).toHaveCount(0)
  })

  test('a running TAQ run is stopped from its page', async ({ page, api }) => {
    const taq = await api.automation('ngAutomationCreate', {
      handle: `e2e_runs_long_${STAMP}`,
      enabled: true,
      meta: { short: `${NAME} long` },
      triggers: [
        {
          triggerID: '101',
          handle: 'run',
          enabled: true,
          resourceType: 'automation:trigger:agentic',
          eventType: 'onAgentic',
          meta: { short: 'Run' },
        },
      ],
      steps: [
        {
          stepID: '1',
          handle: 'count',
          kind: 'iterator',
          ref: 'loopSequence',
          meta: { short: 'Count' },
          arguments: [
            { argumentName: 'first', value: '1', type: 'Integer' },
            { argumentName: 'last', value: '500000000', type: 'Integer' },
          ],
        },
      ],
      paths: [{ parentID: '101', childID: '1' }],
    })
    longID = taq.automationID

    // the run waits for its end, which only the stop brings
    const ended = api.automation('ngAutomationExec', { automationID: longID })

    let longRun = ''
    await expect(async () => {
      const { set } = await api.automation('runList', { automationID: longID, status: ['running'] })
      expect(set).toHaveLength(1)
      longRun = set[0].runID
    }).toPass({ timeout: 15000 })

    await page.goto(`/admin/automation/sessions/taq/${longRun}`)
    await expect(page.getByText('Running', { exact: true })).toBeVisible({ timeout: 30000 })
    await page.getByRole('button', { name: 'Stop run' }).click()

    await expect(page.getByText('Cancelled', { exact: true })).toBeVisible({ timeout: 15000 })
    await expect(page.getByRole('button', { name: 'Stop run' })).toHaveCount(0)
    expect((await ended).status).toBe('cancelled')
  })
})
