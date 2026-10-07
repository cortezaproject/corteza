import { expect, test, type Page } from '@playwright/test'

// A Custom chart from the chart type picker: a report over a module with one
// dimension, the bar starter written against its columns, saved, reopened, and
// drawn. Everything is created in a namespace of its own, removed in `afterAll`.

const BASE_URL = process.env.E2E_BASE_URL || 'http://localhost:5173'
const STORAGE_STATE = 'e2e/.auth/state.json'
const STAMP = Date.now()
const SLUG = `e2e_custom_chart_${STAMP}`
const NAME = `e2e-custom-chart-${STAMP}`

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

// The option editor's text, as CodeMirror holds it.
function optionText(page: Page) {
  return page.locator('[data-testid="custom-chart-option"] .cm-content')
}

test.describe.serial('custom chart', () => {
  let namespaceID = ''

  test.beforeAll(async ({ browser }) => {
    const context = await browser.newContext({ baseURL: BASE_URL, storageState: STORAGE_STATE })
    try {
      const page = await context.newPage()
      await page.goto('/')
      namespaceID = await withApp(
        page,
        async ({ $ComposeAPI: compose }, { slug }) => {
          const ns = await compose.namespaceCreate({ name: slug, slug, enabled: true, meta: {} })
          const deal = await compose.moduleCreate({
            namespaceID: ns.namespaceID,
            name: 'Deal',
            handle: 'e2e_deal',
            meta: {},
            fields: [
              { name: 'stage', kind: 'String', label: 'Stage' },
              { name: 'amount', kind: 'Number', label: 'Amount' },
            ],
          })
          for (const [stage, amount] of [
            ['won', '10'],
            ['won', '5'],
            ['lost', '3'],
          ]) {
            await compose.recordCreate({
              namespaceID: ns.namespaceID,
              moduleID: deal.moduleID,
              values: [
                { name: 'stage', value: stage },
                { name: 'amount', value: amount },
              ],
            })
          }
          return ns.namespaceID
        },
        { slug: SLUG },
      )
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
        async ({ $ComposeAPI: compose }, id) => {
          if (id) await compose.namespaceDelete({ namespaceID: id }).catch(() => {})
        },
        namespaceID,
      )
    } catch {
      // Teardown is best effort; the namespace name carries the e2e- prefix.
    } finally {
      await context.close()
    }
  })

  test('is created from the picker, saved with its option, and drawn on reopen', async ({
    page,
  }) => {
    test.skip(!namespaceID, 'the namespace could not be created')

    // A saved session renders, re-authenticates and renders again.
    await page.goto(`/compose/namespace/${SLUG}/admin/charts`)
    await page.waitForLoadState('networkidle')
    await page.getByRole('button', { name: 'New Chart' }).click()
    await page.getByRole('dialog').getByText('Custom chart', { exact: false }).click()
    await expect(page).toHaveURL(/admin\/charts\/create\?category=custom/)

    await page.locator('input#name').fill(NAME)

    const report = page.locator('[data-testid="custom-report-0"]')
    await report.locator('[data-testid="custom-report-module"]').click()
    await page.getByRole('option', { name: 'Deal' }).click()

    await report.locator('[data-testid="custom-report-add-dimension"]').click()
    await report.locator('[data-testid="custom-report-dimension-field"]').click()
    await page.getByRole('option', { name: /Stage/ }).click()
    await expect(
      report.locator('[data-testid="custom-report-dimension-column-0"]'),
    ).toHaveAttribute('aria-label', /"dimension_0"/)

    // The new chart already holds the bar starter, so this one asks nothing.
    await page.locator('[data-testid="custom-chart-starter-barLine"]').click()
    await expect(optionText(page)).toContainText('"type": "bar"')
    await expect(optionText(page)).toContainText('"x": "dimension_0"')
    await expect(page.locator('[data-testid="custom-chart-issues"]')).toHaveCount(0)

    await page.getByRole('button', { name: 'Save', exact: true }).first().click()
    await expect(page).toHaveURL(/admin\/charts\/\d+\/edit/)

    await page.reload()
    await page.waitForLoadState('networkidle')
    await expect(optionText(page)).toContainText('"type": "bar"', { timeout: 20000 })
    await expect(optionText(page)).toContainText('"x": "dimension_0"')
    await expect(page.locator('[data-testid="custom-chart-editor"]')).toBeVisible()
    await expect(page.locator('canvas').first()).toBeVisible({ timeout: 20000 })
  })
})
