import { appReady, expect, openRowMenu, test } from '../../fixtures'

// Admin › Roles offers Export for a role this instance made, in its row menu
// and on its screen, and never for a built-in role, which every instance
// keeps its own of.

const STAMP = Date.now()
const NAME = `E2E exported role ${STAMP}`
const tid = (id: string) => `[data-test-id="${id}"]`

test.describe.serial('role export', () => {
  let roleID = ''
  let builtinID = ''
  let builtinName = ''

  test.beforeAll(async ({ api }) => {
    const role = await api.system('roleCreate', { name: NAME, handle: `e2e_role_export_${STAMP}` })
    roleID = role.roleID
    const { set } = await api.system('roleList', { query: 'super', limit: 100 })
    const builtin = set.find((r: any) => r.handle === 'super-admin')
    builtinID = builtin?.roleID || ''
    builtinName = builtin?.name || ''
  })

  test.afterAll(async ({ api }) => {
    // Best-effort: an e2e leftover is noise, not a failure.
    if (roleID) await api.system('roleDelete', { roleID }).catch(() => {})
  })

  test('an ordinary role has Export in its row menu and on its screen', async ({ page }) => {
    await page.goto('/admin/system/roles')
    await appReady(page)
    await page.locator('[data-toolbar-part="actions"] input').fill(NAME)
    const row = page.getByRole('row').filter({ hasText: NAME })
    await expect(row).toHaveCount(1, { timeout: 15000 })
    await openRowMenu(page, row, 'Export')
    await page.keyboard.press('Escape')

    await page.goto(`/admin/system/roles/${roleID}`)
    await appReady(page)
    await page.locator(tid('editor-menu')).click()
    await expect(page.locator(tid('editor-menu-export'))).toBeVisible()
  })

  test('a built-in role has no Export', async ({ page }) => {
    expect(builtinID, 'the instance has a super-admin role').not.toBe('')

    await page.goto(`/admin/system/roles/${builtinID}`)
    await appReady(page)
    // the screen is up once it shows the role
    await expect(page.getByRole('textbox', { name: 'Handle' })).toHaveValue('super-admin', {
      timeout: 15000,
    })
    await page.locator(tid('editor-menu')).click()
    await expect(page.locator(tid('editor-menu-permissions'))).toBeVisible()
    await expect(page.locator(tid('editor-menu-export'))).toHaveCount(0)
    await page.keyboard.press('Escape')

    await page.goto('/admin/system/roles')
    await appReady(page)
    await page.locator('[data-toolbar-part="actions"] input').fill(builtinName)
    const row = page.getByRole('row').filter({ hasText: builtinName })
    await expect(row.first()).toBeVisible({ timeout: 15000 })
    await openRowMenu(page, row.first(), 'Permissions')
    await expect(page.getByRole('menuitem', { name: 'Export' })).toHaveCount(0)
  })
})
