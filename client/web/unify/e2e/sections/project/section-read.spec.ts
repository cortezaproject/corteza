import {
  appReady,
  byTestId,
  clientsOn,
  expect,
  shot,
  signIn,
  SIGNED_OUT,
  test,
} from '../../fixtures'
import { addOwnerAndBuilder, removeProject } from './_members'

// Project role matrix › read: a builder whose role holds no read on Context ›
// Policies and on both Risk Scenarios sections finds neither in the
// navigation, gets "Restricted for your role" on a deep link, is refused the
// policy by the API, and sees the AI system's scenarios as restricted; once
// the administrator ticks edit on Policies for the role, Policies is back.
// The same role raises and signs nothing and hides Build › Agents, Setup ›
// Approval gates and Comply's frameworks: agents are gone from the navigation
// and the API and show as restricted in the AI system's components. It reads
// the gates of the stages it reads; once the gates are Build › Agents and the
// conformity record alone, they are refused and show as restricted on
// Publish.
//
// The project, its policy and AI system and both members are made and
// removed here, through the API as the e2e administrator; the builder signs in
// through the login form.

const STAMP = Date.now()
const OWNER = `e2e-read-owner-${STAMP}@local.dev`
const BUILDER = `e2e-read-builder-${STAMP}@local.dev`
const PASSWORD = `Members-${STAMP}!A1`

