import { BASE_URL, byTestId, clientsOn, contextAs, expect, test } from '../../fixtures'

// Two people on the same record page. The second one's save shows the first a
// strip and later turns her Save into the conflict dialog; the topbar pill
// shows who else has the record open.
const STAMP = Date.now().toString(36)
const SLUG = `e2e_recpage_${STAMP}`
const PASSWORD = 'E2e-Strong-Passw0rd!'
const BO = { name: `Bo ${STAMP}`, email: `e2e-recpage-${STAMP}@local.dev` }

test.describe.serial('record page collaboration', () => {
  let namespaceID: string
  let moduleID: string
  let pageID: string
  let recordID: string
  let boID: string

  const viewPath = () => `/compose/namespace/${SLUG}/pages/${pageID}/records/${recordID}`
  const editPath = () => `${viewPath()}?edit=1`
  const titleInput = (p: import('@playwright/test').Page) => p.locator('.field-value input').first()
  const save = (p: import('@playwright/test').Page) =>
    p.getByRole('button', { name: 'Save', exact: true }).click()

  test.beforeAll(async ({ api }) => {
    const ns = await api.compose('namespaceCreate', {
      name: 'E2E record page',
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
    const page = await api.compose('pageCreate', {
      namespaceID,
      moduleID,
      title: 'Thing',
      handle: 'thing_record',
      visible: true,
      blocks: [
        {
          blockID: '1',
          kind: 'Record',
          title: 'Thing',
          xywh: [0, 0, 12, 10],
          options: { fields: ['title'] },
        },
      ],
    })
    pageID = page.pageID
    const rec = await api.compose('recordCreate', {
      namespaceID,
      moduleID,
      values: [{ name: 'title', value: 'First' }],
    })
    recordID = rec.recordID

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

  test('pill, live strip and conflict dialog on a record', async ({ page, browser }) => {
    await page.goto(editPath())
    const input = titleInput(page)
    await expect(input).toHaveValue('First')
    await expect(byTestId(page, 'presence-pill')).toBeHidden()

    // Bo opens the same record: the pill names him.
    const boContext = await contextAs(browser, BO.email, PASSWORD)
    const boPage = await boContext.newPage()
    await boPage.goto(`${BASE_URL}${viewPath()}`)
    await expect(byTestId(boPage, 'presence-pill')).toBeVisible({ timeout: 10000 })
    await expect(
      byTestId(page, 'presence-pill').locator('[data-avatar-part="person"]'),
    ).toHaveAttribute('aria-label', BO.name, { timeout: 10000 })

    // Bo saves through the API as himself: Ana's strip names him, Reload takes it.
    const boApi = clientsOn(boPage)
    const saveAsBo = async (title: string) => {
      const cur = await boApi.compose('recordRead', { namespaceID, moduleID, recordID })
      await boApi.compose('recordUpdate', {
        namespaceID,
        moduleID,
        recordID,
        values: [{ name: 'title', value: title }],
        ownedBy: cur.ownedBy,
        meta: cur.meta,
      })
    }
    await saveAsBo('By Bo')
    const strip = byTestId(page, 'live-change-strip')
    await expect(strip).toBeVisible({ timeout: 10000 })
    await expect(byTestId(page, 'live-change-body')).toContainText(
      `${BO.name} saved changes to this record`,
    )
    await byTestId(page, 'live-change-reload').click()
    await expect(strip).toBeHidden()
    await expect(input).toHaveValue('By Bo')

    // Bo saves again; Ana edits and saves into the conflict dialog; Reload shows his value.
    await new Promise(r => setTimeout(r, 1100))
    await saveAsBo('Bo again')
    await expect(strip).toBeVisible({ timeout: 10000 })
    await byTestId(page, 'live-change-keep').click()
    await input.fill('By Ana')
    await save(page)
    const dialog = byTestId(page, 'save-conflict-dialog')
    await expect(dialog).toBeVisible({ timeout: 10000 })
    await byTestId(page, 'save-conflict-reload').click()
    await expect(dialog).toBeHidden()
    await expect(input).toHaveValue('Bo again')

    // Overwrite keeps hers.
    await new Promise(r => setTimeout(r, 1100))
    await saveAsBo('Bo once more')
    await expect(strip).toBeVisible({ timeout: 10000 })
    await byTestId(page, 'live-change-keep').click()
    await input.fill('Ana wins')
    await save(page)
    await expect(dialog).toBeVisible({ timeout: 10000 })
    await byTestId(page, 'save-conflict-overwrite').click()
    await expect(dialog).toBeHidden()
    await expect(page.locator('.p-toast-message-success')).toBeVisible()
    const stored = await boApi.compose('recordRead', { namespaceID, moduleID, recordID })
    expect(stored.values.find((v: { name: string }) => v.name === 'title')?.value).toBe('Ana wins')

    await boContext.close()
    await expect(byTestId(page, 'presence-pill')).toBeHidden({ timeout: 10000 })
  })
})
