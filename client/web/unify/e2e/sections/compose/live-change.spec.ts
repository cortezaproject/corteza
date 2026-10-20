import { BASE_URL, byTestId, contextAs, expect, test } from '../../fixtures'

// Two people on the same module editor. When the second one saves, the first
// sees a strip under the topbar naming them, and can take their version or
// keep editing. Their own save raises no strip.
const STAMP = Date.now().toString(36)
const SLUG = `e2e_live_${STAMP}`
const PASSWORD = 'E2e-Strong-Passw0rd!'
const BO = { name: `Bo ${STAMP}`, email: `e2e-live-${STAMP}@local.dev` }

test.describe.serial('module editor live change notice', () => {
  let namespaceID: string
  let moduleID: string
  let boID: string

  const editorPath = () => `/compose/namespace/${SLUG}/admin/modules/${moduleID}/edit`
  const save = (p: import('@playwright/test').Page) =>
    p.getByRole('button', { name: 'Save', exact: true }).click()

  test.beforeAll(async ({ api }) => {
    const ns = await api.compose('namespaceCreate', {
      name: 'E2E live change',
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

  test("another person's save shows the strip; Reload takes theirs, Keep editing keeps mine", async ({
    page,
    browser,
  }) => {
    await page.goto(editorPath())
    const name = page.locator('#name')
    await expect(name).toHaveValue('Thing')
    const strip = byTestId(page, 'live-change-strip')
    await expect(strip).toBeHidden()

    const boContext = await contextAs(browser, BO.email, PASSWORD)
    const boPage = await boContext.newPage()
    await boPage.goto(`${BASE_URL}${editorPath()}`)
    await expect(boPage.locator('#name')).toHaveValue('Thing')

    // Bo saves: Ana hears about it, Bo does not hear about his own save.
    await boPage.locator('#name').fill('Renamed by Bo')
    await save(boPage)
    await expect(boPage.locator('.p-toast-message-success')).toBeVisible()
    await expect(strip).toBeVisible({ timeout: 10000 })
    await expect(byTestId(page, 'live-change-body')).toContainText(
      `${BO.name} saved changes to this module`,
    )
    await expect(byTestId(boPage, 'live-change-strip')).toBeHidden()

    // Reload takes Bo's version.
    await byTestId(page, 'live-change-reload').click()
    await expect(strip).toBeHidden()
    await expect(name).toHaveValue('Renamed by Bo')

    // Bo saves again while Ana has edits; Keep editing leaves her draft alone.
    await name.fill('Draft by Ana')
    await boPage.locator('#name').fill('Bo again')
    await save(boPage)
    await expect(strip).toBeVisible({ timeout: 10000 })
    await byTestId(page, 'live-change-keep').click()
    await expect(strip).toBeHidden()
    await expect(name).toHaveValue('Draft by Ana')

    // Ana takes Bo's version, then saves her own: no strip for her, one for Bo.
    await page.reload()
    await expect(name).toHaveValue('Bo again')
    await name.fill('Saved by Ana')
    await save(page)
    await expect(page.locator('.p-toast-message-success')).toBeVisible()
    await expect(strip).toBeHidden()
    await expect(byTestId(boPage, 'live-change-strip')).toBeVisible({ timeout: 10000 })
    await expect(byTestId(boPage, 'live-change-body')).toContainText('saved changes to this module')

    await boContext.close()
  })
})
