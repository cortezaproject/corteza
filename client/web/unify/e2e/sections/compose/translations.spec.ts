import type { Page } from '@playwright/test'
import { expect, needs, test, watchForCrashes } from '../../fixtures'

// Contract under test:
// - components/Translator/Translator.intent.md: one dialog serves the whole
//   section; a key is named through the config's `keyPrettifier`; `highlight`
//   marks and scrolls to a row, matched on resource AND key.
// - components/Admin/Admin.intent.md: a wrapper's `update:*` emit carries the
//   TYPED resource — handing back a plain object crashed the editor on save.
// - views/Admin/Modules/Edit.intent.md: one translate button per field row,
//   covering every key that field has.
// - views/Admin/Pages/Edit.intent.md: a layout row opens the page's translator
//   aimed at that layout.
//
// Every assertion here stands for a defect that shipped: field dialogs that
// opened empty (the server loaded the module without its fields), dialogs that
// listed raw dotted paths, and a save that replaced the editor's resource with
// a plain object and threw.
//
// Setup/teardown are hooks through the API, not tests: inside a serial block a
// failing test skips the rest, and cleanup has to survive that. Translations
// show only on an instance with more than one language; that is read once.

const STAMP = Date.now()
const SLUG = `e2e_translations_${STAMP}`
const NAME = `e2e-translations-${STAMP}`

/** Rows the translation dialog is showing, by their Key column. */
async function dialogKeys(page: Page): Promise<string[]> {
  const dialog = page.getByRole('dialog')
  await expect(dialog.locator('table')).toBeVisible()
  return dialog.locator('tbody tr:not(.bg-emphasis) td:first-child').allInnerTexts()
}

