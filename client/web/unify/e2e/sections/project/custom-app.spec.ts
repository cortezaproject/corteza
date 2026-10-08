import { expect, test, type Browser, type Page } from '@playwright/test'

// Build › Custom web app (sections/project/components/customApps): a builder of
// a project, who is no administrator, creates a custom app in the draft,
// writes its page in the console, opens it, and disables and enables it; on the
// published version the app is read only.
//
// The project, the builder and the app are made and removed here, through the
// API as the e2e administrator; the builder signs in through the login form.

const BASE_URL = process.env.E2E_BASE_URL || 'http://localhost:5173'
const STORAGE_STATE = 'e2e/.auth/state.json'
const STAMP = Date.now()
const BUILDER = `e2e-ca-builder-${STAMP}@local.dev`
const PASSWORD = `Builder-${STAMP}!a1`
const NAME = `Team board ${STAMP}`
const MARK = `mark-${STAMP}`

const call = (page: Page, fn: string, args: Record<string, unknown> = {}) =>
  page.evaluate(
    ({ fn, args }) =>
      (document.querySelector('#app') as any).__vue_app__.config.globalProperties.$SystemAPI[fn](
        args,
      ),
    { fn, args },
  )

async function asAdmin<T>(browser: Browser, fn: (_page: Page) => Promise<T>): Promise<T> {
  const context = await browser.newContext({ baseURL: BASE_URL, storageState: STORAGE_STATE })
  try {
    const page = await context.newPage()
    await page.goto('/')
    await page.waitForFunction(() => (document.querySelector('#app') as any)?.__vue_app__)
    return await fn(page)
  } finally {
    await context.close()
  }
}

// The webapp marks elements with `data-test-id`, not Playwright's default.
const byTestId = (page: Page, id: string) => page.locator(`[data-test-id="${id}"]`)

async function signIn(page: Page) {
  await page.goto('/')
  await page.waitForURL(/\/auth\//)
  await page.fill('input[name="email"]', BUILDER)
  await page.fill('input[name="password"]', PASSWORD)
  await page.click('button[type="submit"]')
  await page.waitForURL(url => !url.pathname.includes('/auth/'))
  await page.waitForFunction(() => (document.querySelector('#app') as any)?.__vue_app__)
}

test.describe.serial('a custom app built in a project', () => {
  test.use({ storageState: { cookies: [], origins: [] } })

  let projectID = ''
  let userID = ''
  let applicationID = ''

  test.beforeAll(async ({ browser }) => {
    await asAdmin(browser, async page => {
      const project = await call(page, 'projectCreate', {
        handle: `e2e_ca_${STAMP}`,
        meta: { name: `e2e custom app ${STAMP}` },
      })
      projectID = project.projectID

      const groups = await call(page, 'userGroupList', { limit: 1 })
      const user = await call(page, 'userCreate', {
        email: BUILDER,
        name: `e2e builder ${STAMP}`,
        userGroupID: groups.set[0].userGroupID,
      })
      userID = user.userID
      await call(page, 'userSetPassword', { userID, password: PASSWORD })
      await call(page, 'projectAddMember', { projectID, userID, role: 'builder' })
    })
  })

  test.afterAll(async ({ browser }) => {
    await asAdmin(browser, async page => {
      // Best-effort: an e2e- leftover is noise, not a failure.
      if (applicationID) await call(page, 'applicationDelete', { applicationID }).catch(() => {})
      if (projectID) await call(page, 'projectDelete', { projectID }).catch(() => {})
      if (userID) await call(page, 'userDelete', { userID }).catch(() => {})
    }).catch(() => {})
  })

  test('a builder creates an app in the draft and writes its page', async ({ page }) => {
    await signIn(page)
    await page.goto(`/projects/${projectID}/build/customApp`)

    await byTestId(page, 'ca-new').first().click()
    await expect(byTestId(page, 'ca-record')).toBeVisible()
    await expect(page).toHaveURL(/[?&]record=\d+/)
    applicationID = new URL(page.url()).searchParams.get('record') || ''

    const editor = page.locator('#customSource .cm-content')
    await editor.waitFor({ timeout: 20000 })
    // An app just opened has nothing to save.
    await page.waitForLoadState('networkidle')
    await expect(byTestId(page, 'ca-save')).toBeDisabled()

    await byTestId(page, 'ca-name').fill(NAME)
    await editor.click()
    await page.keyboard.type(`<p id="mark">${MARK}</p>`)
    await byTestId(page, 'ca-save').click()

    await expect(byTestId(page, 'record-status')).toHaveAttribute('data-status', 'saved')
    const stored = await call(page, 'applicationSourceRead', { applicationID })
    expect(stored.source).toContain(MARK)
    const app = await call(page, 'applicationRead', { applicationID })
    expect(app.projectID).toBe(projectID)
    expect(app.unify.name).toBe(NAME)
    expect(app.unify.url).toBe(`app/${applicationID}`)

    await byTestId(page, 'record-back').click()
    await expect(byTestId(page, `ca-card-${applicationID}`)).toContainText(NAME)
  })

  test('the app opens at its own address for a member', async ({ page }) => {
    test.skip(!applicationID, 'the application was not created')
    await signIn(page)
    await page.goto(`/app/${applicationID}`)

    const inner = page
      .frameLocator('iframe[srcdoc]')
      .first()
      .frameLocator('iframe[sandbox^="allow-scripts"]')
      .first()
    await expect(inner.locator('#mark')).toHaveText(MARK)
  })

  test('a builder disables the app and enables it again', async ({ page }) => {
    test.skip(!applicationID, 'the application was not created')
    await signIn(page)
    await page.goto(`/projects/${projectID}/build/customApp`)
    const card = byTestId(page, `ca-card-${applicationID}`)
    await expect(card).toBeVisible()
    await expect(byTestId(page, 'ca-link')).toHaveCount(0)

    await card.locator('[data-test-id="ca-card-toggle"]').click()
    await expect(card.locator('[data-test-id="ca-card-status"]')).toHaveText('Disabled')
    expect((await call(page, 'applicationRead', { applicationID })).enabled).toBe(false)

    await card.locator('[data-test-id="ca-card-toggle"]').click()
    await expect(card.locator('[data-test-id="ca-card-status"]')).toHaveText('Enabled')
    expect((await call(page, 'applicationRead', { applicationID })).enabled).toBe(true)
  })

  test('on the published version the app is read only', async ({ page, browser }) => {
    test.skip(!applicationID, 'the application was not created')
    await signIn(page)
    // The builder asks for approval and an administrator grants it: nobody
    // decides on their own request.
    await call(page, 'projectRequestApproval', { projectID })
    await asAdmin(browser, async admin => {
      await call(admin, 'projectGrantApproval', { projectID })
      await call(admin, 'projectPublish', { projectID, confirm: true })
    })

    await page.goto(`/projects/${projectID}/build/customApp`)
    await expect(byTestId(page, `ca-card-${applicationID}`)).toBeVisible()
    await expect(byTestId(page, 'ca-new')).toHaveCount(0)
    await expect(byTestId(page, 'ca-card-toggle')).toHaveCount(0)

    await byTestId(page, `ca-card-${applicationID}`).click()
    await expect(byTestId(page, 'ca-record')).toBeVisible()
    await expect(byTestId(page, 'ca-save')).toHaveCount(0)
    await expect(byTestId(page, 'ca-name')).toBeDisabled()
    await expect(page.locator('#customSource .cm-content')).toHaveAttribute(
      'contenteditable',
      'false',
    )
  })
})
