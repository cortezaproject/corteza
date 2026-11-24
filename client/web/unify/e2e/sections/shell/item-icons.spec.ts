import { appReady, byTestId, expect, fillsOnHover, test, watchForCrashes } from '../../fixtures'

// A resource's own icon and colour, picked from the one preset list, drawn
// wherever the resource is shown: an agent's in the Agents list and on its
// project card (gray while inactive), a module's on its Data layer card, its
// Compose drawer row and its Compose Modules list row. A resource starts with
// no icon wherever it is made. A resource that picked no icon has no tile in
// its section's list.
//
// Setup/teardown are hooks through the API, not tests: inside a serial block a
// failing test skips the rest, and cleanup has to survive that.

const STAMP = Date.now()
const NAME = `e2e item icons ${STAMP}`
const ICON_AGENT = `E2E icon agent ${STAMP}`
const PLAIN_AGENT = `E2E plain agent ${STAMP}`

test.describe.serial('item icons', () => {
  let projectID = ''
  let namespaceID = ''
  let slug = ''
  let iconAgentID = ''
  let plainAgentID = ''
  let moduleID = ''

  test.beforeAll(async ({ api }) => {
    const project = await api.system('projectCreate', {
      handle: `e2e_item_icons_${STAMP}`,
      meta: { name: NAME },
    })
    projectID = project.projectID
    namespaceID = project.config.namespaceID
    slug = (await api.compose('namespaceRead', { namespaceID })).slug

    const agent = (short: string, meta: Record<string, string> = {}) =>
      api.system('agentCreate', {
        projectID,
        status: 'active',
        meta: { short, description: '', ...meta },
        behavior: { systemPrompt: 'Answer briefly.' },
      })
    iconAgentID = (await agent(ICON_AGENT, { icon: 'pi pi-bolt', color: 'rose' })).agentID
    plainAgentID = (await agent(PLAIN_AGENT)).agentID
  })

  test.afterAll(async ({ api }) => {
    // Best-effort: an e2e leftover is noise, not a failure.
    for (const agentID of [iconAgentID, plainAgentID].filter(Boolean)) {
      await api.system('agentDelete', { agentID }).catch(() => {})
    }
    if (projectID) await api.system('projectDelete', { projectID }).catch(() => {})
  })

  test("an agent's own icon is on its list row and its project card, gray while inactive", async ({
    page,
    api,
  }) => {
    const crashes = watchForCrashes(page)
    const search = async (text: string) => {
      await page.goto('/agentic')
      await appReady(page)
      await page.getByPlaceholder('Search for agents').fill(text)
    }
    await search(ICON_AGENT)
    const row = page.locator('tr', { hasText: ICON_AGENT })
    const rowTile = row.locator('[data-test-id="item-tile"]')
    await expect(rowTile).toHaveClass(/(^| )bg-rose-100( |$)/, { timeout: 30000 })
    await expect(rowTile).toHaveClass(/group-hover:bg-rose-700/)
    await fillsOnHover(row, rowTile)
    await expect(rowTile.locator('i')).toHaveClass(/pi-bolt/)

    await search(PLAIN_AGENT)
    await expect(page.locator('tr', { hasText: PLAIN_AGENT })).toBeVisible({
      timeout: 30000,
    })
    await expect(
      page.locator('tr', { hasText: PLAIN_AGENT }).locator('[data-test-id="item-tile"]'),
    ).toHaveCount(0)

    const cardTile = (id: string) =>
      page.locator(`[data-test-id="ag-card-${id}"] [data-entity-part="tile"]`)
    await page.goto(`/projects/${projectID}/build/agents`)
    await appReady(page)
    await expect(cardTile(iconAgentID)).toHaveClass(/(^| )bg-rose-100( |$)/, { timeout: 30000 })
    await expect(cardTile(iconAgentID).locator('i')).toHaveClass(/pi-bolt/)
    await expect(cardTile(plainAgentID).locator('i')).toHaveClass(/pi-sparkles/)

    const stored = await api.system('agentRead', { agentID: iconAgentID })
    await api.system('agentUpdate', { ...stored, agentID: iconAgentID, status: 'inactive' })
    await page.reload()
    await appReady(page)
    await expect(cardTile(iconAgentID)).toHaveClass(/(^| )bg-gray-200( |$)/, { timeout: 30000 })
    await expect(cardTile(iconAgentID).locator('i')).toHaveClass(/pi-bolt/)
    expect(crashes).toEqual([])
  })

  test('a module made in the Data layer starts with no icon', async ({ page, api }) => {
    await page.goto(`/projects/${projectID}/build/dataLayer`)
    await appReady(page)
    await byTestId(page, 'dl-new').click()
    await expect(byTestId(page, 'dl-panel')).toBeVisible({ timeout: 30000 })
    await expect
      .poll(async () => {
        const { set = [] } = await api.compose('moduleList', { namespaceID })
        moduleID = set[0]?.moduleID || ''
        return set.map((m: any) => m.meta?.icon)
      })
      .toEqual([undefined])
    await byTestId(page, 'dl-tab-basics').click()
    await expect(byTestId(page, 'dl-module-icon-none')).toHaveAttribute('aria-pressed', 'true')
    await expect(byTestId(page, 'dl-module-icon-database')).toHaveAttribute('aria-pressed', 'false')
  })

  test("the project's New agent dialog starts with no icon and no colour", async ({ page }) => {
    await page.goto(`/projects/${projectID}/build/agents`)
    await appReady(page)
    await byTestId(page, 'ag-new').click()
    await expect(byTestId(page, 'ag-new-dialog-icon-none')).toHaveAttribute(
      'aria-pressed',
      'true',
      {
        timeout: 30000,
      },
    )
    await expect(byTestId(page, 'ag-new-dialog-color-none')).toHaveAttribute('aria-pressed', 'true')
    await byTestId(page, 'ag-new-dialog-cancel').click()
  })

  test('an icon picked in the Data layer is drawn in Compose', async ({ page, api }) => {
    const crashes = watchForCrashes(page)
    await page.goto(`/projects/${projectID}/build/dataLayer`)
    await appReady(page)
    await byTestId(page, `dl-row-${moduleID}`)
      .or(byTestId(page, `dl-card-${moduleID}`))
      .click()
    await byTestId(page, 'dl-tab-basics').click()
    await byTestId(page, 'dl-module-icon-ticket').click()
    await byTestId(page, 'dl-module-color-teal').click()
    await byTestId(page, 'panel-save').click()
    await expect
      .poll(async () => (await api.compose('moduleRead', { namespaceID, moduleID })).meta, {
        timeout: 15000,
      })
      .toMatchObject({ icon: 'pi pi-ticket', color: 'teal' })

    await page.goto(`/compose/namespace/${slug}/admin/modules/${moduleID}/edit`)
    await appReady(page)
    const navTile = page.locator(`[data-nav-item="module-${moduleID}"] [data-entity-part="tile"]`)
    await expect(navTile.locator('i')).toHaveClass(/pi-ticket/, { timeout: 30000 })

    await page.goto(`/compose/namespace/${slug}/admin/modules`)
    await appReady(page)
    const row = page.locator('tbody tr')
    const rowTile = row.locator('[data-test-id="item-tile"]')
    await expect(rowTile).toHaveClass(/(^| )bg-teal-100( |$)/)
    await expect(rowTile).toHaveClass(/group-hover:bg-teal-600/)
    await fillsOnHover(row, rowTile)
    await expect(rowTile.locator('i')).toHaveClass(/pi-ticket/)
    expect(crashes).toEqual([])
  })

  test("Compose's new-module form starts with no icon and no colour", async ({ page }) => {
    await page.goto(`/compose/namespace/${slug}/admin/modules/create`)
    await appReady(page)
    await expect(byTestId(page, 'item-icon-none')).toHaveAttribute('aria-pressed', 'true', {
      timeout: 30000,
    })
    await expect(byTestId(page, 'item-icon-database')).toHaveAttribute('aria-pressed', 'false')
    await expect(byTestId(page, 'item-color-none')).toHaveAttribute('aria-pressed', 'true')
  })
})
