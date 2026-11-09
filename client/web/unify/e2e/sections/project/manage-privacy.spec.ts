import type { Page } from '@playwright/test'
import { byTestId, expect as baseExpect, shot, test, type Api } from '../../fixtures'

// The steps wait on a shared dev stack, often under a peer's build.
const expect = baseExpect.configure({ timeout: 20000 })

// What a request answers before it is resolved, on the draft's test bench
// (sections/project/components/requests): a privacy incident about a
// minimal-risk AI system is asked whether personal data was affected and not
// the EU AI Act Art. 73 question; a yes opens a breach assessment under it,
// received when the incident was detected, and each links to the other. A
// subject access request is due a month after receipt, three months once the
// extension is recorded, and is refused only with the reasons and the
// person's rights told (GDPR Art. 12(3)–(4)). A data protection complaint goes
// to its own queue and asks nothing before it is resolved.
//
// The project, its AI system and the requests are made and removed here,
// through the API as the e2e administrator, who owns the project.

const STAMP = Date.now()
const INCIDENT = `Claims export emailed to the wrong broker ${STAMP}`
const ACCESS = `Copy of my claim notes ${STAMP}`
const COMPLAINT = `Complaint about call recordings ${STAMP}`
const DETECTED = '2026-11-02T09:00'
const RECEIVED = '2026-11-03T10:00'

