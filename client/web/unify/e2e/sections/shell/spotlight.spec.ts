import type { Page } from '@playwright/test'
import { appReady, byTestId, contextAs, expect, test } from '../../fixtures'

// The spotlight: Ctrl+K anywhere, type a name, arrow to it, Enter opens it.
//
// Driven from the keyboard throughout, since that is the contract: the box
// keeps focus and the list answers to the arrows. The target is an admin
// screen because the places need no data to exist and no discovery service.

test.describe.configure({ timeout: 90_000 })

const openShell = async (page: Page, path: string) => {
  await page.goto(path)
  await expect(page.getByTestId('app-topbar')).toBeVisible({ timeout: 30_000 })
}

const activeRow = (page: Page) => page.locator('[data-testid="spotlight-row"][data-active="true"]')

test('typing a name, arrowing to it and pressing Enter opens it', async ({ page }) => {
  await openShell(page, '/admin/system/users')

  await page.keyboard.press('Control+k')
  const input = page.getByTestId('spotlight-input')
  await expect(input).toBeFocused()

  await input.fill('Admin › Rol')
  const target = page.getByTestId('spotlight-row').filter({ hasText: 'Admin › Roles' })
  await expect(target).toBeVisible()

  // The first row is the one Enter would open; the arrows move from there.
  await expect(activeRow(page)).toHaveCount(1)
  const rows = await page.getByTestId('spotlight-row').count()
  for (let i = 0; i < rows; i++) {
    if ((await target.getAttribute('data-active')) === 'true') break
    await page.keyboard.press('ArrowDown')
  }
  await expect(target).toHaveAttribute('data-active', 'true')

  await page.keyboard.press('Enter')
  await expect(page).toHaveURL(/\/admin\/system\/roles/)
  await expect(page.getByTestId('spotlight')).toBeHidden()
})

test('a screen is found by what it is for, which shows under its name', async ({ page }) => {
  await openShell(page, '/admin/system/users')
  await page.keyboard.press('Control+k')
  const input = page.getByTestId('spotlight-input')

  await input.fill('password')
  const security = page.getByTestId('spotlight-row').filter({ hasText: 'Admin › Security' })
  await expect(security).toBeVisible({ timeout: 15_000 })
  await expect(security.getByTestId('spotlight-sub')).toContainText('Password rules')
  await expect(security.getByTestId('spotlight-sub').locator('b')).toHaveText('Password')
  const account = page
    .getByTestId('spotlight-row')
    .filter({ hasText: 'Your account › Change password' })
  await expect(account).toBeVisible()
  await expect(account.getByTestId('spotlight-sub')).toHaveCount(0)

  await input.fill('invite')
  await expect(page.getByTestId('spotlight-row').first()).toContainText('Admin › Users', {
    timeout: 15_000,
  })
  await expect(
    page.getByTestId('spotlight-row').first().getByTestId('spotlight-sub'),
  ).toContainText('Invite, suspend and edit')
})

test.describe('a row found by its handle', () => {
  const STAMP = `${Date.now()}_${process.env.TEST_PARALLEL_INDEX || 0}`
  const HANDLE = `zz_spot_handle_${STAMP}`
  let roleID = ''

  test.beforeAll(async ({ api }) => {
    const role = await api.system('roleCreate', {
      name: `Spotlight probe ${STAMP}`,
      handle: HANDLE,
    })
    roleID = role.roleID
  })

  test.afterAll(async ({ api }) => {
    if (roleID) await api.system('roleDelete', { roleID }).catch(() => {})
  })

  test('shows the handle as its second line, the typed part strong', async ({ page }) => {
    await openShell(page, '/admin/system/users')
    await page.keyboard.press('Control+k')
    await page.getByTestId('spotlight-input').fill('zz_spot_handle')

    const row = page.getByTestId('spotlight-row').filter({ hasText: `Spotlight probe ${STAMP}` })
    await expect(row).toBeVisible({ timeout: 15_000 })
    await expect(row.getByTestId('spotlight-sub')).toHaveText(HANDLE)
    await expect(row.getByTestId('spotlight-sub').locator('b')).toHaveText('zz_spot_handle')

    await page.getByTestId('spotlight-input').fill('Spotlight probe')
    await expect(row.getByTestId('spotlight-sub')).toHaveCount(0, { timeout: 15_000 })
  })
})

