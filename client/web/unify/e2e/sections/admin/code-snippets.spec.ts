import type { Page } from '@playwright/test'
import { byTestId, expect, test } from '../../fixtures'

// Contract under test: sections/admin/views/system/CodeSnippets — a list of the
// snippets in the order pages load them, rows dragged to reorder, and a
// full-page editor addressed by the snippet's id with a preview of what the
// code injects.
//
// Snippets are one global setting; the spec stores its own and puts the value
// it found back in `afterAll`.

const SETTING = 'code-snippets'
const STAMP = Date.now()
const FIRST = `e2e-first-${STAMP}`
const SECOND = `e2e-second-${STAMP}`
const CREATED = `e2e-created-${STAMP}`

type Snippet = {
  id?: string
  name: string
  description?: string
  script: string
  enabled: boolean
  createdAt?: string
}

const list = (page: Page) => byTestId(page, 'code-snippets-list').locator('tbody tr')

test.describe.serial('code snippets', () => {
  let original: unknown = null

  async function stored(api): Promise<Snippet[]> {
    const values = await api.system('settingsList', { prefix: SETTING })
    return values.find(v => v.name === SETTING)?.value || []
  }

  test.beforeAll(async ({ api }) => {
    original = (await stored(api)) ?? null
    await api.system('settingsUpdate', {
      values: [
        {
          name: SETTING,
          value: [
            {
              name: FIRST,
              description: 'first e2e snippet',
              script: '<script>window.e2eFirst = 1</script>',
              enabled: true,
            },
            { name: SECOND, script: '<script>window.e2eSecond = 1</script>', enabled: false },
          ],
        },
      ],
    })
  })

  test.afterAll(async ({ api }) => {
    await api.system('settingsUpdate', { values: [{ name: SETTING, value: original }] })
  })

  test('the server gives every stored snippet an id and a creation time', async ({ api }) => {
    const snippets = await stored(api)
    expect(snippets.map(s => s.name)).toEqual([FIRST, SECOND])
    for (const s of snippets) {
      expect(s.id).toMatch(/^\d+$/)
      expect(Date.parse(s.createdAt!)).toBeGreaterThan(0)
    }
  })

  test('the list shows description, status and last change', async ({ page }) => {
    await page.goto('/admin/system/code-snippets')
    const first = list(page).filter({ hasText: FIRST })
    await expect(first).toContainText('first e2e snippet', { timeout: 30000 })
    await expect(first).toContainText('Enabled')
    await expect(first.locator('[data-changed-at]')).not.toBeEmpty()
    await expect(list(page).filter({ hasText: SECOND })).toContainText('Disabled')
  })

  test('dragging a row reorders the snippets', async ({ page, api }) => {
    await page.goto('/admin/system/code-snippets')
    await expect(list(page)).toHaveCount(2, { timeout: 30000 })

    // The handle column appears once the user's rights are known.
    const handle = list(page).nth(1).locator('[data-pc-section="reorderablerowhandle"]')
    await expect(handle).toBeVisible()
    await page.waitForLoadState('networkidle')
    const from = await handle.boundingBox()
    const to = await list(page).nth(0).boundingBox()
    await page.mouse.move(from!.x + from!.width / 2, from!.y + from!.height / 2)
    await page.mouse.down()
    await page.mouse.move(to!.x + 40, to!.y + 5, { steps: 12 })
    await page.mouse.move(to!.x + 40, to!.y + 3, { steps: 4 })
    await page.mouse.up()

    await expect.poll(async () => (await stored(api)).map(s => s.name)).toEqual([SECOND, FIRST])
  })

  test('a new snippet is written in the editor, previewed and saved under its id', async ({
    page,
    api,
  }) => {
    await page.goto('/admin/system/code-snippets/new')
    await page.locator('#name').fill(CREATED)
    await page.locator('#description').fill('made in the editor')
    await page
      .locator('.cm-content')
      .fill('<script async src="https://cdn.e2e.test/x.js" onload="go()"></script>\n<div></div>')

    const preview = byTestId(page, 'code-snippet-preview')
    await expect(preview).toContainText('External')
    await expect(preview).toContainText('cdn.e2e.test')
    await expect(preview).toContainText('Attributes left out: onload')
    await expect(preview).toContainText('<div>')

    await page.locator('button[type="submit"]').click()
    await expect(page).toHaveURL(/\/admin\/system\/code-snippets\/[0-9a-f]{24}$/)

    const id = page.url().split('/').pop()
    const saved = (await stored(api)).find(s => s.id === id)
    expect(saved?.name).toBe(CREATED)
    expect(saved?.description).toBe('made in the editor')
    expect(saved?.script).toContain('cdn.e2e.test/x.js')
  })

  test('a snippet is deleted from its row after confirming', async ({ page, api }) => {
    await page.goto('/admin/system/code-snippets')
    const row = list(page).filter({ hasText: CREATED })
    await row.hover()
    await row.locator('td').last().locator('button').click()
    await page.getByRole('menuitem', { name: 'Delete' }).click()

    const dialog = page.getByRole('alertdialog')
    await expect(dialog).toContainText(CREATED)
    expect((await stored(api)).some(s => s.name === CREATED)).toBe(true)

    await dialog.getByRole('button', { name: 'Delete' }).click()
    await expect(row).toHaveCount(0)
    expect((await stored(api)).map(s => s.name)).toEqual([SECOND, FIRST])
  })
})
