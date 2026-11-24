import type { Page } from '@playwright/test'
import {
  byTestId,
  contextAs,
  expect,
  needs,
  openApi,
  pdfRendererDown,
  shot,
  test,
  type Api,
} from '../../fixtures'

// Comply › EU AI Act (sections/project/components/comply): the owner of a
// published project generates its Annex IV technical documentation for an AI
// system, follows a sourced row to where it was read from, sees a changed
// record read again on regenerating, writes and accepts a row nothing in the
// project answers, exports the report as a PDF, and sends it for review and
// to the authority, after which it reads only. An incident resolved as
// serious under Art. 73 opens its draft report, and the two link to each
// other.
//
// The project, its AI system and its incident are made and removed here,
// through the API as the e2e administrator, who owns the project; a builder
// asks for the publish sign-off, which the administrator gives. The report is
// on the draft that follows, whose AI system can still change; the incident
// is raised on the published version.

const STAMP = Date.now()
const SYSTEM = `Applicant screener ${STAMP}`
const PURPOSE = 'Helps recruiters read applications faster; a recruiter decides.'
const PURPOSE_AFTER = 'Ranks applications for a recruiter, who decides who is shortlisted.'
const WRITTEN = 'Self-hosted deployment; no SDK is distributed.'
const BUILDER = `e2e-comply-builder-${STAMP}@local.dev`
const PASSWORD = `Members-${STAMP}!A1`

