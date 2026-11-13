import type { Page } from '@playwright/test'
import { byTestId, expect, shot, test } from '../../fixtures'

// Comply › NIST AI RMF (sections/project/components/comply): every project
// sees the 21 outcome areas, filed under the four functions and the profiles,
// and the Filter popover narrows them to one function. A record is numbered
// RMF-0001, documented and then verified. The United Kingdom is no regime:
// the frameworks list does not offer it. The Compliance dashboard rings NIST.
//
// The project, its AI system and its records are made and removed here,
// through the API as the e2e administrator, who owns the project.

const STAMP = Date.now()
const SYSTEM = `Hiring screener ${STAMP}`

test.describe.serial('NIST AI RMF records', () => {
  let projectID = ''
  let recordID = ''

  // A first load can end on the home page; go again until `marker` shows.
  const open = async (page: Page, path: string, marker: string) => {
    await expect(async () => {
      if (!page.url().includes(path)) await page.goto(path)
      await expect(byTestId(page, marker)).toBeVisible({ timeout: 10000 })
    }).toPass({ timeout: 60000 })
  }

  test.beforeAll(async ({ api }) => {
    const project = await api.system('projectCreate', {
      handle: `e2e_comply_nist_${STAMP}`,
      meta: { name: `e2e Comply NIST ${STAMP}` },
    })
    projectID = project.projectID
    await api.system('projectAiSystemCreate', {
      projectID,
      handle: `screener_${STAMP}`,
      name: SYSTEM,
      intendedPurpose: 'Ranks job applicants for a recruiter to review.',
    })
    // An impact record still auto-drafted, so the dashboard has one to do.
    await api.system('projectSubmissionCreate', {
      projectID,
      regime: 'nist_ai_rmf',
      obligation: 'nist_map_impacts',
    })
  })

  test.afterAll(async ({ api }) => {
    // Best-effort: an e2e- leftover is noise, not a failure.
    if (projectID) await api.system('projectDelete', { projectID }).catch(() => {})
  })

  test('the outcome areas narrow to one function', async ({ page }) => {
    await open(page, `/projects/${projectID}/comply/nistAiRmf`, 'comply-page')
    await expect(byTestId(page, 'comply-context')).toContainText(
      'NIST AI RMF 1.0 · GOVERN, MAP, MEASURE, MANAGE · 21 outcome areas',
    )
    await expect(byTestId(page, 'comply-view-obligations')).toHaveText('Outcome areas')
    await expect(byTestId(page, 'comply-count')).toHaveText('1 of 1 record')
    await expect(page.getByText('United Kingdom', { exact: true })).toHaveCount(0)

    await byTestId(page, 'comply-view-obligations').click()
    await expect(byTestId(page, 'comply-obl-count')).toHaveText('21 of 21 outcome areas')
    await byTestId(page, 'comply-obl-filter').click()
    await byTestId(page, 'comply-obl-filter-role-govern').locator('label').click()
    await expect(byTestId(page, 'comply-obl-count')).toHaveText('6 of 21 outcome areas')
    await expect(byTestId(page, 'comply-obl-nist_gv_policies')).toBeVisible()
    await expect(byTestId(page, 'comply-obl-nist_map_context')).toHaveCount(0)
    await shot(page, 'comply-nist-govern')
  })

  test('a record is documented, then verified', async ({ page, api }) => {
    await open(page, `/projects/${projectID}/comply/nistAiRmf`, 'comply-page')
    await byTestId(page, 'comply-view-obligations').click()
    await byTestId(page, 'comply-obl-generate-nist_gv_policies').click()
    await expect(byTestId(page, 'comply-new-system')).toContainText(SYSTEM)
    await byTestId(page, 'comply-new-create').click()

    await expect(page).toHaveURL(/[?&]panel=\d+/)
    recordID = new URL(page.url()).searchParams.get('panel') || ''
    await expect(byTestId(page, 'comply-record-status')).toHaveText('Auto-drafted')
    await shot(page, 'comply-nist-record')

    await byTestId(page, 'comply-record-tab-submission').click()
    await expect(byTestId(page, 'comply-record-tab-submission')).toContainText('Assurance')
    await expect(byTestId(page, 'comply-advance-button')).toHaveText('Send for review')
    await byTestId(page, 'comply-advance-button').click()
    await expect(byTestId(page, 'comply-advance-button')).toHaveText('Mark documented')
    await byTestId(page, 'comply-advance-button').click()
    await expect(byTestId(page, 'comply-record-status')).toHaveText('Documented')
    await expect(byTestId(page, 'comply-advance-button')).toHaveText('Mark verified')
    await byTestId(page, 'comply-advance-button').click()
    await expect(byTestId(page, 'comply-record-status')).toHaveText('Verified')
    const read = await api.system('projectSubmissionRead', { projectID, submissionID: recordID })
    expect(read.status).toBe('ack')
    expect(read.refNo).toBe(2)
  })

  test('the United Kingdom section opens no regime page', async ({ page }) => {
    await page.goto(`/projects/${projectID}/comply/uk`)
    await expect(byTestId(page, 'comply-context')).not.toContainText('United Kingdom')
    await expect(page.getByText('Pro-innovation framework')).toHaveCount(0)
  })

  test('the Compliance dashboard rings the NIST records', async ({ page }) => {
    await open(page, `/compliance/overview?project=${projectID}`, 'compliance-overview')
    await expect(byTestId(page, 'compliance-card-nistAiRmf')).toContainText('NIST AI RMF')
    await expect(byTestId(page, 'compliance-card-nistAiRmf-todo')).toHaveText('1')
    await expect(byTestId(page, 'compliance-card-nistAiRmf-ack')).toContainText('1')
    await expect(byTestId(page, 'compliance-card-uk')).toHaveCount(0)
  })
})
