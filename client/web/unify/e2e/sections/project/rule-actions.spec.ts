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
// rule an incident to file, assigned to themselves and telling the project's
// builder, and activates it. Tripping the rule files INC-0001 on the version,
// with the rule's scenario and AI system; its ticket names the rule, opens the
// events behind the firing and leads back to the rule. The builder, who only
// reads Govern and Manage, is told in-app and lands on the ticket from the
// notification, and cannot change the actions or file one. The owner files
// the action by hand: INC-0002, with no firing behind it. A task action
// added beside it files TSK-0001, in Manage › Tasks.
//
// The project, its AI system, scenario and both members are made and removed
// here, through the API as the e2e administrator; the members sign in through
// the login form.

const STAMP = Date.now()
const OWNER = `e2e-ra-owner-${STAMP}@local.dev`
const BUILDER = `e2e-ra-builder-${STAMP}@local.dev`
const PASSWORD = `Members-${STAMP}!a1`
const RULE = `Repeated reads ${STAMP}`
const TITLE = `Support assistant read twice ${STAMP}`
const SCENARIO = `Unfair refusals ${STAMP}`
const TASK = `Review the repeated reads ${STAMP}`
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
    (await api.system('projectRequestList', { projectID, ruleID, limit: 10 })).set || []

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
      aiSystemID,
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
    await page.goto(`/projects/${projectID}/govern/monitoringRules?panel=${ruleID}`)
    await expect(byTestId(page, 'mr-panel-tab-actions-count')).toHaveText('0')
    await byTestId(page, 'mr-panel-tab-actions').click()
    await expect(byTestId(page, 'mr-actions-none')).toBeVisible()

    await byTestId(page, 'mr-action-add-incident').click()
    await expect(byTestId(page, 'mr-action-0-title')).toHaveValue(RULE)
    await expect(byTestId(page, 'mr-action-0-scenario')).toContainText(SCENARIO)
    await expect(byTestId(page, 'mr-action-0-system')).toContainText('Support assistant')
    await byTestId(page, 'mr-action-0-title').fill(TITLE)
    await byTestId(page, 'mr-action-0-priority').click()
    await page.locator('.p-select-option', { hasText: 'High' }).click()
    await byTestId(page, 'mr-action-0-field-impact').click()
    await page.locator('.p-select-option', { hasText: 'Multiple users' }).click()
    await byTestId(page, 'mr-action-0-assignee').click()
    await page.locator('.p-select-option', { hasText: OWNER.split('@')[0] }).click()
    await byTestId(page, 'mr-action-0-users').click()
    await page.locator('.p-multiselect-option', { hasText: BUILDER.split('@')[0] }).click()
    await page.keyboard.press('Escape')
    await expect(byTestId(page, 'mr-action-0-create')).toBeDisabled()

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
        priority: 'high',
        fields: { impact: 'multiple_users' },
        assigneeID: userIDs[0],
        notifyUserIDs: [userIDs[1]],
      },
    ])

    await byTestId(page, 'mr-panel-tab-actions').click()
    await expect(byTestId(page, 'mr-action-summary-0')).toHaveText(
      `${TITLE} · created immediately · notifies 1`,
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
      ref: 'INC-0001',
      type: 'incident',
      title: TITLE,
      status: 'assigned',
      priority: 'high',
      source: 'monitoring',
      revisionID: projectID,
      riskScenarioID: scenarioID,
      aiSystemID,
      assigneeID: userIDs[0],
      meta: { fields: { impact: 'multiple_users' } },
    })
    expect(request.firingID).not.toBe('0')

    await signIn(page.context(), OWNER, PASSWORD)
    await page.goto(`/projects/${projectID}/manage/incidents?panel=${requestID}`)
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
    await page.goto(`/projects/${projectID}/govern/monitoringRules?panel=${ruleID}`)
    await expect(byTestId(page, 'mr-panel')).toBeVisible()

    const { set = [] } = await clientsOn(page).system('notificationList', { limit: 20 })
    const told = set.filter((n: any) => n.config?.simple?.title === `INC-0001 · ${TITLE}`)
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
    await page.getByText(`INC-0001 · ${TITLE}`).first().click()
    await expect(page).toHaveURL(new RegExp(`/manage/incidents\\?panel=${requestID}`))
    await expect(byTestId(page, 'request-panel')).toBeVisible()
    await expect(byTestId(page, 'request-provenance-rule')).toHaveText(`Created by rule · ${RULE}`)
  })

  test('the owner files the action by hand', async ({ page, api }) => {
    test.skip(!requestID, 'the incident was not filed')
    await signIn(page.context(), OWNER, PASSWORD)
    await page.goto(`/projects/${projectID}/govern/monitoringRules?panel=${ruleID}`)
    await byTestId(page, 'mr-panel-tab-actions').click()
    await byTestId(page, 'mr-action-toggle-0').click()
    await byTestId(page, 'mr-action-0-create').click()
    await expect(byTestId(page, 'mr-action-0-created')).toContainText(
      'INC-0002 created in Manage › Incidents',
    )

    const byHand = (await filed(api)).find((r: any) => r.ref === 'INC-0002')
    expect(byHand).toMatchObject({ title: TITLE, firingID: '0', assigneeID: userIDs[0] })

    await byTestId(page, 'mr-action-0-created-open').click()
    await expect(page).toHaveURL(new RegExp(`/manage/incidents\\?panel=${byHand.requestID}`))
    await expect(byTestId(page, 'request-provenance-note')).toContainText(
      'Filed by hand from an action of this rule',
    )
    await expect(byTestId(page, 'request-evidence')).toHaveCount(0)
  })

  test('the owner gives the rule a task to file as well', async ({ page, api }) => {
    test.skip(!requestID, 'the incident was not filed')
    await signIn(page.context(), OWNER, PASSWORD)
    const rulePath = `/projects/${projectID}/govern/monitoringRules?panel=${ruleID}`
    // A first load can end on the home page; go again until the rule shows.
    await expect(async () => {
      if (!page.url().includes(rulePath)) await page.goto(rulePath)
      await expect(byTestId(page, 'mr-panel')).toBeVisible({ timeout: 10000 })
    }).toPass({ timeout: 60000 })
    await byTestId(page, 'mr-panel-tab-actions').click()
    await byTestId(page, 'mr-action-add-task').click()
    await byTestId(page, 'mr-action-1-title').fill(TASK)
    await byTestId(page, 'mr-action-1-field-task_type').click()
    await page.locator('.p-select-option', { hasText: 'Investigation' }).click()
    await byTestId(page, 'panel-save').click()
    await expect(byTestId(page, 'panel-save')).toBeDisabled()
    await expect(byTestId(page, 'mr-panel-tab-actions-count')).toHaveText('2')

    await byTestId(page, 'mr-action-1-create').click()
    await expect(byTestId(page, 'mr-action-1-created')).toContainText(
      'TSK-0001 created in Manage › Tasks',
    )
    expect((await filed(api)).find((r: any) => r.ref === 'TSK-0001')).toMatchObject({
      type: 'task',
      title: TASK,
      meta: { fields: { task_type: 'investigation' } },
      source: 'monitoring',
    })
  })
})