test.describe.serial('privacy questions before a request is resolved', () => {
  test.describe.configure({ timeout: 180000 })

  let projectID = ''
  let systemID = ''

  const read = (api: Api, requestID: string) =>
    api.system('projectRequestRead', { projectID, requestID })

  // A first load can end on the home page; go again until `marker` shows.
  const open = async (page: Page, path: string, marker: string) => {
    await expect(async () => {
      if (!page.url().includes(path)) await page.goto(path)
      await expect(byTestId(page, marker)).toBeVisible({ timeout: 10000 })
    }).toPass({ timeout: 60000 })
  }

  // Takes the open request and starts work on it.
  const start = async (page: Page) => {
    await byTestId(page, 'request-take').click()
    await byTestId(page, 'request-action-start').click()
    await expect(byTestId(page, 'request-status-pill')).toHaveText('In progress')
  }

  test.beforeAll(async ({ api }) => {
    const project = await api.system('projectCreate', {
      handle: `e2e_privacy_${STAMP}`,
      meta: { name: `e2e Manage Privacy ${STAMP}` },
    })
    projectID = project.projectID
    const system = await api.system('projectAiSystemCreate', {
      projectID,
      name: 'Claims router',
      riskClass: 'minimal',
    })
    systemID = system.projectAiSystemID
  })

  test.afterAll(async ({ api }) => {
    // Best-effort: an e2e- leftover is noise, not a failure.
    if (projectID) await api.system('projectDelete', { projectID }).catch(() => {})
  })

  test('a privacy incident with personal data opens a linked breach assessment', async ({
    page,
    api,
  }) => {
    const incident = await api.system('projectRequestCreate', {
      projectID,
      type: 'incident',
      title: INCIDENT,
      aiSystemID: systemID,
      fields: { incident_category: 'privacy', detected_at: DETECTED },
    })
    await open(
      page,
      `/projects/${projectID}/manage/incidents?panel=${incident.requestID}`,
      'request-panel',
    )
    await start(page)
    await byTestId(page, 'request-resolution').fill('Broker confirmed deletion.')
    await expect(byTestId(page, 'request-regulatory')).toContainText('Was personal data affected?')
    await expect(byTestId(page, 'request-regulatory-serious_incident_art73')).toHaveCount(0)
    await expect(byTestId(page, 'request-action-resolve')).toBeDisabled()
    await byTestId(page, 'request-regulatory-personal_data_affected-yes').click()
    await expect(byTestId(page, 'request-regulatory-breach-note')).toContainText('72-hour clock')
    await byTestId(page, 'request-action-resolve').click()
    await expect(byTestId(page, 'request-status-pill')).toHaveText('Resolved')

    const { set } = await api.system('projectRequestList', {
      projectID,
      versionID: projectID,
      parentID: incident.requestID,
    })
    expect(set).toHaveLength(1)
    const breach = set[0]
    expect(breach).toMatchObject({
      type: 'privacy_request',
      queue: 'breach',
      test: true,
      parentID: incident.requestID,
      meta: { fields: { privacy_request_type: 'breach_assessment', received_at: DETECTED } },
    })

    await page.reload()
    await expect(byTestId(page, 'request-regulatory-answer-personal_data_affected')).toHaveText(
      'Personal data affected: Yes',
    )
    const link = byTestId(page, `request-breach-${breach.requestID}`)
    await expect(link).toContainText(`Personal data breach: ${INCIDENT}`)
    await shot(page, 'manage-privacy-incident-breach')
    await link.click()
    await expect(byTestId(page, 'request-parent-link')).toContainText(INCIDENT)
    await expect(byTestId(page, 'request-parent-required')).toHaveCount(0)
    await expect(byTestId(page, 'request-field-received_at')).toHaveValue(DETECTED)
  })

  test('a subject access request is extended in time and refused with its reasons', async ({
    page,
    api,
  }) => {
    const created = await api.system('projectRequestCreate', {
      projectID,
      type: 'privacy_request',
      title: ACCESS,
      fields: { privacy_request_type: 'access', received_at: RECEIVED },
    })
    const due = (await read(api, created.requestID)).meta.fields.statutory_due_at
    expect(due.slice(0, 10)).toBe('2026-12-03')

    await open(
      page,
      `/projects/${projectID}/manage/privacy?panel=${created.requestID}`,
      'request-panel',
    )
    await expect(byTestId(page, 'request-field-statutory_due_at')).toContainText('2026')
    await expect(byTestId(page, 'request-field-statutory_due_at')).toContainText(
      'three months once an extension is recorded',
    )
    await byTestId(page, 'request-field-extension_told_at').fill('2026-11-20T12:00')
    await byTestId(page, 'request-field-extension_reasons').fill(
      'The notes span three claim systems.',
    )
    await byTestId(page, 'panel-save').click()
    await expect(byTestId(page, 'panel-save')).toBeDisabled()
    await expect
      .poll(async () => (await read(api, created.requestID)).meta.fields.statutory_due_at)
      .toMatch(/^2027-02-03/)

    await start(page)
    await byTestId(page, 'request-resolution').fill('Released what the exemption allows.')
    await expect(byTestId(page, 'request-regulatory')).toContainText(
      'What was the outcome of the request?',
    )
    await expect(byTestId(page, 'request-action-resolve')).toBeDisabled()
    await byTestId(page, 'request-regulatory-privacy_outcome-refused').click()
    await expect(byTestId(page, 'request-action-resolve')).toBeDisabled()
    await byTestId(page, 'request-regulatory-refusal_reasons').fill(
      'The notes hold a third party’s data (DPA 2018 Sch. 2 para. 16).',
    )
    await expect(byTestId(page, 'request-action-resolve')).toBeDisabled()
    await byTestId(page, 'request-regulatory-rights_told').click()
    await expect(byTestId(page, 'request-action-resolve')).toBeEnabled()
    await shot(page, 'manage-privacy-refusal')
    await byTestId(page, 'request-action-resolve').click()
    await expect(byTestId(page, 'request-status-pill')).toHaveText('Resolved')
    await expect
      .poll(async () => (await read(api, created.requestID)).meta.fields)
      .toMatchObject({ privacy_outcome: 'refused', rights_told: 'yes' })
    await page.reload()
    await expect(byTestId(page, 'request-regulatory-answer-privacy_outcome')).toHaveText(
      'Outcome: Refused',
    )
  })

  test('a data protection complaint has its own queue and asks nothing', async ({ page, api }) => {
    const created = await api.system('projectRequestCreate', {
      projectID,
      type: 'privacy_request',
      title: COMPLAINT,
      fields: { privacy_request_type: 'complaint', received_at: RECEIVED },
    })
    expect(await read(api, created.requestID)).toMatchObject({ queue: 'complaints' })
    await open(page, `/projects/${projectID}/manage/privacy`, 'queue-complaints')
    await expect(byTestId(page, 'queue-count-complaints')).toHaveText('1')
    await byTestId(page, 'queue-complaints').click()
    await page.getByText(COMPLAINT).click()
    await start(page)
    await byTestId(page, 'request-resolution').fill('Acknowledged and answered.')
    await expect(byTestId(page, 'request-regulatory')).toHaveCount(0)
    await expect(byTestId(page, 'request-action-resolve')).toBeEnabled()
  })
})
