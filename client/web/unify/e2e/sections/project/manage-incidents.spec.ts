import {
  appReady,
  byTestId,
  clientsOn,
  expect as baseExpect,
  shot,
  signIn,
  SIGNED_OUT,
  test,
  type Api,
} from '../../fixtures'
import { addOwnerAndBuilder, removeProject } from './_members'

// The steps wait on a shared dev stack, often under a peer's build.
const expect = baseExpect.configure({ timeout: 20000 })

type Page = import('@playwright/test').Page

// Manage is the draft's test bench (sections/project/components/desk): it
// opens on My work. A governance owner of a project, who is no administrator,
// raises an incident by hand on the draft under Incidents: a test, numbered
// TEST-INC-0001. They associate it with a harm scenario and raise its impact to
// High, which makes it P2 through the desk's table;
// the category's badge counts it while it is open, and My work once they take
// it. They start work on it, cannot resolve it without a note or before saying
// whether it is a serious incident under EU AI Act Art. 73, resolve it with
// both, and find it under Resolved in My work. A builder of the same project,
// whose role only reads Manage, opens it and cannot change it or raise
// another. Publishing deletes the draft's tests; Manage on the published
// version points to the Service Desk, and Operations opens the desk on the
// project, where the owner raises a live incident, INC-0001, and works it.
// The next version's draft is an empty bench: its own test is TEST-INC-0002,
// and the live incident is not on it. Once that version is published, the
// test is gone and the open live incident is carried over to it and worked
// there.
//
// The project, its AI system, scenario and both members are made and removed
// here, through the API as the e2e administrator; the members sign in through
// the login form.

const STAMP = Date.now()
const OWNER = `e2e-inc-owner-${STAMP}@local.dev`
const BUILDER = `e2e-inc-builder-${STAMP}@local.dev`
const PASSWORD = `Members-${STAMP}!A1`
const TITLE = `Override rate above threshold ${STAMP}`
const LIVE_TITLE = `Bulk ticket deletion ${STAMP}`
const SCENARIO = `Unfair refusals ${STAMP}`

