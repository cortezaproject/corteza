import { expect, test, type Page } from '@playwright/test'

// A chart colour scheme made in a project's chart editor is tied to that
// project: its charts are offered it, another project's are not. The picker
// shows palettes as colours alone. Two projects are created for this, each with
// its own namespace, and removed in `afterAll` with the scheme.

const BASE_URL = process.env.E2E_BASE_URL || 'http://localhost:5173'
const STORAGE_STATE = 'e2e/.auth/state.json'
const STAMP = Date.now()
const SCHEME = `E2E scheme ${STAMP}`

async function withApp<T>(page: Page, fn: (apis: any, arg: any) => Promise<T>, arg?: unknown) {
  await page.waitForFunction(() => (document.querySelector('#app') as any)?.__vue_app__)
  return page.evaluate(
    async ({ src, arg }) => {
      const apis = (document.querySelector('#app') as any).__vue_app__.config.globalProperties
      // eslint-disable-next-line no-new-func
      return new Function('apis', 'arg', `return (${src})(apis, arg)`)(apis, arg)
    },
    { src: fn.toString(), arg },
  )
}

type Project = { projectID: string; slug: string }

test.describe.serial('chart colour schemes in projects', () => {
  const projects: Project[] = []
  let schemeID = ''

  test.beforeAll(async ({ browser }) => {
    const context = await browser.newContext({ baseURL: BASE_URL, storageState: STORAGE_STATE })
    try {
      const page = await context.newPage()
      await page.goto('/')
      const made = await withApp(
        page,
        async ({ $SystemAPI: system, $ComposeAPI: compose }, { stamp }) => {
          const out = []
          for (const name of ['alpha', 'beta']) {
            const p = await system.projectCreate({ handle: `e2e_scheme_${name}_${stamp}` })
            const ns = await compose.namespaceRead({ namespaceID: p.config.namespaceID })
            out.push({ projectID: p.projectID, slug: ns.slug })
          }
          return out
        },
        { stamp: STAMP },
      )
      projects.push(...made)
    } finally {
      await context.close()
    }
  })

  test.afterAll(async ({ browser }) => {
    const context = await browser.newContext({ baseURL: BASE_URL, storageState: STORAGE_STATE })
    try {
      const page = await context.newPage()
      await page.goto('/')
      await withApp(
        page,
        async ({ $SystemAPI: system }, { projects, schemeID }) => {
          if (schemeID) await system.chartColorSchemeDelete({ schemeID }).catch(() => {})
          for (const p of projects) {
            await system.projectDelete({ projectID: p.projectID }).catch(() => {})
          }
        },
        { projects, schemeID },
      )
    } catch {
      // Teardown is best effort; the project handles carry the e2e_ prefix.
    } finally {
      await context.close()
    }
  })

  async function openPicker(page: Page, slug: string) {
    await page.goto(`/compose/namespace/${slug}/admin/charts/create`)
    await page.locator('#colorScheme').click()
  }

  test('a scheme made in a project is tied to it and offered only there', async ({ page }) => {
    test.skip(projects.length !== 2, 'the projects could not be created')
    const [alpha, beta] = projects

    await openPicker(page, alpha.slug)
    await page.locator('[data-testid="chart-color-scheme-add"]').click()
    await page.locator('#colorSchemeName').fill(SCHEME)
    await page.locator('[data-testid="chart-color-scheme-save"]').click()

    const listed = await withApp(
      page,
      async ({ $SystemAPI: system }, { projectID, name }) =>
        (await system.chartColorSchemeList({ projectID })).find((s: any) => s.name === name),
      { projectID: alpha.projectID, name: SCHEME },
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
