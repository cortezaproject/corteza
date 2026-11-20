import { appReady, byTestId, expect, fillsOnHover, test, watchForCrashes } from '../../fixtures'

// An icon and colour picked in a resource's own editor is stored in its meta
// and drawn on its tile: a role's in Admin › Roles and its editor's topbar, an
// end-user role's and an auth client's on their project cards.
//
// Setup/teardown are hooks through the API, not tests: inside a serial block a
// failing test skips the rest, and cleanup has to survive that.

const STAMP = Date.now()
const ROLE = `E2E icon role ${STAMP}`

test.describe.serial('icons picked in an editor', () => {
  let projectID = ''
  let roleID = ''
  let endUserRoleID = ''
  let clientID = ''

  test.beforeAll(async ({ api }) => {
    roleID = (await api.system('roleCreate', { name: ROLE, meta: { description: '' } })).roleID
    const project = await api.system('projectCreate', {
      handle: `e2e_icons_picked_${STAMP}`,
      meta: { name: `e2e icons picked ${STAMP}` },
    })
    projectID = project.projectID
    endUserRoleID = (
      await api.system('roleCreate', {
        projectID,
        name: `E2E customers ${STAMP}`,
        meta: { description: '' },
      })
    ).roleID
    clientID = (
      await api.system('authClientCreate', {
        projectID,
        handle: `e2e_icons_client_${STAMP}`,
        meta: { name: `E2E portal ${STAMP}`, description: '' },
        validGrant: 'authorization_code',
        redirectURI: 'https://portal.example/cb',
        enabled: true,
        security: { userGroup: '0', impersonateUser: '0' },
      })
    ).authClientID
  })

  test.afterAll(async ({ api }) => {
    // Best-effort: an e2e leftover is noise, not a failure.
    if (clientID) await api.system('authClientDelete', { clientID }).catch(() => {})
    for (const id of [roleID, endUserRoleID].filter(Boolean)) {
      await api.system('roleDelete', { roleID: id }).catch(() => {})
    }
    if (projectID) await api.system('projectDelete', { projectID }).catch(() => {})
  })

  test("a role's icon is picked in its editor and drawn in its list and topbar", async ({
    page,
    api,
  }) => {
    const crashes = watchForCrashes(page)
    await page.goto(`/admin/system/roles/${roleID}`)
    await appReady(page)
    await byTestId(page, 'item-icon-users').click()
    await byTestId(page, 'item-color-rose').click()
    await page.getByRole('button', { name: 'Save' }).click()
    await expect
      .poll(async () => (await api.system('roleRead', { roleID })).meta, { timeout: 15000 })
      .toMatchObject({ icon: 'pi pi-users', color: 'rose' })

    const topbar = page.locator('#topbar-title [data-topbar-part="tile"]')
    await expect(topbar).toHaveClass(/bg-rose-700/)
    await expect(topbar.locator('i')).toHaveClass(/pi-users/)

    await page.goto('/admin/system/roles')
    await appReady(page)
    const row = page.locator('tr', { hasText: ROLE })
    const tile = row.locator('[data-test-id="item-tile"]')
    await expect(tile).toHaveClass(/(^| )bg-rose-100( |$)/, { timeout: 30000 })
    await expect(tile).toHaveClass(/group-hover:bg-rose-700/)
    await fillsOnHover(row, tile)
    await expect(tile.locator('i')).toHaveClass(/pi-users/)
    expect(crashes).toEqual([])
  })

  test("an end-user role's icon is picked in its panel and drawn on its card", async ({
    page,
    api,
  }) => {
    const crashes = watchForCrashes(page)
    await page.goto(`/projects/${projectID}/build/roles`)
    await appReady(page)
    const card = byTestId(page, `eur-card-${endUserRoleID}`)
    await expect(card.locator('[data-icon-tile]').first()).toHaveClass(/(^| )bg-fuchsia-100( |$)/, {
      timeout: 30000,
    })
    await card.click()
    await byTestId(page, 'eur-panel-icon-shopping-cart').click()
    await byTestId(page, 'eur-panel-color-orange').click()
    await byTestId(page, 'eur-panel-submit').click()
    await expect
      .poll(async () => (await api.system('roleRead', { roleID: endUserRoleID })).meta, {
        timeout: 15000,
      })
      .toMatchObject({ icon: 'pi pi-shopping-cart', color: 'orange' })

    await byTestId(page, 'eur-back').click()
    const tile = byTestId(page, `eur-card-${endUserRoleID}`).locator('[data-icon-tile]').first()
    await expect(tile).toHaveClass(/(^| )bg-orange-100( |$)/)
    await expect(tile.locator('i')).toHaveClass(/pi-shopping-cart/)
    expect(crashes).toEqual([])
  })

  test("an auth client's icon is picked in its panel and drawn on its card", async ({
    page,
    api,
  }) => {
    const crashes = watchForCrashes(page)
    await page.goto(`/projects/${projectID}/build/clients`)
    await appReady(page)
    await byTestId(page, `ac-card-${clientID}`).click()
    await byTestId(page, 'ac-icon-building').click()
    await byTestId(page, 'ac-color-teal').click()
    await byTestId(page, 'ac-panel-submit').click()
    await expect
      .poll(async () => (await api.system('authClientRead', { clientID })).meta, {
        timeout: 15000,
      })
      .toMatchObject({ name: `E2E portal ${STAMP}`, icon: 'pi pi-building', color: 'teal' })

    await byTestId(page, 'ac-back').click()
    const tile = byTestId(page, `ac-card-${clientID}`).locator('[data-icon-tile]').first()
    await expect(tile).toHaveClass(/(^| )bg-teal-100( |$)/, { timeout: 30000 })
    await expect(tile.locator('i')).toHaveClass(/pi-building/)
    expect(crashes).toEqual([])
  })
})
