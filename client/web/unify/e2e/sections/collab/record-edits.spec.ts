import { BASE_URL, byTestId, clientsOn, contextAs, expect, test } from '../../fixtures'

// The three other places that save a record — the admin record editor, the
// record block's inline edit, the record list's inline edit — refuse a stale
// save with the conflict dialog, like the record page does.
const STAMP = Date.now().toString(36)
const SLUG = `e2e_recedit_${STAMP}`
const PASSWORD = 'E2e-Strong-Passw0rd!'
const BO = { name: `Bo ${STAMP}`, email: `e2e-recedit-${STAMP}@local.dev` }

type Page = import('@playwright/test').Page

test.describe.serial('record edits beyond the record page', () => {
  let namespaceID: string
  let moduleID: string
  let recordPageID: string
  let listPageID: string
  let recordID: string
  let boID: string
  let boPage: Page
  let saveAsBo: (title: string) => Promise<void>

  const titleOf = async (api: ReturnType<typeof clientsOn>) => {
    const r = await api.compose('recordRead', { namespaceID, moduleID, recordID })
    return r.values.find((v: { name: string }) => v.name === 'title')?.value
  }

  test.beforeAll(async ({ api, browser }) => {
    const ns = await api.compose('namespaceCreate', {
      name: 'E2E record edits',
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
    const recordPage = await api.compose('pageCreate', {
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
          options: { fields: ['title'], inlineRecordEditEnabled: true },
        },
      ],
    })
    recordPageID = recordPage.pageID
    const listPage = await api.compose('pageCreate', {
      namespaceID,
      title: 'Things',
      handle: 'things',
      visible: true,
      blocks: [
        {
          blockID: '1',
          kind: 'RecordList',
          title: 'Things',
          xywh: [0, 0, 12, 12],
          options: {
            moduleID,
            fields: ['title'],
            inlineRecordEditEnabled: true,
            inlineEditFields: ['title'],
          },
        },
      ],
    })
    listPageID = listPage.pageID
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

    const boContext = await contextAs(browser, BO.email, PASSWORD)
    boPage = await boContext.newPage()
    await boPage.goto(`${BASE_URL}/compose/namespace/${SLUG}`)
    const boApi = clientsOn(boPage)
    saveAsBo = async title => {
      // Stamps are whole seconds: a save in the same second as the last one is
      // indistinguishable from it, so Bo's saves are spaced out.
      await new Promise(r => setTimeout(r, 1100))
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
  })

  test.afterAll(async ({ api }) => {
    await boPage?.context().close()
    if (namespaceID) await api.compose('namespaceDelete', { namespaceID }).catch(() => {})
    if (boID) await api.system('userDelete', { userID: boID }).catch(() => {})
  })

  test('admin record editor: dialog on a stale save, Reload takes theirs', async ({ page }) => {
    await page.goto(`/compose/namespace/${SLUG}/admin/modules/${moduleID}/records/${recordID}/edit`)
    const input = page.locator('.field-value input').first()
    await expect(input).toHaveValue('First')

    await saveAsBo('Admin by Bo')
    await input.fill('Admin by Ana')
    await page.getByRole('button', { name: 'Save', exact: true }).click()
    const dialog = byTestId(page, 'save-conflict-dialog')
    await expect(dialog).toBeVisible({ timeout: 10000 })
    await byTestId(page, 'save-conflict-reload').click()
    await expect(dialog).toBeHidden()
    await expect(input).toHaveValue('Admin by Bo')
  })

  test('record block inline edit on the record page: dialog, then Overwrite keeps mine', async ({
    page,
  }) => {
    await page.goto(`/compose/namespace/${SLUG}/pages/${recordPageID}/records/${recordID}`)
    await page.getByTitle('Edit value').first().click()
    const input = page.locator('.field-value input').first()
    await expect(input).toBeVisible()

    await saveAsBo('Block by Bo')
    await input.fill('Block by Ana')
    // The inline edit's own tick button, inside the block.
    await page.locator('button:has(.pi-check)').first().click()
    const dialog = byTestId(page, 'save-conflict-dialog')
    await expect(dialog).toBeVisible({ timeout: 10000 })
    await byTestId(page, 'save-conflict-overwrite').click()
    await expect(dialog).toBeHidden()
    await expect.poll(() => titleOf(clientsOn(page))).toBe('Block by Ana')
  })

  test('record list inline edit: dialog on a stale row, Reload takes theirs', async ({ page }) => {
    await page.goto(`/compose/namespace/${SLUG}/pages/${listPageID}`)
    // The one record is the one row; once its cell is an editor the text is in
    // the input, so the row is held by position, not by text.
    const row = page.locator('tbody tr').first()
    await expect(row).toContainText('Block by Ana')
    // The pencil shows on hover and opens the cell's editor.
    await row.hover()
    await row.locator('button:has(.pi-pencil)').first().click()
    const input = row.locator('input[type="text"], input.p-inputtext').first()
    await expect(input).toBeVisible()

    await saveAsBo('List by Bo')
    await input.fill('List by Ana')
    await row.locator('button:has(.pi-check)').click()
    const dialog = byTestId(page, 'save-conflict-dialog')
    await expect(dialog).toBeVisible({ timeout: 10000 })
    await byTestId(page, 'save-conflict-reload').click()
    await expect(dialog).toBeHidden()
    await expect(page.locator('tr', { hasText: 'List by Bo' })).toBeVisible()
    await expect(page.locator('tr', { hasText: 'List by Ana' })).toBeHidden()
  })
})
