import { expect, test, type Browser, type Page } from '@playwright/test'

// Contract under test: a project's connectors (dev/gotchas/project.md,
// Connections). The project owner permits an installed connector in Setup ›
// Connections; a builder, who is no administrator, sets up the project's own
// connection of it in Build › Connections; the TAQ builder offers that
// project's automations its own connections and not another project's.
//
// Two draft projects, a builder user and the connections are made through the
// API and deleted again in `afterAll`. The spec skips when the stack has no
// installed GitHub connector.

const BASE_URL = process.env.E2E_BASE_URL || 'http://localhost:5173'
const STORAGE_STATE = 'e2e/.auth/state.json'
const STAMP = Date.now()
const PASSWORD = 'E2e-Strong-Passw0rd!'
const BUILDER_EMAIL = `e2e-conn-builder-${STAMP}@local.dev`
const MINE = `e2e-mine-${STAMP}`
const THEIRS = `e2e-theirs-${STAMP}`

async function settled(page: Page) {
  await page.goto('/projects')
  await expect(page.locator('header')).toBeVisible({ timeout: 30000 })
  await page.waitForFunction(() => !!(document.querySelector('#app') as any)?.__vue_app__)
}

async function api(page: Page, client: string, fn: string, args: Record<string, unknown>) {
  return page.evaluate(
    ({ client, fn, args }) =>
      (document.querySelector('#app') as any).__vue_app__.config.globalProperties[client][fn](args),
    { client, fn, args },
  )
}

async function asAdmin<T>(browser: Browser, body: (page: Page) => Promise<T>): Promise<T> {
  const context = await browser.newContext({ baseURL: BASE_URL, storageState: STORAGE_STATE })
  try {
    const page = await context.newPage()
    await settled(page)
    return await body(page)
  } finally {
    await context.close()
  }
}

