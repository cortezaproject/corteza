import type { Page } from '@playwright/test'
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

// A monitoring rule's Related Actions (components/monitoringRules/RuleActions):
// a governance owner of a project, who is no administrator, gives a paused
// rule an incident to file, assigned to themselves, due three days after
// filing, tagged, at medium impact and high urgency (P2 through the desk's
// table), and telling the project's builder in-app and by email, and
// activates it. Tripping the rule files TEST-INC-0001 on the draft,
// with the rule's scenario and AI system; its ticket names the rule, opens the
// events behind the firing and leads back to the rule. The builder, who only
// reads Govern and Manage, is told in-app and lands on the ticket from the
// notification, and cannot change the actions. Nobody files an action by
// hand: the editor offers the five request types to add and no way to file
// one. A privacy request action added beside the incident, saved twice in one
// sitting under the same ID, is filed by the next firing: TEST-PRV-0001, in
// Manage › Privacy; that firing is added to the still open TEST-INC-0001, whose
// ticket shows it fired twice. A backlog action can be added only once the
// rule files something else, and is filed nowhere until it names that parent:
// filed under TEST-INC-0001 by the next firing, required, it keeps the
// incident from being resolved, and each ticket links to the other.
//
// The project, its AI system, scenario and both members are made and removed
// here, through the API as the e2e administrator; the members sign in through
// the login form.

const STAMP = Date.now()
const OWNER = `e2e-ra-owner-${STAMP}@local.dev`
const BUILDER = `e2e-ra-builder-${STAMP}@local.dev`
const PASSWORD = `Members-${STAMP}!A1`
const RULE = `Repeated reads ${STAMP}`
const TITLE = `Support assistant read twice ${STAMP}`
const SCENARIO = `Unfair refusals ${STAMP}`
const PRIVACY = `Check the repeated reads ${STAMP}`
const BACKLOG = `Rate-limit lookups ${STAMP}`
const LOOKUP = 'system:project-ai-system.lookup'

