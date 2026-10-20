import { BASE_URL, byTestId, clientsOn, contextAs, expect, SIGNED_OUT, test } from '../../fixtures'

// Two governance owners of one project, Ana and Bo, on the same register
// entry: Bo's save raises Ana's strip, a later one turns her Save into the
// conflict dialog, and the topbar pill shows who else has the entry open.
// The policy register carries the full ladder; sensitive data shows the
// shared seam carries to another register.
const STAMP = Date.now().toString(36)
const PASSWORD = 'E2e-Strong-Passw0rd!'
const ANA = { name: `Ana ${STAMP}`, email: `e2e-reg-ana-${STAMP}@local.dev` }
const BO = { name: `Bo ${STAMP}`, email: `e2e-reg-bo-${STAMP}@local.dev` }

type Page = import('@playwright/test').Page

test.describe.serial('project register collaboration', () => {
  test.use({ storageState: SIGNED_OUT })

  let projectID: string
  let policyID: string
  let sensitiveID: string
  const userIDs: string[] = []
  let ana: Page
  let bo: Page

  const policyPath = () => `${BASE_URL}/projects/${projectID}/context/policies?panel=${policyID}`
  const sensitivePath = () =>
    `${BASE_URL}/projects/${projectID}/govern/sensitiveData?panel=${sensitiveID}`
  const wait = (ms: number) => new Promise(r => setTimeout(r, ms))

  test.beforeAll(async ({ api, browser }) => {
    const project = await api.system('projectCreate', {
      handle: `e2e_reg_${STAMP}`,
      meta: { name: `e2e registers ${STAMP}` },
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
      clauses: [],
      history: [],
    })
    policyID = policy.projectPolicyID
    const sensitive = await api.system('projectSensitiveDataCreate', {
      projectID,
      name: 'Student grades',
      category: 'personal',
      level: 'confidential',
      status: 'draft',
      ownerID: '0',
      subject: 'Students',
      description: 'First',
      purpose: '',
      source: '',
    })
    sensitiveID = sensitive.projectSensitiveDataID

    const groups = await api.system('userGroupList', { limit: 1 })
    for (const who of [ANA, BO]) {
      const user = await api.system('userCreate', {
        ...who,
        userGroupID: groups.set[0].userGroupID,
      })
      userIDs.push(user.userID)
      await api.system('userSetPassword', { userID: user.userID, password: PASSWORD })
      await api.system('projectAddMember', {
        projectID,
        userID: user.userID,
        role: 'governance-owner',
      })
    }

    ana = await (await contextAs(browser, ANA.email, PASSWORD)).newPage()
    bo = await (await contextAs(browser, BO.email, PASSWORD)).newPage()
  })

  test.afterAll(async ({ api }) => {
    await ana?.context().close()
    await bo?.context().close()
    if (projectID) await api.system('projectDelete', { projectID }).catch(() => {})
    for (const userID of userIDs) await api.system('userDelete', { userID }).catch(() => {})
  })

  test('policy: pill, live strip with Reload, conflict dialog with Overwrite', async () => {
    await ana.goto(policyPath())
    const title = byTestId(ana, 'policy-title')
    await expect(title).toHaveValue('Acceptable use')
    await expect(byTestId(ana, 'presence-pill')).toBeHidden()

    await bo.goto(policyPath())
    await expect(byTestId(bo, 'policy-title')).toHaveValue('Acceptable use')
    await expect(
      byTestId(ana, 'presence-pill').locator('[data-avatar-part="person"]'),
    ).toHaveAttribute('aria-label', BO.name, { timeout: 10000 })

    // Bo saves through the API as himself: the strip names him, Reload takes it.
    const boApi = clientsOn(bo)
    const saveAsBo = async (patch: Record<string, unknown>) => {
      await wait(1100)
      const cur = await boApi.system('projectPolicyRead', { projectID, projectPolicyID: policyID })
      await boApi.system('projectPolicyUpdate', {
        ...cur,
        projectID,
        projectPolicyID: policyID,
        ...patch,
      })
    }
    await saveAsBo({ title: 'Acceptable use (Bo)' })
    const strip = byTestId(ana, 'live-change-strip')
    await expect(strip).toBeVisible({ timeout: 10000 })
    await expect(byTestId(ana, 'live-change-body')).toContainText(
      `${BO.name} saved changes to this policy`,
    )
    await byTestId(ana, 'live-change-reload').click()
    await expect(strip).toBeHidden()
    await expect(title).toHaveValue('Acceptable use (Bo)')

    // Bo saves again; Ana edits and saves into the dialog; Overwrite keeps hers.
    await saveAsBo({ title: 'Acceptable use (Bo 2)' })
    await expect(strip).toBeVisible({ timeout: 10000 })
    await byTestId(ana, 'live-change-keep').click()
    await title.fill('Acceptable use (Ana)')
    await byTestId(ana, 'panel-save').click()
    const dialog = byTestId(ana, 'save-conflict-dialog')
    await expect(dialog).toBeVisible({ timeout: 10000 })
    await byTestId(ana, 'save-conflict-overwrite').click()
    await expect(dialog).toBeHidden()
    await expect(byTestId(ana, 'panel-status')).toBeVisible()
    const stored = await boApi.system('projectPolicyRead', { projectID, projectPolicyID: policyID })
    expect(stored.title).toBe('Acceptable use (Ana)')
  })

  test('sensitive data: a stale save opens the dialog; Reload takes theirs', async () => {
    await ana.goto(sensitivePath())
    const name = byTestId(ana, 'sdr-name')
    await expect(name).toHaveValue('Student grades')

    const boApi = clientsOn(bo)
    await wait(1100)
    const cur = await boApi.system('projectSensitiveDataRead', {
      projectID,
      projectSensitiveDataID: sensitiveID,
    })
    await boApi.system('projectSensitiveDataUpdate', {
      ...cur,
      projectID,
      projectSensitiveDataID: sensitiveID,
      name: 'Student grades (Bo)',
    })
    await expect(byTestId(ana, 'live-change-strip')).toBeVisible({ timeout: 10000 })
    await byTestId(ana, 'live-change-keep').click()

    await name.fill('Student grades (Ana)')
    await byTestId(ana, 'panel-save').click()
    const dialog = byTestId(ana, 'save-conflict-dialog')
    await expect(dialog).toBeVisible({ timeout: 10000 })
    await byTestId(ana, 'save-conflict-reload').click()
    await expect(dialog).toBeHidden()
    await expect(name).toHaveValue('Student grades (Bo)')
  })
})
