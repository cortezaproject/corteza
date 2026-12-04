import type { Page } from '@playwright/test'
import { appFrame, byTestId, expect, test } from '../../fixtures'

// Contract under test: sections/admin/views/system/Application/Editor.intent.md
// (custom kind, locked url, the Custom app panel) and sections/app/app.intent.md
// (a switched-off custom app previews for whoever may change its page).
//
// The application is made through the editor itself; its page is stored through
// the API, since the editor only shows one. Removed again in `afterAll`.
//
// The editor is opened once per test and each test walks several of its
// settings in turn, saving between them; a reload stays only where surviving
// one is what is asserted.

const NAME = `e2e-custom-app-${Date.now()}`
const PAGE = '<title>Editor probe</title><p id="hello">hello from the stored page</p>'

// The namespace and module the declaration picks: the spec's own, so the pick
// does not depend on what the stack happens to list first.
const NS_NAME = `e2e custom app data ${Date.now()}`
const NS_SLUG = `e2e-custom-app-${Date.now()}`
const MODULE_NAME = `${NS_NAME} items`

// The page is saved with the application, by the editor's own Save.
const saveButton = (page: Page) => page.getByRole('button', { name: 'Save', exact: true })

// Saves and waits for the editor to read the page back, which replaces the
// draft: whatever is typed before that is lost.
async function saveSettled(page: Page, applicationID: string) {
  const reread = page.waitForResponse(
    r => r.request().method() === 'GET' && r.url().endsWith(`/application/${applicationID}/source`),
  )
  await saveButton(page).click()
  await reread
  // Saved and settled: nothing left to save, and no longer saving.
  await expect(saveButton(page)).toBeDisabled()
  await expect(saveButton(page)).not.toHaveClass(/p-button-loading/)
}

const sourceEditor = (page: Page) => page.locator('#customSource .cm-content')

// The shell renders the route under its loading overlay and only then decides
// whether the application is switched off, so a view seen before the page has
// settled is one the disabled screen may still replace.
async function shellSettled(page: Page) {
  await page.waitForLoadState('networkidle')
  await expect(page.getByText('Application Disabled')).toHaveCount(0)
}