test.describe.serial("a rule's Related Actions file incidents in Manage", () => {
  test.use({ storageState: SIGNED_OUT })

  let projectID = ''
  let aiSystemID = ''
  let scenarioID = ''
  let ruleID = ''
  let requestID = ''
  const userIDs: string[] = []

  const filed = async (api: Api) =>
    (await api.system('projectRequestList', { projectID, versionID: projectID, ruleID, limit: 10 }))
      .set || []

  // A first load can end on the home page; go again until the panel shows.
  const open = async (page: Page, path: string, panel: string) => {
    await expect(async () => {
      if (!page.url().includes(path)) await page.goto(path)
      await expect(byTestId(page, panel)).toBeVisible({ timeout: 10000 })
    }).toPass({ timeout: 60000 })
  }
  const openRule = (page: Page) =>
    open(page, `/projects/${projectID}/govern/monitoringRules?panel=${ruleID}`, 'mr-panel')

  test.beforeAll(async ({ api }) => {
    const project = await api.system('projectCreate', {
      handle: `e2e_ra_${STAMP}`,
      meta: { name: `e2e Rule Actions ${STAMP}` },
    })
    projectID = project.projectID

    const system = await api.system('projectAiSystemCreate', {
      projectID,
      name: 'Support assistant',
    })
    aiSystemID = system.projectAiSystemID
    const scenario = await api.system('projectFriaScenarioCreate', {
      projectID,
      aiSystemIDs: [aiSystemID],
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

    const rule = await api.system('projectMonitoringRuleCreate', {
      projectID,
      name: RULE,
      status: 'paused',
      pattern: 'count',
      riskScenarioID: scenarioID,
      windowN: 1,
      windowUnit: 'hours',
      count: 2,
      steps: [{ event: LOOKUP }],
    })
    ruleID = rule.projectMonitoringRuleID
  })

  test.afterAll(async ({ api }) => {
    await removeProject(api, projectID, userIDs)
  })

  test('the owner gives the rule an incident to file', async ({ page, api }) => {
    await signIn(page.context(), OWNER, PASSWORD)
    await openRule(page)
    await expect(byTestId(page, 'mr-panel-tab-actions-count')).toHaveText('0')
    await byTestId(page, 'mr-panel-tab-actions').click()
    await expect(byTestId(page, 'mr-actions-none')).toBeVisible()
    await expect(byTestId(page, 'mr-action-add-issue_backlog')).toBeDisabled()

    await byTestId(page, 'mr-action-add-incident').click()
    await expect(byTestId(page, 'mr-action-add-issue_backlog')).toBeEnabled()
    await expect(byTestId(page, 'mr-action-0-title')).toHaveValue(RULE)
    await expect(byTestId(page, 'mr-action-0-scenario')).toContainText(SCENARIO)
    await expect(byTestId(page, 'mr-action-0-system')).toContainText('Support assistant')
    await byTestId(page, 'mr-action-0-title').fill(TITLE)
    await expect(byTestId(page, 'mr-action-0-priority')).toHaveText('P3 · Medium')
    await byTestId(page, 'mr-action-0-urgency').click()
    await page.locator('.p-select-option', { hasText: 'High' }).click()
    await expect(byTestId(page, 'mr-action-0-priority')).toHaveText('P2 · High')
    await byTestId(page, 'mr-action-0-assignee').click()
    await page.locator('.p-select-option', { hasText: OWNER.split('@')[0] }).click()
    await byTestId(page, 'mr-action-0-users').click()
    await page.locator('.p-multiselect-option', { hasText: BUILDER.split('@')[0] }).click()
    await page.keyboard.press('Escape')
    await byTestId(page, 'mr-action-0-due').locator('input').fill('3')
    await byTestId(page, 'mr-action-0-tags-input').fill('ai-behaviour')
    await page.keyboard.press('Enter')
    await byTestId(page, 'mr-action-0-by-email').click()
    await expect(byTestId(page, 'mr-action-0-by-app')).toBeVisible()
    for (const type of [
      'incident',
      'feature_request',
      'privacy_request',
      'task',
      'review',
      'issue_backlog',
    ])
      await expect(byTestId(page, `mr-action-add-${type}`)).toBeVisible()
    await expect(byTestId(page, 'mr-action-0-create')).toHaveCount(0)

    await byTestId(page, 'mr-panel-tab-rule').click()
    await byTestId(page, 'mr-state-active').click()
    await byTestId(page, 'panel-save').click()
    await expect(byTestId(page, 'panel-save')).toBeDisabled()
    await expect(byTestId(page, 'mr-panel-tab-actions-count')).toHaveText('1')

    const stored = await api.system('projectMonitoringRuleRead', {
      projectID,
      projectMonitoringRuleID: ruleID,
    })
    expect(stored.status).toBe('active')
    expect(stored.meta.actions).toMatchObject([
      {
        type: 'incident',
        title: TITLE,
        impact: 'medium',
        urgency: 'high',
        priority: 'high',
        assigneeID: userIDs[0],
        notifyUserIDs: [userIDs[1]],
      },
    ])

    await byTestId(page, 'mr-panel-tab-actions').click()
    await expect(byTestId(page, 'mr-action-summary-0')).toHaveText(
      `${TITLE} · created immediately · due 3 days after filing · notifies 1`,
    )
    await shot(page, 'rule-actions-saved')
  })

  test('tripping the rule files the incident on the version', async ({ page, api }) => {
    test.skip(!ruleID, 'the rule was not made')

    // The evaluator reloads its rules after a rule action, asynchronously.
    await expect
      .poll(async () => {
        await api.system('projectAiSystemRead', { projectID, projectAiSystemID: aiSystemID })
        return (await filed(api)).length
      })
      .toBe(1)
    const [request] = await filed(api)
    requestID = request.requestID
    expect(request).toMatchObject({
      ref: 'TEST-INC-0001',
      test: true,
      type: 'incident',
      title: TITLE,
      status: 'assigned',
      priority: 'high',
      source: 'monitoring',
      untriaged: true,
      revisionID: projectID,
      riskScenarioID: scenarioID,
      aiSystemID,
      assigneeID: userIDs[0],
      meta: { impact: 'medium', urgency: 'high', tags: ['ai-behaviour'] },
    })
    expect(request.firingID).not.toBe('0')
    const days = (Date.parse(request.dueAt) - Date.parse(request.createdAt)) / 86400000
    expect(days).toBeCloseTo(3, 2)

    await signIn(page.context(), OWNER, PASSWORD)
    await open(page, `/projects/${projectID}/manage/incidents?panel=${requestID}`, 'request-panel')
    await expect(byTestId(page, 'request-provenance-rule')).toHaveText(`Created by rule · ${RULE}`)
    await expect(byTestId(page, 'request-provenance-note')).toContainText(
      'everything else the same firing filed',
    )
    await expect(byTestId(page, 'request-siblings-none')).toBeVisible()
    await expect(byTestId(page, 'request-evidence-count')).toHaveText('2')
    await shot(page, 'rule-actions-ticket')

    await byTestId(page, 'request-evidence').click()
    await expect(byTestId(page, 'mr-evidence-matched')).toHaveText('2 events matched this rule')
    await byTestId(page, 'mr-evidence-close').click()
    await expect(byTestId(page, 'mr-evidence')).toHaveCount(0)

    await byTestId(page, 'request-open-rule').click()
    await expect(page).toHaveURL(new RegExp(`/govern/monitoringRules\\?panel=${ruleID}`))
    await expect(byTestId(page, 'mr-panel')).toBeVisible()
  })

  test("the builder's notification opens the ticket", async ({ page }) => {
    test.skip(!requestID, 'the incident was not filed')
    await signIn(page.context(), BUILDER, PASSWORD)
    await openRule(page)

    const { set = [] } = await clientsOn(page).system('notificationList', { limit: 20 })
    const told = set.filter((n: any) => n.config?.simple?.title === `TEST-INC-0001 · ${TITLE}`)
    expect(told).toHaveLength(1)
    expect(told[0].config.simple.description).toBe(`Filed by the monitoring rule “${RULE}”.`)

    await byTestId(page, 'mr-panel-tab-actions').click()
    await expect(byTestId(page, 'mr-action-0')).toBeVisible()
    await expect(byTestId(page, 'mr-action-add-incident')).toHaveCount(0)
    await expect(byTestId(page, 'mr-action-remove-0')).toHaveCount(0)
    await byTestId(page, 'mr-action-toggle-0').click()
    await expect(byTestId(page, 'mr-action-0-title')).toBeDisabled()
    await expect(byTestId(page, 'mr-action-0-create')).toHaveCount(0)

    await page.getByTestId('notification-bell').click()
    await page.getByText(`TEST-INC-0001 · ${TITLE}`).first().click()
    await expect(page).toHaveURL(new RegExp(`/manage/incidents\\?panel=${requestID}`))
    await expect(byTestId(page, 'request-panel')).toBeVisible()
    await expect(byTestId(page, 'request-provenance-rule')).toHaveText(`Created by rule · ${RULE}`)
  })

  test('the next firing files the privacy request and adds to the open incident', async ({
    page,
    api,
  }) => {
    test.skip(!requestID, 'the incident was not filed')
    const actionIDs = async () =>
      (
        await api.system('projectMonitoringRuleRead', {
          projectID,
          projectMonitoringRuleID: ruleID,
        })
      ).meta.actions.map((a: any) => a.id)

    await signIn(page.context(), OWNER, PASSWORD)
    await openRule(page)
    await byTestId(page, 'mr-panel-tab-actions').click()
    await byTestId(page, 'mr-action-add-privacy_request').click()
    await byTestId(page, 'mr-action-1-title').fill(`${PRIVACY} draft`)
    await byTestId(page, 'mr-action-1-field-privacy_request_type').click()
    await page.locator('.p-select-option', { hasText: 'Access' }).click()
    await byTestId(page, 'panel-save').click()
    await expect(byTestId(page, 'panel-save')).toBeDisabled()
    await expect(byTestId(page, 'mr-panel-tab-actions-count')).toHaveText('2')
    const saved = await actionIDs()

    await byTestId(page, 'mr-action-1-title').fill(PRIVACY)
    await byTestId(page, 'panel-save').click()
    await expect(byTestId(page, 'panel-save')).toBeDisabled()
    expect(await actionIDs()).toEqual(saved)

    await expect
      .poll(async () => {
        await api.system('projectAiSystemRead', { projectID, projectAiSystemID: aiSystemID })
        return (await filed(api)).map((r: any) => r.ref).sort()
      })
      .toEqual(['TEST-INC-0001', 'TEST-PRV-0001'])
    const incident = (await filed(api)).find((r: any) => r.ref === 'TEST-INC-0001')
    expect(incident.meta.repeats).toBe(1)
    const privacy = (await filed(api)).find((r: any) => r.ref === 'TEST-PRV-0001')
    expect(privacy).toMatchObject({
      type: 'privacy_request',
      title: PRIVACY,
      meta: { fields: { privacy_request_type: 'access' } },
      source: 'monitoring',
    })
    expect(privacy.firingID).not.toBe('0')

    await open(page, `/projects/${projectID}/manage/incidents?panel=${requestID}`, 'request-panel')
    await expect(byTestId(page, 'request-repeats')).toContainText('Fired 2 times')
    await expect(byTestId(page, 'request-timeline-evidence')).toHaveCount(1)
  })
  test('a backlog action files under the incident and keeps it open', async ({ page, api }) => {
    test.skip(!requestID, 'the incident was not filed')
    await signIn(page.context(), OWNER, PASSWORD)
    await openRule(page)
    await byTestId(page, 'mr-panel-tab-actions').click()
    await byTestId(page, 'mr-action-add-issue_backlog').click()
    await expect(byTestId(page, 'mr-action-2-parent-missing')).toHaveText(
      'No parent request — will not be created',
    )
    await expect(byTestId(page, 'mr-action-2-parent-missing-note')).toBeVisible()
    await byTestId(page, 'mr-action-2-title').fill(BACKLOG)
    await byTestId(page, 'mr-action-2-parent').click()
    await page.locator('.p-select-option', { hasText: `Action 1 · Incident — ${TITLE}` }).click()
    await expect(byTestId(page, 'mr-action-2-parent-missing')).toHaveCount(0)
    await expect(byTestId(page, 'mr-action-2-required')).toBeVisible()
    await shot(page, 'rule-actions-backlog')
    await byTestId(page, 'panel-save').click()
    await expect(byTestId(page, 'panel-save')).toBeDisabled()

    const stored = await api.system('projectMonitoringRuleRead', {
      projectID,
      projectMonitoringRuleID: ruleID,
    })
    expect(stored.meta.actions[2]).toMatchObject({
      type: 'issue_backlog',
      title: BACKLOG,
      parentActionID: stored.meta.actions[0].id,
    })
    expect(stored.meta.actions[2].optional).toBeFalsy()

    await expect
      .poll(async () => {
        await api.system('projectAiSystemRead', { projectID, projectAiSystemID: aiSystemID })
        return (await filed(api)).map((r: any) => r.ref).sort()
      })
      .toEqual(['TEST-BLG-0001', 'TEST-INC-0001', 'TEST-PRV-0001'])
    const item = (await filed(api)).find((r: any) => r.ref === 'TEST-BLG-0001')
    expect(item).toMatchObject({ parentID: requestID, meta: { blocksParent: true } })

    await expect(
      api.system('projectRequestUpdate', {
        projectID,
        requestID,
        title: TITLE,
        status: 'resolved',
        priority: 'high',
        source: 'monitoring',
        resolution: 'Rate-limited',
        fields: { serious_incident_art73: 'no' },
      }),
    ).rejects.toThrow(/required backlog items/)

    await open(page, `/projects/${projectID}/manage/incidents?panel=${requestID}`, 'request-panel')
    await expect(byTestId(page, 'request-backlog-progress')).toHaveText('0 of 1 done')
    const row = byTestId(page, `request-backlog-${item.requestID}`)
    await expect(row).toContainText(BACKLOG)
    await expect(row).toContainText('Required')
    await shot(page, 'rule-actions-backlog-parent')

    await row.click()
    await expect(page).toHaveURL(new RegExp(`/manage/backlog\\?panel=${item.requestID}`))
    await expect(byTestId(page, 'request-parent-link')).toContainText('TEST-INC-0001')
    await expect(byTestId(page, 'request-parent-required')).toContainText('Yes')
    await shot(page, 'rule-actions-backlog-item')

    await byTestId(page, 'request-parent-link').click()
    await expect(page).toHaveURL(new RegExp(`/manage/incidents\\?panel=${requestID}`))
    await expect(byTestId(page, 'request-backlog')).toBeVisible()
  })
})
