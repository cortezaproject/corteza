import type { Browser, Page } from '@playwright/test'
import { BASE_URL, byTestId, expect, SIGNED_OUT, STORAGE_STATE, test } from '../../fixtures'

// Contract under test: sections/app/app.intent.md, Public, and host.intent.md,
// Public apps. A custom app opened by its public link, by a browser that never
// signed in: the page, its calls answered by the server bridge as the run-as
// user, the link going away when it is replaced or switched off, and the
// visitor limits.
//
// Built through the e2e administrator's API in an `e2e_` namespace, removed in
// `afterAll`. The app runs as the signed-in e2e user, which needs no
// impersonation; who may name somebody else is a server test.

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

// A link to another site, which the visitor is asked about first.
const ELSEWHERE = 'https://example.com/e2e-public-app-link'
const LINKS = `<a id="site" href="${ELSEWHERE}">elsewhere</a>`

type Made = { namespaceID: string; me: string; apps: Record<string, { id: string; key: string }> }

const made: Made = { namespaceID: '', me: '', apps: {} }

// The builder, signed in, on a page of its own that has loaded nothing yet.
async function signedIn<T>(browser: Browser, fn: (_page: Page) => Promise<T>): Promise<T> {
  const context = await browser.newContext({ baseURL: BASE_URL, storageState: STORAGE_STATE })
  try {
    return await fn(await context.newPage())
  } finally {
    await context.close()
  }
}

// A public app has a frame of its own, not the signed-in sandbox's srcdoc pair.
const appFrame = (page: Page) => page.frameLocator('iframe.public-frame').frameLocator('iframe')

async function probe(page: Page, key: string, hash = '') {
  await page.goto(`/p/${key}${hash}`)
  const out = appFrame(page).locator('#out')
  await expect(out).not.toBeEmpty({ timeout: 20000 })
  return JSON.parse(await out.innerText())
}