test('a row shows the project it belongs to beside its kind', async ({ page }) => {
  await page.route('**/system/search/**', route =>
    route.fulfill({
      json: {
        response: {
          set: [
            {
              kind: 'agent',
              name: 'Intake triage',
              link: '/agentic/1/edit',
              project: 'Clinic Intake Desk',
            },
            { kind: 'agent', name: 'Global helper', link: '/agentic/2/edit' },
          ],
        },
      },
    }),
  )
  await openShell(page, '/admin/system/users')
  await page.keyboard.press('Control+k')
  await page.getByTestId('spotlight-input').fill('zz_project_label')

  const labelled = page.getByTestId('spotlight-row').filter({ hasText: 'Intake triage' })
  await expect(labelled.getByTestId('spotlight-project')).toHaveText('Clinic Intake Desk', {
    timeout: 15_000,
  })
  const global = page.getByTestId('spotlight-row').filter({ hasText: 'Global helper' })
  await expect(global.getByTestId('spotlight-project')).toHaveCount(0)
})

test.describe('on a touch screen', () => {
  test.use({ hasTouch: true, isMobile: true, viewport: { width: 390, height: 844 } })

  test('the dialog shows no key hints', async ({ page }) => {
    await openShell(page, '/admin/system/users')
    await page.keyboard.press('Control+k')
    await expect(page.getByTestId('spotlight-input')).toBeVisible()
    await expect(page.getByTestId('spotlight-keys')).toBeHidden()
  })
})

test('with a mouse the dialog shows its key hints', async ({ page }) => {
  await openShell(page, '/admin/system/users')
  await page.keyboard.press('Control+k')
  await expect(page.getByTestId('spotlight-keys')).toBeVisible()
})

test('an account page opens on the auth server in a new tab', async ({ page }) => {
  await openShell(page, '/admin/system/users')
  await page.keyboard.press('Control+k')
  await page.getByTestId('spotlight-input').fill('change password')
  const row = page
    .getByTestId('spotlight-row')
    .filter({ hasText: 'Your account › Change password' })
  await expect(row).toBeVisible({ timeout: 15_000 })

  // What is asked of window.open, without leaving for the auth server
  await page.evaluate(() => {
    const w = window as unknown as { opened: unknown[][] }
    w.opened = []
    window.open = (...args: unknown[]) => {
      w.opened.push(args)
      return null
    }
  })
  await row.click()
  const opened = await page.evaluate(() => (window as unknown as { opened: unknown[][] }).opened)
  expect(opened).toHaveLength(1)
  expect(String(opened[0][0])).toMatch(/\/change-password$/)
  expect(opened[0][1]).toBe('_blank')
  await expect(page.getByTestId('spotlight')).toBeHidden()
  await expect(page).toHaveURL(/\/admin\/system\/users/)
})

test('the arrows move the row Enter opens, and Tab narrows to a kind', async ({ page }) => {
  await openShell(page, '/admin/system/users')

  await page.keyboard.press('Control+k')
  const input = page.getByTestId('spotlight-input')
  await input.fill('admin')
  await expect(page.getByTestId('spotlight-row').nth(1)).toBeVisible()

  const first = await activeRow(page).textContent()
  await page.keyboard.press('ArrowDown')
  await expect(activeRow(page)).not.toHaveText(first || '')
  await page.keyboard.press('ArrowUp')
  await expect(activeRow(page)).toHaveText(first || '')

  await expect(page.getByTestId('spotlight-kind-all')).toHaveAttribute('aria-pressed', 'true')
  await page.keyboard.press('Tab')
  await expect(page.getByTestId('spotlight-kind-places')).toHaveAttribute('aria-pressed', 'true')
  await expect(input).toBeFocused()
})

// Settings with search and record search on, and a stand-in discovery
// service that answers the first `answered` record queries and refuses the rest
const withDiscovery = async (page: Page, answered: number) => {
  await page.route(/\/api\/system\/settings\/current(\?.*)?$/, async route => {
    const res = await route.fetch()
    const body = await res.json()
    const settings = body.response || {}
    settings.discovery = { ...(settings.discovery || {}), enabled: true }
    settings.ui = {
      ...(settings.ui || {}),
      topbar: { ...(settings.ui?.topbar || {}), showSearch: true },
    }
    await route.fulfill({ response: res, json: body })
  })
  let seen = 0
  await page.route(/resourceTypes=compose(%3A|:)record/, route =>
    seen++ < answered
      ? route.fulfill({ json: { response: { hits: [] } } })
      : route.abort('connectionrefused'),
  )
}

