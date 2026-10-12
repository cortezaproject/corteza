import { expect, test, type Page } from '@playwright/test'

// Contract under test: sections/admin/views/system/Application/Editor.intent.md
// (custom kind, locked url, the Custom app panel) and sections/app/app.intent.md
// (a switched-off custom app previews for whoever may change its page).
//
// The application is made through the editor itself; its page is stored through
// the API, since the editor only shows one. Removed again in `afterAll`.

const BASE_URL = process.env.E2E_BASE_URL || 'http://localhost:5173'
const STORAGE_STATE = 'e2e/.auth/state.json'
const NAME = `e2e-custom-app-${Date.now()}`
const PAGE = '<title>Editor probe</title><p id="hello">hello from the stored page</p>'

async function api(page: Page, fn: string, args: Record<string, unknown>, client = '$SystemAPI') {
  await page.waitForFunction(() => (document.querySelector('#app') as any)?.__vue_app__)
  return page.evaluate(
    ({ fn, args, client }) =>
      (document.querySelector('#app') as any).__vue_app__.config.globalProperties[client][fn](args),
    { fn, args, client },
  )
}

// The namespace and module the declaration picks: the spec's own, so the pick
// does not depend on what the stack happens to list first.
const NS_NAME = `e2e custom app data ${Date.now()}`
const NS_SLUG = `e2e-custom-app-${Date.now()}`
const MODULE_NAME = `${NS_NAME} items`

// The shell renders the route under its loading overlay and only then decides
// whether the application is switched off, so a view seen before the page has
// settled is one the disabled screen may still replace.
// The page is saved with the application, by the editor's own Save.
const saveButton = (page: Page) => page.getByRole('button', { name: 'Save', exact: true })

async function shellSettled(page: Page) {
  await page.waitForLoadState('networkidle')
  await expect(page.getByText('Application Disabled')).toHaveCount(0)
}