test.describe.serial('a project section the role cannot read', () => {
  test.use({ storageState: SIGNED_OUT })

  let projectID = ''
  let policyID = ''
  let aiSystemID = ''
  let agentID = ''
  const userIDs: string[] = []

  test.beforeAll(async ({ api }) => {
    const project = await api.system('projectCreate', {
      handle: `e2e_read_${STAMP}`,
      meta: { name: `e2e section read ${STAMP}` },
    })
    projectID = project.projectID

    const policy = await api.system('projectPolicyCreate', {
      projectID,
      title: 'Acceptable use',
      category: 'use-conduct',
      status: 'draft',
      kind: 'text',
      version: '0.1',
      body: 'First',
      ownerID: '0',
    })
    policyID = policy.projectPolicyID
    const system = await api.system('projectAiSystemCreate', {
      projectID,
      name: 'Help assistant',
    })
    aiSystemID = system.projectAiSystemID
    const agent = await api.system('agentCreate', {
      projectID,
      handle: `triage_${STAMP}`,
      meta: { short: 'Support triage assistant' },
    })
    agentID = agent.agentID
    await api.system('projectAiSystemEntryAdd', {
      projectID,
      projectAiSystemID: aiSystemID,
      resourceRef: `corteza::system:agent/${agentID}`,
    })

    await addOwnerAndBuilder(
      api,
      projectID,
      { owner: OWNER, builder: BUILDER, password: PASSWORD },
      userIDs,
    )
    const roles = await api.system('projectListRoles', { projectID })
    const builder = roles.set.find((r: any) => r.role === 'builder')
    await api.system('projectUpdateRole', {
      projectID,
      role: 'builder',
      capabilities: {
        ...Object.fromEntries(Object.keys(builder.capabilities).map(area => [area, ['read']])),
        'build.agents': [],
        'setup.gates': [],
        'context.policies': [],
        'context.riskScenarios': [],
        'govern.riskScenarios': [],
        'comply.euAiAct': [],
        'comply.iso42001': [],
        'comply.gdpr': [],
        'comply.nistAiRmf': [],
      },
    })
  })

  test.afterAll(async ({ api }) => {
    await removeProject(api, projectID, userIDs)
  })

  test('the builder neither finds nor opens what the role cannot read', async ({ page }) => {
    await signIn(page.context(), BUILDER, PASSWORD)
    await page.goto(`/projects/${projectID}/context/sensitiveData`)
    await appReady(page)
    await expect(byTestId(page, 'section-nav')).toBeVisible()
    await expect(byTestId(page, 'section-sensitiveData')).toBeVisible()
    await expect(byTestId(page, 'section-policies')).toHaveCount(0)
    await expect(byTestId(page, 'section-riskScenarios')).toHaveCount(0)

    await page.goto(`/projects/${projectID}/context/policies`)
    await expect(byTestId(page, 'section-restricted')).toContainText('Restricted for your role')
    await shot(page, 'section-restricted')

    const builder = clientsOn(page)
    const listed = await builder.system('projectPolicyList', { projectID })
    expect(listed.set ?? []).toHaveLength(0)
    const read = await builder
      .system('projectPolicyRead', { projectID, projectPolicyID: policyID })
      .then(
        () => 'read',
        () => 'refused',
      )
    expect(read).toBe('refused')

    await page.goto(`/projects/${projectID}/govern/aiSystems?panel=${aiSystemID}`)
    await byTestId(page, 'ais-tab-scenarios').click()
    await expect(byTestId(page, 'ais-scenarios-empty')).toHaveText('Restricted for your role')
  })

  test('the builder neither finds the agents nor the gates', async ({ page, api }) => {
    await signIn(page.context(), BUILDER, PASSWORD)
    await page.goto(`/projects/${projectID}/build/agents`)
    await appReady(page)
    await expect(byTestId(page, 'section-restricted')).toContainText('Restricted for your role')
    await expect(byTestId(page, 'section-chatbots')).toBeVisible()
    await expect(byTestId(page, 'section-agents')).toHaveCount(0)

    const builder = clientsOn(page)
    const listed = await builder.system('agentList', { projectID })
    expect(listed.set ?? []).toHaveLength(0)
    const refused = (fn: string, args: Record<string, unknown>) =>
      builder.system(fn, args).then(
        () => 'read',
        () => 'refused',
      )
    expect(await refused('agentRead', { agentID })).toBe('refused')
    const read = await builder.system('projectGates', { projectID })
    expect(read.gates.map((g: any) => g.key)).toEqual([
      'setup',
      'context',
      'build',
      'govern',
      'manage',
    ])
    await api.system('projectUpdateGates', { projectID, keys: ['build.agents'] })
    expect(await refused('projectGates', { projectID })).toBe('refused')
    const graph = await builder.system('projectGraph', { projectID })
    expect(graph.nodes.filter((n: any) => n.kind === 'agent')).toHaveLength(0)

    await page.goto(`/projects/${projectID}/govern/aiSystems?panel=${aiSystemID}`)
    await byTestId(page, 'ais-tab-components').click()
    await expect(byTestId(page, 'ais-picker-group-agent-restricted')).toBeVisible()
    await expect(byTestId(page, 'ais-picker-group-chatbot-restricted')).toHaveCount(0)

    // A section named on a page of one section is unknown, and lands on the page.
    await page.goto(`/projects/${projectID}/publish/publish`)
    await expect(page).toHaveURL(new RegExp(`/projects/${projectID}/publish$`))
    await expect(byTestId(page, 'publish-step-approval-toggle')).toHaveAttribute(
      'aria-expanded',
      'true',
    )
    await expect(byTestId(page, 'section-nav')).toHaveCount(0)
    await expect(byTestId(page, 'publish-gates-restricted')).toBeVisible()
    await shot(page, 'publish-gates-restricted')
  })

  test('ticking edit on Policies for the role brings the section back', async ({ page, api }) => {
    const admin = api.page
    await admin.goto(`/projects/${projectID}/setup/members?panel=builder`)
    await expect(byTestId(admin, 'role-panel-matrix')).toBeVisible()
    await byTestId(admin, 'companion-expand-context').click()
    await byTestId(admin, 'companion-cell-context.policies-edit').click()
    await expect(byTestId(admin, 'companion-cell-context.policies-read')).toHaveAttribute(
      'data-state',
      'own',
    )
    await byTestId(admin, 'role-panel-save').click()
    await expect(byTestId(admin, 'role-panel-save')).toBeDisabled()

    await signIn(page.context(), BUILDER, PASSWORD)
    await page.goto(`/projects/${projectID}/context/policies`)
    await appReady(page)
    await expect(byTestId(page, 'section-policies')).toBeVisible()
    await expect(byTestId(page, 'section-restricted')).toHaveCount(0)
    const read = await clientsOn(page).system('projectPolicyRead', {
      projectID,
      projectPolicyID: policyID,
    })
    expect(read.title).toBe('Acceptable use')
  })
})