test.describe.serial('public custom apps', () => {
  // `page` is a visitor who never signed in; signedIn() is the builder.
  test.use({ storageState: SIGNED_OUT })

  test.beforeAll(async ({ api }) => {
    const me = String(
      await api.page.evaluate(
        () =>
          (document.querySelector('#app') as any).__vue_app__.config.globalProperties.$Auth.user
            .userID,
      ),
    )

    const ns = await api.compose('namespaceCreate', {
      name: NAME,
      slug: SLUG,
      enabled: true,
      meta: {},
    })
    made.namespaceID = ns.namespaceID
    made.me = me
    const companies = await api.compose('moduleCreate', {
      namespaceID: ns.namespaceID,
      name: `${NAME} companies`,
      handle: 'e2e_companies',
      meta: {},
      fields: [{ name: 'name', kind: 'String', label: 'Name' }],
    })
    await api.compose('moduleCreate', {
      namespaceID: ns.namespaceID,
      name: `${NAME} contacts`,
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

    for (const [kind, source] of Object.entries({
      form: FORM,
      probe: PROBE,
      burst: BURST,
      links: LINKS,
    })) {
      const created = await api.system('applicationCreate', {
        name: `${NAME}-${kind}`,
        enabled: true,
        unify: { name: `${NAME} ${kind}`, listed: false, url: '', kind: 'custom' },
      })
      await api.system('applicationSourceSet', {
        applicationID: created.applicationID,
        source,
        namespace: SLUG,
        modules: ['e2e_contacts', 'e2e_companies'],
        writes: ['e2e_contacts'],
        links: kind === 'links',
      })
      const settings = await api.system('applicationPublicSet', {
        applicationID: created.applicationID,
        enabled: true,
        runAs: me,
        ...(kind === 'burst' ? { callsPerMinute: 2, writesPerMinute: 1 } : {}),
      })
      made.apps[kind] = { id: created.applicationID, key: settings.key }
    }
  })

  test.afterAll(async ({ api }) => {
    // Teardown is best-effort: an e2e_ namespace left behind is noise, not a failure.
    for (const { id } of Object.values(made.apps)) {
      await api.system('applicationDelete', { applicationID: id }).catch(() => {})
    }
    if (made.namespaceID)
      await api.compose('namespaceDelete', { namespaceID: made.namespaceID }).catch(() => {})
  })

  test('a visitor who never signed in fills in the form and it is stored as the run-as user', async ({
    page,
    api,
  }) => {
    await page.goto(`/p/${made.apps.form.key}`)
    await expect(byTestId(page, 'public-footer')).toContainText(`${NAME} form`)

    const app = appFrame(page)
    await app.locator('#name').fill('Grace Visitor')
    await app.locator('#email').fill('grace@example.com')
    await app.getByRole('button', { name: 'Send' }).click()
    await expect(app.locator('#out')).toHaveText(/^saved \d+$/, { timeout: 15000 })

    const { namespaceID } = made
    const { set } = await api.compose('moduleList', { namespaceID, handle: 'e2e_contacts' })
    const { set: records } = await api.compose('recordList', {
      namespaceID,
      moduleID: set[0].moduleID,
      query: "name = 'Grace Visitor'",
    })
    const stored = records.map((r: any) => ({ createdBy: String(r.createdBy), values: r.values }))
    expect(stored).toHaveLength(1)
    expect(stored[0].createdBy).toBe(made.me)
    expect(stored[0].values).toContainEqual({ name: 'email', value: 'grace@example.com' })
  })

  test('the page reaches only what it declared, with no @Human around it', async ({ page }) => {
    const out = await probe(page, made.apps.probe.key)
    expect(out.live).toBe(true)
    expect(out.list.ok.records.map((r: any) => r.values.name)).toContain('Grace Visitor')
    expect(out.undeclared.error).toContain('module "e2e_secret" is not declared for this app')
    expect(out.open.error).toContain('operation "records.open" is not available to a public app')
    expect(out.user.ok).toBeNull()
    expect(out.context.ok).toEqual({ public: true, hash: '' })
    expect(out.readOnly.error).toMatch(/not declared as one this app may change/)
  })

  test("the page reads its link's #fragment, which never reaches the server", async ({ page }) => {
    const sent: string[] = []
    page.on('request', r => sent.push(r.url()))
    const out = await probe(page, made.apps.probe.key, '#k=Q7f-client-code')
    expect(out.context.ok).toEqual({ public: true, hash: '#k=Q7f-client-code' })
    expect(sent.some(u => u.includes('Q7f-client-code'))).toBe(false)
  })

  test("a signed-in visitor's session stays out of the page's reach", async ({ browser }) => {
    const out = await signedIn(browser, page => probe(page, made.apps.probe.key))
    expect(out.fetch.error).toBeTruthy()
    expect(out.storage).toBe('SecurityError')
  })

  test('a link asks the visitor in the page, then opens in a new tab', async ({ page }) => {
    await page
      .context()
      .route(`${ELSEWHERE}**`, route =>
        route.fulfill({ contentType: 'text/html', body: '<p>elsewhere</p>' }),
      )
    await page.goto(`/p/${made.apps.links.key}`)
    const dialog = byTestId(page, 'public-ask')

    await appFrame(page).locator('#site').click()
    await expect(dialog).toContainText(ELSEWHERE)
    await dialog.getByRole('button', { name: 'Stay here' }).click()
    await expect(dialog).toHaveCount(0)

    await appFrame(page).locator('#site').click()
    const [tab] = await Promise.all([
      page.context().waitForEvent('page'),
      dialog.getByRole('button', { name: 'Open the link' }).click(),
    ])
    await tab.waitForURL(ELSEWHERE)
    expect(page.context().pages()).toHaveLength(2)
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
      const section = byTestId(editor, 'custom-app-public-section')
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
    await expect(byTestId(page, 'public-notice')).toContainText('This page is not available')
  })

  test('a replaced or switched-off link opens nothing', async ({ page, api }) => {
    const { id, key: old } = made.apps.probe
    // Changes the app's public settings as the builder; answers the key.
    const setPublic = async (settings: Record<string, unknown>) =>
      (await api.system('applicationPublicSet', { applicationID: id, ...settings })).key as string

    const fresh = await setPublic({ enabled: true, runAs: made.me, regenerate: true })
    expect(fresh).not.toBe(old)

    await page.goto(`/p/${old}`)
    await expect(byTestId(page, 'public-notice')).toContainText('This page is not available')

    await setPublic({ enabled: false, runAs: made.me })
    await page.goto(`/p/${fresh}`)
    await expect(byTestId(page, 'public-notice')).toContainText('This page is not available')

    await page.goto('/p/nosuchkey')
    await expect(byTestId(page, 'public-notice')).toContainText('This page is not available')
  })
})