test.describe.serial('custom application in the editor', () => {
  let applicationID = ''
  let namespaceID = ''

  test.beforeAll(async ({ api }) => {
    const ns = await api.compose('namespaceCreate', {
      name: NS_NAME,
      slug: NS_SLUG,
      enabled: true,
      meta: {},
    })
    namespaceID = ns.namespaceID
    await api.compose('moduleCreate', {
      namespaceID,
      name: MODULE_NAME,
      handle: 'e2e_items',
      meta: {},
      fields: [{ name: 'name', kind: 'String', label: 'Name' }],
    })
  })

  test.afterAll(async ({ api }) => {
    try {
      if (applicationID) await api.system('applicationDelete', { applicationID })
      if (namespaceID) await api.compose('namespaceDelete', { namespaceID })
    } catch {
      // Teardown is best-effort: an e2e- application left behind is noise, not a failure.
    }
  })

  test('creating a custom app gives it its own address and an empty page to write', async ({
    page,
    api,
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
    await expect(sourceEditor(page)).toBeVisible()

    // What the launcher opens is the stored url, not what the editor displays.
    const stored = await api.system('applicationRead', { applicationID })
    expect(stored.unify.url).toBe(`app/${applicationID}`)
  })

  test('the editor shows, edits and limits the stored page, and sets what the app may reach', async ({
    page,
    api,
  }) => {
    test.skip(!applicationID, 'the application was not created')
    // Five settings in turn, two of them across a reload.
    test.setTimeout(150_000)
    const editor = sourceEditor(page)

    await test.step('the editor shows the stored page and keeps the kind when saved', async () => {
      // No namespace: this step is about the editor, and a declaration naming
      // something that is not here is refused while the page is stored.
      await api.system('applicationSourceSet', { applicationID, source: PAGE })

      await page.goto(`/admin/system/applications/${applicationID}`)
      await expect(editor).toContainText('hello from the stored page', { timeout: 20000 })

      await page.locator('#description').fill('saved by e2e')
      await saveSettled(page, applicationID)
      await expect(editor).toContainText('hello from the stored page')

      const saved = await api.system('applicationRead', { applicationID })
      expect(saved.unify.kind).toBe('custom')
      expect(saved.unify.url).toBe(`app/${applicationID}`)
    })

    // Whoever may change the page does it here; what the sandbox could not run
    // is refused in the editor exactly as it is over the API.
    await test.step('the page is edited and saved from the editor', async () => {
      // A mark of its own, so a page left behind by an earlier run cannot pass
      // this step for it.
      const mark = `added-${Date.now()}`
      await editor.click()
      await page.keyboard.press('Control+End')
      await page.keyboard.type(`<p id="added">${mark}</p>`)
      await saveSettled(page, applicationID)

      await expect
        .poll(async () => (await api.system('applicationSourceRead', { applicationID })).source)
        .toContain(mark)

      // the page's own meta keeps up with what was saved
      const after = await api.system('applicationSourceRead', { applicationID })
      expect(after.sourceMeta.size).toBe(after.source.length)
    })

    // The page size limit is the application's own, set beside its address;
    // empty is the server default.
    await test.step('the page size limit is set in the editor', async () => {
      const limit = page.locator('#unifySourceMaxSize')
      await expect(limit).toHaveValue('')
      await limit.fill('1')
      await limit.blur()
      await saveSettled(page, applicationID)

      await expect
        .poll(
          async () => (await api.system('applicationRead', { applicationID })).unify.sourceMaxSize,
        )
        .toBe(1)

      // A page above it is refused.
      await expect(
        api.system('applicationSourceSet', {
          applicationID,
          source: `<p>${'x'.repeat(2048)}</p>`,
        }),
      ).rejects.toThrow()

      await page.reload()
      await editor.waitFor({ timeout: 20000 })
      await expect(limit).toHaveValue('1')
      await limit.fill('')
      await limit.blur()
      await saveSettled(page, applicationID)

      await expect
        .poll(
          async () => (await api.system('applicationRead', { applicationID })).unify.sourceMaxSize,
        )
        .toBeFalsy()
    })

    // What the app may reach is set here, by hand, not only through the API.
    await test.step('what the app reads and changes is set in the editor', async () => {
      await editor.waitFor({ timeout: 20000 })

      await byTestId(page, 'custom-namespace').click()
      await page.getByRole('option', { name: NS_NAME }).click()
      // The list that answered this click is still closing; opening the next one
      // while it is there hands back an option belonging to the one just used.
      await expect(page.getByRole('option')).toHaveCount(0)

      // A picked module is read before the declaration takes it; a Save sent
      // sooner stores the declaration without it.
      await byTestId(page, 'custom-modules').click()
      const moduleRead = page.waitForResponse(
        r => r.request().method() === 'GET' && /\/module\/\d+$/.test(new URL(r.url()).pathname),
      )
      await page.getByRole('option', { name: MODULE_NAME }).click()
      await moduleRead
      await page.keyboard.press('Escape')

      await saveSettled(page, applicationID)

      await expect
        .poll(
          async () =>
            (await api.system('applicationSourceRead', { applicationID })).sourceMeta?.namespace,
        )
        .toBeTruthy()

      // Saved by name, and resolved to what this instance calls it.
      const meta = (await api.system('applicationSourceRead', { applicationID })).sourceMeta
      expect(meta.namespace).toBe(NS_SLUG)
      expect(meta.namespaceID).toBe(namespaceID)
      expect(meta.modules).toEqual(['e2e_items'])
    })

    await test.step('when the viewer is asked before a change or a link is set in the editor', async () => {
      const ask = byTestId(page, 'custom-writes-ask')
      const allowLinks = byTestId(page, 'custom-links-allow')
      const warnLinks = byTestId(page, 'custom-links-warn')
      // Nothing may be changed yet, so there is nothing to ask about.
      await byTestId(page, 'custom-writes').click()
      const module = page.getByRole('option').first()
      // Named as the module picker names it, not by handle.
      await expect(module).toHaveText(MODULE_NAME)
      await module.click()
      await page.keyboard.press('Escape')
      await expect(page.getByRole('option')).toHaveCount(0)

      await ask.click()
      await page.getByRole('option', { name: /Never ask the viewer/ }).click()
      // Links do nothing until allowed, and then warn first until that is off.
      await expect(allowLinks.locator('input')).not.toBeChecked()
      await expect(warnLinks.locator('input')).toBeChecked()
      await allowLinks.click()
      await warnLinks.click()
      await saveSettled(page, applicationID)

      await expect
        .poll(async () => {
          const meta = (await api.system('applicationSourceRead', { applicationID })).sourceMeta
          return [meta?.askWrites, meta?.links, meta?.askLinks]
        })
        .toEqual(['never', true, 'never'])

      // Opened again, the editor shows the setting and opens clean: leaving it
      // raises no unsaved-changes prompt.
      await page.reload()
      await editor.waitFor({ timeout: 20000 })
      await expect(ask).toContainText('Never ask the viewer')
      await expect(allowLinks.locator('input')).toBeChecked()
      await expect(warnLinks.locator('input')).not.toBeChecked()
      const prompts: string[] = []
      page.on('dialog', d => {
        prompts.push(d.message())
        d.dismiss()
      })
      await page.getByRole('button', { name: 'Back' }).click()
      await expect(page).toHaveURL(/\/admin\/system\/applications(\?|$)/)
      expect(prompts).toEqual([])
      await expect(page.locator('[data-test-id="leave-keep"]')).toHaveCount(0)
    })
  })

  test('the editor opens the app, previews a draft and refuses what the sandbox could not run', async ({
    page,
    api,
  }) => {
    test.skip(!applicationID, 'the application was not created')
    test.setTimeout(90_000)
    const editor = sourceEditor(page)
    await page.goto(`/admin/system/applications/${applicationID}`)
    await editor.waitFor({ timeout: 20000 })

    await test.step('open the app from the editor', async () => {
      // The stored app opens in a tab of its own; the editor stays.
      const [opened] = await Promise.all([
        page.context().waitForEvent('page'),
        byTestId(page, 'button-open-custom-app').click(),
      ])
      await expect(opened).toHaveURL(new RegExp(`/app/${applicationID}$`))
      await expect(page).toHaveURL(new RegExp(`/admin/system/applications/${applicationID}$`))
      await expect(appFrame(opened).locator('#hello')).toHaveText('hello from the stored page', {
        timeout: 20000,
      })
      await opened.close()
    })

    await test.step('the editor previews the page as written, before it is saved', async () => {
      const mark = `preview-${Date.now()}`
      await editor.click()
      await page.keyboard.press('Control+End')
      await page.keyboard.type(`<p id="draft">${mark}</p>`)
      await byTestId(page, 'custom-app-preview').click()

      const preview = byTestId(page, 'custom-app-preview-dialog')
      await expect(
        preview
          .frameLocator('iframe[srcdoc]')
          .first()
          .frameLocator('iframe[sandbox^="allow-scripts"]')
          .first()
          .locator('#draft'),
      ).toHaveText(mark, { timeout: 20000 })

      const stored = await api.system('applicationSourceRead', { applicationID })
      expect(stored.source).not.toContain(mark)

      await page.keyboard.press('Escape')
      await expect(preview).toBeHidden()
    })

    await test.step('the editor refuses a page the sandbox could not run', async () => {
      await editor.click()
      await page.keyboard.press('Control+End')
      await page.keyboard.type('<a href="details.html">more</a>')
      await saveButton(page).click()

      await expect(page.getByText(/could not be saved|a full address/)).toBeVisible()
      const after = await api.system('applicationSourceRead', { applicationID })
      expect(after.source).not.toContain('details.html')
    })
  })

  test('an application made a custom app gets its page in the same save', async ({ page, api }) => {
    const made = await api.system('applicationCreate', {
      name: `${NAME}-switched`,
      enabled: false,
      unify: { name: `${NAME}-switched`, listed: false },
    })
    try {
      await page.goto(`/admin/system/applications/${made.applicationID}`)
      await page.locator('#unifyKind').getByText('Custom app').click()

      const editor = sourceEditor(page)
      await editor.waitFor({ timeout: 20000 })
      const mark = `switched-${Date.now()}`
      await editor.click()
      await page.keyboard.type(`<p>${mark}</p>`)
      await saveButton(page).click()

      await expect
        .poll(async () => {
          const read = await api
            .system('applicationSourceRead', { applicationID: made.applicationID })
            .catch(() => ({ source: '' }))
          return read.source
        })
        .toContain(mark)
      await expect(page.getByText(/errors\./)).toHaveCount(0)
    } finally {
      await api.system('applicationDelete', { applicationID: made.applicationID })
    }
  })

  test('switched off, it previews for whoever may change its page', async ({ page, api }) => {
    test.skip(!applicationID, 'the application was not created')
    const app = await api.system('applicationRead', { applicationID })
    await api.system('applicationUpdate', {
      applicationID,
      name: app.name,
      enabled: false,
      weight: app.weight,
      meta: app.meta,
      unify: app.unify,
    })

    await page.goto(`/app/${applicationID}`)
    await shellSettled(page)
    await expect(byTestId(page, 'custom-app-preview')).toBeVisible()
    await expect(page.locator('iframe[srcdoc]')).toHaveCount(1)
  })
})
