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
//
// The project, its policy and AI system and both members are made and
// removed here, through the API as the e2e administrator; the builder signs in
// through the login form.

const STAMP = Date.now()
const OWNER = `e2e-read-owner-${STAMP}@local.dev`
const BUILDER = `e2e-read-builder-${STAMP}@local.dev`
const PASSWORD = `Members-${STAMP}!a1`

test.describe.serial('a project section the role cannot read', () => {
  test.use({ storageState: SIGNED_OUT })

  let projectID = ''
  let policyID = ''
  let aiSystemID = ''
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
        ...builder.capabilities,
        'context.policies': [],
        'context.riskScenarios': [],
        'govern.riskScenarios': [],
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