test.describe.serial('compose resource translations', () => {
  const namespacePath = `/compose/namespace/${SLUG}`
  let namespaceID = ''
  let modulePath = ''
  let pagePath = ''
  let chartPath = ''
  let oneLanguage = false

  test.beforeAll(async ({ api }) => {
    oneLanguage = await api.page.evaluate(() => {
      const ll = (
        document.querySelector('#app') as any
      ).__vue_app__.config.globalProperties.$Settings.get('resourceTranslations.languages')
      return !Array.isArray(ll) || ll.length < 2
    })

    const ns = await api.compose('namespaceCreate', {
      name: NAME,
      slug: SLUG,
      enabled: true,
      meta: {},
    })
    namespaceID = ns.namespaceID

    const module = await api.compose('moduleCreate', {
      namespaceID,
      name: NAME,
      meta: {},
      fields: [{ name: 'probe', label: 'Probe', kind: 'String' }],
    })
    modulePath = `${namespacePath}/admin/modules/${module.moduleID}/edit`

    // A page, so the layout-row test has a layout to aim at. The server
    // seeds every new page a `primary` layout.
    const page = await api.compose('pageCreate', { namespaceID, title: NAME, blocks: [] })
    pagePath = `${namespacePath}/admin/pages/${page.pageID}/edit`

    // A chart over the module, as the editor saves a new one with only a name
    // and a module picked: the default metric it seeds is what carries the
    // id-keyed translation row.
    const formatting = { presetFormat: 'custom', prefix: '', suffix: '', format: '' }
    const chart = await api.compose('chartCreate', {
      namespaceID,
      name: NAME,
      config: {
        colorScheme: '',
        noAnimation: false,
        toolbox: { saveAsImage: false, timeline: '' },
        reports: [
          {
            moduleID: module.moduleID,
            filter: '',
            dimensions: [{ conditions: {}, meta: {}, rotateLabel: 0 }],
            metrics: [{ formatting }],
            yAxis: {
              axisType: 'linear',
              axisPosition: 'left',
              labelPosition: 'end',
              rotateLabel: 0,
              formatting,
            },
            tooltip: {},
          },
        ],
      },
    })
    chartPath = `${namespacePath}/admin/charts/${chart.chartID}/edit`
  })

  test.afterAll(async ({ api }) => {
    // Teardown is best-effort: a namespace left behind is noise, not a failure.
    if (namespaceID) await api.compose('namespaceDelete', { namespaceID }).catch(() => {})
  })

  test.beforeEach(() => {
    needs(oneLanguage ? 'resource translations are off on this stack (one language)' : '')
  })

  // One load of the module editor: the field row's dialog first, then a save
  // through the editor's first translate button.
  test('a field row translates every key that field has, and saving a translation leaves the editor alive', async ({
    page,
  }) => {
    const errors = watchForCrashes(page)
    await page.goto(modulePath)

    const row = page.locator('[data-drag-item]').first()
    await expect(row).toBeVisible({ timeout: 20000 })
    await row.locator('button:has(.pi-language)').first().click()

    const keys = await dialogKeys(page)
    // The field's own keys, and named — not `Meta › Description › View`.
    expect(keys.length).toBeGreaterThan(0)
    expect(keys.some(k => k.includes('›'))).toBe(false)
    expect(keys).toContain('Field label')

    const dialog = page.getByRole('dialog')
    await page.keyboard.press('Escape')
    await expect(dialog).toBeHidden()

    await page.locator('button:has(.pi-language)').first().click()
    const cell = dialog.locator('tbody tr').first().locator('textarea').first()
    const current = await cell.inputValue()
    await cell.fill(current === 'e2e A' ? 'e2e B' : 'e2e A')
    await dialog.getByRole('button', { name: 'Save', exact: true }).click()
    await expect(dialog).toBeHidden({ timeout: 15000 })

    // The editor holds a typed resource and calls its methods; handed a plain
    // object it throws on the next render.
    expect(errors).toEqual([])
    await expect(page.locator('[data-drag-item]').first()).toBeVisible()
  })

  test("a layout row opens the page's translator on its own row", async ({ page }) => {
    // Straight to the page the hooks made: the page list is a tree, not a table.
    await page.goto(pagePath)

    await expect(page.locator('[data-drag-item]').first()).toBeVisible({ timeout: 20000 })
    await page.locator('[data-drag-item] button:has(.pi-language)').first().click()

    const dialog = page.getByRole('dialog')
    // One dialog for the whole page: its own keys plus a section per layout.
    await expect(dialog.locator('tbody tr.bg-emphasis').first()).toBeVisible()

    const keys = await dialogKeys(page)
    expect(keys.some(k => k.includes('›'))).toBe(false)
    expect(keys).toContain('Page title')

    // Exactly one row marked, and it is the layout's own title row — this
    // catches a caller aiming at the wrong resource or key. The narrower case
    // the highlight was resource-blind for (two resources sharing a key name)
    // cannot be built from real page data, since a page's title key is `title`
    // and a layout's is `meta.title`; CTranslatorForm.test.ts covers it.
    const marked = dialog.locator('tbody tr.bg-highlight')
    await expect(marked).toHaveCount(1)
    await expect(marked.locator('td').first()).toHaveText('Layout title')
  })

  test("a chart's dialog names its keys and survives a save", async ({ page }) => {
    const errors = watchForCrashes(page)
    await page.goto(chartPath)

    await expect(page.locator('input#name')).toBeVisible({ timeout: 20000 })
    await page.locator('button:has(.pi-language)').first().click()

    const keys = await dialogKeys(page)
    // A metric is keyed by snowflake id; the chart says what to call it.
    expect(keys).toContain('Y axis label')
    expect(keys.some(k => k.includes('›'))).toBe(false)

    const dialog = page.getByRole('dialog')
    const cell = dialog.locator('tbody tr').first().locator('textarea').first()
    const current = await cell.inputValue()
    await cell.fill(current === 'e2e A' ? 'e2e B' : 'e2e A')
    await dialog.getByRole('button', { name: 'Save', exact: true }).click()
    await expect(dialog).toBeHidden({ timeout: 15000 })

    // The chart editor binds `report.yAxis.formatting`, and a raw read has no
    // `yAxis` — so a save that hands back the raw chart throws here.
    expect(errors).toEqual([])
    await expect(page.locator('input#name')).toBeVisible()
  })

  test("a namespace's dialog names its keys and survives a save", async ({ page }) => {
    const errors = watchForCrashes(page)
    await page.goto(`/compose/namespaces/edit/${SLUG}`)

    await expect(page.locator('input#name')).toBeVisible({ timeout: 20000 })
    await page.locator('button:has(.pi-language)').first().click()

    const keys = await dialogKeys(page)
    expect(keys).toContain('Namespace name')
    expect(keys.some(k => k.includes('›'))).toBe(false)

    const dialog = page.getByRole('dialog')
    const cell = dialog.locator('tbody tr').first().locator('textarea').first()
    const current = await cell.inputValue()
    await cell.fill(current === 'e2e A' ? 'e2e B' : 'e2e A')
    await dialog.getByRole('button', { name: 'Save', exact: true }).click()
    await expect(dialog).toBeHidden({ timeout: 15000 })

    expect(errors).toEqual([])
    await expect(page.locator('input#name')).toBeVisible()
  })
})
