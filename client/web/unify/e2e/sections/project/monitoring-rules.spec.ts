import type { Page } from '@playwright/test'
import { byTestId, expect, shot, signIn, SIGNED_OUT, test, type Api } from '../../fixtures'
import { menuItem } from './_menu'
import { addOwnerAndBuilder, removeProject } from './_members'

// Govern › Monitoring Rules (sections/project/components/monitoringRules): a
// governance owner of a project, who is no administrator, writes a rule on a
// harm scenario that watches one runtime enforcement trip, activates it,
// turns it into an ordered sequence, finds it again after a reload and on its
// card, duplicates it and deletes the copy; the enforcement's card counts the
// rule watching it, and a rule made from the enforcement opens as a draft on
// its trigger. Paused, the rule covers nothing: the scenario and the
// enforcement are flagged again. A builder of the same project, whose role
// only reads Govern, sees the rule and cannot change it. Once the enforcement
// is deleted, the step still names it and is flagged as deleted, and the rule
// can still be activated, covering nothing. A count rule tripped by two
// reads of the AI system lists its firing, whose evidence holds both reads,
// and on request the project's activity around it, and what the AI system's
// own workflow did and logged around it. The scenario filter offers
// only the chosen AI system's scenarios and lets go of another system's.
//
// The project, its AI system, scenario, enforcement and both members are made
// and removed here, through the API as the e2e administrator; the members
// sign in through the login form.

const STAMP = Date.now()
const OWNER = `e2e-mr-owner-${STAMP}@local.dev`
const BUILDER = `e2e-mr-builder-${STAMP}@local.dev`
const PASSWORD = `Members-${STAMP}!A1`
const NAME = `Advice blocked then edited ${STAMP}`
const SCENARIO = `Misleading advice ${STAMP}`
const ENFORCEMENT = `Restricted advice ${STAMP}`
const TRIGGER = 'system:project-runtime-enforcement.trigger'
const UPDATE = 'compose:record.update'
const LOOKUP = 'system:project-ai-system.lookup'

// Picks an event by its key, which the picker searches but does not show.
async function pickEvent(page: Page, i: number, event: string) {
  await byTestId(page, `mr-step-event-${i}`).click()
  await page.locator('.p-select-filter').fill(event)
  await expect(page.locator('.p-select-option')).toHaveCount(1)
  await page.locator('.p-select-option').click()
}

