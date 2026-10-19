import { expect, test } from '../../fixtures'

// Contract under test: sections/admin/views/automation/Session — one list of
// the runs of both engines, filtered from the route, and a TAQ run opening its
// own read-only page.

const STAMP = Date.now()
const NAME = `e2e runs ${STAMP}`

test.describe.serial('automation runs', () => {
  let automationID = ''
  let runID = ''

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
    await expect(page.getByRole('link', { name: NAME })).toHaveAttribute(
      'href',
      new RegExp(`/admin/automation/taq/.*${automationID}`),
    )
  })
})
