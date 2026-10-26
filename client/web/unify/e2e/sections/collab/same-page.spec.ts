import { BASE_URL, byTestId, clientsOn, contextAs, expect, test } from '../../fixtures'

// The topbar avatars show only the people on the same page: two people on one
// compose page, module editor or record see each other at full strength with
// a primary border; somebody on another page of the same namespace, or with
// the same record open on another screen, is not shown. A record in edit mode
// reads "is editing". Somebody is shown only to a viewer who may read what
// they have open there, so declaring a page's path tells nothing.
const STAMP = Date.now().toString(36)
const SLUG = `e2e_same_${STAMP}`
const PASSWORD = 'E2e-Strong-Passw0rd!'
const BO = { name: `Bo ${STAMP}`, email: `e2e-same-bo-${STAMP}@local.dev` }
const CY = { name: `Cy ${STAMP}`, email: `e2e-same-cy-${STAMP}@local.dev` }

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

// Bo shows on the page in full, with the primary border.
async function expectHere(p: Page, tooltip: string) {
  await expect(avatarOf(p, BO.name)).toHaveCSS('opacity', '1', { timeout: 10000 })
  await expect(avatarOf(p, BO.name)).toHaveClass(/!border-primary/)
  await expect.poll(() => tooltipOf(p, BO.name), { timeout: 20000 }).toBe(tooltip)
}

