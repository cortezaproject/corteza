import { appReady, byTestId, expect, test } from '../../fixtures'

// A resource with a logo shows either its icon or its logo on its tile, set by
// one Icon/Logo switch in its editor: a namespace stores the choice as
// `meta.logoEnabled` and keeps its icon either way; an application in Logo
// mode has no own icon. A namespace's "hide sidebar" hides the sidebar on its
// pages and record pages; its admin screens keep it.
//
// Setup/teardown are hooks through the API, not tests: inside a serial block a
// failing test skips the rest, and cleanup has to survive that.

const STAMP = Date.now()
const SLUG = `e2e_tile_${STAMP}`
const APP = `e2e tile app ${STAMP}`

test.describe.serial('the tile setting', () => {
  let namespaceID = ''
  let pageID = ''
  let applicationID = ''

  test.beforeAll(async ({ api }) => {
    namespaceID = (
      await api.compose('namespaceCreate', {
        name: `e2e tile ${STAMP}`,
        slug: SLUG,
        enabled: true,
        meta: { icon: 'pi pi-bolt', color: 'rose', hideSidebar: true },
      })
    ).namespaceID
    pageID = (
      await api.compose('pageCreate', {
        namespaceID,
        title: 'Tile home',
        visible: true,
        blocks: [],
      })
    ).pageID
    applicationID = (
      await api.system('applicationCreate', {
        name: APP,
        enabled: false,
        meta: { icon: 'pi pi-heart', color: 'teal' },
        unify: { name: APP, listed: false },
      })
    ).applicationID
  })

  test.afterAll(async ({ api }) => {
    if (namespaceID) await api.compose('namespaceDelete', { namespaceID }).catch(() => {})
    if (applicationID) await api.system('applicationDelete', { applicationID }).catch(() => {})
  })

  test('a namespace switches to its logo and back without losing its icon', async ({
    page,
    api,
  }) => {
    await page.goto(`/compose/namespaces/edit/${namespaceID}`)
    await appReady(page)
    await expect(byTestId(page, 'namespace-icon-bolt')).toBeVisible({ timeout: 30000 })
    await expect(byTestId(page, 'namespace-logo')).toHaveCount(0)

    await byTestId(page, 'namespace-tile-mode-logo').click()
    await expect(byTestId(page, 'namespace-logo')).toBeVisible()
    await expect(byTestId(page, 'namespace-icons')).toHaveCount(0)
    await page.getByRole('button', { name: 'Save', exact: true }).click()
    await expect
      .poll(async () => (await api.compose('namespaceRead', { namespaceID })).meta, {
        timeout: 15000,
      })
      .toMatchObject({ logoEnabled: true, icon: 'pi pi-bolt', color: 'rose' })

    await byTestId(page, 'namespace-tile-mode-icon').click()
    await expect(byTestId(page, 'namespace-icon-bolt')).toHaveAttribute('aria-pressed', 'true')
    await page.getByRole('button', { name: 'Save', exact: true }).click()
    await expect
      .poll(async () => (await api.compose('namespaceRead', { namespaceID })).meta.logoEnabled, {
        timeout: 15000,
      })
      .toBeFalsy()
  })

  test('an application in Logo mode drops its own icon', async ({ page, api }) => {
    await page.goto(`/admin/system/applications/${applicationID}`)
    await appReady(page)
    await expect(byTestId(page, 'application-icon-heart')).toBeVisible({ timeout: 30000 })

    await byTestId(page, 'application-tile-mode-logo').click()
    await expect(byTestId(page, 'application-logo')).toBeVisible()
    await page.getByRole('button', { name: 'Save', exact: true }).click()
    await expect
      .poll(async () => (await api.system('applicationRead', { applicationID })).meta?.icon ?? '', {
        timeout: 15000,
      })
      .toBe('')
  })

  test('a namespace that hides the sidebar hides it on its pages, not its admin screens', async ({
    page,
  }) => {
    await page.goto(`/compose/namespace/${SLUG}/pages/${pageID}`)
    await appReady(page)
    await expect(page.getByText('Tile home').first()).toBeVisible({ timeout: 30000 })
    await expect(page.getByTestId('app-sidebar')).toBeHidden()

    await page.goto(`/compose/namespace/${SLUG}/admin/modules`)
    await appReady(page)
    await expect(page.getByTestId('app-sidebar')).toBeVisible({ timeout: 30000 })
  })
})
