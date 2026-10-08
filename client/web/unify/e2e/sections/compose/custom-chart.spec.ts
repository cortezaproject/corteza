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

    // A new chart opens on the templates; closing them keeps the bar chart.
    const templates = page.getByRole('dialog', { name: 'Choose a template' })
    await expect(templates).toBeVisible()
    await page.keyboard.press('Escape')
    await expect(templates).toBeHidden()

    await page.locator('input#name').fill(NAME)

    const report = page.locator('[data-testid="custom-report-0"]')
    await report.locator('[data-testid="custom-report-module"]').click()
    await page.getByRole('option', { name: 'Deal' }).click()

    // A report still as it was added gets an empty dimension row, marked as missing until picked.
    const dimensionField = report.locator('[data-testid="custom-report-dimension-field"]')
    await expect(dimensionField).toHaveClass(/p-invalid/)
    await dimensionField.click()
    await page.getByRole('option', { name: /Stage/ }).click()
    await expect(dimensionField).not.toHaveClass(/p-invalid/)

    // A report takes a name of its own in place of its number.
    await report.locator('[data-testid="custom-report-rename"]').click()
    await report.locator('[data-testid="custom-report-name"]').fill('Deals by stage')
    await report.locator('[data-testid="custom-report-name-confirm"]').click()
    await expect(
      report.locator('[data-testid="custom-report-dimension-column-0"]'),
    ).toHaveAttribute('aria-label', /"dimension_0"/)

    // The new chart already holds the bar starter, so this one asks nothing.
    // Templates the report cannot feed say why rather than hiding.
    await page.locator('[data-testid="custom-chart-starters-open"]').click()
    const picker = page.locator('[data-testid="custom-chart-starter-dialog"]')
    await expect(picker.locator('[data-testid="custom-chart-starter-sankey"]')).toBeDisabled()
    await expect(
      picker.locator('[data-testid="custom-chart-starter-docs-funnel"]'),
    ).toHaveAttribute('href', 'https://echarts.apache.org/en/option.html#series-funnel')
    // A template's picture is an image: the card under it takes the click.
    const picture = picker.locator('[data-testid="custom-chart-starter-barLine"] canvas')
    await expect(picture).toBeVisible()
    const box = (await picture.boundingBox())!
    const centre = [box.x + box.width / 2, box.y + box.height / 2]
    expect(
      await page.evaluate(([x, y]) => document.elementFromPoint(x, y)?.tagName, centre),
    ).not.toBe('CANVAS')
    await page.mouse.click(centre[0], centre[1])
    await expect(picker).toHaveCount(0)
    await expect(optionText(page)).toContainText('"type": "bar"')
    await expect(optionText(page)).toContainText('"x": "dimension_0"')
    await expect(page.locator('[data-testid="custom-chart-issues"]')).toHaveCount(0)

    // The report lists what the chart gets: its columns by name, and the rows the preview drew.
    const columns = report.locator('[data-testid="custom-report-columns-0"]')
    await expect(columns.locator('[data-testid="custom-report-column-dimension_0"]')).toContainText(
      'Stage',
    )
    await expect(columns.locator('[data-testid="custom-report-sample-0"]')).toContainText('won', {
      timeout: 20000,
    })

    await page.getByRole('button', { name: 'Save', exact: true }).first().click()
    await expect(page).toHaveURL(/admin\/charts\/\d+\/edit/)

    await page.reload()
    await page.waitForLoadState('networkidle')
    await expect(optionText(page)).toContainText('"type": "bar"', { timeout: 20000 })
    await expect(optionText(page)).toContainText('"x": "dimension_0"')
    await expect(page.locator('[data-testid="custom-chart-editor"]')).toBeVisible()
    await expect(page.locator('[data-testid="custom-report-0"]')).toContainText('Deals by stage')
    await expect(page.locator('canvas').first()).toBeVisible({ timeout: 20000 })
  })

  test('a template picked on a new chart gives its report the rows it reads', async ({ page }) => {
    test.skip(!namespaceID, 'the namespace could not be created')

    await page.goto(`/compose/namespace/${SLUG}/admin/charts/create?category=custom`)
    const templates = page.getByRole('dialog', { name: 'Choose a template' })
    await expect(templates).toBeVisible()
    await expect(
      templates.locator('button[data-testid^="custom-chart-starter-"]:disabled'),
    ).toHaveCount(0)

    await templates.locator('[data-testid="custom-chart-starter-pie"]').click()
    await expect(templates).toBeHidden()

    // The pie reads one dimension: its row is there, empty, before any module.
    const report = page.locator('[data-testid="custom-report-0"]')
    await report.locator('[data-testid="custom-report-module"]').click()
    await page.getByRole('option', { name: 'Deal' }).click()
    const dimensionField = report.locator('[data-testid="custom-report-dimension-field"]')
    await expect(dimensionField).toHaveCount(1)
    await expect(dimensionField).toHaveClass(/p-invalid/)

    await dimensionField.click()
    await page.getByRole('option', { name: /Stage/ }).click()
    await expect(optionText(page)).toContainText('"pie"')
    await expect(optionText(page)).toContainText('"itemName": "dimension_0"')
  })
})