test('record search is not offered when the discovery service does not answer', async ({
  page,
}) => {
  await withDiscovery(page, 0)
  await openShell(page, '/admin/system/users')
  await page.keyboard.press('Control+k')
  await page.getByTestId('spotlight-input').fill('users')

  await expect(page.getByTestId('spotlight-kind-places')).toBeVisible({ timeout: 15_000 })
  await expect(page.getByTestId('spotlight-kind-records')).toHaveCount(0)
  await expect(page.getByText('Search inside records')).toHaveCount(0)
})

test('a record search that fails says so instead of finding nothing', async ({ page }) => {
  await withDiscovery(page, 1)
  await openShell(page, '/admin/system/users')
  await page.keyboard.press('Control+k')
  await page.getByTestId('spotlight-input').fill('weekly')

  await expect(page.getByTestId('spotlight-kind-records')).toBeVisible({ timeout: 15_000 })
  await page.getByTestId('spotlight-kind-records').click()
  await expect(
    page.getByTestId('spotlight-empty').getByText('Record search is unavailable right now'),
  ).toBeVisible()
  await expect(page.getByText('No record holds')).toHaveCount(0)
})

// Recently opened is kept in the browser for one user: what somebody else
// left there is not shown, and signing out takes this user's list with it.
test("recently opened is the signed-in user's own and goes at sign-out", async ({ browser }) => {
  const context = await contextAs(browser, process.env.E2E_USER!, process.env.E2E_PASS!)
  const page = await context.newPage()
  const stored = () =>
    page.evaluate(() => Object.keys(localStorage).filter(k => k.startsWith('spotlight-recent')))

  try {
    await page.goto('/admin/system/users')
    await appReady(page)
    const left = JSON.stringify([
      { kind: 'user', name: 'Left by someone else', link: '/admin/system/users/1' },
    ])
    await page.evaluate(list => {
      localStorage.setItem('spotlight-recent', list)
      localStorage.setItem('spotlight-recent:1', list)
    }, left)

    await page.keyboard.press('Control+k')
    const input = page.getByTestId('spotlight-input')
    await expect(input).toBeFocused()
    await expect(page.getByTestId('spotlight-row')).toHaveCount(0)
    expect(await stored()).toEqual(['spotlight-recent:1'])

    await input.fill('Admin › Rol')
    await expect(
      page.getByTestId('spotlight-row').filter({ hasText: 'Admin › Roles' }),
    ).toBeVisible()
    await page.keyboard.press('Enter')
    await expect(page).toHaveURL(/\/admin\/system\/roles/)

    await page.keyboard.press('Control+k')
    await expect(page.getByTestId('spotlight-row')).toHaveCount(1)
    await expect(page.getByTestId('spotlight-row')).toContainText('Admin › Roles')
    await expect(page.getByTestId('spotlight-row')).not.toContainText('Left by someone else')
    expect(await stored()).toHaveLength(2)
    await page.keyboard.press('Escape')

    await byTestId(page, 'dropdown-profile').click()
    await page.getByRole('menuitem', { name: 'Logout' }).click()
    await page.waitForURL(/\/auth\/logout/)

    // Storage is the webapp's, so read it from a page of the webapp's origin.
    await page.goto('/favicon.ico')
    expect(await stored()).toEqual(['spotlight-recent:1'])
  } finally {
    await context.close()
  }
})

// A search the server could not answer says so, and is not "nothing found".
test('a failed search says it is unavailable and Enter tries again', async ({ page }) => {
  await openShell(page, '/admin/system/users')
  await page.route('**/system/search/**', route => route.fulfill({ status: 500, body: 'down' }))

  await page.keyboard.press('Control+k')
  const input = page.getByTestId('spotlight-input')
  await input.fill('qzxv nothing by this name')
  const empty = page.getByTestId('spotlight-empty')
  await expect(empty).toContainText('Search is unavailable right now')
  await expect(empty).toContainText('Press Enter to try again.')
  await expect(empty).not.toContainText('Nothing you can open')

  await page.unroute('**/system/search/**')
  await page.keyboard.press('Enter')
  await expect(empty).toContainText('Nothing you can open is named')
})

