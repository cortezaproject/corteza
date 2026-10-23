import { BASE_URL, byTestId, contextAs, expect, test } from '../../fixtures'

// Two people on the same module editor see each other in the topbar pill;
// when one leaves, the other's pill goes away. The pill never counts the
// signed-in user, so a second tab of the same person shows nothing.
const STAMP = Date.now().toString(36)
const SLUG = `e2e_presence_${STAMP}`
const PASSWORD = 'E2e-Strong-Passw0rd!'
const BO = { name: `Bo ${STAMP}`, email: `e2e-presence-${STAMP}@local.dev` }

test.describe.serial('module editor presence', () => {
  let namespaceID: string
  let moduleID: string
  let boID: string

  const editorPath = () => `/compose/namespace/${SLUG}/admin/modules/${moduleID}/edit`

  test.beforeAll(async ({ api }) => {
    const ns = await api.compose('namespaceCreate', {
      name: 'E2E presence',
      slug: SLUG,
      enabled: true,
      meta: {},
    })
    namespaceID = ns.namespaceID
    const mod = await api.compose('moduleCreate', {
      namespaceID,
      name: 'Thing',
      handle: 'thing',
      meta: {},
      fields: [{ name: 'title', kind: 'String', label: 'Title' }],
    })
    moduleID = mod.moduleID

    const bo = await api.system('userCreate', { ...BO, userGroupID: '0' })
    boID = bo.userID
    await api.system('userSetPassword', { userID: boID, password: PASSWORD })
    const { set: roles } = await api.system('roleList', { query: 'super-admin' })
    await api.system('roleMemberAdd', { roleID: roles[0].roleID, userID: boID })
  })

  test.afterAll(async ({ api }) => {
    if (namespaceID) await api.compose('namespaceDelete', { namespaceID }).catch(() => {})
    if (boID) await api.system('userDelete', { userID: boID }).catch(() => {})
  })

  test('shows who else has the module open, and clears when they leave', async ({
    page,
    browser,
  }) => {
    await page.goto(editorPath())
    await expect(page.locator('#name')).toHaveValue('Thing')
    await expect(byTestId(page, 'presence-pill')).toBeHidden()

    // A second tab of the same person is not "someone else".
    const twin = await page.context().newPage()
    await twin.goto(editorPath())
    await expect(twin.locator('#name')).toHaveValue('Thing')
    await expect(byTestId(page, 'presence-pill')).toBeHidden()
    await twin.close()

    // Bo opens the same module.
    const boContext = await contextAs(browser, BO.email, PASSWORD)
    const boPage = await boContext.newPage()
    await boPage.goto(`${BASE_URL}${editorPath()}`)
    await expect(boPage.locator('#name')).toHaveValue('Thing')

    await expect(byTestId(page, 'presence-pill')).toBeVisible({ timeout: 10000 })
    await expect(
      byTestId(page, 'presence-pill').locator('[data-avatar-part="person"]'),
    ).toHaveAttribute('aria-label', BO.name)
    await expect(byTestId(boPage, 'presence-pill')).toBeVisible()

    // Hovering an avatar says the person is here, after the tooltip delay.
    await byTestId(page, 'presence-pill').locator('[data-avatar-part="person"]').hover()
    await expect(page.locator('.p-tooltip')).toHaveText(`${BO.name} is on this page`, {
      timeout: 5000,
    })

    // Bo leaves: the socket closes with the context and the pill goes.
    await boContext.close()
    await expect(byTestId(page, 'presence-pill')).toBeHidden({ timeout: 10000 })
  })
})
