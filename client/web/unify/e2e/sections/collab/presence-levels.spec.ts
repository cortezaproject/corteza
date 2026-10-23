import { BASE_URL, byTestId, clientsOn, contextAs, expect, test } from '../../fixtures'

// The topbar avatars show everyone near: full with a primary border on the
// same resource, fainter in the same namespace or project, fainter still in
// the same section and only when the viewer may read what they have open. The
// tooltip says what the person has open only when the viewer may read it;
// a record in edit mode reads "is editing".
const STAMP = Date.now().toString(36)
const SLUG_A = `e2e_lvl_a_${STAMP}`
const SLUG_B = `e2e_lvl_b_${STAMP}`
const PASSWORD = 'E2e-Strong-Passw0rd!'
const BO = { name: `Bo ${STAMP}`, email: `e2e-lvl-bo-${STAMP}@local.dev` }
const CY = { name: `Cy ${STAMP}`, email: `e2e-lvl-cy-${STAMP}@local.dev` }

type Page = import('@playwright/test').Page

// The avatar of one person in a page's presence pill.
const avatarOf = (p: Page, name: string) =>
  byTestId(p, 'presence-pill').locator(`[data-avatar-part="person"][aria-label="${name}"]`)

// What the avatar's tooltip says, after the hover delay. A presence message
// landing during the delay re-renders the avatar, so the hover is retried.
async function tooltipOf(p: Page, name: string) {
  let text = ''
  await expect(async () => {
    await p.mouse.move(0, 0)
    await avatarOf(p, name).hover()
    const tip = p.locator('.p-tooltip').last()
    await expect(tip).toBeVisible({ timeout: 2000 })
    text = (await tip.innerText()).trim()
  }).toPass({ timeout: 15000 })
  return text
}