test.describe.serial('an EU AI Act report generated from the project', () => {
  let projectID = ''
  let systemID = ''
  let draftID = ''
  let draftSystemID = ''
  let submissionID = ''
  let builderID = ''

  // A first load can end on the home page; go again until `marker` shows.
  const open = async (page: Page, path: string, marker: string) => {
    await expect(async () => {
      if (!page.url().includes(path)) await page.goto(path)
      await expect(byTestId(page, marker)).toBeVisible({ timeout: 10000 })
    }).toPass({ timeout: 60000 })
  }

  const report = (page: Page) => byTestId(page, 'comply-report')
  const row = (page: Page, requirement: string) =>
    report(page).locator('[data-state]', { hasText: requirement })
  const stored = (api: Api) =>
    api.system('projectSubmissionRead', { projectID: draftID, submissionID })
  const record = () => `/projects/${draftID}/comply/euAiAct?panel=${submissionID}`

  test.beforeAll(async ({ api, browser }) => {
    const project = await api.system('projectCreate', {
      handle: `e2e_comply_${STAMP}`,
      meta: { name: `e2e Comply ${STAMP}` },
    })
    projectID = project.projectID
    const system = await api.system('projectAiSystemCreate', {
      projectID,
      handle: `screener_${STAMP}`,
      name: SYSTEM,
      intendedPurpose: PURPOSE,
    })
    systemID = system.projectAiSystemID

    // Published, so what Manage raises on it is no test. The draft needs only
    // the conformity gate, signed once; nobody signs their own request.
    const groups = await api.system('userGroupList', { limit: 1 })
    const builder = await api.system('userCreate', {
      email: BUILDER,
      name: BUILDER.split('@')[0],
      userGroupID: groups.set[0].userGroupID,
    })
    builderID = builder.userID
    await api.system('userSetPassword', { userID: builderID, password: PASSWORD })
    await api.system('projectAddMember', { projectID, userID: builderID, role: 'builder' })
    await api.system('projectUpdateGates', { projectID, keys: ['comply'], quorum: 'one' })
    const context = await contextAs(browser, BUILDER, PASSWORD)
    try {
      const raised = await (
        await openApi(context)
      ).system('projectRaiseGateRequest', {
        projectID,
        gate: 'comply',
        note: 'Ready to go live',
      })
      const gate = raised.gates.find((g: any) => g.key === 'comply').request
      await api.system('projectSignGateRequest', {
        projectID,
        requestID: gate.id,
        note: 'Reviewed',
      })
    } finally {
      await context.close()
    }
    await api.system('projectPublish', { projectID, confirm: true })
    draftID = (await api.system('projectCreateRevision', { projectID })).projectID
    const { set } = await api.system('projectAiSystemList', { projectID: draftID })
    draftSystemID = set[0].projectAiSystemID
  })

  test.afterAll(async ({ api }) => {
    // Best-effort: an e2e- leftover is noise, not a failure.
    if (projectID) await api.system('projectDelete', { projectID }).catch(() => {})
    if (builderID) await api.system('userDelete', { userID: builderID }).catch(() => {})
  })

  test('Annex IV is generated for an AI system and reads the project', async ({ page }) => {
    await open(page, `/projects/${draftID}/comply/euAiAct`, 'comply-page')
    await expect(byTestId(page, 'comply-empty')).toContainText('Nothing has been generated')

    await byTestId(page, 'comply-view-obligations').click()
    await expect(byTestId(page, 'comply-obl-latest-annex4')).toHaveText(
      'Never generated for this project',
    )
    await byTestId(page, 'comply-obl-generate-annex4').click()
    await expect(byTestId(page, 'comply-new-obl-annex4')).toHaveAttribute('aria-checked', 'true')
    await expect(byTestId(page, 'comply-new-system')).toContainText(SYSTEM)
    await byTestId(page, 'comply-new-scope').fill('Whole system')
    await byTestId(page, 'comply-new-create').click()

    await expect(page).toHaveURL(/[?&]panel=\d+/)
    submissionID = new URL(page.url()).searchParams.get('panel') || ''
    await expect(byTestId(page, 'comply-record-status')).toHaveText('Auto-drafted')
    await expect(byTestId(page, 'comply-coverage-count')).toHaveText(/^\d+ of 28$/)
    await expect(row(page, 'Intended purpose')).toHaveAttribute('data-state', 'sourced')
    await expect(row(page, 'Intended purpose')).toContainText(PURPOSE)
    await shot(page, 'comply-report')

    // Its source opens where it was read from.
    await row(page, 'Intended purpose').locator('[data-test-id$="-source"]').click()
    await expect(byTestId(page, 'comply-source-where')).toHaveText('Govern › AI Systems')
    await byTestId(page, 'comply-source-open').click()
    await expect(page).toHaveURL(new RegExp(`/projects/${draftID}/govern/aiSystems`))
  })

  test('submissions switch to a list, without the toggle on the obligations', async ({ page }) => {
    test.skip(!submissionID, 'nothing was generated')
    await open(page, `/projects/${draftID}/comply/euAiAct`, 'comply-page')
    await byTestId(page, 'view-list').click()

    await expect(byTestId(page, `comply-row-status-${submissionID}`)).toHaveText('Auto-drafted')
    await expect(byTestId(page, 'comply-grid')).toHaveCount(0)

    await byTestId(page, 'comply-view-obligations').click()
    await expect(byTestId(page, 'comply-obligations')).toBeVisible()
    await expect(byTestId(page, 'view-list')).toHaveCount(0)

    await byTestId(page, 'comply-view-submissions').click()
    await expect(byTestId(page, 'view-list')).toBeVisible()
    await expect(byTestId(page, 'comply-table')).toBeVisible()

    await byTestId(page, `comply-row-${submissionID}`).click()
    await expect(page).toHaveURL(new RegExp(`[?&]panel=${submissionID}`))
  })

  test('regenerating reads a changed record again', async ({ page, api }) => {
    test.skip(!submissionID, 'nothing was generated')
    await api.system('projectAiSystemUpdate', {
      projectID: draftID,
      projectAiSystemID: draftSystemID,
      name: SYSTEM,
      intendedPurpose: PURPOSE_AFTER,
    })
    await open(page, record(), 'comply-report')
    await expect(row(page, 'Intended purpose')).toContainText(PURPOSE)
    await byTestId(page, 'comply-regenerate').click()
    await expect(row(page, 'Intended purpose')).toContainText(PURPOSE_AFTER)
  })

  test('a person writes and accepts what the project cannot answer', async ({ page, api }) => {
    test.skip(!submissionID, 'nothing was generated')
    await open(page, record(), 'comply-report')
    const before = (await stored(api)).coverage.filled

    const forms = row(page, 'Forms in which the system is placed on the market')
    await expect(forms).toHaveAttribute('data-state', 'gap')
    await expect(forms).toContainText('Needs a human')
    await forms.locator('textarea').fill(WRITTEN)
    await forms.locator('[data-test-id$="-accept"]').click()

    await expect(forms).toHaveAttribute('data-state', 'accepted')
    await expect(forms).toContainText(WRITTEN)
    await expect(byTestId(page, 'comply-coverage-count')).toHaveText(`${before + 1} of 28`)
    await expect.poll(async () => (await stored(api)).coverage.filled).toBe(before + 1)
  })

  test('the report exports as a PDF named by its ref', async ({ page }) => {
    test.skip(!submissionID, 'nothing was generated')
    const down = await pdfRendererDown()
    needs(down, 'pdf')
    await open(page, record(), 'comply-report')
    const download = page.waitForEvent('download', { timeout: 30000 })
    await byTestId(page, 'comply-export').click()
    expect((await download).suggestedFilename()).toBe('DRAFT-0001.pdf')
  })

  test('once submitted it reads only', async ({ page, api }) => {
    test.skip(!submissionID, 'nothing was generated')
    await open(page, record(), 'comply-report')
    await byTestId(page, 'comply-record-tab-submission').click()
    await expect(byTestId(page, 'comply-fact-reference')).toContainText('DRAFT-0001')
    await expect(byTestId(page, 'comply-linked-none')).toBeVisible()

    await expect(byTestId(page, 'comply-advance-button')).toHaveText('Send for review')
    await byTestId(page, 'comply-advance-button').click()
    await expect(byTestId(page, 'comply-record-status')).toHaveText('In review')
    await byTestId(page, 'comply-advance-button').click()
    await expect(byTestId(page, 'comply-record-status')).toHaveText('Submitted')
    await expect(byTestId(page, 'comply-advance-note')).toContainText('Submitted to its recipient')
    await expect(byTestId(page, 'comply-trail-submitted')).toBeVisible()
    await expect(byTestId(page, 'panel-delete')).toHaveCount(0)

    await byTestId(page, 'comply-record-tab-report').click()
    await expect(byTestId(page, 'comply-regenerate')).toHaveCount(0)
    await expect(report(page).locator('textarea')).toHaveCount(0)
    await expect.poll(async () => (await stored(api)).status).toBe('submitted')
    await expect(
      api.system('projectSubmissionRegenerate', { projectID: draftID, submissionID }),
    ).rejects.toThrow(/has been filed/)
  })

  test('a serious incident opens its draft report', async ({ page, api }) => {
    const detected = new Date(Math.floor(Date.now() / 1000 - 2 * 24 * 3600) * 1000)
    const incident = await api.system('projectRequestCreate', {
      projectID,
      type: 'incident',
      title: 'Qualified applicant screened out',
      aiSystemID: systemID,
    })
    await api.system('projectRequestUpdate', {
      projectID,
      requestID: incident.requestID,
      title: incident.title,
      priority: incident.priority,
      source: incident.source,
      queue: incident.queue,
      aiSystemID: systemID,
      status: 'resolved',
      resolution: 'Threshold corrected and the applicant re-reviewed.',
      fields: {
        serious_incident_art73: 'yes',
        serious_incident_case: 'death',
        detected_at: detected.toISOString().slice(0, 19) + 'Z',
      },
    })

    const { set } = await api.system('projectSubmissionList', {
      projectID,
      requestID: incident.requestID,
    })
    expect(set).toHaveLength(1)
    expect(set[0]).toMatchObject({ obligation: 'art73', status: 'draft', ref: 'DRAFT-0002' })
    // A death is reported within 10 days of the incident being detected.
    expect(new Date(set[0].dueAt).getTime()).toBe(detected.getTime() + 10 * 24 * 3600 * 1000)
    expect(set[0].meta.dueNote).toContain('Art. 73(4)')

    // The ticket links to its report, and the report back to the ticket.
    await open(
      page,
      `/desk/incidents?project=${projectID}&panel=${incident.requestID}`,
      'request-report',
    )
    await expect(byTestId(page, 'request-report')).toContainText('DRAFT-0002')
    await byTestId(page, 'request-report').click()
    await expect(byTestId(page, 'comply-record-status')).toHaveText('Draft')
    await byTestId(page, 'comply-record-tab-submission').click()
    await expect(byTestId(page, 'comply-linked-request')).toContainText(
      'Qualified applicant screened out',
    )
    await shot(page, 'comply-serious-incident')
    await byTestId(page, 'comply-linked-request').click()
    await expect(page).toHaveURL(new RegExp(`/desk/incidents\\?.*panel=${incident.requestID}`))
  })
})
