import type { Page } from '@playwright/test'
import { byTestId, expect, shot, test } from '../../fixtures'

// Comply › United Kingdom (sections/project/components/comply): every project
// sees the 15 evidence areas, each answering to one of nine regulators. The
// "Answers to" band counts each regulator's areas, dots the ones with a
// record needing a person, and picking one narrows both lists through the
// same regulator filter the Filter popover holds. A record names its
// regulator and why it is in scope, and is evidenced and then assured. The
// Compliance dashboard rings the regime.
//
// The project, its AI system and its records are made and removed here,
// through the API as the e2e administrator, who owns the project.

const STAMP = Date.now()
const SYSTEM = `Hiring screener ${STAMP}`

test.describe.serial('UK evidence records', () => {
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
      handle: `e2e_comply_uk_${STAMP}`,
      meta: { name: `e2e Comply UK ${STAMP}` },
    })
    projectID = project.projectID
    await api.system('projectAiSystemCreate', {
      projectID,
      handle: `screener_${STAMP}`,
      name: SYSTEM,
      intendedPurpose: 'Ranks job applicants for a recruiter to review.',
    })
    // An equality record still auto-drafted, so EHRC needs a person.
    await api.system('projectSubmissionCreate', { projectID, regime: 'uk', obligation: 'uk_eqia' })
  })

  test.afterAll(async ({ api }) => {
    // Best-effort: an e2e- leftover is noise, not a failure.
    if (projectID) await api.system('projectDelete', { projectID }).catch(() => {})
  })

  test('the band narrows both lists to one regulator', async ({ page }) => {
    await open(page, `/projects/${projectID}/comply/uk`, 'comply-page')
    await expect(byTestId(page, 'comply-context')).toContainText(
      'Pro-innovation framework · five cross-cutting principles · 15 evidence areas across 9 regulators',
    )
    await expect(byTestId(page, 'comply-view-obligations')).toHaveText('Evidence areas')

    await expect(byTestId(page, 'comply-regulator-all')).toHaveText('All 9 regulators')
    await expect(byTestId(page, 'comply-regulator-count-ico')).toHaveText('4')
    await expect(byTestId(page, 'comply-regulator-attention-ehrc')).toBeVisible()
    await expect(byTestId(page, 'comply-regulator-attention-ico')).toHaveCount(0)
    await expect(byTestId(page, 'comply-count')).toHaveText('1 of 1 record')

    await byTestId(page, 'comply-regulator-ico').click()
    await expect(byTestId(page, 'comply-regulator-ico')).toHaveAttribute('aria-pressed', 'true')
    await expect(byTestId(page, 'comply-regulator-remit')).toContainText(
      'Information Commissioner’s Office — Personal data',
    )
    await expect(byTestId(page, 'comply-count')).toHaveText('0 of 1 record')
    await expect(byTestId(page, 'comply-chip-regulator')).toContainText('ICO')
    await shot(page, 'comply-uk-band')

    await byTestId(page, 'comply-view-obligations').click()
    await expect(byTestId(page, 'comply-obl-count')).toHaveText('4 of 15 evidence areas')
    await expect(byTestId(page, 'comply-obl-chip-regulator')).toContainText('ICO')

    // Clearing the popover's chip clears the band.
    await byTestId(page, 'comply-obl-reset').click()
    await expect(byTestId(page, 'comply-obl-count')).toHaveText('15 of 15 evidence areas')
    await expect(byTestId(page, 'comply-regulator-all')).toHaveAttribute('aria-pressed', 'true')
  })

  test('a record answers to its regulator and is evidenced, then assured', async ({
    page,
    api,
  }) => {
    await open(page, `/projects/${projectID}/comply/uk`, 'comply-page')
    await byTestId(page, 'comply-view-obligations').click()
    await expect(byTestId(page, 'comply-obl-regulator-uk_notice')).toHaveText('ICO')
    await byTestId(page, 'comply-obl-generate-uk_notice').click()
    await expect(byTestId(page, 'comply-new-system')).toContainText(SYSTEM)
    await byTestId(page, 'comply-new-create').click()

    await expect(page).toHaveURL(/[?&]panel=\d+/)
    recordID = new URL(page.url()).searchParams.get('panel') || ''
    await expect(byTestId(page, 'comply-record-status')).toHaveText('Auto-drafted')
    await expect(byTestId(page, 'comply-record-regulator')).toHaveText('ICO')
    await expect(byTestId(page, 'comply-record-answers')).toHaveText(
      /^Answers to ICO · in scope because: .+/,
    )
    await shot(page, 'comply-uk-record')

    await byTestId(page, 'comply-record-tab-submission').click()
    await expect(byTestId(page, 'comply-record-tab-submission')).toContainText('Assurance')
    await expect(byTestId(page, 'comply-advance-button')).toHaveText('Send for review')
    await byTestId(page, 'comply-advance-button').click()
    await expect(byTestId(page, 'comply-advance-button')).toHaveText('Mark evidenced')
    await byTestId(page, 'comply-advance-button').click()
    await expect(byTestId(page, 'comply-record-status')).toHaveText('Evidenced')
    await expect(byTestId(page, 'comply-advance-button')).toHaveText('Mark assured')
    await byTestId(page, 'comply-advance-button').click()
    await expect(byTestId(page, 'comply-record-status')).toHaveText('Assured')
    await expect
      .poll(
        async () =>
          (await api.system('projectSubmissionRead', { projectID, submissionID: recordID })).status,
      )
      .toBe('ack')
  })

  test('the Compliance dashboard rings the UK records', async ({ page }) => {
    await open(page, `/desk/compliance/overview?project=${projectID}`, 'compliance-overview')
    await expect(byTestId(page, 'compliance-card-uk')).toContainText('United Kingdom')
    await expect(byTestId(page, 'compliance-card-uk-todo')).toHaveText('1')
    await expect(byTestId(page, 'compliance-card-uk-ack')).toContainText('1')
  })
})