test.describe.serial('incidents on the test bench and in the Service Desk', () => {
  test.use({ storageState: SIGNED_OUT })
  test.describe.configure({ timeout: 180000 })

  let projectID = ''
  let scenarioID = ''
  let requestID = ''
  let liveID = ''
  const userIDs: string[] = []

  const stored = (api: Api, id = requestID) =>
    api.system('projectRequestRead', { projectID, requestID: id })

  // A first load can end on the home page; go again until `marker` shows.
  const open = async (page: Page, path: string, marker: string) => {
    await expect(async () => {
      if (!page.url().includes(path)) await page.goto(path)
      await expect(byTestId(page, marker)).toBeVisible({ timeout: 10000 })
    }).toPass({ timeout: 60000 })
  }

  test.beforeAll(async ({ api }) => {
    const project = await api.system('projectCreate', {
      handle: `e2e_inc_${STAMP}`,
      meta: { name: `e2e Manage Incidents ${STAMP}` },
    })
    projectID = project.projectID

    const system = await api.system('projectAiSystemCreate', {
      projectID,
      name: 'Support assistant',
    })
    const scenario = await api.system('projectFriaScenarioCreate', {
      projectID,
      aiSystemIDs: [system.projectAiSystemID],
      title: SCENARIO,
      severity: 'high',
    })
    scenarioID = scenario.projectFriaScenarioID

    await addOwnerAndBuilder(
      api,
      projectID,
      { owner: OWNER, builder: BUILDER, password: PASSWORD },
      userIDs,
    )
  })

  test.afterAll(async ({ api }) => {
    await removeProject(api, projectID, userIDs)
  })

  test('a governance owner raises an incident and resolves it', async ({ page, api }) => {
    await signIn(page.context(), OWNER, PASSWORD)
    await page.goto(`/projects/${projectID}/manage`)
    await expect(page).toHaveURL(new RegExp(`/projects/${projectID}/manage/my`))
    await expect(byTestId(page, 'requests-empty')).toContainText(
      'Nothing open here is assigned to you',
    )
    await expect(byTestId(page, 'section-count-my')).toHaveText('0')

    await byTestId(page, 'queue-firstLine').click()
    await expect(byTestId(page, 'requests-test-bench')).toContainText('Test bench')
    await byTestId(page, 'requests-test-bench-more').click()
    await expect(byTestId(page, 'requests-test-bench-help')).toContainText('TEST-INC-0001')
    await page.keyboard.press('Escape')
    await expect(byTestId(page, 'requests-empty')).toContainText(
      'No open incidents on this version',
    )
    await expect(byTestId(page, 'queue-count-firstLine')).toHaveText('0')

    await byTestId(page, 'requests-new').click()
    await expect(byTestId(page, 'request-panel')).toBeVisible()
    await expect(byTestId(page, 'request-provenance-note')).toContainText('Raised by hand')
    await byTestId(page, 'request-title').fill(TITLE)
    await byTestId(page, 'request-channel-phone').click()
    await byTestId(page, 'request-requester-name').fill('Ana Novak')
    await byTestId(page, 'request-description-input').fill('Reviewers overrode 40% of replies.')
    await byTestId(page, 'request-scenario').click()
    await page.locator('.p-select-option', { hasText: SCENARIO }).click()
    await expect(byTestId(page, 'request-priority')).toHaveText('P3 · Medium')
    await byTestId(page, 'request-impact').click()
    await page.locator('.p-select-option', { hasText: 'High' }).click()
    await expect(byTestId(page, 'request-priority')).toHaveText('P2 · High')
    await byTestId(page, 'panel-save').click()

    await expect(page).toHaveURL(/[?&]panel=\d+/)
    requestID = new URL(page.url()).searchParams.get('panel') || ''
    await expect(byTestId(page, 'panel-save')).toBeDisabled()
    await expect(byTestId(page, 'queue-count-firstLine')).toHaveText('1')
    expect(await stored(api)).toMatchObject({
      ref: 'TEST-INC-0001',
      test: true,
      type: 'incident',
      revisionID: projectID,
      status: 'new',
      priority: 'high',
      queue: 'first_line',
      source: 'desk',
      channel: 'phone',
      requesterName: 'Ana Novak',
      riskScenarioID: scenarioID,
      meta: { impact: 'high', urgency: 'medium' },
    })

    await byTestId(page, 'request-take').click()
    await byTestId(page, 'request-action-start').click()
    await expect(byTestId(page, 'request-status-pill')).toHaveText('In progress')
    await expect(byTestId(page, 'section-count-my')).toHaveText('1')
    await byTestId(page, 'request-resolution').fill('Retrained')
    await expect(byTestId(page, 'request-regulatory')).toContainText(
      'Is this a serious incident under EU AI Act Art. 73?',
    )
    await expect(byTestId(page, 'request-action-resolve')).toBeDisabled()
    await byTestId(page, 'request-regulatory-serious_incident_art73-yes').click()
    await expect(byTestId(page, 'request-regulatory')).toContainText(
      'Which case under Art. 73 is it?',
    )
    await expect(byTestId(page, 'request-regulatory-serious_incident_case-death')).toContainText(
      'Report due within 10 days of detection',
    )
    await expect(byTestId(page, 'request-action-resolve')).toBeDisabled()
    await byTestId(page, 'request-regulatory-serious_incident_case-death').click()
    await expect(byTestId(page, 'request-action-resolve')).toBeEnabled()
    await byTestId(page, 'request-regulatory-serious_incident_art73-no').click()
    await expect(byTestId(page, 'request-regulatory-serious_incident_case-death')).toHaveCount(0)
    await expect(byTestId(page, 'request-action-resolve')).toBeEnabled()
    // Under load the clear has been seen to leave the note selected and in
    // place, so it is repeated until the field is empty.
    await expect(async () => {
      await byTestId(page, 'request-resolution').fill('')
      await expect(byTestId(page, 'request-resolution')).toHaveText('', { timeout: 1000 })
    }).toPass({ timeout: 15000 })
    await expect(byTestId(page, 'request-action-resolve')).toBeDisabled()
    await byTestId(page, 'request-resolution').fill('Retrained the reviewers on the policy.')
    await byTestId(page, 'request-action-resolve').click()
    await expect(byTestId(page, 'request-status-pill')).toHaveText('Resolved')
    await expect(byTestId(page, 'request-action-close')).toBeVisible()
    await expect(byTestId(page, 'queue-count-firstLine')).toHaveText('0')
    await expect(byTestId(page, 'section-count-my')).toHaveText('0')
    await expect.poll(async () => (await stored(api)).status).toBe('resolved')
    const resolved = await stored(api)
    expect(resolved).toMatchObject({
      status: 'resolved',
      meta: {
        resolution: 'Retrained the reviewers on the policy.',
        fields: { serious_incident_art73: 'no' },
      },
    })
    await page.reload()
    await expect(byTestId(page, 'request-regulatory-answer-serious_incident_art73')).toHaveText(
      'Serious incident under EU AI Act Art. 73: No',
    )
    expect(resolved.resolvedAt).toBeTruthy()

    const owner = OWNER.split('@')[0]
    await expect(byTestId(page, 'request-timeline-what')).toHaveText([
      'Resolved — Retrained the reviewers on the policy. · Edited Serious incident under EU AI Act Art. 73',
      `Work started · Assigned to ${owner}`,
      'Logged at the desk',
    ])
    await expect(byTestId(page, 'request-timeline-who').first()).toContainText(`${owner} · `)
    await shot(page, 'manage-incident-resolved')

    await byTestId(page, 'panel-back').click()
    await expect(byTestId(page, 'requests-empty')).toBeVisible()
    await byTestId(page, 'requests-filter-tab-resolved').click()
    await expect(byTestId(page, `requests-card-${requestID}`)).toContainText(TITLE)
    await expect(byTestId(page, `requests-status-${requestID}`)).toHaveText('Resolved')

    await byTestId(page, 'section-my').click()
    await expect(byTestId(page, 'requests-filter-tab-unassigned')).toHaveCount(0)
    await byTestId(page, 'requests-filter-tab-resolved').click()
    await expect(byTestId(page, `requests-card-${requestID}`)).toContainText(TITLE)

    await byTestId(page, 'view-list').click()
    await expect(byTestId(page, `requests-row-${requestID}`)).toContainText(`TEST-INC-0001${TITLE}`)
    await expect(byTestId(page, `requests-origin-${requestID}`)).toHaveText(
      / · from .+ · Incident$/,
    )
    await expect(byTestId(page, `requests-assignee-${requestID}`)).toHaveAttribute(
      'aria-label',
      OWNER.split('@')[0],
    )
  })

  test('a builder reads the incident and cannot change it', async ({ page }) => {
    test.skip(!requestID, 'the incident was not raised')
    await signIn(page.context(), BUILDER, PASSWORD)
    await page.goto(`/projects/${projectID}/manage/incidents?panel=${requestID}`)
    await expect(byTestId(page, 'request-panel')).toBeVisible()
    await expect(byTestId(page, 'request-title')).toBeDisabled()
    await expect(byTestId(page, 'request-action-close')).toHaveCount(0)
    await expect(byTestId(page, 'request-description-edit')).toHaveCount(0)
    await expect(byTestId(page, 'request-timeline-what')).toHaveCount(3)
    await expect(byTestId(page, 'request-timeline-what').first()).toHaveText(
      'Resolved — Retrained the reviewers on the policy. · Edited Serious incident under EU AI Act Art. 73',
    )

    await page.goto(`/projects/${projectID}/manage/incidents`)
    await expect(byTestId(page, 'requests-register')).toBeVisible()
    await expect(byTestId(page, 'requests-new')).toHaveCount(0)
  })

  test('publishing deletes the tests and the desk takes the live ones', async ({ page, api }) => {
    test.skip(!requestID, 'the incident was not raised')
    await signIn(page.context(), OWNER, PASSWORD)
    await open(page, `/projects/${projectID}/manage/incidents`, 'requests-register')

    // The draft needs only the conformity gate, signed once. The owner asks
    // for it and an administrator signs it: nobody signs their own request.
    await api.system('projectUpdateGates', { projectID, keys: ['comply'], quorum: 'one' })
    const raised = await clientsOn(page).system('projectRaiseGateRequest', {
      projectID,
      gate: 'comply',
      note: 'Ready to go live',
    })
    const gate = raised.gates.find((g: any) => g.key === 'comply').request
    await api.system('projectSignGateRequest', { projectID, requestID: gate.id, note: 'Reviewed' })
    await api.system('projectPublish', { projectID, confirm: true })

    await page.reload()
    await expect(byTestId(page, 'requests-in-desk')).toContainText('Service Desk')
    await expect(byTestId(page, 'requests-new')).toHaveCount(0)
    await expect(byTestId(page, 'requests-counts')).toHaveCount(0)
    await expect(byTestId(page, 'view-list')).toHaveCount(0)
    await expect(byTestId(page, 'requests-empty')).toHaveCount(0)
    await expect(byTestId(page, 'requests-open-desk')).toHaveAttribute(
      'href',
      new RegExp(`/desk/incidents\\?project=${projectID}&sub=firstLine$`),
    )

    await byTestId(page, 'topbar-operations').click()
    const [desk] = await Promise.all([
      page.context().waitForEvent('page'),
      byTestId(page, 'topbar-operations-desk').click(),
    ])
    await expect(page).toHaveURL(new RegExp(`/projects/${projectID}/manage/incidents`))
    await expect(desk).toHaveURL(new RegExp(`/desk/[a-z]+\\?project=${projectID}$`))
    await appReady(desk)
    await byTestId(desk, 'queue-firstLine').click()
    await expect(desk).toHaveURL(new RegExp(`/desk/incidents\\?project=${projectID}`))
    await expect(byTestId(desk, 'requests-empty')).toBeVisible()
    await expect(byTestId(desk, `requests-card-${requestID}`)).toHaveCount(0)

    await byTestId(desk, 'requests-new').click()
    await byTestId(desk, 'request-title').fill(LIVE_TITLE)
    await byTestId(desk, 'request-channel-phone').click()
    await byTestId(desk, 'request-requester-name').fill('Ana Novak')
    await byTestId(desk, 'panel-save').click()
    await expect(desk).toHaveURL(/[?&]panel=\d+/)
    liveID = new URL(desk.url()).searchParams.get('panel') || ''
    expect(await stored(api, liveID)).toMatchObject({ ref: 'INC-0001', test: false, status: 'new' })

    await byTestId(desk, 'request-action-start').click()
    await expect(byTestId(desk, 'request-status-pill')).toHaveText('In progress')
    await expect.poll(async () => (await stored(api, liveID)).status).toBe('in_progress')
    await shot(desk, 'desk-incident-live')
  })

  test('the next draft is an empty bench and its publish carries the live one over', async ({
    page,
    api,
  }) => {
    test.skip(!liveID, 'the live incident was not raised')
    await signIn(page.context(), OWNER, PASSWORD)
    const v2 = (await api.system('projectCreateRevision', { projectID })).projectID

    await open(page, `/projects/${v2}/manage/incidents`, 'requests-test-bench')
    await expect(byTestId(page, 'requests-empty')).toBeVisible()
    await expect(byTestId(page, `requests-card-${liveID}`)).toHaveCount(0)
    await byTestId(page, 'requests-new').click()
    await byTestId(page, 'request-title').fill(`Second test ${STAMP}`)
    await byTestId(page, 'request-channel-phone').click()
    await byTestId(page, 'request-requester-name').fill('Ana Novak')
    await byTestId(page, 'panel-save').click()
    await expect(page).toHaveURL(/[?&]panel=\d+/)
    const testID = new URL(page.url()).searchParams.get('panel') || ''
    expect(await stored(api, testID)).toMatchObject({ ref: 'TEST-INC-0002', test: true })

    await api.system('projectUpdateGates', { projectID: v2, keys: ['comply'], quorum: 'one' })
    const raised = await clientsOn(page).system('projectRaiseGateRequest', {
      projectID: v2,
      gate: 'comply',
      note: 'Ready to go live',
    })
    const gate = raised.gates.find((g: any) => g.key === 'comply').request
    await api.system('projectSignGateRequest', {
      projectID: v2,
      requestID: gate.id,
      note: 'Reviewed',
    })
    await api.system('projectPublish', { projectID: v2, confirm: true })

    await page.goto(`/desk/incidents?project=${projectID}`)
    await expect(byTestId(page, `requests-card-${liveID}`)).toContainText(LIVE_TITLE)
    await expect(byTestId(page, `requests-card-${testID}`)).toHaveCount(0)
    await expect(byTestId(page, 'queue-count-firstLine')).toHaveText('1')

    await page.goto(`/desk/incidents?project=${projectID}&panel=${liveID}`)
    await expect(byTestId(page, 'request-facts')).toContainText('v1 · Archived + v2 · Current')
    await expect(byTestId(page, 'request-archived')).toHaveCount(0)
    await expect(byTestId(page, 'request-timeline-what').first()).toHaveText(
      'v1 archived — carried over to v2',
    )
    await byTestId(page, 'request-resolution').fill('Restored the tickets from the backup.')
    await byTestId(page, 'request-regulatory-serious_incident_art73-yes').click()
    await byTestId(page, 'request-regulatory-serious_incident_case-other').click()
    await byTestId(page, 'request-action-resolve').click()
    await expect(byTestId(page, 'request-status-pill')).toHaveText('Resolved')
    await expect
      .poll(() => stored(api, liveID))
      .toMatchObject({ status: 'resolved', revisionID: projectID, lastRevisionID: v2 })
    await shot(page, 'desk-incident-carried-over')

    await page.goto(`/projects/${projectID}/manage/incidents`)
    await expect(byTestId(page, 'requests-in-desk')).toBeVisible()
    await page.goto(`/projects/${v2}/manage/incidents`)
    await expect(byTestId(page, 'requests-in-desk')).toBeVisible()
  })
})