async function signInAsBuilder(browser: Browser): Promise<Page> {
  // The project's `use.storageState` reaches every new context; this one starts signed out.
  const context = await browser.newContext({
    baseURL: BASE_URL,
    storageState: { cookies: [], origins: [] },
  })
  const page = await context.newPage()
  await page.goto('/')
  await page.waitForURL(/\/auth\//)
  await page.fill('input[name="email"]', BUILDER_EMAIL)
  await page.fill('input[name="password"]', PASSWORD)
  await page.click('button[type="submit"]')
  await page.waitForURL(url => !url.pathname.includes('/auth/'))
  return page
}

test.describe.serial('a project connects to the connectors it permits', () => {
  let github = ''
  let projectID = ''
  let otherID = ''
  let builderID = ''

  test.beforeAll(async ({ browser }) => {
    await asAdmin(browser, async page => {
      const { set = [] } = await api(page, '$SystemAPI', 'connectionList', { status: ['active'] })
      github = (set.find((c: any) => c.handle === 'github') || {}).connectionID || ''
      if (!github) return

      const p = await api(page, '$SystemAPI', 'projectCreate', {
        handle: `e2e_conn_${STAMP}`,
        meta: { short: `e2e-conn-${STAMP}` },
      })
      projectID = p.projectID
      const q = await api(page, '$SystemAPI', 'projectCreate', {
        handle: `e2e_conn_other_${STAMP}`,
        meta: { short: `e2e-conn-other-${STAMP}` },
      })
      otherID = q.projectID

      const u = await api(page, '$SystemAPI', 'userCreate', {
        email: BUILDER_EMAIL,
        name: `e2e-conn-builder-${STAMP}`,
        userGroupID: '0',
      })
      builderID = u.userID
      await api(page, '$SystemAPI', 'userSetPassword', { userID: builderID, password: PASSWORD })
      await api(page, '$SystemAPI', 'projectAddMember', {
        projectID,
        userID: builderID,
        role: 'builder',
      })

      // Another project's enabled connection of the same connector.
      await api(page, '$SystemAPI', 'projectSetConnections', {
        projectID: otherID,
        connectionIDs: [github],
      })
      const theirs = await api(page, '$SystemAPI', 'connectionConfigure', {
        connectionID: github,
        projectID: otherID,
        name: THEIRS,
        config: { params: [] },
      })
      await api(page, '$SystemAPI', 'configuredConnectionEnable', {
        connectionID: theirs.configurationID,
      })
    })
  })

  test.afterAll(async ({ browser }) => {
    await asAdmin(browser, async page => {
      for (const id of [projectID, otherID]) {
        if (!id) continue
        const { set = [] } = await api(page, '$SystemAPI', 'configuredConnectionList', {
          projectID: id,
        }).catch(() => ({ set: [] }))
        for (const cc of set) {
          await api(page, '$SystemAPI', 'configuredConnectionDelete', {
            connectionID: cc.configurationID,
          }).catch(() => {})
        }
        await api(page, '$SystemAPI', 'projectDelete', { projectID: id }).catch(() => {})
      }
      if (builderID) {
        await api(page, '$SystemAPI', 'userDelete', { userID: builderID }).catch(() => {})
      }
    }).catch(() => {
      // Teardown is best-effort: e2e- leftovers are noise, not a failure.
    })
  })

  test('the project owner permits GitHub in Setup › Connections', async ({ page }) => {
    test.skip(!github, 'no installed GitHub connector on this stack')

    await page.goto(`/projects/${projectID}/setup/connections`)
    const row = page.locator(`[data-test-id="cp-row-${github}"]`)
    await expect(row).toBeVisible({ timeout: 30000 })

    await row.locator('input').check()
    await expect(row).toContainText('Permitted')
    await expect(page.locator('[data-test-id="cp-count"]')).toContainText('1 of')
  })

  test('a builder may not change the permits', async ({ browser }) => {
    test.skip(!github, 'no installed GitHub connector on this stack')

    const page = await signInAsBuilder(browser)
    try {
      await page.goto(`/projects/${projectID}/setup/connections`)
      await expect(page.locator(`[data-test-id="cp-row-${github}"]`)).toBeVisible({
        timeout: 30000,
      })
      await expect(page.locator('[data-test-id="cp-read-only"]')).toBeVisible()
      await expect(page.locator(`[data-test-id="cp-row-${github}"] input`)).toBeDisabled()
    } finally {
      await page.context().close()
    }
  })

  test("a builder sets up the project's own GitHub connection in Build", async ({ browser }) => {
    test.skip(!github, 'no installed GitHub connector on this stack')

    const page = await signInAsBuilder(browser)
    try {
      await page.goto(`/projects/${projectID}/build/connections`)
      const open = page.locator(`[data-test-id="cc-card-open-${github}"]`)
      await expect(open).toBeVisible({ timeout: 30000 })
      await expect(page.locator('[data-test-id^="cc-card-open-"]')).toHaveCount(1)

      await open.click()
      const dialog = page.locator('[data-test-id="cc-dialog"]')
      await dialog.locator('[data-test-id="cc-create"]').click()

      // The editor is a dialog of its own, above the connections one.
      const editor = page.getByRole('dialog', { name: 'Connection' })
      await editor.locator('#ccName').fill(MINE)
      await editor
        .locator('#param-apikey input, input#param-apikey')
        .first()
        .fill('e2e-not-a-real-key')
      await editor.getByRole('button', { name: 'Save' }).click()

      // Saved, it is listed. The editor's Enable checks the credentials first,
      // which a made-up key fails, so the builder enables it through their own
      // API session instead.
      await expect(dialog.getByRole('row').filter({ hasText: MINE })).toBeVisible({
        timeout: 30000,
      })
      const { set = [] } = await api(page, '$SystemAPI', 'configuredConnectionList', { projectID })
      const mine = set.find((cc: any) => cc.name === MINE)
      expect(mine, 'the connection is saved with the project').toBeTruthy()
      await api(page, '$SystemAPI', 'configuredConnectionEnable', {
        connectionID: mine.configurationID,
      })

      // Closing the dialog leaves the section as it was: its header, and no
      // list state written into the URL.
      await expect(async () => {
        await page.keyboard.press('Escape')
        await expect(dialog).toBeHidden({ timeout: 1000 })
      }).toPass({ timeout: 15000 })
      await expect(dialog).toBeHidden()
      await expect(page.locator('[data-test-id="pane-header"] h2')).toHaveText('Connections')
      expect(new URL(page.url()).search).toBe('')
    } finally {
      await page.context().close()
    }
  })

  test('a TAQ of the project is offered only its own connection', async ({ page }) => {
    test.skip(!github, 'no installed GitHub connector on this stack')

    await page.goto(`/taq/builder?projectID=${projectID}`)
    await page.getByRole('button', { name: 'Add Trigger' }).click()
    const firstTrigger = page.getByRole('dialog').locator('.node-item').first()
    await expect(firstTrigger).toBeVisible({ timeout: 30000 })
    await firstTrigger.click()

    await page.locator('.edge-button button').first().click()
    const picker = page.getByRole('dialog')
    await expect(picker.locator('.node-item').first()).toBeVisible({ timeout: 30000 })
    await picker
      .getByRole('button', { name: /GitHub/i })
      .first()
      .click()
    await picker.locator('.node-item').first().click()

    const configuration = page.getByText('Select Configuration', { exact: true })
    await expect(configuration).toBeVisible({ timeout: 30000 })
    await configuration.click()
    const options = page.getByRole('option')
    await expect(options.filter({ hasText: MINE })).toHaveCount(1)
    await expect(options.filter({ hasText: THEIRS })).toHaveCount(0)
  })
})