test.describe.serial('a rule written in Govern › Monitoring Rules', () => {
  test.use({ storageState: SIGNED_OUT })

  let projectID = ''
  let scenarioID = ''
  let enforcementID = ''
  let aiSystemID = ''
  const userIDs: string[] = []

  const stored = (api: Api, page: Page) =>
    api.system('projectMonitoringRuleRead', {
      projectID,
      projectMonitoringRuleID: new URL(page.url()).searchParams.get('panel'),
    })

  test.beforeAll(async ({ api }) => {
    const project = await api.system('projectCreate', {
      handle: `e2e_mr_${STAMP}`,
      meta: { name: `e2e Monitoring Rules ${STAMP}` },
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
    aiSystemID = system.projectAiSystemID
    const enforcement = await api.system('projectRuntimeEnforcementCreate', {
      projectID,
      title: ENFORCEMENT,
      status: 'draft',
      riskScenarioID: scenarioID,
    })
    enforcementID = enforcement.projectRuntimeEnforcementID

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

  test('a governance owner writes, activates and duplicates a rule', async ({ page, api }) => {
    await signIn(page.context(), OWNER, PASSWORD)
    await page.goto(`/projects/${projectID}/govern/runtimeEnforcement`)
    await expect(byTestId(page, 'rte-unwatched')).toHaveText(
      '1 enforcement has no active monitoring rule watching its event.',
    )

    await page.goto(`/projects/${projectID}/govern/monitoringRules`)
    await expect(byTestId(page, 'mr-empty')).toContainText('Add a rule for each pattern')
    await expect(byTestId(page, 'mr-uncovered')).toHaveText(
      '1 harm scenario has no active rule attached',
    )

    await byTestId(page, 'mr-new').click()
    await expect(byTestId(page, 'mr-panel')).toBeVisible()
    await byTestId(page, 'mr-name').fill(NAME)
    await byTestId(page, 'mr-scenario').click()
    await page.locator('.p-select-option', { hasText: SCENARIO }).click()
    await expect(byTestId(page, 'mr-scenario-siblings')).toContainText('The only rule')

    // A record event takes a module; an enforcement event takes an enforcement.
    await pickEvent(page, 0, TRIGGER)
    await byTestId(page, 'mr-step-target-0').click()
    await page.locator('.p-select-option', { hasText: ENFORCEMENT }).click()
    await byTestId(page, 'mr-step-note-0').fill('medical wording')
    // InputNumber commits its value on blur.
    await page.locator('#mr-window').fill('2')
    await page.locator('#mr-window').press('Tab')
    await expect(byTestId(page, 'mr-summary-text')).toHaveText(
      `Runtime Enforcement Triggered on ${ENFORCEMENT} — once within 2 hours`,
    )
    await byTestId(page, 'mr-state-active').click()

    await byTestId(page, 'panel-save').click()
    await expect(page).toHaveURL(/[?&]panel=\d+/)
    await expect(byTestId(page, 'panel-save')).toBeDisabled()
    await expect(byTestId(page, 'mr-summary')).not.toContainText('corteza::')
    await expect(byTestId(page, 'mr-window-hint')).toHaveText(
      'Measured back from each matching event. After it fires, the rule stays quiet for one period.',
    )
    await expect(byTestId(page, 'mr-logged-fires')).toHaveText('Not yet fired')

    const enforcementRef = `corteza::system:project-runtime-enforcement/${enforcementID}`
    expect(await stored(api, page)).toMatchObject({
      name: NAME,
      status: 'active',
      pattern: 'single-window',
      riskScenarioID: scenarioID,
      meta: {
        windowN: 2,
        windowUnit: 'hours',
        steps: [{ event: TRIGGER, target: enforcementRef, scope: 'medical wording' }],
      },
    })

    await page.reload()
    await expect(byTestId(page, 'mr-name')).toHaveValue(NAME)
    await expect(byTestId(page, 'mr-panel-status')).toHaveText('Active')
    await expect(byTestId(page, 'mr-pattern-single-window')).toHaveAttribute('aria-checked', 'true')
    await expect(byTestId(page, 'panel-save')).toBeDisabled()

    // A sequence takes a second step on the same event; the record edit is
    // moved first, and the order is what is stored.
    await byTestId(page, 'mr-pattern-strict-seq').click()
    await expect(byTestId(page, 'mr-step-1')).toBeVisible()
    await pickEvent(page, 1, UPDATE)
    // A record update narrows to a field and a record once a module is chosen.
    await expect(byTestId(page, 'mr-step-field-1')).toBeVisible()
    await expect(byTestId(page, 'mr-step-record-1')).toBeDisabled()
    await expect(byTestId(page, 'mr-step-target-note-1')).toHaveText(
      'Watching records of every module in this version. Pick a module to make this targeted — then a field or one record to narrow it further.',
    )
    await expect(byTestId(page, 'mr-step-field-0')).toHaveCount(0)
    await byTestId(page, 'mr-step-up-1').click()
    await expect(byTestId(page, 'mr-summary-text')).toHaveText(
      `In order: Update Record → Runtime Enforcement Triggered on ${ENFORCEMENT} — within 2 hours`,
    )
    await shot(page, 'monitoring-rules-panel')
    await byTestId(page, 'panel-save').click()
    await expect(byTestId(page, 'panel-save')).toBeDisabled()
    expect((await stored(api, page)).meta.steps).toEqual([
      { event: UPDATE },
      { event: TRIGGER, target: enforcementRef, scope: 'medical wording' },
    ])

    await byTestId(page, 'panel-back').click()
    const card = page.locator('[data-test-id^="mr-card-"]').first()
    await expect(card).toContainText(NAME)
    await expect(card).toContainText(`Harm · ${SCENARIO}`)
    await expect(card).toContainText('Strict sequence in a period')
    await expect(card).toContainText('2 events')
    await expect(card).toContainText('Not yet fired')
    await expect(card).toContainText('Active')
    await expect(byTestId(page, 'mr-uncovered')).toHaveText(
      'Every harm scenario has at least one active rule',
    )
    await shot(page, 'monitoring-rules-list')

    // A duplicate, from the card's ⋮, is a new draft with the same pattern,
    // opened at once.
    await menuItem(page, card, 'duplicate')
    await expect(byTestId(page, 'mr-name')).toHaveValue(`${NAME} (copy)`)
    await expect(byTestId(page, 'mr-panel-status')).toHaveText('Draft')
    await expect(byTestId(page, 'mr-step-1')).toBeVisible()
    await expect(byTestId(page, 'panel-save')).toBeDisabled()
    expect((await stored(api, page)).status).toBe('draft')

    await byTestId(page, 'panel-delete').click()
    await page.locator('.p-confirmdialog-accept-button').click()
    await expect(page.locator('[data-test-id^="mr-card-"]')).toHaveCount(1)
    await expect(byTestId(page, 'mr-counts')).toHaveText('1 rule')

    // A card's ⋮ deletes it once confirmed.
    await menuItem(page, card, 'duplicate')
    await expect(byTestId(page, 'mr-name')).toHaveValue(`${NAME} (copy)`)
    await byTestId(page, 'panel-back').click()
    const copy = page.locator('[data-test-id^="mr-card-"]', { hasText: `${NAME} (copy)` })
    await menuItem(page, copy, 'delete')
    await page.locator('.p-confirmdialog-accept-button').click()
    await expect(page.locator('[data-test-id^="mr-card-"]')).toHaveCount(1)
    await expect(byTestId(page, 'mr-counts')).toHaveText('1 rule')

    // The enforcement the rule names counts it, on its card and in its panel.
    await page.goto(`/projects/${projectID}/govern/runtimeEnforcement`)
    await expect(byTestId(page, `rte-watching-${enforcementID}`)).toHaveText(
      '1 active rule watching',
    )
    await expect(byTestId(page, 'rte-unwatched')).toHaveText(
      'Every enforcement has an active monitoring rule watching its event.',
    )
    await byTestId(page, `rte-card-${enforcementID}`).click()
    await expect(byTestId(page, 'rte-logged-rules')).toHaveText(`Watched by ${NAME}`)

    // A rule made from the enforcement is a draft on its trigger, for its
    // scenario, opened in Monitoring Rules.
    await expect(byTestId(page, 'rte-make-rule')).toHaveText('Add another monitoring rule')
    await byTestId(page, 'rte-make-rule').click()
    await expect(page).toHaveURL(/\/govern\/monitoringRules\?panel=\d+/)
    await expect(byTestId(page, 'mr-name')).toHaveValue(`Runtime enforcement — ${ENFORCEMENT}`)
    await expect(byTestId(page, 'mr-panel-status')).toHaveText('Draft')
    await expect(byTestId(page, 'mr-scenario')).toContainText(SCENARIO)
    await expect(byTestId(page, 'mr-pattern-single')).toHaveAttribute('aria-checked', 'true')
    await expect(byTestId(page, 'mr-summary-text')).toHaveText(
      `Every time: Runtime Enforcement Triggered on ${ENFORCEMENT}`,
    )
    await expect(byTestId(page, 'panel-save')).toBeDisabled()
    await byTestId(page, 'panel-delete').click()
    await page.locator('.p-confirmdialog-accept-button').click()
    await expect(byTestId(page, 'mr-counts')).toHaveText('1 rule')
  })

  test('a paused rule covers nothing', async ({ page, api }) => {
    await signIn(page.context(), OWNER, PASSWORD)
    await page.goto(`/projects/${projectID}/govern/monitoringRules`)
    await page.locator('[data-test-id^="mr-card-"]').first().click()
    await byTestId(page, 'mr-state-paused').click()
    await byTestId(page, 'panel-save').click()
    await expect(byTestId(page, 'panel-save')).toBeDisabled()
    expect((await stored(api, page)).status).toBe('paused')
    await byTestId(page, 'panel-back').click()
    await expect(byTestId(page, 'mr-uncovered')).toHaveText(
      '1 harm scenario has no active rule attached',
    )
    await page.goto(`/projects/${projectID}/govern/runtimeEnforcement`)
    await expect(byTestId(page, `rte-watching-${enforcementID}`)).toHaveText(
      'No active rule watching',
    )
    await expect(byTestId(page, 'rte-unwatched')).toHaveText(
      '1 enforcement has no active monitoring rule watching its event.',
    )
  })

  test('a builder sees the rule and cannot change it', async ({ page }) => {
    await signIn(page.context(), BUILDER, PASSWORD)
    await page.goto(`/projects/${projectID}/govern/monitoringRules`)
    const card = page.locator('[data-test-id^="mr-card-"]').first()
    await expect(card).toContainText(NAME)
    await expect(byTestId(page, 'mr-new')).toHaveCount(0)
    // Nothing in the ⋮ is theirs to use: no Duplicate or Delete, and no grant.
    await expect(page.locator('[data-test-id^="mr-menu-"]')).toHaveCount(0)

    await card.click()
    await expect(byTestId(page, 'mr-panel')).toBeVisible()
    await expect(byTestId(page, 'mr-name')).toBeDisabled()
    await expect(byTestId(page, 'mr-pattern-count')).toBeDisabled()
    await expect(byTestId(page, 'mr-step-note-1')).toBeDisabled()
    await expect(byTestId(page, 'mr-step-add')).toHaveCount(0)
    await expect(byTestId(page, 'panel-save')).toHaveCount(0)

    await page.goto(`/projects/${projectID}/govern/runtimeEnforcement?panel=${enforcementID}`)
    await expect(byTestId(page, 'rte-logged-rules')).toHaveText(
      'No active monitoring rule watches this event yet.',
    )
    await expect(byTestId(page, 'rte-make-rule')).toHaveCount(0)
  })

  test('the register lists rules as rows that open', async ({ page }) => {
    await signIn(page.context(), BUILDER, PASSWORD)
    await page.goto(`/projects/${projectID}/govern/monitoringRules`)
    await byTestId(page, 'view-list').click()
    await expect(byTestId(page, 'mr-grid')).toHaveCount(0)
    const row = page.locator('[data-test-id^="mr-row-"]').first()
    await expect(row).toContainText(NAME)
    await expect(byTestId(page, 'mr-table')).toContainText('Not yet fired')

    await row.click()
    await expect(byTestId(page, 'mr-panel')).toBeVisible()
  })

  test('a rule whose enforcement was deleted is flagged and still saves', async ({ page, api }) => {
    await api.system('projectRuntimeEnforcementDelete', {
      projectID,
      projectRuntimeEnforcementID: enforcementID,
    })

    await signIn(page.context(), OWNER, PASSWORD)
    await page.goto(`/projects/${projectID}/govern/monitoringRules`)
    await expect(page.locator('[data-test-id^="mr-gone-"]')).toHaveText(
      'Step 2 names something deleted from this version, so it matches nothing until it names another.',
    )

    await page.locator('[data-test-id^="mr-card-"]').first().click()
    await expect(byTestId(page, 'mr-step-target-1')).toContainText('Deleted runtime enforcement')
    await expect(byTestId(page, 'mr-step-target-note-1')).toContainText(
      'The runtime enforcement this step watched was deleted',
    )
    await byTestId(page, 'mr-state-active').click()
    await byTestId(page, 'panel-save').click()
    await expect(byTestId(page, 'panel-save')).toBeDisabled()
    const saved = await stored(api, page)
    expect(saved.status).toBe('active')
    expect(saved.meta.steps[1].target).toBe(
      `corteza::system:project-runtime-enforcement/${enforcementID}`,
    )

    await byTestId(page, 'panel-back').click()
    await expect(byTestId(page, 'mr-uncovered')).toHaveText(
      '1 harm scenario has no active rule attached',
    )
  })

  test("a rule's firing opens the evidence behind it", async ({ page, api }) => {
    const rule = await api.system('projectMonitoringRuleCreate', {
      projectID,
      name: `Repeated reads ${STAMP}`,
      status: 'active',
      pattern: 'count',
      riskScenarioID: scenarioID,
      windowN: 1,
      windowUnit: 'hours',
      count: 2,
      steps: [{ event: LOOKUP }],
    })
    const ruleID = rule.projectMonitoringRuleID
    const firings = () =>
      api.system('projectMonitoringRuleFirings', { projectID, projectMonitoringRuleID: ruleID })

    // The evaluator reloads its rules after a rule action, asynchronously.
    await expect
      .poll(async () => {
        await api.system('projectAiSystemRead', { projectID, projectAiSystemID: aiSystemID })
        return (await firings()).length
      })
      .toBeGreaterThan(0)
    const [firing] = await firings()

    await signIn(page.context(), OWNER, PASSWORD)
    await page.goto(`/projects/${projectID}/govern/monitoringRules?panel=${ruleID}`)
    await expect(byTestId(page, 'mr-logged-fires')).toHaveText('Fired once')
    const row = byTestId(page, `mr-firing-${firing.firingID}`)
    await expect(row).toContainText('2 matching events')

    await byTestId(page, `mr-firing-evidence-${firing.firingID}`).click()
    await expect(byTestId(page, 'mr-evidence')).toBeVisible()
    await expect(byTestId(page, 'mr-evidence-matched')).toHaveText('2 events matched this rule')
    const group = byTestId(page, 'mr-evidence-group-0')
    await expect(group).toContainText('View AI System')
    await expect(group).not.toContainText(LOOKUP)
    await expect(group).toContainText('2 events')
    const rows = group.locator('[data-test-id^="mr-evidence-row-"][data-test-id$="-toggle"]')
    await expect(rows).toHaveCount(2)
    await rows.first().click()
    await expect(group.locator('[data-test-id$="-meta"]')).toContainText('View AI System')
    await expect(group.locator('[data-test-id$="-meta"]')).toContainText('info')

    // Around the firing: whatever the log kept for the project, the rule's
    // own creation and firing among it.
    await byTestId(page, 'mr-evidence-all').click()
    await expect(byTestId(page, 'mr-evidence-all-count')).toContainText('within ± 5 min')
    await expect(
      page.locator('[data-test-id^="mr-evidence-around-"][data-test-id$="-tag"]', {
        hasText: 'Project',
      }),
    ).not.toHaveCount(0)
    await shot(page, 'monitoring-rules-evidence')
    await byTestId(page, 'mr-evidence-close').click()
    await expect(byTestId(page, 'mr-evidence')).toHaveCount(0)
  })

  test("a firing's evidence includes what its AI system did around it", async ({ page, api }) => {
    const { set: rules } = await api.system('projectMonitoringRuleList', { projectID })
    const rule = rules.find((r: any) => r.name === `Repeated reads ${STAMP}`)
    const [firing] = await api.system('projectMonitoringRuleFirings', {
      projectID,
      projectMonitoringRuleID: rule.projectMonitoringRuleID,
    })

    // A workflow of the AI system, created and run right after the firing.
    const wf = await api.automation('workflowCreate', {
      projectID,
      handle: `e2e_mr_related_${STAMP}`,
      meta: { name: 'Escalate advice', description: '' },
      enabled: true,
      runAs: '0',
      ownedBy: userIDs[0],
      steps: [
        {
          stepID: '1',
          kind: 'expressions',
          arguments: [{ target: 'result', expr: '1 + 1', type: 'Integer' }],
        },
      ],
      paths: [],
    })
    await api.system('projectAiSystemEntryAdd', {
      projectID,
      projectAiSystemID: aiSystemID,
      resourceRef: `corteza::automation:workflow/${wf.workflowID}`,
    })
    await api.automation('workflowExec', { workflowID: wf.workflowID, stepID: '1', wait: true })

    await signIn(page.context(), OWNER, PASSWORD)
    await page.goto(
      `/projects/${projectID}/govern/monitoringRules?panel=${rule.projectMonitoringRuleID}`,
    )
    await byTestId(page, `mr-firing-evidence-${firing.firingID}`).click()
    await expect(byTestId(page, 'mr-evidence-related')).toContainText(
      'Only the events the rule pattern matched are shown.',
    )
    await expect(byTestId(page, 'mr-evidence-related-system')).toHaveCount(0)

    await byTestId(page, 'mr-evidence-related').click()
    await expect(byTestId(page, 'mr-evidence-related')).toContainText(
      'Other components of Support assistant within 5 min',
    )
    const system = byTestId(page, 'mr-evidence-related-system')
    await expect(system).toContainText('Other components in Support assistant')
    const run = byTestId(page, 'mr-evidence-related-run-0')
    await expect(byTestId(page, 'mr-evidence-related-run-0-title')).toHaveText(
      /^Escalate advice · run \d+$/,
    )
    await expect(byTestId(page, 'mr-evidence-related-run-0-hint')).toHaveText(
      'Touches Escalate advice in Support assistant. Whole run shown.',
    )
    await run.locator('[data-test-id$="-toggle"]').first().click()
    await expect(run.locator('[data-test-id$="-meta"]').first()).toContainText(
      'Escalate advice · Workflow',
    )
    await shot(page, 'monitoring-rules-evidence-related')

    await byTestId(page, 'mr-evidence-related-scope-automation').click()
    await expect(run).toBeVisible()
    await expect(system).toHaveCount(0)
    await byTestId(page, 'mr-evidence-related-scope-system').click()
    await expect(system).toBeVisible()
    await expect(run).toHaveCount(0)
  })

  test('the event log reference lists the events and starts a rule from one', async ({ page }) => {
    await signIn(page.context(), OWNER, PASSWORD)
    await page.goto(`/projects/${projectID}/govern/monitoringRules`)
    await byTestId(page, 'mr-evr-open').click()
    await expect(byTestId(page, 'mr-evr')).toBeVisible()
    await expect(byTestId(page, 'mr-evr-count')).toHaveText(/^\s*[1-9]\d* events/)

    // The full list scrolls; a category card is never squeezed below its rows.
    const group = page.locator('[data-test-id^="mr-evr-group-"]').first()
    const row = group.locator('[data-test-id^="mr-evr-event-"]').first()
    const [g, r] = [await group.boundingBox(), await row.boundingBox()]
    expect(g!.y + g!.height).toBeGreaterThanOrEqual(r!.y + r!.height)
    await expect(byTestId(page, 'mr-evr-group-Record Actions')).toBeVisible()
    await expect(
      byTestId(page, 'mr-evr-group-Record Actions').locator('[data-test-id="mr-evr-group-icon"]'),
    ).toHaveClass(/pi-table/)

    // Scrolling keeps the toolbar in place and the category's header over its rows.
    const covered = await byTestId(page, `mr-evr-event-${UPDATE}`).evaluate(row => {
      row.scrollIntoView({ block: 'start' })
      const list = row.closest('[data-test-id="mr-evr-list"]')!.getBoundingClientRect()
      const head = row.closest('section')!.querySelector('[data-test-id="mr-evr-group-head"]')!
      const h = head.getBoundingClientRect().height
      return [2, h - 2].map(y =>
        head.contains(document.elementFromPoint(list.left + 60, list.top + y)),
      )
    })
    expect(covered).toEqual([true, true])
    await expect(byTestId(page, 'mr-evr-filter')).toBeInViewport()

    // Resource and kinds of action narrow the list as chips; reopening clears them.
    await byTestId(page, 'mr-evr-filter').click()
    await byTestId(page, 'mr-evr-filter-resource').click()
    await page.getByRole('option', { name: /Record Actions/ }).click()
    await byTestId(page, 'mr-evr-filter-panel').click({ position: { x: 4, y: 4 } })
    await byTestId(page, 'mr-evr-filter-kind-delete').click()
    await byTestId(page, 'mr-evr-filter-kind-restore').click()
    await expect(byTestId(page, 'mr-evr-count')).toHaveText(/^\s*2 of /)
    await expect(byTestId(page, 'mr-evr-event-compose:record.delete')).toBeVisible()
    await expect(byTestId(page, 'mr-evr-event-compose:record.undelete')).toBeVisible()
    await expect(byTestId(page, `mr-evr-event-${UPDATE}`)).toHaveCount(0)
    await expect(byTestId(page, 'mr-evr-chip-kind')).toContainText('Delete, Restore')
    await byTestId(page, 'mr-evr-count').click()
    await byTestId(page, 'mr-evr-chip-kind').locator('[data-pc-section="removeicon"]').click()
    await expect(byTestId(page, `mr-evr-event-${UPDATE}`)).toBeVisible()
    await byTestId(page, 'mr-evr-close').click()
    await byTestId(page, 'mr-evr-open').click()
    await expect(byTestId(page, 'mr-evr-count')).not.toContainText('of')

    // Titles and log messages are shown; the key only finds the event.
    await byTestId(page, 'mr-evr-search').locator('input').fill(UPDATE)
    await expect(byTestId(page, 'mr-evr-count')).toContainText('1 of')
    const event = byTestId(page, `mr-evr-event-${UPDATE}`)
    await expect(event).toContainText('Update Record')
    await expect(event).toContainText('updated ‹record›')
    await expect(event).not.toContainText(UPDATE)
    await shot(page, 'monitoring-rules-event-reference')

    await byTestId(page, `mr-evr-create-${UPDATE}`).click()
    await expect(byTestId(page, 'mr-evr')).toHaveCount(0)
    await expect(byTestId(page, 'mr-name')).toHaveValue('Rule from “Update Record”')
    await expect(byTestId(page, 'mr-pattern-single')).toHaveAttribute('aria-checked', 'true')
    await expect(byTestId(page, 'mr-summary-text')).toHaveText('Every time: Update Record')
  })

  test('the scenario filter follows the chosen AI system', async ({ page, api }) => {
    const other = await api.system('projectAiSystemCreate', {
      projectID,
      name: 'Billing assistant',
    })
    await api.system('projectFriaScenarioCreate', {
      projectID,
      aiSystemIDs: [other.projectAiSystemID],
      title: `Overcharge ${STAMP}`,
      severity: 'high',
    })

    await signIn(page.context(), OWNER, PASSWORD)
    await page.goto(`/projects/${projectID}/govern/monitoringRules`)
    await byTestId(page, 'mr-filter').click()
    await byTestId(page, 'mr-filter-riskScenarioID').click()
    await page.locator('.p-select-option', { hasText: SCENARIO }).click()
    await expect(byTestId(page, 'mr-chip-riskScenarioID')).toBeVisible()

    await byTestId(page, 'mr-filter-aiSystemID').click()
    await page.locator('.p-select-option', { hasText: 'Billing assistant' }).click()
    await expect(byTestId(page, 'mr-chip-riskScenarioID')).toHaveCount(0)
    await byTestId(page, 'mr-filter-riskScenarioID').click()
    await expect(page.locator('.p-select-option', { hasText: `Overcharge ${STAMP}` })).toBeVisible()
    await expect(page.locator('.p-select-option', { hasText: SCENARIO })).toHaveCount(0)
  })
})
