import type { Page } from '@playwright/test'
import { appReady, expect, test, watchForCrashes } from '../../fixtures'

// A module's own icon and colour, picked in the module editor: stored in the
// module's meta through the server, drawn on its row in the Compose drawer and
// before the editor's title in the topbar. A module without one has no tile in
// either.
//
// Setup/teardown are hooks through the API, not tests: inside a serial block a
// failing test skips the rest, and cleanup has to survive that.

const STAMP = Date.now()
const SLUG = `e2e_module_icon_${STAMP}`
const NAME = `e2e module icon ${STAMP}`

const navRow = (page: Page, moduleID: string) =>
  page.locator(`[data-nav-item="module-${moduleID}"]`)
const navTile = (page: Page, moduleID: string) =>
  navRow(page, moduleID).locator('[data-entity-part="tile"]')
const topbarTile = (page: Page) => page.locator('#topbar-title [data-topbar-part="tile"]')

test.describe.serial('module icon', () => {
  let namespaceID = ''
  let moduleID = ''

  test.beforeAll(async ({ api }) => {
    const ns = await api.compose('namespaceCreate', {
      name: NAME,
      slug: SLUG,
      enabled: true,
      meta: {},
    })
    namespaceID = ns.namespaceID
    const mod = await api.compose('moduleCreate', {
      namespaceID,
      name: 'Tickets',
      handle: 'ticket',
      meta: {},
      fields: [{ name: 'title', kind: 'String', label: 'Title' }],
    })
    moduleID = mod.moduleID
  })

  test.afterAll(async ({ api }) => {
    // Best-effort: an e2e leftover is noise, not a failure.
    if (namespaceID) await api.compose('namespaceDelete', { namespaceID }).catch(() => {})
  })

  test('a module without an icon has no tile in the drawer or the topbar', async ({ page }) => {
    await page.goto(`/compose/namespace/${SLUG}/admin/modules/${moduleID}/edit`)
    await appReady(page)
    await expect(navRow(page, moduleID)).toBeVisible({ timeout: 30000 })
    await expect(navTile(page, moduleID)).toHaveCount(0)
    await expect(topbarTile(page)).toHaveCount(0)
  })

  test('the editor stores the picked icon and colour, which the drawer and topbar draw', async ({
    page,
    api,
  }) => {
    const crashes = watchForCrashes(page)
    await page.goto(`/compose/namespace/${SLUG}/admin/modules/${moduleID}/edit`)
    await appReady(page)
    await page.locator('[data-test-id="item-icon-bell"]').click()
    await page.locator('[data-test-id="item-color-teal"]').click()
    await page.getByRole('button', { name: 'Save', exact: true }).click()

    await expect
      .poll(async () => (await api.compose('moduleRead', { namespaceID, moduleID })).meta, {
        timeout: 15000,
      })
      .toMatchObject({ icon: 'pi pi-bell', color: 'teal' })
    await expect(navTile(page, moduleID)).toHaveClass(/bg-teal-600/)
    await expect(navTile(page, moduleID).locator('i')).toHaveClass(/pi-bell/)
    await expect(topbarTile(page)).toHaveClass(/bg-teal-600/)
    await expect(topbarTile(page).locator('i')).toHaveClass(/pi-bell/)

    await page.reload()
    await appReady(page)
    await expect(navTile(page, moduleID).locator('i')).toHaveClass(/pi-bell/, { timeout: 30000 })
    await expect(topbarTile(page).locator('i')).toHaveClass(/pi-bell/)
    // Reopened on a module with an icon, the editor starts clean: leaving asks
    // nothing.
    await page.locator('[data-nav-item="modules"]').click()
    await expect(page).toHaveURL(new RegExp(`/compose/namespace/${SLUG}/admin/modules(\\?|$)`))
    await expect(page.locator('[data-test-id="leave-keep"]')).toHaveCount(0)
    expect(crashes).toEqual([])
  })
})