test('kinds the server could not search are named under the results', async ({ page }) => {
  await openShell(page, '/admin/system/users')
  await page.route('**/system/search/**', route =>
    route.fulfill({
      status: 200,
      contentType: 'application/json',
      body: JSON.stringify({ response: { set: [], failed: ['module', 'page'] } }),
    }),
  )

  await page.keyboard.press('Control+k')
  await page.getByTestId('spotlight-input').fill('Admin › Rol')
  await expect(page.getByTestId('spotlight-row').first()).toBeVisible()
  await expect(page.getByTestId('spotlight-notice')).toContainText('Module, Page')
})

test('a filter picked with the pointer leaves the keyboard in the box', async ({ page }) => {
  await openShell(page, '/admin/system/users')

  await page.keyboard.press('Control+k')
  const input = page.getByTestId('spotlight-input')
  await input.fill('Admin › Rol')
  await expect(page.getByTestId('spotlight-row').first()).toBeVisible()

  await page.getByTestId('spotlight-kind-places').click()
  await expect(page.getByTestId('spotlight-kind-places')).toHaveAttribute('aria-pressed', 'true')
  await expect(input).toBeFocused()

  await page.keyboard.type('es')
  await expect(input).toHaveValue('Admin › Roles')
  await page.keyboard.press('Enter')
  await expect(page).toHaveURL(/\/admin\/system\/roles/)
})

test('focus taken by the page behind comes back to the box', async ({ page }) => {
  await openShell(page, '/admin/system/users')

  await page.keyboard.press('Control+k')
  const input = page.getByTestId('spotlight-input')
  await expect(input).toBeFocused()

  await page.evaluate(() =>
    (document.querySelector('[data-test-id="dropdown-profile"]') as HTMLElement).focus(),
  )
  await expect(input).toBeFocused()
  await page.keyboard.type('Admin › Rol')
  await expect(input).toHaveValue('Admin › Rol')
})

// One search per pause in the typing, and a filter chosen for a query that
// has already answered asks for that filter's kinds alone.
test('typing sends one search per pause and a filter click one more', async ({ page }) => {
  await openShell(page, '/admin/system/users')

  const asked: string[] = []
  page.on('request', r => {
    if (r.url().includes('/system/search/')) asked.push(new URL(r.url()).search)
  })

  await page.keyboard.press('Control+k')
  const input = page.getByTestId('spotlight-input')
  await expect(input).toBeFocused()
  await expect(input).toHaveAttribute('maxlength', '100')

  await page.keyboard.type('administrator', { delay: 60 })
  await expect(page.getByTestId('spotlight-kind-all')).toBeVisible()
  await page.waitForTimeout(600)
  expect(asked).toHaveLength(1)
  expect(asked[0]).toContain('query=administrator')

  await page.getByTestId('spotlight-kind-people').click()
  await expect(page.getByTestId('spotlight-kind-people')).toHaveAttribute('aria-pressed', 'true')
  await page.waitForTimeout(600)
  expect(asked).toHaveLength(2)
  expect(asked[1]).toContain('kinds')
})

test('a switched-off item says so, and a full kind counts with a plus', async ({ page }) => {
  await openShell(page, '/admin/system/users')
  const hit = (kind: string, n: number, more = {}) => ({
    kind,
    name: `Dunnock ${kind} ${n}`,
    link: `/x/${kind}/${n}`,
    ...more,
  })
  await page.route('**/system/search/**', route =>
    route.fulfill({
      status: 200,
      contentType: 'application/json',
      body: JSON.stringify({
        response: {
          set: [
            ...[1, 2, 3, 4, 5].map(n => hit('policy', n)),
            hit('workflow', 1),
            hit('workflow', 2, { disabled: true }),
            hit('page', 1, { name: 'Plain page', sub: 'Where the dunnock counts are entered' }),
          ],
        },
      }),
    }),
  )

  await page.keyboard.press('Control+k')
  await page.getByTestId('spotlight-input').fill('dunnock')
  await expect(page.getByTestId('spotlight-row')).toHaveCount(8)

  const count = (id: string) =>
    page.getByTestId(`spotlight-kind-${id}`).getByTestId('spotlight-count')
  await expect(count('projects')).toHaveText('5+')
  await expect(count('automation')).toHaveText('2')
  await expect(count('all')).toHaveText('8+')

  const described = page.getByTestId('spotlight-row').filter({ hasText: 'Plain page' })
  await expect(described.getByTestId('spotlight-sub')).toHaveText(
    'Where the dunnock counts are entered',
  )
  await expect(described.getByTestId('spotlight-sub').locator('b')).toHaveText('dunnock')

  await expect(page.getByTestId('spotlight-disabled')).toHaveCount(1)
  await expect(page.getByTestId('spotlight-disabled')).toHaveAttribute('data-tone', 'amber')
  await expect(
    page.getByTestId('spotlight-row').filter({ hasText: 'Dunnock workflow 2' }),
  ).toContainText('Disabled')
})