test.describe.serial('same page presence', () => {
  const ids: Record<string, string> = {}
  const userIDs: string[] = []
  let bo: Page

  const pageURL = (id: string) => `${BASE_URL}/compose/namespace/${SLUG}/pages/${id}`
  const moduleEditor = (id: string) =>
    `${BASE_URL}/compose/namespace/${SLUG}/admin/modules/${id}/edit`

  test.beforeAll(async ({ api, browser }) => {
    const ns = await api.compose('namespaceCreate', {
      name: `E2E same ${STAMP}`,
      slug: SLUG,
      enabled: true,
      meta: {},
    })
    ids.ns = ns.namespaceID
    for (const [key, name] of [
      ['m1', 'Ticket'],
      ['m2', 'Invoice'],
    ]) {
      const mod = await api.compose('moduleCreate', {
        namespaceID: ids.ns,
        name,
        handle: name.toLowerCase(),
        meta: {},
        fields: [{ name: 'title', kind: 'String', label: 'Title' }],
      })
      ids[key] = mod.moduleID
    }
    for (const key of ['p1', 'p2']) {
      const page = await api.compose('pageCreate', {
        namespaceID: ids.ns,
        title: `Dashboard ${key}`,
        handle: `dash_${key}`,
        visible: true,
        blocks: [
          {
            blockID: '1',
            kind: 'Content',
            title: 'Hello',
            xywh: [0, 0, 12, 4],
            options: { body: '<p>Hello</p>' },
          },
        ],
      })
      ids[key] = page.pageID
    }
    const recordPage = await api.compose('pageCreate', {
      namespaceID: ids.ns,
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
    ids.recordPage = recordPage.pageID
    const rec = await api.compose('recordCreate', {
      namespaceID: ids.ns,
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
    if (ids.ns) await api.compose('namespaceDelete', { namespaceID: ids.ns }).catch(() => {})
    for (const key of ['project', 'other']) {
      if (ids[key]) await api.system('projectDelete', { projectID: ids[key] }).catch(() => {})
    }
    for (const userID of userIDs) await api.system('userDelete', { userID }).catch(() => {})
  })

  test('the same compose page shows, another page of the namespace does not', async ({ page }) => {
    await page.goto(pageURL(ids.p1))
    await expect(page.getByText('Hello').first()).toBeVisible()

    await bo.goto(pageURL(ids.p1))
    await expect(bo.getByText('Hello').first()).toBeVisible()
    await expectHere(page, `${BO.name} is on this page`)

    await bo.goto(pageURL(ids.p2))
    await expect(bo.getByText('Hello').first()).toBeVisible()
    await expect(avatarOf(page, BO.name)).toHaveCount(0, { timeout: 10000 })
  })

  test('the same module editor shows, another module does not', async ({ page }) => {
    await page.goto(moduleEditor(ids.m1))
    await expect(page.locator('#name')).toHaveValue('Ticket')

    await bo.goto(moduleEditor(ids.m1))
    await expect(bo.locator('#name')).toHaveValue('Ticket')
    await expectHere(page, `${BO.name} is on this page`)

    await bo.goto(moduleEditor(ids.m2))
    await expect(bo.locator('#name')).toHaveValue('Invoice')
    await expect(avatarOf(page, BO.name)).toHaveCount(0, { timeout: 10000 })
  })

  test('a record in edit mode reads "is editing"; the same record elsewhere does not show', async ({
    page,
  }) => {
    const recordPath = `${pageURL(ids.recordPage)}/records/${ids.record}`
    await page.goto(recordPath)
    await expect(page.getByText('Fix login bug').first()).toBeVisible()

    await bo.goto(`${recordPath}?edit=1`)
    await expect(bo.locator('.field-value input').first()).toHaveValue('Fix login bug')
    await expectHere(page, `${BO.name} is editing this record`)

    // Back to viewing the same record: "on this page".
    await bo.goto(recordPath)
    await expect(bo.getByText('Fix login bug').first()).toBeVisible()
    await expectHere(page, `${BO.name} is on this page`)

    // The same record in the admin record editor is another page.
    await bo.goto(
      `${BASE_URL}/compose/namespace/${SLUG}/admin/modules/${ids.m1}/records/${ids.record}/edit`,
    )
    await expect(avatarOf(page, BO.name)).toHaveCount(0, { timeout: 10000 })
  })

  test('somebody is shown only to a viewer who may read what they have open', async ({
    api,
    page,
    browser,
  }) => {
    const project = await api.system('projectCreate', {
      handle: `e2e_same_proj_${STAMP}`,
      meta: { name: `e2e same ${STAMP}` },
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
      handle: `e2e_same_other_${STAMP}`,
      meta: { name: `e2e same other ${STAMP}` },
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

    const policiesPath = `/projects/${ids.project}/context/policies`
    await bo.goto(`${BASE_URL}${policiesPath}?panel=${policy.projectPolicyID}`)
    await expect(byTestId(bo, 'policy-title')).toHaveValue('Acceptable use')

    // Ana may read the policy, on the same page: she sees Bo.
    await page.goto(`${BASE_URL}${policiesPath}`)
    await expectHere(page, `${BO.name} is on this page`)

    // Cy may not read it. She declares the page's path from her own tab, and
    // is still told nothing about Bo.
    const cy = await (await contextAs(browser, CY.email, PASSWORD)).newPage()
    const received: string[] = []
    const sent: string[] = []
    cy.on('websocket', ws => {
      ws.on('framereceived', f => received.push(String(f.payload)))
      ws.on('framesent', f => sent.push(String(f.payload)))
    })
    await cy.goto(`${BASE_URL}/projects/${ids.other}/manage/my`)
    await cy.waitForLoadState('networkidle')
    await expect(
      clientsOn(cy).system('projectPolicyRead', {
        projectID: ids.project,
        projectPolicyID: policy.projectPolicyID,
      }),
    ).rejects.toThrow()
    // The shell would put her own place back on its next move, so it is held.
    await cy.evaluate(
      ({ screen, container }) => {
        const store = (
          document.querySelector('#app') as any
        ).__vue_app__.config.globalProperties.$pinia._s.get('presence')
        store.setPlace({ screen, container })
        store.setPlace = () => {}
      },
      { screen: policiesPath, container: `corteza::system:project/${ids.project}` },
    )
    await expect
      .poll(() => sent.filter(f => f.includes(`"screen":"${policiesPath}"`)).length, {
        timeout: 10000,
      })
      .toBeGreaterThan(0)

    // Bo, on the page, hears of Cy: she may read nothing he has to hide.
    await expect(avatarOf(bo, CY.name)).toHaveCount(1, { timeout: 10000 })
    expect(received.join('\n')).not.toContain(BO.name)
    await expect(avatarOf(cy, BO.name)).toHaveCount(0)
    await cy.context().close()
  })
})