test.describe.serial('custom application in the editor', () => {
  let applicationID = ''
  let namespaceID = ''

  test.beforeAll(async ({ browser }) => {
    const context = await browser.newContext({ baseURL: BASE_URL, storageState: STORAGE_STATE })
    try {
      const page = await context.newPage()
      await page.goto('/')
      const ns = await api(
        page,
        'namespaceCreate',
        { name: NS_NAME, slug: NS_SLUG, enabled: true, meta: {} },
        '$ComposeAPI',
      )
      namespaceID = ns.namespaceID
      await api(
        page,
        'moduleCreate',
        {
          namespaceID,
          name: MODULE_NAME,
          handle: 'e2e_items',
          meta: {},
          fields: [{ name: 'name', kind: 'String', label: 'Name' }],
        },
        '$ComposeAPI',
      )
    } finally {
      await context.close()
    }
  })

  test.afterAll(async ({ browser }) => {
    if (!applicationID && !namespaceID) return
    const context = await browser.newContext({ baseURL: BASE_URL, storageState: STORAGE_STATE })
    try {
      const page = await context.newPage()
      await page.goto('/')
      if (applicationID) await api(page, 'applicationDelete', { applicationID })
      if (namespaceID) await api(page, 'namespaceDelete', { namespaceID }, '$ComposeAPI')
    } catch {
      // Teardown is best-effort: an e2e- application left behind is noise, not a failure.
    } finally {
      await context.close()
    }
  })

  test('creating a custom app gives it its own address and an empty page to write', async ({
    page,
  }) => {
    await page.goto('/admin/system/applications/new')
    await page.locator('input#name').fill(NAME)
    await page.locator('#unifyKind').getByText('Custom app').click()
    await expect(page.locator('#unifyUrl')).toBeDisabled()
    await page.getByRole('button', { name: 'Save', exact: true }).click()

    await page.waitForURL(/\/admin\/system\/applications\/\d+$/, { timeout: 20000 })
    applicationID = page.url().split('/').pop()!

    await expect(page.locator('#unifyUrl')).toHaveValue(`app/${applicationID}`)
    // With nothing stored yet, whoever may change the page is offered the
    // editor rather than told there is nothing to see.
    await expect(page.locator('#customSource .cm-content')).toBeVisible()

    // What the launcher opens is the stored url, not what the editor displays.
    const stored = await api(page, 'applicationRead', { applicationID })
    expect(stored.unify.url).toBe(`app/${applicationID}`)
  })

  test('the editor shows the stored page and keeps the kind when saved', async ({ page }) => {
    test.skip(!applicationID, 'the application was not created')
    await page.goto('/')
    // No namespace: this spec is about the editor, and a declaration naming
    // something that is not here is refused while the page is stored.
    await api(page, 'applicationSourceSet', { applicationID, source: PAGE })

    await page.goto(`/admin/system/applications/${applicationID}`)
    await expect(page.locator('#customSource .cm-content')).toContainText(
      'hello from the stored page',
      { timeout: 20000 },
    )

    await page.locator('#description').fill('saved by e2e')
    await page.getByRole('button', { name: 'Save', exact: true }).click()
    await expect(page.locator('#customSource .cm-content')).toContainText(
      'hello from the stored page',
    )

    const saved = await api(page, 'applicationRead', { applicationID })
    expect(saved.unify.kind).toBe('custom')
    expect(saved.unify.url).toBe(`app/${applicationID}`)
  })

  // Whoever may change the page does it here; what the sandbox could not run
  // is refused in the editor exactly as it is over the API.
  test('the page is edited and saved from the editor', async ({ page }) => {
    test.skip(!applicationID, 'the application was not created')
    await page.goto(`/admin/system/applications/${applicationID}`)

    const editor = page.locator('#customSource .cm-content')
    await editor.waitFor({ timeout: 20000 })

    // A mark of its own, so a page left behind by an earlier run cannot pass
    // this test for it.
    const mark = `added-${Date.now()}`
    await editor.click()
    await page.keyboard.press('Control+End')
    await page.keyboard.type(`<p id="added">${mark}</p>`)
    await saveButton(page).click()

    await expect
      .poll(async () => (await api(page, 'applicationSourceRead', { applicationID })).source)
      .toContain(mark)

    // the page's own meta keeps up with what was saved
    const after = await api(page, 'applicationSourceRead', { applicationID })
    expect(after.sourceMeta.size).toBe(after.source.length)
  })

  test('an application made a custom app gets its page in the same save', async ({ page }) => {
    await page.goto('/')
    const made = await api(page, 'applicationCreate', {
      name: `${NAME}-switched`,
      enabled: false,
      unify: { name: `${NAME}-switched`, listed: false },
    })
    try {
      await page.goto(`/admin/system/applications/${made.applicationID}`)
      await page.locator('#unifyKind').getByText('Custom app').click()

      const editor = page.locator('#customSource .cm-content')
      await editor.waitFor({ timeout: 20000 })
      const mark = `switched-${Date.now()}`
      await editor.click()
      await page.keyboard.type(`<p>${mark}</p>`)
      await saveButton(page).click()

      await expect
        .poll(async () => {
          const read = await api(page, 'applicationSourceRead', {
            applicationID: made.applicationID,
          }).catch(() => ({ source: '' }))
          return read.source
        })
        .toContain(mark)
      await expect(page.getByText(/errors\./)).toHaveCount(0)
    } finally {
      await api(page, 'applicationDelete', { applicationID: made.applicationID })
    }
  })

  test('the editor previews the page as written, before it is saved', async ({ page }) => {
    test.skip(!applicationID, 'the application was not created')
    await page.goto(`/admin/system/applications/${applicationID}`)

    const editor = page.locator('#customSource .cm-content')
    await editor.waitFor({ timeout: 20000 })
    const mark = `preview-${Date.now()}`
    await editor.click()
    await page.keyboard.press('Control+End')
    await page.keyboard.type(`<p id="draft">${mark}</p>`)
    await page.locator('[data-test-id="custom-app-preview"]').click()

    await expect(
      page
        .locator('[data-test-id="custom-app-preview-dialog"]')
        .frameLocator('iframe[srcdoc]')
        .first()
        .frameLocator('iframe[sandbox^="allow-scripts"]')
        .first()
        .locator('#draft'),
    ).toHaveText(mark, { timeout: 20000 })

    const stored = await api(page, 'applicationSourceRead', { applicationID })
    expect(stored.source).not.toContain(mark)
  })

  test('the editor refuses a page the sandbox could not run', async ({ page }) => {
    test.skip(!applicationID, 'the application was not created')
    await page.goto(`/admin/system/applications/${applicationID}`)

    const editor = page.locator('#customSource .cm-content')
    await editor.waitFor({ timeout: 20000 })
    await editor.click()
    await page.keyboard.press('Control+End')
    await page.keyboard.type('<a href="https://example.com/">leave</a>')
    await saveButton(page).click()

    await expect(page.getByText(/could not be saved|leaves the page/)).toBeVisible()
    const after = await api(page, 'applicationSourceRead', { applicationID })
    expect(after.source).not.toContain('example.com')
  })

  // The page size limit is the application's own, set beside its address; empty
  // is the server default.
  test('the page size limit is set in the editor', async ({ page }) => {
    test.skip(!applicationID, 'the application was not created')
    await page.goto(`/admin/system/applications/${applicationID}`)
    await page.locator('#customSource .cm-content').waitFor({ timeout: 20000 })

    const limit = page.locator('#unifySourceMaxSize')
    await expect(limit).toHaveValue('')
    await limit.fill('1')
    await limit.blur()
    await saveButton(page).click()

    await expect
      .poll(async () => (await api(page, 'applicationRead', { applicationID })).unify.sourceMaxSize)
      .toBe(1)

    // A page above it is refused.
    await expect(
      api(page, 'applicationSourceSet', { applicationID, source: `<p>${'x'.repeat(2048)}</p>` }),
    ).rejects.toThrow()

    await page.reload()
    await expect(limit).toHaveValue('1')
    await limit.fill('')
    await limit.blur()
    await saveButton(page).click()

    await expect
      .poll(async () => (await api(page, 'applicationRead', { applicationID })).unify.sourceMaxSize)
      .toBeFalsy()
  })

  // What the app may reach is set here, by hand, not only through the API.
  test('what the app reads and changes is set in the editor', async ({ page }) => {
    test.skip(!applicationID, 'the application was not created')
    await page.goto(`/admin/system/applications/${applicationID}`)
    await page.locator('#customSource .cm-content').waitFor({ timeout: 20000 })

    await page.locator('[data-test-id="custom-namespace"]').click()
    await page.getByRole('option', { name: NS_NAME }).click()
    // The list that answered this click is still closing; opening the next one
    // while it is there hands back an option belonging to the one just used.
    await expect(page.getByRole('option')).toHaveCount(0)

    await page.locator('[data-test-id="custom-modules"]').click()
    await page.getByRole('option', { name: MODULE_NAME }).click()
    await page.keyboard.press('Escape')

    await saveButton(page).click()

    await expect
      .poll(
        async () =>
          (await api(page, 'applicationSourceRead', { applicationID })).sourceMeta?.namespace,
      )
      .toBeTruthy()

    // Saved by name, and resolved to what this instance calls it.
    const meta = (await api(page, 'applicationSourceRead', { applicationID })).sourceMeta
    expect(meta.namespace).toBe(NS_SLUG)
    expect(meta.namespaceID).toBe(namespaceID)
    expect(meta.modules).toEqual(['e2e_items'])
  })

  test('when the viewer is asked before a change is set in the editor', async ({ page }) => {
    test.skip(!applicationID, 'the application was not created')
    await page.goto(`/admin/system/applications/${applicationID}`)
    await page.locator('#customSource .cm-content').waitFor({ timeout: 20000 })

    const ask = page.locator('[data-test-id="custom-writes-ask"]')
    // Nothing may be changed yet, so there is nothing to ask about.
    await page.locator('[data-test-id="custom-writes"]').click()
    const module = page.getByRole('option').first()
    test.skip(!(await module.count()), 'no module was declared to change')
    // Named as the module picker names it, not by handle.
    await expect(module).toHaveText(MODULE_NAME)
    await module.click()
    await page.keyboard.press('Escape')
    await expect(page.getByRole('option')).toHaveCount(0)

    await ask.click()
    await page.getByRole('option', { name: /Never ask the viewer/ }).click()
    await saveButton(page).click()

    await expect
      .poll(
        async () =>
          (await api(page, 'applicationSourceRead', { applicationID })).sourceMeta?.askWrites,
      )
      .toBe('never')

    // Opened again, the editor shows the setting and opens clean: leaving it
    // raises no unsaved-changes prompt.
    await page.reload()
    await page.locator('#customSource .cm-content').waitFor({ timeout: 20000 })
    await expect(ask).toContainText('Never ask the viewer')
    const prompts: string[] = []
    page.on('dialog', d => {
      prompts.push(d.message())
      d.dismiss()
    })
    await page.getByRole('button', { name: 'Back' }).click()
    await expect(page).toHaveURL(/\/admin\/system\/applications(\?|$)/)
    expect(prompts).toEqual([])
  })

  test('open the app from the editor', async ({ page }) => {
    test.skip(!applicationID, 'the application was not created')
    await page.goto(`/admin/system/applications/${applicationID}`)
    // The stored app opens in a tab of its own; the editor stays.
    const [opened] = await Promise.all([
      page.context().waitForEvent('page'),
      page.locator('[data-test-id="button-open-custom-app"]').click(),
    ])
    await expect(opened).toHaveURL(new RegExp(`/app/${applicationID}$`))
    await expect(page).toHaveURL(new RegExp(`/admin/system/applications/${applicationID}$`))
    await expect(
      opened
        .frameLocator('iframe[srcdoc]')
        .first()
        .frameLocator('iframe[sandbox^="allow-scripts"]')
        .first()
        .locator('#hello'),
    ).toHaveText('hello from the stored page', { timeout: 20000 })
  })

  test('switched off, it previews for whoever may change its page', async ({ page }) => {
    test.skip(!applicationID, 'the application was not created')
    await page.goto('/')
    const app = await api(page, 'applicationRead', { applicationID })
    await api(page, 'applicationUpdate', {
      applicationID,
      name: app.name,
      enabled: false,
      weight: app.weight,
      meta: app.meta,
      unify: app.unify,
    })

    await page.goto(`/app/${applicationID}`)
    await shellSettled(page)
    await expect(page.locator('[data-test-id="custom-app-preview"]')).toBeVisible()
    await expect(page.locator('iframe[srcdoc]')).toHaveCount(1)
  })
})
