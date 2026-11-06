import type { Page } from '@playwright/test'
import { appReady, byTestId, expect, test, watchForCrashes } from '../../fixtures'

// A page's navigation icon picked from the shared presets, with the colour of
// its tile:
// in Compose's page editor and in a project's page builder. Each stores a
// `library` icon with `style.hue` through the server, and the navigation and
// both page trees draw it on its hue's tile. An editor reopened on a page with
// a preset opens clean.
//
// Setup/teardown are hooks through the API, not tests: inside a serial block a
// failing test skips the rest, and cleanup has to survive that.

const STAMP = Date.now()
const SLUG = `e2e_page_icon_${STAMP}`
const NAME = `e2e page icon ${STAMP}`

/** The icon tile the sidebar's admin panel draws for the page being edited. */
const navTile = (page: Page, pageID: string) =>
  page.locator(`[data-nav-item="admin-page-${pageID}"] [data-entity-part="tile"]`)

/** The icon tile of the page tree row called `title`. */
const treeTile = (page: Page, title: string) =>
  byTestId(page, 'page-tree-node')
    .filter({ has: byTestId(page, 'page-tree-title').filter({ hasText: title }) })
    .locator('[data-test-id="page-tree-icon"]')

test.describe.serial('page icon presets', () => {
  let namespaceID = ''
  let pageID = ''
  let projectID = ''
  let projectNamespaceID = ''
  let projectPageID = ''

  test.beforeAll(async ({ api }) => {
    const ns = await api.compose('namespaceCreate', {
      name: NAME,
      slug: SLUG,
      enabled: true,
      meta: {},
    })
    namespaceID = ns.namespaceID
    const p = await api.compose('pageCreate', {
      namespaceID,
      title: NAME,
      visible: true,
      blocks: [],
    })
    pageID = p.pageID

    const project = await api.system('projectCreate', {
      handle: `e2e_pgicon_${STAMP}`,
      meta: { name: NAME },
    })
    projectID = project.projectID
    projectNamespaceID = project.config.namespaceID
    const pp = await api.compose('pageCreate', {
      namespaceID: projectNamespaceID,
      title: NAME,
      visible: true,
      blocks: [],
    })
    projectPageID = pp.pageID
  })

  test.afterAll(async ({ api }) => {
    // Best-effort: an e2e leftover is noise, not a failure.
    if (projectID) await api.system('projectDelete', { projectID }).catch(() => {})
    if (namespaceID) await api.compose('namespaceDelete', { namespaceID }).catch(() => {})
  })

  test('the page editor stores a preset that the sidebar and tree draw', async ({ page, api }) => {
    const crashes = watchForCrashes(page)
    const editPath = `/compose/namespace/${SLUG}/admin/pages/${pageID}/edit`
    await page.goto(editPath)
    await appReady(page)

    // The hue waits for an icon.
    await expect(byTestId(page, 'page-color-teal')).toBeDisabled()
    await byTestId(page, 'page-icon-chart-bar').click()
    await byTestId(page, 'page-color-teal').click()
    await expect(byTestId(page, 'page-icon-chart-bar')).toHaveClass(/bg-teal-600/)

    await page.getByRole('button', { name: 'Save', exact: true }).click()
    await expect
      .poll(async () => {
        const stored = await api.compose('pageRead', { namespaceID, pageID })
        return stored.config?.navItem?.icon
      })
      .toEqual({ type: 'library', src: 'pi pi-chart-bar', style: { hue: 'teal' } })

    // Reopened, the editor shows the preset and has nothing to save.
    const prompts: string[] = []
    page.on('dialog', d => {
      prompts.push(d.message())
      d.dismiss()
    })
    await page.goto(editPath)
    await appReady(page)
    await expect(byTestId(page, 'page-icon-chart-bar')).toHaveAttribute('aria-pressed', 'true')
    await expect(byTestId(page, 'page-color-teal')).toHaveAttribute('aria-pressed', 'true')

    const tile = navTile(page, pageID)
    await expect(tile).toHaveClass(/bg-teal-600/)
    await expect(tile.locator('i')).toHaveClass(/pi-chart-bar/)

    await page.goto(`/compose/namespace/${SLUG}/admin/pages`)
    await appReady(page)
    expect(prompts).toEqual([])
    await expect(page.locator('[data-test-id="leave-keep"]')).toHaveCount(0)
    await expect(treeTile(page, NAME)).toHaveClass(/bg-teal-600/)

    // On the page itself its row in the Pages group is current, on its own hue.
    await page.goto(`/compose/namespace/${SLUG}/pages/${pageID}`)
    await appReady(page)
    const row = page.locator(`[data-nav-group="pages"] [data-nav-item="${pageID}"]`)
    await expect(row).toHaveAttribute('aria-current', 'page')
    await expect(row.locator('[data-entity-part="tile"]')).toHaveClass(/bg-teal-600/)
    await expect(page.locator('[data-nav-group="admin"]')).toContainText('Admin panel')
    // No heading over the pages, and the topbar draws the page's tile.
    await expect(page.locator('[data-nav-group="pages"] [data-nav-part="heading"]')).toHaveCount(0)
    const topbar = page.locator('#topbar-title [data-topbar-part="tile"]')
    await expect(topbar).toHaveClass(/bg-teal-600/)
    await expect(topbar.locator('i')).toHaveClass(/pi-chart-bar/)

    expect(crashes).toEqual([])
  })

  test('no icon clears the preset everywhere', async ({ page, api }) => {
    await page.goto(`/compose/namespace/${SLUG}/admin/pages/${pageID}/edit`)
    await appReady(page)
    await byTestId(page, 'page-icon-none').click()
    await expect(byTestId(page, 'page-color-teal')).toBeDisabled()
    await page.getByRole('button', { name: 'Save', exact: true }).click()

    await expect
      .poll(async () => {
        const stored = await api.compose('pageRead', { namespaceID, pageID })
        return stored.config?.navItem?.icon?.src || ''
      })
      .toBe('')
    await page.reload()
    await appReady(page)
    // A page with no icon of its own has no tile, in the drawer or the topbar.
    await expect(page.locator(`[data-nav-item="admin-page-${pageID}"]`)).toBeVisible()
    await expect(navTile(page, pageID)).toHaveCount(0)
    await page.goto(`/compose/namespace/${SLUG}/pages/${pageID}`)
    await appReady(page)
    await expect(page.locator(`[data-nav-item="${pageID}"]`)).toBeVisible()
    await expect(page.locator(`[data-nav-item="${pageID}"] [data-entity-part="tile"]`)).toHaveCount(
      0,
    )
    await expect(page.locator('#topbar-title')).toContainText(NAME)
    await expect(page.locator('#topbar-title [data-topbar-part="tile"]')).toHaveCount(0)
  })

  test('a page with an image keeps showing it until a preset replaces it', async ({
    page,
    api,
  }) => {
    const IMAGE = 'https://example.test/icon.png'
    const before = await api.compose('pageRead', { namespaceID, pageID })
    await api.compose('pageUpdate', {
      ...before,
      namespaceID,
      pageID,
      config: {
        ...before.config,
        navItem: { ...before.config?.navItem, icon: { type: 'link', src: IMAGE } },
      },
    })

    await page.goto(`/compose/namespace/${SLUG}/admin/pages/${pageID}/edit`)
    await appReady(page)
    await expect(byTestId(page, 'page-icon-image').locator('img')).toHaveAttribute('src', IMAGE)
    await expect(byTestId(page, 'page-icon-none')).toHaveAttribute('aria-pressed', 'true')
    await expect(page.getByRole('button', { name: 'Configure page icon' })).toHaveCount(0)

    await byTestId(page, 'page-icon-home').click()
    await byTestId(page, 'page-color-red').click()
    await page.getByRole('button', { name: 'Save', exact: true }).click()
    await expect
      .poll(async () => {
        const stored = await api.compose('pageRead', { namespaceID, pageID })
        return stored.config?.navItem?.icon
      })
      .toEqual({ type: 'library', src: 'pi pi-home', style: { hue: 'red' } })
    await expect(byTestId(page, 'page-icon-image')).toHaveCount(0)
  })

  test('a project page takes a preset in the builder', async ({ page, api }) => {
    const crashes = watchForCrashes(page)
    await page.goto(`/projects/${projectID}/build/pages?page=${projectPageID}`)
    await appReady(page)

    await byTestId(page, 'pgb-page-icon-table').click()
    await byTestId(page, 'pgb-page-color-violet').click()
    await byTestId(page, 'panel-save').click()
    await expect(byTestId(page, 'panel-status')).toHaveAttribute('data-status', 'saved')

    const stored = await api.compose('pageRead', {
      namespaceID: projectNamespaceID,
      pageID: projectPageID,
    })
    expect(stored.config?.navItem?.icon).toEqual({
      type: 'library',
      src: 'pi pi-table',
      style: { hue: 'violet' },
    })

    // The header tile, and the row in the Pages tree.
    await expect(page.locator('[data-test-id="pgb"] i.pi-table').first()).toBeVisible()
    await byTestId(page, 'pgb-back').click()
    await expect(treeTile(page, NAME)).toHaveClass(/bg-violet-600/)

    expect(crashes).toEqual([])
  })
})
