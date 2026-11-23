import { appReady, expect, test } from '../../fixtures'

// An evaluated cell on Admin › Permissions opens what decided it. A user
// allowed only through their user group sees the group's role decide.

const STAMP = Date.now()
const ROLE = `E2E explained role ${STAMP}`
const WHO = `E2E Explained ${STAMP}`

test.describe.serial('permission explain', () => {
  let roleID = ''
  let userGroupID = ''
  let userID = ''

  test.beforeAll(async ({ api }) => {
    const role = await api.system('roleCreate', { name: ROLE, handle: `e2e_explain_${STAMP}` })
    roleID = role.roleID
    await api.system('permissionsUpdate', {
      roleID,
      rules: [{ resource: 'corteza::system/', operation: 'role.create', access: 'allow' }],
    })

    const { set } = await api.system('userGroupList', { limit: 100 })
    const parent = set.find((g: any) => g.handle === 'default-sub-root') || set[0]
    const group = await api.system('userGroupCreate', {
      handle: `e2e_explain_${STAMP}`,
      config: { path: [{ selfID: parent.userGroupID, name: '' }] },
    })
    userGroupID = group.userGroupID
    await api.system('roleMemberAddGroup', { roleID, userGroupID })

    const user = await api.system('userCreate', {
      email: `e2e.explain.${STAMP}@example.test`,
      name: WHO,
      handle: `e2e_explain_${STAMP}`,
      userGroupID,
    })
    userID = user.userID
  })

  test.afterAll(async ({ api }) => {
    // Best-effort: an e2e leftover is noise, not a failure.
    if (userID) await api.system('userDelete', { userID }).catch(() => {})
    if (userGroupID) await api.system('userGroupDelete', { userGroupID }).catch(() => {})
    if (roleID) await api.system('roleDelete', { roleID }).catch(() => {})
  })

  test('a user allowed through their group sees that group decide', async ({ page }) => {
    await page.goto('/admin/permissions/system')
    await appReady(page)
    await page.evaluate(
      ([id, name]) =>
        localStorage.setItem(
          'permissionList.roles',
          JSON.stringify([
            { mode: 'eval', ID: `eval-${id}`, roleID: null, userID: id, name: [name] },
          ]),
        ),
      [userID, WHO],
    )
    await page.reload()
    await appReady(page)

    const cell = page.locator('[data-permission-row="role.create"] [data-explain-cell]')
    await expect(cell.locator('i.pi-check')).toHaveCount(1, { timeout: 15000 })
    await cell.click()

    const dialog = page.locator('[data-permission-explain]')
    await expect(dialog.locator('[data-explain-verdict]')).toHaveAttribute('data-access', 'allow', {
      timeout: 15000,
    })
    const decided = dialog.locator(`[data-explain-role="${roleID}"]`)
    await expect(decided).toHaveAttribute('data-status', 'decided')
    await expect(decided).toContainText(ROLE)
    await expect(dialog.locator('[data-explain-notes]')).toBeVisible()
  })
})
