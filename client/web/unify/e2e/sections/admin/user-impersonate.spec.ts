import { expect, test, type Page } from '@playwright/test'

// Contract under test: sections/admin/views/system/User/Editor.intent.md
// (Impersonate opens a new tab acting as the user, under a banner, and ending
// it revokes that tab's token and closes it, leaving the admin's tab signed in).
//
// The target user is made through the API and deleted again in `afterAll`.

const BASE_URL = process.env.E2E_BASE_URL || 'http://localhost:5173'
const STORAGE_STATE = 'e2e/.auth/state.json'
const STAMP = Date.now()
const NAME = `e2e-impersonate-${STAMP}`

async function settled(page: Page) {
  await page.goto('/admin/system/users')
  await expect(page.locator('tbody tr').first()).toBeVisible({ timeout: 30000 })
}

async function api(page: Page, fn: string, args: Record<string, unknown>) {
  return page.evaluate(
    ({ fn, args }) =>
      (document.querySelector('#app') as any).__vue_app__.config.globalProperties.$SystemAPI[fn](
        args,
      ),
    { fn, args },
  )
}

test.describe.serial('impersonating a user', () => {
  let userID = ''

  test.beforeAll(async ({ browser }) => {
    const context = await browser.newContext({ baseURL: BASE_URL, storageState: STORAGE_STATE })
    try {
      const page = await context.newPage()
      await settled(page)
      const created = await api(page, 'userCreate', {
        email: `${NAME}@local.dev`,
        name: NAME,
        userGroupID: '0',
      })
      userID = created.userID
    } finally {
      await context.close()
    }
  })

  test.afterAll(async ({ browser }) => {
    if (!userID) return
    const context = await browser.newContext({ baseURL: BASE_URL, storageState: STORAGE_STATE })
    try {
      const page = await context.newPage()
      await settled(page)
      await api(page, 'userDelete', { userID })
    } catch {
      // Teardown is best-effort: an e2e- user left behind is noise, not a failure.
    } finally {
      await context.close()
    }
  })

  test('opens a tab acting as the user and ends it', async ({ page, context }) => {
    await page.goto(`/admin/system/users/${userID}`)
    await expect(page.locator('input[name="email"]')).toBeVisible({ timeout: 30000 })

    const open = page.getByTestId('user-impersonate')
    await expect(open).toHaveText('Impersonate')
    await open.click()

    const dialog = page.getByRole('alertdialog')
    await expect(dialog).toContainText(`Open a new tab as ${NAME}?`)

    const [tab] = await Promise.all([
      context.waitForEvent('page'),
      dialog.getByRole('button', { name: 'Impersonate', exact: true }).click(),
    ])

    const banner = tab.getByTestId('impersonation-banner')
    await expect(banner).toBeVisible({ timeout: 30000 })
    await expect(banner).toContainText('Acting as')
    await expect(banner).toContainText(NAME)
    await expect(tab.getByTestId('impersonation-end')).toHaveText('End impersonation')

    // the tab takes the user's own theme; the token's claims do not carry it
    const primary = await tab.evaluate(() =>
      getComputedStyle(document.documentElement).getPropertyValue('--p-primary-500').trim(),
    )
    expect(primary).toMatch(/^#[0-9a-f]{6}$/i)

    // the token is never in the URL
    expect(tab.url()).not.toMatch(/jwt|token/i)

    // the admin's own tab is not impersonating
    await expect(page.getByTestId('impersonation-banner')).toHaveCount(0)

    const [end] = await Promise.all([
      tab.waitForResponse(r => /\/system\/auth\/impersonate\/end$/.test(r.url())),
      tab.waitForEvent('close'),
      tab.getByTestId('impersonation-end').click(),
    ])
    expect(end.status()).toBe(200)

    // the admin is still signed in
    await settled(page)
  })
})
