import type { Page } from '@playwright/test'
import { expect, test } from '../../fixtures'

// A chart colour scheme made in a project's chart editor is tied to that
// project: its charts are offered it, another project's are not. The picker
// shows palettes as colours alone. Two projects are created for this, each with
// its own namespace, and removed in `afterAll` with the scheme.

const STAMP = Date.now()
const SCHEME = `E2E scheme ${STAMP}`

type Project = { projectID: string; slug: string }

test.describe.serial('chart colour schemes in projects', () => {
  const projects: Project[] = []
  let schemeID = ''

  test.beforeAll(async ({ api }) => {
    for (const name of ['alpha', 'beta']) {
      const p = await api.system('projectCreate', { handle: `e2e_scheme_${name}_${STAMP}` })
      const ns = await api.compose('namespaceRead', { namespaceID: p.config.namespaceID })
      projects.push({ projectID: p.projectID, slug: ns.slug })
    }
  })

  test.afterAll(async ({ api }) => {
    // Teardown is best effort; the project handles carry the e2e_ prefix.
    if (schemeID) await api.system('chartColorSchemeDelete', { schemeID }).catch(() => {})
    for (const p of projects) {
      await api.system('projectDelete', { projectID: p.projectID }).catch(() => {})
    }
  })

  async function openPicker(page: Page, slug: string) {
    await page.goto(`/compose/namespace/${slug}/admin/charts/create`)
    await page.locator('#colorScheme').click()
  }

  test('a scheme made in a project is tied to it and offered only there', async ({ page, api }) => {
    test.skip(projects.length !== 2, 'the projects could not be created')
    const [alpha, beta] = projects

    await openPicker(page, alpha.slug)
    await page.locator('[data-testid="chart-color-scheme-add"]').click()
    await page.locator('#colorSchemeName').fill(SCHEME)
    await page.locator('[data-testid="chart-color-scheme-save"]').click()

    const listed = (await api.system('chartColorSchemeList', { projectID: alpha.projectID })).find(
      (s: any) => s.name === SCHEME,
    )
    expect(listed, 'the scheme was created').toBeTruthy()
    schemeID = listed.id
    expect(listed.projectID).toBe(alpha.projectID)

    // The picker shows the new palette selected, as colours.
    const value = page.locator('#colorScheme')
    await expect(value.locator(`[title="${SCHEME}"]`)).toBeVisible()

    // Alpha's charts are offered it; the option is colours alone.
    await page.locator('#colorScheme').click()
    const option = page.locator(`[data-testid="chart-color-scheme-option-${schemeID}"]`)
    await expect(option).toBeVisible()
    await expect(option).toHaveText('')
    await page.keyboard.press('Escape')

    // Beta's are not.
    await openPicker(page, beta.slug)
    await expect(
      page.locator('[data-testid^="chart-color-scheme-option-tableau."]').first(),
    ).toBeVisible()
    await expect(page.locator(`[data-testid="chart-color-scheme-option-${schemeID}"]`)).toHaveCount(
      0,
    )
  })
})
