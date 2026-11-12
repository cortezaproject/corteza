import type { Page } from '@playwright/test'
import { appReady, byTestId, expect, test } from '../../fixtures'

// The Compliance application (compliance/views/ComplianceShell.vue): one
// project's Comply records as a ring per regime by status with what is still
// to do, the items sourced and those needing a person, the latest activity
// and the deadlines, overdue first. A project's Operations menu opens it, and
// the Service Desk no longer carries it. A record opens in Comply; with every
// project picked, the dashboard asks for one.
//
// The project and its records are made and removed here, through the API as
// the e2e administrator, who owns the project.

const STAMP = Date.now()
const DAY = 24 * 60 * 60 * 1000
const at = (days: number) => new Date(Date.now() + days * DAY).toISOString()

test.describe.serial('the Compliance dashboard', () => {
  let projectID = ''
  const ids: Record<string, string> = {}

  const dashboard = (section = 'overview') => `/compliance/${section}?project=${projectID}`

  // A first load can end on the home page; go again until `marker` shows.
  const open = async (page: Page, path: string, marker: string) => {
    await expect(async () => {
      if (!page.url().includes(path)) await page.goto(path)
      await expect(byTestId(page, marker)).toBeVisible({ timeout: 10000 })
    }).toPass({ timeout: 60000 })
  }

  test.beforeAll(async ({ api }) => {
    const project = await api.system('projectCreate', {
      handle: `e2e_compliance_${STAMP}`,
      meta: { short: `e2e Compliance ${STAMP}` },
    })
    projectID = project.projectID

    const generate = async (regime: string, obligation: string, dueAt?: string) =>
      (
        await api.system('projectSubmissionCreate', {
          projectID,
          regime,
          obligation,
          ...(dueAt ? { dueAt } : {}),
        })
      ).submissionID

    // Sent to the regulator: in review, then submitted.
    ids.sent = await generate('eu_ai_act', 'art4')
    for (let i = 0; i < 2; i++)
      await api.system('projectSubmissionAdvance', { projectID, submissionID: ids.sent })
    // Owed: one due in three days, one in ten.
    ids.soon = await generate('eu_ai_act', 'annex4', at(3))
    ids.later = await generate('eu_ai_act', 'art73', at(10))
    // Past its date, so it reads overdue.
    ids.late = await generate('gdpr', 'gdpr_breach', at(-2))
  })

  test.afterAll(async ({ api }) => {
    // Best-effort: an e2e- leftover is noise, not a failure.
    if (projectID) await api.system('projectDelete', { projectID }).catch(() => {})
  })

  test('rings each regime by status around what is still to do', async ({ page }) => {
    await open(page, dashboard(), 'compliance-overview')

    await expect(byTestId(page, 'compliance-card-euAiAct-todo')).toHaveText('2')
    await expect(byTestId(page, 'compliance-card-euAiAct-submitted')).toContainText('1')
    await expect(byTestId(page, 'compliance-card-euAiAct-drafted')).toContainText('2')
    await expect(byTestId(page, 'compliance-card-gdpr-todo')).toHaveText('1')
    await expect(byTestId(page, 'compliance-card-gdpr-overdue')).toContainText('1')
    await expect(byTestId(page, 'compliance-card-iso42001-todo')).toHaveText('—')

    await expect(byTestId(page, 'compliance-stat-records')).toHaveText('4')
    await expect(byTestId(page, 'compliance-activity-0')).toBeVisible()
    await expect(byTestId(page, 'section-count-euAiAct')).toHaveText('3')
    await expect(byTestId(page, 'section-count-deadlines')).toHaveText('3')
  })

  test('lists the deadlines overdue first, then soonest first', async ({ page }) => {
    await open(page, dashboard(), 'compliance-deadlines')
    const rows = byTestId(page, 'compliance-deadlines').locator('[data-test-id^="compliance-row-"]')
    await expect(rows).toHaveCount(3)
    const order = await rows.evaluateAll(els => els.map(e => e.getAttribute('data-test-id')))
    expect(order).toEqual([
      `compliance-row-${ids.late}`,
      `compliance-row-${ids.soon}`,
      `compliance-row-${ids.later}`,
    ])
    await expect(byTestId(page, `compliance-status-${ids.late}`)).toHaveText('Overdue')
  })

  test('a ring opens its regime, and a record opens in Comply', async ({ page }) => {
    await open(page, dashboard(), 'compliance-card-euAiAct')
    await byTestId(page, 'compliance-card-euAiAct').click()
    await expect(page).toHaveURL(/\/compliance\/euAiAct\?/)
    const list = byTestId(page, 'compliance-list-euAiAct')
    await expect(list.locator('[data-test-id^="compliance-row-"]')).toHaveCount(3)
    await expect(byTestId(page, 'compliance-open-comply')).toBeVisible()

    await byTestId(page, `compliance-row-${ids.soon}`).click()
    await expect(page).toHaveURL(new RegExp(`/comply/euAiAct\\?panel=${ids.soon}`))
    await expect(byTestId(page, 'comply-report')).toBeVisible()
  })

  test('is an application of its own, opened from a project Operations menu', async ({ page }) => {
    await open(page, `/desk?project=${projectID}`, 'desk-shell')
    await expect(byTestId(page, 'desk-mode-compliance')).toHaveCount(0)

    await open(page, `/projects/${projectID}/setup`, 'topbar-operations')
    await byTestId(page, 'topbar-operations').click()
    await expect(byTestId(page, 'topbar-operations-desk')).toHaveAttribute(
      'href',
      new RegExp(`/desk\\?project=${projectID}$`),
    )
    const [tab] = await Promise.all([
      page.context().waitForEvent('page'),
      byTestId(page, 'topbar-operations-compliance').click(),
    ])
    await expect(page).toHaveURL(new RegExp(`/projects/${projectID}/setup`))
    await expect(tab).toHaveURL(new RegExp(`/compliance/overview\\?project=${projectID}$`))
    await appReady(tab)
    await expect(byTestId(tab, 'compliance-overview')).toBeVisible()

    await byTestId(tab, 'app-selector').click()
    await expect(
      tab.locator('[data-test-id="app-tile-description"]', {
        hasText: 'What each project owes its regulators',
      }),
    ).toBeVisible()
  })

  test('asks for a project when every project is picked', async ({ page }) => {
    await open(page, '/compliance', 'compliance-pick')
    await expect(byTestId(page, 'compliance-overview')).toHaveCount(0)
  })
})
