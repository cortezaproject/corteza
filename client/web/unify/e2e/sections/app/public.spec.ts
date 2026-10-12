import { expect, test, type Browser, type Page } from '@playwright/test'

// Contract under test: sections/app/app.intent.md, Public, and host.intent.md,
// Public apps. A custom app opened by its public link, by a browser that never
// signed in: the page, its calls answered by the server bridge as the run-as
// user, the link going away when it is replaced or switched off, and the
// visitor limits.
//
// Built through the webapp's own API clients in an `e2e_` namespace, removed in
// `afterAll`. The app runs as the signed-in e2e user, which needs no
// impersonation; who may name somebody else is a server test.

const BASE_URL = process.env.E2E_BASE_URL || 'http://localhost:5173'
const STORAGE_STATE = 'e2e/.auth/state.json'
const STAMP = Date.now()
const SLUG = `e2e_public_apps_${STAMP}`
const NAME = `e2e-public-apps-${STAMP}`

// A contact form, the way a survey or a sign-up page is written.
const FORM = `
<form id="form">
  <input id="name" name="name" required>
  <input id="email" name="email">
  <button type="submit">Send</button>
</form>
<p id="out"></p>
<script>
document.getElementById('form').addEventListener('submit', async e => {
  e.preventDefault()
  try {
    const { record } = await human.records.create({
      module: 'e2e_contacts',
      values: { name: document.getElementById('name').value, email: document.getElementById('email').value },
    })
    document.getElementById('out').textContent = 'saved ' + record.recordID
  } catch (err) {
    document.getElementById('out').textContent = 'failed ' + err.message
  }
})
</script>`

// What a public page finds out about where it is.
const PROBE = `
<pre id="out"></pre>
<script>
(async () => {
  const settle = p => p.then(ok => ({ ok }), e => ({ error: String(e && e.message || e) }))
  const out = { live: await human.ready }
  out.list = await settle(human.records.list({ module: 'e2e_contacts', limit: 10 }))
  out.undeclared = await settle(human.call('records.list', { module: 'e2e_secret' }))
  out.open = await settle(human.call('records.open', { module: 'e2e_contacts', recordID: '1' }))
  out.user = await settle(human.user())
  out.context = await settle(human.context())
  out.readOnly = await settle(human.records.create({ module: 'e2e_companies', values: { name: 'x' } }))
  out.fetch = await settle(window['fet' + 'ch']('/api/system/users/').then(() => 'reached'))
  try { window['local' + 'Storage'].getItem('auth.refresh-token'); out.storage = 'works' } catch (e) { out.storage = e.name }
  document.getElementById('out').textContent = JSON.stringify(out)
})()
</script>`

// Three listings, for an app allowed two calls a minute: the first one
// reads the modules too, so the second is already over.
const BURST = `
<pre id="out"></pre>
<script>
(async () => {
  const out = []
  for (let i = 0; i < 3; i++) {
    out.push(await human.records.list({ module: 'e2e_contacts' }).then(() => 'ok', e => String(e.message || e)))
  }
  document.getElementById('out').textContent = JSON.stringify(out)
})()
</script>`

type Made = { namespaceID: string; me: string; apps: Record<string, { id: string; key: string }> }

let made: Made = { namespaceID: '', me: '', apps: {} }