test.describe.serial('presence levels', () => {
  const ids: Record<string, string> = {}
  const userIDs: string[] = []
  let bo: Page

  const moduleEditor = (slug: string, moduleID: string) =>
    `${BASE_URL}/compose/namespace/${slug}/admin/modules/${moduleID}/edit`

  test.beforeAll(async ({ api, browser }) => {
    for (const [key, slug] of [
      ['a', SLUG_A],
      ['b', SLUG_B],
    ]) {
      const ns = await api.compose('namespaceCreate', {
        name: `E2E levels ${key}`,
        slug,
        enabled: true,
        meta: {},
      })
      ids[`ns_${key}`] = ns.namespaceID
    }
    for (const [key, ns, name] of [
      ['m1', 'ns_a', 'Ticket'],
      ['m2', 'ns_a', 'Invoice'],
      ['m3', 'ns_b', 'Asset'],
    ]) {
      const mod = await api.compose('moduleCreate', {
        namespaceID: ids[ns],
        name,
        handle: name.toLowerCase(),
        meta: {},
        fields: [{ name: 'title', kind: 'String', label: 'Title' }],
      })
      ids[key] = mod.moduleID
    }
    const page = await api.compose('pageCreate', {
      namespaceID: ids.ns_a,
      moduleID: ids.m1,
      title: 'Ticket',
      handle: 'ticket_record',
      visible: true,
      blocks: [
        {
          blockID: '1',
          kind: 'Record',
          title: 'Ticket',
          xywh: [0, 0, 12, 10],
          options: { fields: ['title'] },
        },
      ],
    })
    ids.page = page.pageID
    const rec = await api.compose('recordCreate', {
      namespaceID: ids.ns_a,
      moduleID: ids.m1,
      values: [{ name: 'title', value: 'Fix login bug' }],
    })
    ids.record = rec.recordID

    const bou = await api.system('userCreate', { ...BO, userGroupID: '0' })
    userIDs.push(bou.userID)
    await api.system('userSetPassword', { userID: bou.userID, password: PASSWORD })
    const { set: roles } = await api.system('roleList', { query: 'super-admin' })
    await api.system('roleMemberAdd', { roleID: roles[0].roleID, userID: bou.userID })

    bo = await (await contextAs(browser, BO.email, PASSWORD)).newPage()
  })

  test.afterAll(async ({ api }) => {
    await bo?.context().close()
    for (const key of ['ns_a', 'ns_b']) {
      if (ids[key]) await api.compose('namespaceDelete', { namespaceID: ids[key] }).catch(() => {})
    }
    for (const key of ['project', 'other']) {
      if (ids[key]) await api.system('projectDelete', { projectID: ids[key] }).catch(() => {})
    }
    for (const userID of userIDs) await api.system('userDelete', { userID }).catch(() => {})
  })

  test('same module, same namespace, same section, then gone', async ({ page }) => {
    await page.goto(moduleEditor(SLUG_A, ids.m1))
    await expect(page.locator('#name')).toHaveValue('Ticket')

    await bo.goto(moduleEditor(SLUG_A, ids.m1))
    await expect(bo.locator('#name')).toHaveValue('Ticket')
    await expect(avatarOf(page, BO.name)).toHaveCSS('opacity', '1', { timeout: 10000 })
    await expect(avatarOf(page, BO.name)).toHaveClass(/!border-primary/)
    expect(await tooltipOf(page, BO.name)).toBe(`${BO.name} is on this page`)

    await bo.goto(moduleEditor(SLUG_A, ids.m2))
    await expect(bo.locator('#name')).toHaveValue('Invoice')
    await expect(avatarOf(page, BO.name)).toHaveCSS('opacity', '0.6', { timeout: 10000 })
    await expect(avatarOf(page, BO.name)).not.toHaveClass(/!border-primary/)
    expect(await tooltipOf(page, BO.name)).toMatch(
      new RegExp(`^${BO.name} is viewing module .*Invoice`),
    )

    await bo.goto(moduleEditor(SLUG_B, ids.m3))
    await expect(bo.locator('#name')).toHaveValue('Asset')
    await expect(avatarOf(page, BO.name)).toHaveCSS('opacity', '0.35', { timeout: 10000 })
    expect(await tooltipOf(page, BO.name)).toMatch(
      new RegExp(`^${BO.name} is viewing module .*Asset`),
    )

    // Another section: Bo is no longer near.
    await bo.goto(`${BASE_URL}/admin`)
    await expect(avatarOf(page, BO.name)).toHaveCount(0, { timeout: 10000 })
  })

  test('a record in edit mode reads "is editing"', async ({ page }) => {
    const recordPath = `${BASE_URL}/compose/namespace/${SLUG_A}/pages/${ids.page}/records/${ids.record}`
    await page.goto(recordPath)
    await expect(page.getByText('Fix login bug').first()).toBeVisible()

    await bo.goto(`${recordPath}?edit=1`)
    await expect(bo.locator('.field-value input').first()).toHaveValue('Fix login bug')
    await expect(avatarOf(page, BO.name)).toHaveCSS('opacity', '1', { timeout: 10000 })
    await expect
      .poll(() => tooltipOf(page, BO.name), { timeout: 20000 })
      .toBe(`${BO.name} is editing this record`)

    // Back to viewing: the same record, "on this page". Bo's reload takes him
    // away and back, so his avatar is awaited at full strength first.
    await bo.goto(recordPath)
    await expect(bo.getByText('Fix login bug').first()).toBeVisible()
    await expect(avatarOf(page, BO.name)).toHaveCSS('opacity', '1', { timeout: 10000 })
    await expect
      .poll(() => tooltipOf(page, BO.name), { timeout: 20000 })
      .toBe(`${BO.name} is on this page`)
  })

  test('what somebody has open reaches only a viewer who may read it', async ({
    api,
    page,
    browser,
  }) => {
    const project = await api.system('projectCreate', {
      handle: `e2e_lvl_${STAMP}`,
      meta: { name: `e2e levels ${STAMP}` },
    })
    ids.project = project.projectID
    const policy = await api.system('projectPolicyCreate', {
      projectID: ids.project,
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

    // Cy works on another project, not this one.
    const other = await api.system('projectCreate', {
      handle: `e2e_lvl_other_${STAMP}`,
      meta: { name: `e2e levels other ${STAMP}` },
    })
    ids.other = other.projectID
    const groups = await api.system('userGroupList', { limit: 1 })
    const cyu = await api.system('userCreate', { ...CY, userGroupID: groups.set[0].userGroupID })
    userIDs.push(cyu.userID)
    await api.system('userSetPassword', { userID: cyu.userID, password: PASSWORD })
    await api.system('projectAddMember', {
      projectID: ids.other,
      userID: cyu.userID,
      role: 'governance-owner',
    })

    const overview = `${BASE_URL}/projects/${ids.project}/manage/overview`
    await bo.goto(
      `${BASE_URL}/projects/${ids.project}/context/policies?panel=${policy.projectPolicyID}`,
    )
    await expect(byTestId(bo, 'policy-title')).toHaveValue('Acceptable use')

    // Ana may read the policy: she is told which one.
    await page.goto(overview)
    await expect(avatarOf(page, BO.name)).toHaveCSS('opacity', '0.6', { timeout: 10000 })
    expect(await tooltipOf(page, BO.name)).toMatch(new RegExp(`^${BO.name} is viewing policy `))

    // Cy may not read it: she hears only that Bo is in the same section, which
    // the pill does not show.
    const cy = await (await contextAs(browser, CY.email, PASSWORD)).newPage()
    const frames: string[] = []
    cy.on('websocket', ws => ws.on('framereceived', f => frames.push(String(f.payload))))
    await cy.goto(`${BASE_URL}/projects/${ids.other}/manage/overview`)
    await cy.waitForLoadState('networkidle')
    await expect(
      clientsOn(cy).system('projectPolicyRead', {
        projectID: ids.project,
        projectPolicyID: policy.projectPolicyID,
      }),
    ).rejects.toThrow()
    const told = () => frames.filter(f => f.includes('"presence"')).join('\n')
    await expect.poll(told, { timeout: 10000 }).toContain(BO.name)
    await expect(avatarOf(cy, BO.name)).toHaveCount(0)
    expect(told()).not.toContain(policy.projectPolicyID)
    expect(told()).not.toContain('Acceptable use')
    await cy.context().close()
  })
})
