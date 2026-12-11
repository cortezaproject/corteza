import type { Page } from '@playwright/test'
import { expect, test } from '../../fixtures'

// Contract under test: sections/admin/views/system/DataSource/Editor.intent.md
// (create, then DAL wiring on the saved connection). The data source is made
// through the editor and removed again in `afterAll`.

const STAMP = Date.now()
const NAME = `e2e-data-source-${STAMP}`
const HANDLE = `e2e_data_source_${STAMP}`
const DSN = 'sqlite3://file::memory:?cache=shared&mode=memory'

async function save(page: Page) {
  await page.getByRole('button', { name: 'Save', exact: true }).click()
}

test.describe.serial('data source editor', () => {
  let connectionID = ''

  test.afterAll(async ({ api }) => {
    if (!connectionID) return
    try {
      await api.system('dalConnectionDelete', { connectionID })
    } catch {
      // Teardown is best-effort: an e2e- data source left behind is noise, not a failure.
    }
  })

  test('create sends no DAL wiring; DSN, ownership and name survive a save and a reload', async ({
    page,
  }) => {
    await test.step('create sends no DAL wiring and lands on the editor with the DSN type offered', async () => {
      await page.goto('/admin/system/data-sources/new')
      await page.locator('input#name').fill(NAME)
      await page.locator('input#handle').fill(HANDLE)

      const created = page.waitForRequest(
        r => r.method() === 'POST' && /\/dal\/connections\/?$/.test(r.url()),
      )
      await save(page)
      expect((await created).postDataJSON().config?.dal).toBeUndefined()

      await page.waitForURL(/\/admin\/system\/data-sources\/\d+$/, { timeout: 20000 })
      connectionID = page.url().split('/').pop() as string

      await expect(page.locator('input#dalType')).toHaveValue('dal:connection:dsn')
    })

    await test.step('DSN, ownership and name survive a save and a reload', async () => {
      await page.locator('input#name').fill(`${NAME} edited`)
      await page.locator('input#ownership').fill('E2E Ops')
      await page.locator('textarea#dalParams').fill(JSON.stringify({ dsn: DSN }))
      await page.locator('textarea#dalParams').blur()

      const updated = page.waitForResponse(
        r => r.request().method() === 'PUT' && r.url().includes(`/dal/connections/${connectionID}`),
      )
      await save(page)
      expect((await updated).request().postDataJSON().config.dal.type).toBe(
        'corteza::dal:connection:dsn',
      )

      await page.reload()
      await expect(page.locator('input#name')).toHaveValue(`${NAME} edited`)
      await expect(page.locator('input#ownership')).toHaveValue('E2E Ops')
      await expect(page.locator('input#dalType')).toHaveValue('dal:connection:dsn')
      await expect(page.locator('textarea#dalParams')).toHaveValue(
        new RegExp(DSN.replace(/[?]/g, '\\?')),
      )
    })
  })
})
