import { appReady, byTestId, expect, shot, signIn, SIGNED_OUT, test } from '../../fixtures'
import { addOwnerAndBuilder, removeProject } from './_members'

// Govern › AI Systems (sections/project/components/aiSystems): a governance
// owner of a project, who is no administrator, defines an AI system in the
// draft, picks the resources it is built from, classifies it and records its
// human oversight and transparency, and finds it all again after a reload; a
// builder of the same project, whose role only reads Govern, sees the system
// and cannot change it.
//
// The project, its module and agent and both members are made and removed
// here, through the API as the e2e administrator; the members sign in through
// the login form.

const STAMP = Date.now()
const OWNER = `e2e-ais-owner-${STAMP}@local.dev`
const BUILDER = `e2e-ais-builder-${STAMP}@local.dev`
const PASSWORD = `Members-${STAMP}!A1`
const NAME = `Ticket reply assistant ${STAMP}`
const PURPOSE = 'Drafts a reply to each new ticket for a support agent to review.'

test.describe.serial('an AI system defined in a project', () => {
  test.use({ storageState: SIGNED_OUT })

  let projectID = ''
  let moduleID = ''
  let agentID = ''
  const userIDs: string[] = []

  test.beforeAll(async ({ api }) => {
    const project = await api.system('projectCreate', {
      handle: `e2e_ais_${STAMP}`,
      meta: { name: `e2e AI systems ${STAMP}` },
    })
    projectID = project.projectID

    const module = await api.compose('moduleCreate', {
      namespaceID: project.config.namespaceID,
      name: 'Ticket',
      handle: 'ticket',
      fields: [{ name: 'subject', kind: 'String' }],
      meta: {},
    })
    moduleID = module.moduleID
    // The knowledge register and the Sensitive Data Registry are what the
    // AI system's cards draw from.
    await api.system('projectKnowledgeRegisterCreate', {
      projectID,
      name: 'Support help centre',
      status: 'approved',
      moduleIDs: [moduleID],
    })

    const agent = await api.system('agentCreate', {
      projectID,
      handle: `triage_${STAMP}`,
      meta: { short: 'Support triage assistant' },
    })
    agentID = agent.agentID

    await api.system('projectSensitiveDataCreate', {
      projectID,
      name: 'Ticket text',
      category: 'personal',
      level: 'confidential',
      purpose: 'Answering the customer',
      locations: [
        { id: 'l1', kind: 'database-field', place: 'Ticket', moduleID, field: 'subject' },
      ],
    })
    await api.system('projectSensitiveDataCreate', {
      projectID,
      name: 'Triage prompts',
      category: 'personal',
      level: 'internal',
      locations: [{ id: 'l2', kind: 'prompt', place: 'Support triage assistant' }],
    })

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

  test('a governance owner defines a system and picks what it is built from', async ({
    page,
    api,
  }) => {
    // One journey through the whole panel, with a sign-in and a reload.
    test.setTimeout(60000)
    await signIn(page.context(), OWNER, PASSWORD)
    await page.goto(`/projects/${projectID}/govern/aiSystems`)
    await appReady(page)
    await expect(byTestId(page, 'ais-empty')).toBeVisible()

    await byTestId(page, 'ais-new').click()
    await expect(byTestId(page, 'ais-panel')).toBeVisible()
    // A new one is started from New only; its pane carries the advice.
    await expect(byTestId(page, 'panel-subtitle')).toHaveText(
      'One intended purpose per system. Split anything that serves two.',
    )
    await byTestId(page, 'ais-name').fill(NAME)
    await byTestId(page, 'ais-purpose').fill(PURPOSE)
    await byTestId(page, 'ais-end-users').fill('Support agents')
    await expect(byTestId(page, 'ais-panel-no-agent')).toBeVisible()

    // The knowledge-base card follows the modules picked: the module the
    // register entry is built on brings it in, with that module named. The
    // sensitive data card brings in each Registry entry recorded as appearing
    // in a component picked: a field of the module, a prompt of the agent.
    await expect(byTestId(page, 'ais-governance-knowledgeBases-count')).toHaveText('0')
    await expect(byTestId(page, 'ais-governance-personalData-count')).toHaveText('0')
    await byTestId(page, `ais-picker-item-module-${moduleID}`).click()
    await expect(byTestId(page, 'ais-governance-knowledgeBases-count')).toHaveText('1')
    await expect(byTestId(page, 'ais-governance-knowledgeBases')).toContainText(
      'Support help centre',
    )
    await expect(byTestId(page, 'ais-governance-knowledgeBases')).toContainText('Ticket')
    await expect(byTestId(page, 'ais-governance-personalData-count')).toHaveText('1')
    await expect(byTestId(page, 'ais-governance-personalData')).toContainText('Ticket text')
    await expect(byTestId(page, 'ais-governance-personalData')).toContainText('Confidential')
    await byTestId(page, `ais-picker-item-agent-${agentID}`).click()
    await expect(byTestId(page, 'ais-governance-personalData-count')).toHaveText('2')
    await expect(byTestId(page, 'ais-governance-personalData')).toContainText('Triage prompts')
    await expect(byTestId(page, 'ais-panel-no-agent')).toHaveCount(0)
    await expect(byTestId(page, 'ais-picker-count')).toContainText('2 of 2')

    await byTestId(page, 'panel-save').click()
    await expect(page).toHaveURL(/[?&]panel=\d+/)
    await expect(byTestId(page, 'panel-save')).toBeDisabled()
    await shot(page, 'ais-panel')

    // Answers on the Classification tab give the result as they are picked.
    await byTestId(page, 'ais-tab-classification').click()
    await expect(byTestId(page, 'ais-tab-classification-count')).toHaveText('0/7')
    await byTestId(page, 'ais-cls-ai-yes').click()
    await byTestId(page, 'ais-cls-prohib-f').click()
    await expect(byTestId(page, 'ais-cls-result-label')).toHaveText('Prohibited')
    await expect(byTestId(page, 'ais-cls-skip-annex1')).toBeVisible()
    await byTestId(page, 'panel-save').click()
    await expect(byTestId(page, 'panel-save')).toBeDisabled()

    // The tab badges on Human oversight and Transparency count the points that
    // hold text.
    await byTestId(page, 'ais-tab-oversight').click()
    await expect(byTestId(page, 'ais-tab-oversight-count')).toHaveText('0/9')
    await expect(byTestId(page, 'ais-oversight-recorded')).toHaveText('0/9 recorded')
    await byTestId(page, 'ais-oversight-who').fill('The support supervisor on duty')
    await byTestId(page, 'ais-oversight-stop').fill('Pausing the agent stops every draft.')
    await expect(byTestId(page, 'ais-tab-oversight-count')).toHaveText('2/9')
    await byTestId(page, 'ais-tab-transparency').click()
    await expect(byTestId(page, 'ais-tab-transparency-count')).toHaveText('0/11')
    await byTestId(page, 'ais-transparency-disclosure').fill('Each draft is marked as AI-written.')
    await expect(byTestId(page, 'ais-transparency-recorded')).toHaveText('1/11 recorded')
    await byTestId(page, 'panel-save').click()
    await expect(byTestId(page, 'panel-save')).toBeDisabled()

    // Everything saved comes back after a reload, the classification with the
    // server's result.
    await page.reload()
    await expect(byTestId(page, 'ais-name')).toHaveValue(NAME)
    await expect(byTestId(page, 'ais-purpose')).toHaveText(PURPOSE)
    await expect(byTestId(page, 'ais-end-users')).toHaveValue('Support agents')
    await expect(byTestId(page, 'ais-panel-stage')).toHaveText('Defined')
    await expect(byTestId(page, `ais-picker-item-agent-${agentID}`)).toHaveAttribute(
      'aria-checked',
      'true',
    )
    await expect(byTestId(page, 'ais-tab-classification-count')).toHaveText('Prohibited')
    await expect(byTestId(page, 'ais-tab-oversight-count')).toHaveText('2/9')
    await expect(byTestId(page, 'ais-tab-transparency-count')).toHaveText('1/11')
    await byTestId(page, 'ais-tab-classification').click()
    await expect(byTestId(page, 'ais-cls-duty-stopUse')).toBeVisible()
    await byTestId(page, 'ais-tab-oversight').click()
    await expect(byTestId(page, 'ais-oversight-who')).toHaveValue('The support supervisor on duty')
    await shot(page, 'ais-oversight')
    const stored = await api.system('projectAiSystemRead', {
      projectID,
      projectAiSystemID: new URL(page.url()).searchParams.get('panel'),
    })
    expect(stored.riskClass).toBe('prohibited')
    expect(stored.meta.oversight).toEqual({
      who: 'The support supervisor on duty',
      stop: 'Pausing the agent stops every draft.',
    })
    expect(stored.meta.transparency).toEqual({
      disclosure: 'Each draft is marked as AI-written.',
    })
    await byTestId(page, 'ais-tab-components').click()

    await byTestId(page, 'ais-picker-mode').getByText('Diagram').click()
    await expect(byTestId(page, 'ais-picker-graph')).toBeVisible()
    await expect(byTestId(page, 'dependency-node-picked')).toHaveCount(2)
    await shot(page, 'ais-diagram')

    await byTestId(page, 'panel-back').click()
    const card = page.locator('[data-test-id^="ais-card-"]').first()
    await expect(card).toContainText(NAME)
    await expect(card).toContainText('2 components included')
    await expect(card).toContainText('1 knowledge base')
    await expect(byTestId(page, 'ais-define')).toHaveCount(0)
    await shot(page, 'ais-list')
  })

  test('a builder sees the system and cannot change it', async ({ page }) => {
    await signIn(page.context(), BUILDER, PASSWORD)
    await page.goto(`/projects/${projectID}/govern/aiSystems`)
    await appReady(page)
    const card = page.locator('[data-test-id^="ais-card-"]').first()
    await expect(card).toContainText(NAME)
    await expect(byTestId(page, 'ais-new')).toHaveCount(0)

    await card.click()
    await expect(byTestId(page, 'ais-panel')).toBeVisible()
    await expect(byTestId(page, 'ais-name')).toBeDisabled()
    await expect(byTestId(page, 'panel-save')).toHaveCount(0)
    await expect(page.locator('[data-test-id^="ais-picker-item-"]').first()).toBeDisabled()
    await byTestId(page, 'ais-tab-oversight').click()
    await expect(byTestId(page, 'ais-tab-oversight-count')).toHaveText('2/9')
    await expect(byTestId(page, 'ais-oversight-who')).toBeDisabled()
  })
})