test('the spotlight is named, announces what it found and says where else to look', async ({
  page,
}) => {
  await openShell(page, '/admin/system/users')
  await page.route('**/system/search/**', route =>
    route.fulfill({
      status: 200,
      contentType: 'application/json',
      body: JSON.stringify({
        response: { set: [{ kind: 'policy', name: 'Dunnock policy', link: '/x/policy/1' }] },
      }),
    }),
  )

  await page.keyboard.press('Control+Shift+K')
  await expect(page.getByRole('dialog', { name: 'Search' })).toBeVisible()
  const input = page.getByRole('combobox', { name: 'Search' })
  await expect(input).toBeFocused()
  await expect(input).toHaveAttribute('aria-expanded', 'false')

  await input.fill('dunnock')
  await expect(page.getByTestId('spotlight-row')).toHaveCount(1)
  await expect(input).toHaveAttribute('aria-expanded', 'true')
  await expect(page.getByTestId('spotlight-status')).toHaveText('Results found: 1')
  await expect(page.getByRole('group', { name: 'Kinds of result' })).toBeVisible()
  await expect(page.getByTestId('spotlight-kind-all')).toHaveAttribute('aria-pressed', 'true')
  await expect(page.getByTestId('spotlight-kind-all')).toHaveClass(
    /bg-primary text-primary-contrast/,
  )
  await expect(page.getByRole('listbox').locator('> *:not([role="group"])')).toHaveCount(0)

  await page.getByTestId('spotlight-kind-people').click()
  await expect(page.getByTestId('spotlight-empty')).toContainText(
    'Nothing under People is named "dunnock"',
  )
  await expect(page.getByTestId('spotlight-empty')).toContainText('Found under All: 1')
  await expect(page.getByTestId('spotlight-status')).toContainText('Nothing under People')

  await page.keyboard.press('Control+k')
  await expect(page.getByTestId('spotlight')).toBeHidden()
})

test('the Page keys move a page of rows at a time', async ({ page }) => {
  await openShell(page, '/admin/system/users')
  await page.route('**/system/search/**', route =>
    route.fulfill({
      status: 200,
      contentType: 'application/json',
      body: JSON.stringify({
        response: {
          set: [1, 2, 3, 4, 5, 6, 7, 8].map(n => ({
            kind: n > 4 ? 'workflow' : 'policy',
            name: `Dunnock ${n}`,
            link: `/x/${n}`,
          })),
        },
      }),
    }),
  )

  await page.keyboard.press('Control+k')
  await page.getByTestId('spotlight-input').fill('dunnock')
  await expect(page.getByTestId('spotlight-row')).toHaveCount(8)
  await page.keyboard.press('PageDown')
  await expect(activeRow(page)).toContainText('Dunnock 6')
  await page.keyboard.press('PageDown')
  await expect(activeRow(page)).toContainText('Dunnock 8')
  await page.keyboard.press('PageUp')
  await expect(activeRow(page)).toContainText('Dunnock 3')
  await page.keyboard.press('Control+End')
  await expect(activeRow(page)).toContainText('Dunnock 8')
  await page.keyboard.press('Control+Home')
  await expect(activeRow(page)).toContainText('Dunnock 1')

  // above any dialog the page behind may open after it
  const layer = await page
    .locator('.p-dialog-mask', { has: page.getByTestId('spotlight') })
    .evaluate(el => Number(getComputedStyle(el).zIndex))
  expect(layer).toBe(1150)
  await expect(page.getByTestId('spotlight-input')).toBeFocused()
})
