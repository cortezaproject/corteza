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
} from '../../fixtures'

// Comply › GDPR (sections/project/components/comply): the owner of a
// published project generates its Art. 30 record of processing in the
// regime's own words, exports it, files it and closes it, after which it
// reads only. A breach assessment resolved as notifiable under Art. 33 opens
// its draft breach record, and the two link to each other.
//
// The project, its AI system and its breach assessment are made and removed
// here, through the API as the e2e administrator, who owns the project; a
// builder asks for the publish sign-off, which the administrator gives.

const STAMP = Date.now()
const SYSTEM = `Customer scorer ${STAMP}`
const BUILDER = `e2e-gdpr-builder-${STAMP}@local.dev`
const PASSWORD = `Members-${STAMP}!A1`
const BREACH = 'Customer list sent to the wrong partner'

test.describe.serial('a GDPR record generated from the project', () => {
  let projectID = ''
  let recordID = ''
  let builderID = ''

  // A first load can end on the home page; go again until `marker` shows.
  const open = async (page: Page, path: string, marker: string) => {
    await expect(async () => {
      if (!page.url().includes(path)) await page.goto(path)
      await expect(byTestId(page, marker)).toBeVisible({ timeout: 10000 })
    }).toPass({ timeout: 60000 })
  }

  const record = () => `/projects/${projectID}/comply/gdpr?panel=${recordID}`

  test.beforeAll(async ({ api, browser }) => {
    const project = await api.system('projectCreate', {
      handle: `e2e_comply_gdpr_${STAMP}`,
      meta: { name: `e2e Comply GDPR ${STAMP}` },
    })
    projectID = project.projectID
    await api.system('projectAiSystemCreate', {
      projectID,
      handle: `scorer_${STAMP}`,
      name: SYSTEM,
      intendedPurpose: 'Scores customers for a retention offer; an agent decides.',
    })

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
      ).system('projectRaiseGateRequest', { projectID, gate: 'comply', note: 'Ready to go live' })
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
  })

  test.afterAll(async ({ api }) => {
    // Best-effort: an e2e- leftover is noise, not a failure.
    if (projectID) await api.system('projectDelete', { projectID }).catch(() => {})
    if (builderID) await api.system('userDelete', { userID: builderID }).catch(() => {})
  })

  test('the record of processing is generated', async ({ page }) => {
    await open(page, `/projects/${projectID}/comply/gdpr`, 'comply-page')
    await expect(byTestId(page, 'comply-context')).toContainText(
      'Acting as controller and as processor',
    )
    await expect(byTestId(page, 'comply-view-submissions')).toHaveText('Records')

    await byTestId(page, 'comply-view-obligations').click()
    await expect(byTestId(page, 'comply-obl-count')).toHaveText('22 of 22 obligations')
    await byTestId(page, 'comply-obl-generate-gdpr_ropa').click()
    await expect(byTestId(page, 'comply-new-system')).toContainText(SYSTEM)
    await expect(byTestId(page, 'comply-new-create')).toHaveText('Generate record')
    await byTestId(page, 'comply-new-create').click()

    await expect(page).toHaveURL(/[?&]panel=\d+/)
    recordID = new URL(page.url()).searchParams.get('panel') || ''
    await expect(byTestId(page, 'comply-record-status')).toHaveText('Auto-drafted')
    await expect(byTestId(page, 'comply-coverage-count')).toHaveText(/^\d+ of 12$/)
  })

  test('the record exports as a PDF named by its ref', async ({ page }) => {
    test.skip(!recordID, 'nothing was generated')
    const down = await pdfRendererDown()
    needs(down, 'pdf')
    await open(page, record(), 'comply-record-status')
    const download = page.waitForEvent('download', { timeout: 30000 })
    await byTestId(page, 'comply-export').click()
    expect((await download).suggestedFilename()).toBe('GDPR-0001.pdf')
  })

  test('the record is filed and closed', async ({ page, api }) => {
    test.skip(!recordID, 'nothing was generated')
    await open(page, record(), 'comply-record-status')
    await byTestId(page, 'comply-record-tab-submission').click()
    await expect(byTestId(page, 'comply-record-tab-submission')).toContainText('Filing')
    await byTestId(page, 'comply-advance-button').click()
    await expect(byTestId(page, 'comply-advance-button')).toHaveText('Mark filed')
    await byTestId(page, 'comply-advance-button').click()
    await expect(byTestId(page, 'comply-record-status')).toHaveText('Filed')
    await expect(byTestId(page, 'comply-advance-note')).toContainText(
      'first thing a supervisory authority asks',
    )
    await expect(byTestId(page, 'comply-advance-button')).toHaveText('Close record')
    await byTestId(page, 'comply-advance-button').click()
    await expect(byTestId(page, 'comply-record-status')).toHaveText('Closed')
    await expect(byTestId(page, 'panel-delete')).toHaveCount(0)
    await expect
      .poll(
        async () =>
          (await api.system('projectSubmissionRead', { projectID, submissionID: recordID })).status,
      )
      .toBe('ack')
  })

  test('a notifiable breach opens its draft record', async ({ page, api }) => {
    const fields = { privacy_request_type: 'breach_assessment' }
    const breach = await api.system('projectRequestCreate', {
      projectID,
      type: 'privacy_request',
      title: BREACH,
      fields,
    })
    await api.system('projectRequestUpdate', {
      projectID,
      requestID: breach.requestID,
      title: breach.title,
      priority: breach.priority,
      source: breach.source,
      queue: breach.queue,
      status: 'resolved',
      resolution: 'Partner confirmed deletion; the export path is closed.',
      fields: { ...fields, authority_notification_art33: 'yes' },
    })

    const { set } = await api.system('projectSubmissionList', {
      projectID,
      requestID: breach.requestID,
    })
    expect(set).toHaveLength(1)
    expect(set[0]).toMatchObject({
      regime: 'gdpr',
      obligation: 'gdpr_breach',
      status: 'draft',
      ref: 'GDPR-0002',
    })
    const raised = Date.parse(breach.createdAt)
    expect(Date.parse(set[0].dueAt) - raised).toBe(72 * 3600 * 1000)

    // The ticket links to its record, and the record back to the ticket.
    await open(
      page,
      `/desk/privacy?project=${projectID}&panel=${breach.requestID}`,
      'request-report',
    )
    await expect(byTestId(page, 'request-report')).toContainText(
      'Personal data breach record · GDPR',
    )
    await expect(byTestId(page, 'request-report')).toContainText('GDPR-0002')
    await expect(byTestId(page, 'request-report')).toContainText('Draft')
    await byTestId(page, 'request-report').click()
    await expect(page).toHaveURL(new RegExp(`/comply/gdpr\\?.*panel=${set[0].submissionID}`))
    await expect(byTestId(page, 'comply-record-status')).toHaveText('Draft')
    await byTestId(page, 'comply-record-tab-submission').click()
    await expect(byTestId(page, 'comply-linked-request')).toContainText(BREACH)
    await shot(page, 'comply-gdpr-breach')
    await byTestId(page, 'comply-linked-request').click()
    await expect(page).toHaveURL(new RegExp(`/desk/privacy\\?.*panel=${breach.requestID}`))
  })
})