async function signedIn<T>(browser: Browser, fn: (page: Page) => Promise<T>): Promise<T> {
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

const appFrame = (page: Page) => page.frameLocator('iframe.public-frame').frameLocator('iframe')

async function probe(page: Page, key: string) {
  await page.goto(`/p/${key}`)
  const out = appFrame(page).locator('#out')
  await expect(out).not.toBeEmpty({ timeout: 20000 })
  return JSON.parse(await out.innerText())
}

// Changes an app's public settings as the signed-in user; answers the key.
async function setPublic(
  browser: Browser,
  applicationID: string,
  settings: Record<string, unknown>,
) {
  return signedIn(browser, page =>
    page.evaluate(
      async ({ applicationID, settings }) => {
        const { $SystemAPI: system } = (document.querySelector('#app') as any).__vue_app__.config
          .globalProperties
        const out = await system.applicationPublicSet({ applicationID, ...settings })
        return out.key as string
      },
      { applicationID, settings },
    ),
  )
}

test.describe.serial('public custom apps', () => {
  // `page` is a visitor who never signed in; signedIn() is the builder.
  test.use({ storageState: { cookies: [], origins: [] } })

  test.beforeAll(async ({ browser }) => {
    made = await signedIn(browser, page =>
      page.evaluate(
        async ({ slug, name, sources }) => {
          const vue = (document.querySelector('#app') as any).__vue_app__.config.globalProperties
          const { $ComposeAPI: compose, $SystemAPI: system, $Auth: auth } = vue
          const me = String(auth.user.userID)

          const ns = await compose.namespaceCreate({ name, slug, enabled: true, meta: {} })
          const namespaceID = ns.namespaceID
          const companies = await compose.moduleCreate({
            namespaceID,
            name: `${name} companies`,
            handle: 'e2e_companies',
            meta: {},
            fields: [{ name: 'name', kind: 'String', label: 'Name' }],
          })
          await compose.moduleCreate({
            namespaceID,
            name: `${name} contacts`,
            handle: 'e2e_contacts',
            meta: {},
            fields: [
              { name: 'name', kind: 'String', label: 'Name' },
              { name: 'email', kind: 'Email', label: 'Email' },
              {
                name: 'company',
                kind: 'Record',
                label: 'Company',
                options: { moduleID: companies.moduleID, labelField: 'name' },
              },
            ],
          })

          const apps: Record<string, { id: string; key: string }> = {}
          for (const [kind, source] of Object.entries(sources)) {
            const created = await system.applicationCreate({
              name: `${name}-${kind}`,
              enabled: true,
              unify: { name: `${name} ${kind}`, listed: false, url: '', kind: 'custom' },
            })
            await system.applicationSourceSet({
              applicationID: created.applicationID,
              source,
              namespace: slug,
              modules: ['e2e_contacts', 'e2e_companies'],
              writes: ['e2e_contacts'],
            })
            const settings = await system.applicationPublicSet({
              applicationID: created.applicationID,
              enabled: true,
              runAs: me,
              ...(kind === 'burst' ? { callsPerMinute: 2, writesPerMinute: 1 } : {}),
            })
            apps[kind] = { id: created.applicationID, key: settings.key }
          }

          return { namespaceID, me, apps }
        },
        { slug: SLUG, name: NAME, sources: { form: FORM, probe: PROBE, burst: BURST } },
      ),
    )
  })

  test.afterAll(async ({ browser }) => {
    try {
      await signedIn(browser, page =>
        page.evaluate(async ({ namespaceID, apps }) => {
          const { $ComposeAPI: compose, $SystemAPI: system } = (
            document.querySelector('#app') as any
          ).__vue_app__.config.globalProperties
          for (const { id } of Object.values(apps)) {
            await system.applicationDelete({ applicationID: id }).catch(() => {})
          }
          if (namespaceID) await compose.namespaceDelete({ namespaceID }).catch(() => {})
        }, made),
      )
    } catch {
      // Teardown is best-effort: an e2e_ namespace left behind is noise, not a failure.
    }
  })

  test('a visitor who never signed in fills in the form and it is stored as the run-as user', async ({
    page,
    browser,
  }) => {
    await page.goto(`/p/${made.apps.form.key}`)
    await expect(page.locator('[data-test-id="public-footer"]')).toContainText(`${NAME} form`)

    const app = appFrame(page)
    await app.locator('#name').fill('Grace Visitor')
    await app.locator('#email').fill('grace@example.com')
    await app.getByRole('button', { name: 'Send' }).click()
    await expect(app.locator('#out')).toHaveText(/^saved \d+$/, { timeout: 15000 })

    const stored = await signedIn(browser, p =>
      p.evaluate(async namespaceID => {
        const { $ComposeAPI: compose } = (document.querySelector('#app') as any).__vue_app__.config
          .globalProperties
        const { set } = await compose.moduleList({ namespaceID, handle: 'e2e_contacts' })
        const { set: records } = await compose.recordList({
          namespaceID,
          moduleID: set[0].moduleID,
          query: "name = 'Grace Visitor'",
        })
        return records.map((r: any) => ({ createdBy: String(r.createdBy), values: r.values }))
      }, made.namespaceID),
    )
    expect(stored).toHaveLength(1)
    expect(stored[0].createdBy).toBe(made.me)
    expect(stored[0].values).toContainEqual({ name: 'email', value: 'grace@example.com' })
  })

  test('the page reaches only what it declared, with no Human around it', async ({ page }) => {
    const out = await probe(page, made.apps.probe.key)
    expect(out.live).toBe(true)
    expect(out.list.ok.records.map((r: any) => r.values.name)).toContain('Grace Visitor')
    expect(out.undeclared.error).toContain('module "e2e_secret" is not declared for this app')
    expect(out.open.error).toContain('operation "records.open" is not available to a public app')
    expect(out.user.ok).toBeNull()
    expect(out.context.ok).toEqual({ public: true })
    expect(out.readOnly.error).toMatch(/not declared as one this app may change/)
  })

  test("a signed-in visitor's session stays out of the page's reach", async ({ browser }) => {
    const out = await signedIn(browser, page => probe(page, made.apps.probe.key))
    expect(out.fetch.error).toBeTruthy()
    expect(out.storage).toBe('SecurityError')
  })

  test('over the limit a call is refused until the minute is over', async ({ page }) => {
    const out = await probe(page, made.apps.burst.key)
    expect(out[0]).toBe('ok')
    expect(out[1]).toMatch(/Too many requests/)
    expect(out[2]).toMatch(/Too many requests/)
  })

  test('the editor shows the link and what visitors can do, and switches it off', async ({
    page,
    browser,
  }) => {
    const { id, key } = made.apps.form

    await signedIn(browser, async editor => {
      await editor.goto(`/admin/system/applications/${id}`)
      const section = editor.locator('[data-test-id="custom-app-public-section"]')
      await expect(section).toBeVisible({ timeout: 20000 })
      await expect(section.locator('[data-test-id="custom-app-public-link"]')).toContainText(
        `/p/${key}`,
      )

      const contacts = section.locator('[data-test-id="custom-app-public-module-e2e_contacts"]')
      await expect(
        contacts.locator('[data-test-id="custom-app-public-op-e2e_contacts-create"]'),
      ).toHaveAttribute('data-allowed', 'true')
      await expect(contacts.locator('[data-test-id="custom-app-public-gap"]')).toHaveCount(0)

      const save = section.locator('[data-test-id="custom-app-public-save"]')
      await expect(save).toBeDisabled()
      await section.locator('[data-test-id="custom-app-public-enabled"]').click()
      await expect(save).toBeEnabled()
      await save.click()
      await expect(save).toBeDisabled({ timeout: 10000 })
    })

    await page.goto(`/p/${key}`)
    await expect(page.locator('[data-test-id="public-notice"]')).toContainText(
      'This page is not available',
    )
  })

  test('a replaced or switched-off link opens nothing', async ({ page, browser }) => {
    const { id, key: old } = made.apps.probe

    const fresh = await setPublic(browser, id, { enabled: true, runAs: made.me, regenerate: true })
    expect(fresh).not.toBe(old)

    await page.goto(`/p/${old}`)
    await expect(page.locator('[data-test-id="public-notice"]')).toContainText(
      'This page is not available',
    )

    await setPublic(browser, id, { enabled: false, runAs: made.me })
    await page.goto(`/p/${fresh}`)
    await expect(page.locator('[data-test-id="public-notice"]')).toContainText(
      'This page is not available',
    )

    await page.goto('/p/nosuchkey')
    await expect(page.locator('[data-test-id="public-notice"]')).toContainText(
      'This page is not available',
    )
  })
})
