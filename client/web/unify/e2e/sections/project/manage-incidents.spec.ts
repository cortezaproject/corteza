import {
  byTestId,
  clientsOn,
  expect,
  shot,
  signIn,
  SIGNED_OUT,
  test,
  type Api,
} from '../../fixtures'
import { addOwnerAndBuilder, removeProject } from './_members'

// Manage is the service desk (sections/project/components/desk), locked to
// the project: it opens on My work. A
// governance owner of a project, who is no administrator, raises an incident
// by hand on the draft under Incidents, associates it with a harm scenario and
// fills its impact; the category's badge counts it while it is open, and My
// work once they take it. They start work on it, cannot resolve it without a
// note or before saying whether it is a serious incident under EU AI Act
// Art. 73, resolve it with both, and find it under Resolved in My work.
// A builder of the same project, whose role only reads Manage, opens it and
// cannot change it or raise another. Once the version is published, the
// owner still raises and works incidents on it: the section is not read-only.
// On the next version's draft nothing is raised; once that version is
// published, the open incident is carried over to it and worked there, while
// the resolved one stays on the archived version, read-only, and shows only
// there: the desk lists the version the console shows.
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

test.describe.serial('an incident raised in Manage › Incidents', () => {
  test.use({ storageState: SIGNED_OUT })

  let projectID = ''
  let scenarioID = ''
  let requestID = ''
  let liveID = ''
  const userIDs: string[] = []

  const stored = (api: Api, id = requestID) =>
    api.system('projectRequestRead', { projectID, requestID: id })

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
      aiSystemID: system.projectAiSystemID,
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
    await expect(byTestId(page, 'requests-empty')).toContainText('Nothing open is assigned to you')
    await expect(byTestId(page, 'section-count-my')).toHaveText('0')

    await byTestId(page, 'section-incidents').click()
    await expect(byTestId(page, 'requests-empty')).toContainText(
      'No open incidents on this version',
    )
    await expect(byTestId(page, 'section-count-incidents')).toHaveText('0')

    await byTestId(page, 'requests-new').click()
    await expect(byTestId(page, 'request-panel')).toBeVisible()
    await expect(byTestId(page, 'request-provenance-note')).toContainText('Raised by hand')
    await byTestId(page, 'request-title').fill(TITLE)
    await byTestId(page, 'request-description-input').fill('Reviewers overrode 40% of replies.')
    await byTestId(page, 'request-scenario').click()
    await page.locator('.p-select-option', { hasText: SCENARIO }).click()
    await byTestId(page, 'request-field-impact').click()
    await page.locator('.p-select-option', { hasText: 'Multiple users' }).click()
    await byTestId(page, 'panel-save').click()

    await expect(page).toHaveURL(/[?&]panel=\d+/)
    requestID = new URL(page.url()).searchParams.get('panel') || ''
    await expect(byTestId(page, 'panel-save')).toBeDisabled()
    await expect(byTestId(page, 'section-count-incidents')).toHaveText('1')
    expect(await stored(api)).toMatchObject({
      ref: 'INC-0001',
      type: 'incident',
      revisionID: projectID,
      status: 'new',
      priority: 'medium',
      riskScenarioID: scenarioID,
      meta: { fields: { impact: 'multiple_users' } },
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
    await byTestId(page, 'request-regulatory-serious_incident_art73-no').click()
    await expect(byTestId(page, 'request-action-resolve')).toBeEnabled()
    await byTestId(page, 'request-resolution').fill('')
    await expect(byTestId(page, 'request-action-resolve')).toBeDisabled()
    await byTestId(page, 'request-resolution').fill('Retrained the reviewers on the policy.')
    await byTestId(page, 'request-action-resolve').click()
    await expect(byTestId(page, 'request-status-pill')).toHaveText('Resolved')
    await expect(byTestId(page, 'request-action-close')).toBeVisible()
    await expect(byTestId(page, 'section-count-incidents')).toHaveText('0')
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
    await expect(byTestId(page, 'request-regulatory-answer')).toHaveText(
      'Serious incident under EU AI Act Art. 73: No',
    )
    expect(resolved.resolvedAt).toBeTruthy()

    const owner = OWNER.split('@')[0]
    await expect(byTestId(page, 'request-timeline-what')).toHaveText([
      'Resolved — Retrained the reviewers on the policy. · Edited Serious incident under EU AI Act Art. 73',
      `Work started · Assigned to ${owner}`,
      'Raised in the console',
    ])
    await expect(byTestId(page, 'request-timeline-who').first()).toContainText(`${owner} · `)
    await shot(page, 'manage-incident-resolved')

    await byTestId(page, 'panel-back').click()
    await expect(byTestId(page, 'requests-empty')).toBeVisible()
    await byTestId(page, 'requests-tab-resolved').click()
    await expect(byTestId(page, `requests-card-${requestID}`)).toContainText(TITLE)
    await expect(byTestId(page, `requests-status-${requestID}`)).toHaveText('Resolved')

    await byTestId(page, 'section-my').click()
    await expect(byTestId(page, 'requests-tab-unassigned')).toHaveCount(0)
    await byTestId(page, 'requests-tab-resolved').click()
    await expect(byTestId(page, `requests-card-${requestID}`)).toContainText(TITLE)

    await byTestId(page, 'view-list').click()
    await expect(byTestId(page, `requests-row-${requestID}`)).toContainText(`INC-0001${TITLE}`)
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

  test('on the published version the owner still raises and works one', async ({ page, api }) => {
    test.skip(!requestID, 'the incident was not raised')
    await signIn(page.context(), OWNER, PASSWORD)
    await page.goto(`/projects/${projectID}/manage/incidents`)
    await expect(byTestId(page, 'requests-register')).toBeVisible()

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
    await expect(byTestId(page, 'requests-register')).toBeVisible()
    await expect(byTestId(page, 'read-only-note')).toHaveCount(0)
    await byTestId(page, 'requests-new').click()
    await byTestId(page, 'request-title').fill(LIVE_TITLE)
    await byTestId(page, 'panel-save').click()
    await expect(page).toHaveURL(/[?&]panel=\d+/)
    liveID = new URL(page.url()).searchParams.get('panel') || ''
    expect(await stored(api, liveID)).toMatchObject({ ref: 'INC-0002', status: 'new' })

    await byTestId(page, 'request-action-start').click()
    await expect(byTestId(page, 'request-status-pill')).toHaveText('In progress')
    await expect.poll(async () => (await stored(api, liveID)).status).toBe('in_progress')
  })

  test('the next version takes the open incident over and archives the resolved one', async ({
    page,
    api,
  }) => {
    test.skip(!liveID, 'the incident on the published version was not raised')
    await signIn(page.context(), OWNER, PASSWORD)
    const v2 = (await api.system('projectCreateRevision', { projectID })).projectID

    await page.goto(`/projects/${v2}/manage/incidents`)
    await expect(byTestId(page, 'requests-not-current')).toContainText(
      'When this draft is published',
    )
    await expect(byTestId(page, 'requests-new')).toHaveCount(0)
    await expect(byTestId(page, 'requests-empty')).toBeVisible()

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

    await page.reload()
    await expect(byTestId(page, 'requests-not-current')).toHaveCount(0)
    await expect(byTestId(page, 'requests-new')).toBeVisible()
    await expect(byTestId(page, `requests-card-${liveID}`)).toContainText(LIVE_TITLE)
    await expect(byTestId(page, 'section-count-incidents')).toHaveText('1')
    await byTestId(page, 'requests-tab-resolved').click()
    await expect(byTestId(page, 'requests-empty')).toBeVisible()

    await page.goto(`/projects/${v2}/manage/incidents?panel=${liveID}`)
    await expect(byTestId(page, 'request-facts')).toContainText('v1 · Archived + v2 · Current')
    await expect(byTestId(page, 'request-archived')).toHaveCount(0)
    await expect(byTestId(page, 'request-timeline-what').first()).toHaveText(
      'v1 archived — carried over to v2',
    )
    await byTestId(page, 'request-resolution').fill('Restored the tickets from the backup.')
    await byTestId(page, 'request-regulatory-serious_incident_art73-yes').click()
    await byTestId(page, 'request-action-resolve').click()
    await expect(byTestId(page, 'request-status-pill')).toHaveText('Resolved')
    await expect
      .poll(() => stored(api, liveID))
      .toMatchObject({ status: 'resolved', revisionID: projectID, lastRevisionID: v2 })
    await shot(page, 'manage-incident-carried-over')

    await page.goto(`/projects/${projectID}/manage/incidents`)
    await expect(byTestId(page, 'requests-not-current')).toContainText('This version is archived')
    await expect(byTestId(page, 'requests-new')).toHaveCount(0)
    await byTestId(page, 'requests-tab-resolved').click()
    await expect(byTestId(page, `requests-card-${requestID}`)).toContainText(TITLE)

    await page.goto(`/projects/${projectID}/manage/incidents?panel=${requestID}`)
    await expect(byTestId(page, 'request-archived')).toContainText('read-only')
    await expect(byTestId(page, 'request-facts')).toContainText('v1 · Archived')
    await expect(byTestId(page, 'request-title')).toBeDisabled()
    await expect(byTestId(page, 'request-action-reopen')).toHaveCount(0)
    await shot(page, 'manage-incident-archived')
  })
})
