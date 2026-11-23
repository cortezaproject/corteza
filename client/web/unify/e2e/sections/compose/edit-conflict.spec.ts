import { byTestId, expect, test, type Api } from '../../fixtures'

// Two people on the same module editor. The second one saves first; the first
// one's Save must not overwrite silently. The server refuses the stale stamp
// and the editor offers Reload (take theirs) or Overwrite (keep mine).
const SLUG = `e2e_conflict_${Date.now().toString(36)}`

test.describe('module editor save conflict', () => {
  let namespaceID: string
  let moduleID: string

  const editorPath = () => `/compose/namespace/${SLUG}/admin/modules/${moduleID}/edit`

  // "Someone else" saves through the API, as another tab or an agent would.
  async function someoneElseRenames(api: Api, name: string) {
    const current = await api.compose('moduleRead', { namespaceID, moduleID })
    await api.compose('moduleUpdate', {
      namespaceID,
      moduleID,
      name,
      handle: current.handle,
      fields: current.fields,
      meta: current.meta,
    })
  }

  test.beforeAll(async ({ api }) => {
    const ns = await api.compose('namespaceCreate', {
      name: 'E2E conflict',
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
  })

  test.afterAll(async ({ api }) => {
    if (namespaceID) await api.compose('namespaceDelete', { namespaceID }).catch(() => {})
  })

  // Every test starts from the same stored name, so a retry in a fresh
  // namespace and the order the tests run in change nothing.
  test.beforeEach(async ({ api }) => {
    await someoneElseRenames(api, 'Thing')
  })

  test('a save over a newer version opens the conflict; Reload takes theirs', async ({
    page,
    api,
  }) => {
    await page.goto(editorPath())
    const name = page.locator('#name')
    await expect(name).toHaveValue('Thing')

    await someoneElseRenames(api, 'Renamed by B')

    await name.fill('Renamed by A')
    await page.getByRole('button', { name: 'Save', exact: true }).click()

    const dialog = byTestId(page, 'save-conflict-dialog')
    await expect(dialog).toBeVisible()
    await expect(byTestId(page, 'save-conflict-body')).toContainText(
      'Someone else saved this module',
    )

    await byTestId(page, 'save-conflict-reload').click()
    await expect(dialog).toBeHidden()
    await expect(name).toHaveValue('Renamed by B')
    const stored = await api.compose('moduleRead', { namespaceID, moduleID })
    expect(stored.name).toBe('Renamed by B')
  })

  test('Overwrite keeps mine and the next save is clean', async ({ page, api }) => {
    await page.goto(editorPath())
    const name = page.locator('#name')
    await expect(name).toHaveValue('Thing')

    await someoneElseRenames(api, 'Renamed by B again')

    await name.fill('Mine wins')
    await page.getByRole('button', { name: 'Save', exact: true }).click()
    await expect(byTestId(page, 'save-conflict-dialog')).toBeVisible()

    await byTestId(page, 'save-conflict-overwrite').click()
    await expect(byTestId(page, 'save-conflict-dialog')).toBeHidden()
    await expect(name).toHaveValue('Mine wins')
    expect((await api.compose('moduleRead', { namespaceID, moduleID })).name).toBe('Mine wins')

    // The editor now holds the stamp it just wrote, so saving again is no conflict.
    await name.fill('Mine still')
    await page.getByRole('button', { name: 'Save', exact: true }).click()
    // The overwrite's own toast can still be up, so the stored name is what
    // says this save has landed.
    await expect
      .poll(async () => (await api.compose('moduleRead', { namespaceID, moduleID })).name)
      .toBe('Mine still')
    await expect(page.locator('[data-toast="success"]')).toBeVisible()
    await expect(byTestId(page, 'save-conflict-dialog')).toBeHidden()
  })

  test('Keep editing leaves the draft and the stored version alone', async ({ page, api }) => {
    await page.goto(editorPath())
    const name = page.locator('#name')
    await expect(name).toHaveValue('Thing')

    await someoneElseRenames(api, 'Theirs')

    await name.fill('Undecided')
    await page.getByRole('button', { name: 'Save', exact: true }).click()
    await expect(byTestId(page, 'save-conflict-dialog')).toBeVisible()

    await byTestId(page, 'save-conflict-keep').click()
    await expect(byTestId(page, 'save-conflict-dialog')).toBeHidden()
    await expect(name).toHaveValue('Undecided')
    expect((await api.compose('moduleRead', { namespaceID, moduleID })).name).toBe('Theirs')
  })
})
