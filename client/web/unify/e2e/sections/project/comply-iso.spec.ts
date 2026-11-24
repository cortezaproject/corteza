import type { Page } from '@playwright/test'
import { byTestId, expect, needs, pdfRendererDown, shot, test, type Api } from '../../fixtures'

// Comply › ISO 42001 (sections/project/components/comply): the owner of a
// project generates the AIMS scope record for an AI system from the
// requirements, reads it in the regime's own words — records, requirements,
// retention — exports it as a PDF, and approves it, then marks it audited,
// after which it reads only.
//
// The project and its AI system are made and removed here, through the API as
// the e2e administrator, who owns the project.

const STAMP = Date.now()
const SYSTEM = `Site monitor ${STAMP}`

test.describe.serial('an ISO/IEC 42001 record generated from the project', () => {
  let projectID = ''
  let recordID = ''

  // A first load can end on the home page; go again until `marker` shows.
  const open = async (page: Page, path: string, marker: string) => {
    await expect(async () => {
      if (!page.url().includes(path)) await page.goto(path)
      await expect(byTestId(page, marker)).toBeVisible({ timeout: 10000 })
    }).toPass({ timeout: 60000 })
  }

  const record = () => `/projects/${projectID}/comply/iso42001?panel=${recordID}`
  const stored = (api: Api) =>
    api.system('projectSubmissionRead', { projectID, submissionID: recordID })

  test.beforeAll(async ({ api }) => {
    const project = await api.system('projectCreate', {
      handle: `e2e_comply_iso_${STAMP}`,
      meta: { name: `e2e Comply ISO ${STAMP}` },
    })
    projectID = project.projectID
    await api.system('projectAiSystemCreate', {
      projectID,
      handle: `monitor_${STAMP}`,
      name: SYSTEM,
      intendedPurpose: 'Alerts site security to people on the premises after hours.',
    })
  })

  test.afterAll(async ({ api }) => {
    // Best-effort: an e2e- leftover is noise, not a failure.
    if (projectID) await api.system('projectDelete', { projectID }).catch(() => {})
  })

  test('the AIMS scope record is generated from the requirements', async ({ page }) => {
    await open(page, `/projects/${projectID}/comply/iso42001`, 'comply-page')
    await expect(byTestId(page, 'comply-context')).toContainText(
      'ISO/IEC 42001 AI management system',
    )
    await expect(byTestId(page, 'comply-view-submissions')).toHaveText('Records')
    await expect(byTestId(page, 'comply-empty')).toContainText('Pick a requirement in Requirements')

    await byTestId(page, 'comply-view-obligations').click()
    await expect(byTestId(page, 'comply-obl-count')).toHaveText('16 of 16 requirements')
    await byTestId(page, 'comply-obl-generate-iso_scope').click()
    await expect(byTestId(page, 'comply-new-obl-iso_scope')).toHaveAttribute('aria-checked', 'true')
    await expect(byTestId(page, 'comply-new-system')).toContainText(SYSTEM)
    await byTestId(page, 'comply-new-scope').fill('AIMS scope statement')
    await expect(byTestId(page, 'comply-new-create')).toHaveText('Generate record')
    await byTestId(page, 'comply-new-create').click()

    await expect(page).toHaveURL(/[?&]panel=\d+/)
    recordID = new URL(page.url()).searchParams.get('panel') || ''
    await expect(byTestId(page, 'comply-record-status')).toHaveText('Auto-drafted')
    await expect(byTestId(page, 'comply-record-tab-report')).toContainText('Record')
    await expect(byTestId(page, 'comply-coverage-count')).toHaveText(/^\d+ of 8$/)
    const scope = byTestId(page, 'comply-report').locator('[data-state]', {
      hasText: 'Role of the organization in the AI ecosystem',
    })
    await expect(scope).toHaveAttribute('data-state', /sourced|gap/)
    await shot(page, 'comply-iso-record')
  })

  test('the record exports as a PDF named by its AIMS ref', async ({ page }) => {
    test.skip(!recordID, 'nothing was generated')
    const down = await pdfRendererDown()
    needs(down, 'pdf')
    await open(page, record(), 'comply-report')
    const download = page.waitForEvent('download', { timeout: 30000 })
    await byTestId(page, 'comply-export').click()
    expect((await download).suggestedFilename()).toBe('AIMS-0001.pdf')
  })

  test('approved, then audited, it reads only', async ({ page, api }) => {
    test.skip(!recordID, 'nothing was generated')
    await open(page, record(), 'comply-report')
    await byTestId(page, 'comply-record-tab-submission').click()
    await expect(byTestId(page, 'comply-record-tab-submission')).toContainText('Retention')
    await expect(byTestId(page, 'comply-fact-reference')).toContainText('AIMS-0001')

    await byTestId(page, 'comply-advance-button').click()
    await expect(byTestId(page, 'comply-record-status')).toHaveText('In review')
    await expect(byTestId(page, 'comply-advance-button')).toHaveText('Approve record')
    await byTestId(page, 'comply-advance-button').click()
    await expect(byTestId(page, 'comply-record-status')).toHaveText('Approved')
    await expect(byTestId(page, 'comply-advance-note')).toContainText(
      'sampled at the next internal audit',
    )
    await expect(byTestId(page, 'comply-advance-button')).toHaveText('Mark audited')
    await byTestId(page, 'comply-advance-button').click()
    await expect(byTestId(page, 'comply-record-status')).toHaveText('Audited')
    await expect(byTestId(page, 'comply-trail-ack')).toContainText(
      'Audited by the certification body',
    )
    await expect(byTestId(page, 'panel-delete')).toHaveCount(0)
    await shot(page, 'comply-iso-audited')

    await byTestId(page, 'comply-record-tab-report').click()
    await expect(byTestId(page, 'comply-regenerate')).toHaveCount(0)
    await expect.poll(async () => (await stored(api)).status).toBe('ack')
    await expect(
      api.system('projectSubmissionRegenerate', { projectID, submissionID: recordID }),
    ).rejects.toThrow(/has been filed/)
  })
})
