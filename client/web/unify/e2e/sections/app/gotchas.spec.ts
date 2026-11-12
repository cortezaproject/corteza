import type { Page } from '@playwright/test'
import { appFrame, BASE_URL, byTestId, expect, STORAGE_STATE, test } from '../../fixtures'
import { BRIDGE_SCRIPT } from '../../../src/sections/app/bridge'

// Contract under test: sections/app/app.intent.md, Bridge and Sandbox. One
// test per gotcha a custom app meets — each is something the store or the
// sandbox does that an app author would otherwise find out in production.
//
// The probes run against a namespace this spec creates through the e2e
// administrator's API (custom apps have no editor to drive), with an `e2e_`
// slug, removed again in `afterAll`.

const STAMP = Date.now()
const SLUG = `e2e_custom_apps_${STAMP}`
const NAME = `e2e-custom-apps-${STAMP}`

// Everything a probe app finds out, printed as JSON into #out.
const PROBE = `
<pre id="out"></pre>
<script>__BRIDGE__</script>
<script>
(async () => {
  const settle = p => p.then(ok => ({ ok }), e => ({ error: String(e && e.message || e) }))
  const out = { live: await human.ready }
  out.list = await settle(human.records.list({ module: 'e2e_probes', limit: 10 }))
  out.undeclared = await settle(human.records.list({ module: 'e2e_companies' }))
  out.modules = await settle(human.call('modules'))
  out.theme = await settle(human.theme())
  out.create = await settle(human.call('records.create', { module: 'e2e_probes', values: {} }))
  // Reached indirectly: storing a page that names them is refused, and what
  // these tests are about is what the sandbox does when one gets through.
  out.fetch = await settle(window['fet' + 'ch']('/api/system/users/').then(() => 'reached'))
  try { window['local' + 'Storage'].setItem('probe', '1'); out.storage = 'works' } catch (e) { out.storage = e.name }
  document.getElementById('out').textContent = JSON.stringify(out)
})()
</script>`

// Every way a page can try to load another document. A link is @Human's to
// open; anything else that would navigate the frame is stopped. __HUMAN__ is
// this @Human's own address.
const ELSEWHERE = 'https://example.com/e2e-custom-app-link'
const LINKS = `
<script>__BRIDGE__</script>
<p>
  <a id="anchor" href="#below">anchor</a>
  <a id="site" href="${ELSEWHERE}">site</a>
  <a id="mail" href="mailto:ana@example.com">mail</a>
  <a id="handled" href="${ELSEWHERE}">handled</a>
  <a id="human" href="__HUMAN__/">human</a>
</p>
<form><button id="submit">submit</button></form>
<button id="scripted">scripted</button>
<button id="opener">opener</button>
<button id="download" onclick="human.download('probe.csv', 'a,b')">download</button>
<p id="log"></p>
<script>
var log = text => { document.getElementById('log').textContent = text }
document.getElementById('handled').onclick = e => { e.preventDefault(); log('handled') }
document.getElementById('scripted').onclick = () => { location.href = '${ELSEWHERE}' }
document.getElementById('opener').onclick = () => {
  human.open('${ELSEWHERE}').then(opened => log('opened ' + opened), e => log(e.message))
}
</script>
<div style="height: 3000px"></div>
<p id="below">below</p>`

// An app that does not allow links: storing one is refused, so the link and the
// call are put together at run time, which is what the shell then has to stop.
const NO_LINKS = `
<script>__BRIDGE__</script>
<a id="site">site</a>
<button id="opener">opener</button>
<p id="log"></p>
<script>
document.getElementById('site').setAttribute('href', 'htt' + 'ps://example.com/e2e-custom-app-link')
document.getElementById('opener').onclick = () => {
  human['op' + 'en']('${ELSEWHERE}').then(opened => {
    document.getElementById('log').textContent = 'opened ' + opened
  }, e => { document.getElementById('log').textContent = e.message })
}
</script>`

// A page that throws where a real one did: an object literal, then a line
// beginning with a bracket, which JavaScript reads as calling the object.
const THROWS = `
<h1>Contacts by type</h1>
<script>__BRIDGE__</script>
<script>
window.SAMPLE = { 'records.list': function () { return Promise.resolve({ records: [] }) } }

(async function () {
  document.body.appendChild(document.createTextNode('never reached'))
})()
</script>`

// The ordinary way to build a form: a submit listener, not a click handler.
// Without allow-forms the browser blocks the submission before the listener
// runs, so the page looks right and saves nothing.
const FORM = `
<form id="form"><input name="name" id="name" value="written by a form"><button type="submit">Save</button></form>
<pre id="out"></pre>
<script>__BRIDGE__</script>
<script>
document.getElementById('form').addEventListener('submit', async e => {
  e.preventDefault()
  try {
    const { record } = await human.records.create({ module: 'e2e_probes', values: { name: 'written by a form' } })
    document.getElementById('out').textContent = JSON.stringify({ ok: record.recordID })
  } catch (err) {
    document.getElementById('out').textContent = JSON.stringify({ error: String(err.message || err) })
  }
})
</script>`

// What a page that changes records finds out.
const WRITES = `
<pre id="out"></pre>
<script>__BRIDGE__</script>
<script>
(async () => {
  const settle = p => p.then(ok => ({ ok }), e => ({ error: String(e && e.message || e) }))
  const out = {}
  out.create = await settle(human.records.create({ module: 'e2e_probes', values: { name: 'written by the app', flag: true } }))
  const id = out.create.ok && out.create.ok.record.recordID
  out.update = id ? await settle(human.records.update({ module: 'e2e_probes', recordID: id, values: { flag: false } })) : { error: 'no record' }
  out.readOnlyModule = await settle(human.records.create({ module: 'e2e_companies', values: { name: 'x' } }))
  document.getElementById('out').textContent = JSON.stringify(out)
})()
</script>`

// Two buttons: one creates a record, the other creates one and deletes it.
// Each action writes `<count>:<outcome>` so a test can wait for the nth.
const ASKS = `
<script>__BRIDGE__</script>
<button id="create">create</button><button id="delete">delete</button><p id="log"></p>
<script>
var n = 0
var log = text => { document.getElementById('log').textContent = (++n) + ':' + text }
var made = () => human.records.create({ module: 'e2e_probes', values: { name: 'asked' } })
document.getElementById('create').onclick = () =>
  made().then(() => log('done'), e => log('refused ' + e.message))
document.getElementById('delete').onclick = () =>
  made()
    .then(r => human.records.delete({ module: 'e2e_probes', recordID: r.record.recordID }))
    .then(() => log('done'), e => log('refused ' + e.message))
</script>`

// When an app asks before it changes or deletes records, per declared mode.
const ASK_MODES: Record<string, Record<string, string>> = {
  writesNever: { askWrites: 'never' },
  writesOnce: { askWrites: '' },
  writesAlways: { askWrites: 'always' },
  deletesNever: { askWrites: 'never', askDeletes: 'never' },
  deletesOnce: { askWrites: 'never', askDeletes: '' },
  deletesAlways: { askWrites: 'never', askDeletes: 'always' },
}

const probeSource = (version: number) =>
  PROBE.replace('__BRIDGE__', BRIDGE_SCRIPT.replace(/v: \d+ \}/, `v: ${version} }`))

type Probe = {
  live: boolean
  list: { ok?: { records: any[]; refs: Record<string, string> }; error?: string }
  undeclared: { error?: string }
  modules: { ok?: { handle: string; fields: any[] }[]; error?: string }
  theme: { ok?: { dark: boolean; colors: Record<string, string> }; error?: string }
  create: { error?: string }
  fetch: { ok?: string; error?: string }
  storage: string
}

const byName = (probe: Probe, name: string) =>
  probe.list.ok!.records.find(r => r.values.name === name)

test.describe.serial('custom app gotchas', () => {
  let namespaceID = ''
  const apps: Record<string, string> = {}
  // One signed-in page the probes and the links app run on: a probe's output
  // is read once and every test asserts on it, and a test on the links app
  // loads it only when the page is not showing it already.
  let viewer: Page
  const probes: Record<string, Probe & { themes: unknown; dialogs: number }> = {}

  async function open(path: string) {
    if (new URL(viewer.url(), BASE_URL).pathname !== path) await viewer.goto(path)
    return appFrame(viewer)
  }

  async function probeOf(version: string) {
    if (probes[version]) return probes[version]
    await viewer.goto(`/app/${apps[version]}`)
    const out = appFrame(viewer).locator('#out')
    await expect(out).not.toBeEmpty({ timeout: 20000 })
    const probe: Probe = JSON.parse(await out.innerText())
    const dialogs = await viewer.getByRole('alertdialog').count()
    // The instance's saved palettes, as the settings on this page hold them.
    const themes = await viewer.evaluate(
      () =>
        (document.querySelector('#app') as any).__vue_app__.config.globalProperties.$Settings.get(
          'ui.studio.themes',
        ) || [],
    )
    probes[version] = { ...probe, themes, dialogs }
    return probes[version]
  }

  test.beforeAll(async ({ api, browser }) => {
    const ns = await api.compose('namespaceCreate', {
      name: NAME,
      slug: SLUG,
      enabled: true,
      meta: {},
    })
    namespaceID = ns.namespaceID

    const companies = await api.compose('moduleCreate', {
      namespaceID,
      name: `${NAME} companies`,
      handle: 'e2e_companies',
      meta: {},
      fields: [{ name: 'name', kind: 'String', label: 'Name' }],
    })
    const probesModule = await api.compose('moduleCreate', {
      namespaceID,
      name: `${NAME} probes`,
      handle: 'e2e_probes',
      meta: {},
      fields: [
        { name: 'name', kind: 'String', label: 'Name' },
        { name: 'flag', kind: 'Bool', label: 'Flag' },
        { name: 'amount', kind: 'Number', label: 'Amount', options: { precision: 2 } },
        { name: 'tags', kind: 'String', label: 'Tags', isMulti: true },
        {
          name: 'stage',
          kind: 'Select',
          label: 'Stage',
          options: { options: [{ value: 'won', text: 'Closed won' }] },
        },
        {
          name: 'company',
          kind: 'Record',
          label: 'Company',
          options: { moduleID: companies.moduleID, labelField: 'name' },
        },
      ],
    })

    const acme = await api.compose('recordCreate', {
      namespaceID,
      moduleID: companies.moduleID,
      values: [{ name: 'name', value: 'Acme' }],
    })
    await api.compose('recordCreate', {
      namespaceID,
      moduleID: probesModule.moduleID,
      values: [
        { name: 'name', value: 'on' },
        { name: 'flag', value: '1' },
        { name: 'amount', value: '12.50' },
        { name: 'tags', value: 'a' },
        { name: 'tags', value: 'b' },
        { name: 'company', value: acme.recordID },
      ],
    })
    await api.compose('recordCreate', {
      namespaceID,
      moduleID: probesModule.moduleID,
      values: [{ name: 'name', value: 'off' }],
    })

    const sources = {
      v1: probeSource(1),
      v2: probeSource(2),
      links: LINKS.replace('__BRIDGE__', BRIDGE_SCRIPT).replace('__HUMAN__', BASE_URL),
      quietLinks: LINKS.replace('__BRIDGE__', BRIDGE_SCRIPT).replace('__HUMAN__', BASE_URL),
      noLinks: NO_LINKS.replace('__BRIDGE__', BRIDGE_SCRIPT),
      writes: WRITES.replace('__BRIDGE__', BRIDGE_SCRIPT),
      throws: THROWS.replace('__BRIDGE__', BRIDGE_SCRIPT),
      form: FORM.replace('__BRIDGE__', BRIDGE_SCRIPT),
      ...Object.fromEntries(
        Object.keys(ASK_MODES).map(mode => [mode, ASKS.replace('__BRIDGE__', BRIDGE_SCRIPT)]),
      ),
    }
    for (const [version, source] of Object.entries(sources)) {
      const created = await api.system('applicationCreate', {
        name: `${NAME}-${version}`,
        enabled: true,
        unify: { name: `${NAME}-${version}`, listed: false, url: '', kind: 'custom' },
      })
      await api.system('applicationSourceSet', {
        applicationID: created.applicationID,
        source,
        namespace: SLUG,
        // Only the writing app may read the second module; the others
        // need one they cannot touch.
        modules: version === 'writes' ? ['e2e_probes', 'e2e_companies'] : ['e2e_probes'],
        writes: version === 'writes' || version === 'form' ? ['e2e_probes'] : [],
        links: version === 'links' || version === 'quietLinks',
        askLinks: version === 'quietLinks' ? 'never' : '',
        ...(ASK_MODES[version]
          ? { writes: ['e2e_probes'], deletes: ['e2e_probes'], ...ASK_MODES[version] }
          : {}),
      })
      apps[version] = created.applicationID
    }

    const context = await browser.newContext({ baseURL: BASE_URL, storageState: STORAGE_STATE })
    // The site a link opens answers here, so a new tab has somewhere to land.
    await context.route(`${ELSEWHERE}**`, route =>
      route.fulfill({ contentType: 'text/html', body: '<p>elsewhere</p>' }),
    )
    viewer = await context.newPage()
  })

  test.afterAll(async ({ api }) => {
    await viewer?.context().close()
    // Teardown is best-effort: an e2e_ namespace left behind is noise, not a failure.
    for (const applicationID of Object.values(apps)) {
      await api.system('applicationDelete', { applicationID }).catch(() => {})
    }
    if (namespaceID) await api.compose('namespaceDelete', { namespaceID }).catch(() => {})
  })

  test('contract 2 types a Bool and a Number, and a false Bool is present', async () => {
    const probe = await probeOf('v2')
    expect(probe.live).toBe(true)
    expect(byName(probe, 'on').values).toMatchObject({ flag: true, amount: 12.5, tags: ['a', 'b'] })
    // The store keeps a false Bool as nothing at all.
    expect(byName(probe, 'off').values).toEqual({ name: 'off', flag: false })
  })

  test('contract 1 keeps the strings it was written against', async () => {
    const probe = await probeOf('v1')
    // The store writes a number back in its own form: 12.50 comes out as "12.5".
    expect(byName(probe, 'on').values).toMatchObject({
      flag: '1',
      amount: '12.5',
      tags: ['a', 'b'],
    })
    expect(byName(probe, 'off').values).toEqual({ name: 'off' })
  })

  test('a reference arrives labelled, in every contract', async () => {
    for (const version of ['v1', 'v2']) {
      const probe = await probeOf(version)
      const on = byName(probe, 'on')
      expect(probe.list.ok!.refs[on.values.company]).toBe('Acme')
      expect(probe.list.ok!.refs[on.ownedBy]).toBeTruthy()
    }
  })

  // A page labels a Select from the options the module holds. Read through the
  // API those options say `text`, so an option that arrives under `label`
  // alone renders as nothing at all.
  test('a Select option carries its wording under the name the module uses', async () => {
    const probe = await probeOf('v2')
    const probes = probe.modules.ok!.find((m: { handle: string }) => m.handle === 'e2e_probes')
    const stage = probes.fields.find((f: { name: string }) => f.name === 'stage')
    expect(stage.options).toEqual([{ value: 'won', text: 'Closed won', label: 'Closed won' }])
  })

  // Silence is the worst answer here: the page draws its headings, stops, and
  // reads as a working app that happens to hold no data.
  test('an app that throws says so to the viewer', async ({ page }) => {
    test.skip(!apps.throws, 'the throwing app was not created')
    await page.goto(`/app/${apps.throws}`)
    const said = byTestId(page, 'custom-app-failure')
    await expect(said).toBeVisible({ timeout: 20000 })
    await expect(said).toContainText('is not a function')
  })

  // A page is told to read the palette through the API and ask for it again at
  // run time. The two have to be the same palette, or the page keeps whatever
  // hex values its author copied in and never follows the instance.
  test('the theme arrives under the names the API uses', async () => {
    const probe = await probeOf('v2')
    const { dark, colors } = probe.theme.ok!

    // The instance's saved palette for the mode the app runs in, as the
    // settings hold it: every colour in it reaches the app under its own name.
    const entry = (Array.isArray(probe.themes) ? probe.themes : []).find(
      (t: any) => t.id === (dark ? 'dark' : 'light'),
    )
    let saved: Record<string, string> = {}
    try {
      saved = entry?.values ? JSON.parse(entry.values) : {}
    } catch {
      saved = {}
    }

    const hex = (v: string) => (v.startsWith('#') ? v : `#${v}`).toLowerCase()
    for (const [name, value] of Object.entries(saved)) {
      expect(colors[name]?.toLowerCase(), name).toBe(hex(value))
    }
    // An instance with nothing saved still hands over the default palette.
    for (const name of ['primary', 'body-bg', 'sidebar-bg']) {
      expect(colors[name], name).toMatch(/^#|^rgb/)
    }
  })

  test('a module the app did not declare is refused by name', async () => {
    const probe = await probeOf('v2')
    expect(probe.undeclared.error).toBe('module "e2e_companies" is not declared for this app')
  })

  // An app changes records only where it was deployed to; a page that declared
  // none is refused before the viewer is asked anything.
  test('an app that declared no writable module changes nothing', async () => {
    const probe = await probeOf('v2')
    expect(probe.create.error).toBe(
      'module "e2e_probes" is not declared as one this app may change',
    )
    expect(probe.dialogs).toBe(0)
  })

  test('the page reaches neither the network nor storage', async () => {
    const probe = await probeOf('v2')
    expect(probe.fetch.ok).toBeUndefined()
    expect(probe.fetch.error).toBeTruthy()
    expect(probe.storage).toBe('SecurityError')
  })

  test('an in-page anchor scrolls, and the app keeps running', async () => {
    test.skip(!apps.links, 'the links app was not created')
    const app = await open(`/app/${apps.links}`)
    await app.locator('#anchor').click()
    await expect
      .poll(() => app.locator('body').evaluate(() => Math.round(scrollY)))
      .toBeGreaterThan(1000)
    await expect(viewer.locator('iframe[srcdoc]')).toHaveCount(1)
  })

  // Each way out gets a second to take effect: what is checked is that nothing
  // happens, which no element on the page announces.
  test('a form, a link the page cancels and a mail link open nothing, and the app keeps running', async () => {
    test.skip(!apps.links, 'the links app was not created')
    const app = await open(`/app/${apps.links}`)
    const tabs = viewer.context().pages().length
    for (const id of ['mail', 'handled', 'submit']) {
      await app.locator(`#${id}`).click()
      await viewer.waitForTimeout(1000)
      await expect(viewer.locator('iframe[srcdoc]'), id).toHaveCount(1)
      await expect(viewer.getByRole('alertdialog'), id).toHaveCount(0)
      if (id === 'handled') await expect(app.locator('#log')).toHaveText('handled')
    }
    expect(viewer.context().pages()).toHaveLength(tabs)
  })

  // Clicks a way out and answers @Human's warning, which names where the link
  // goes: 'stay', 'open', or nothing when the app never asks. The new tab, if
  // one opened.
  async function leaveBy(app: ReturnType<typeof appFrame>, id: string, answer?: 'stay' | 'open') {
    const newTab = () => viewer.context().waitForEvent('page')
    if (!answer) return (await Promise.all([newTab(), app.locator(`#${id}`).click()]))[0]

    const dialog = viewer.getByRole('alertdialog')
    await app.locator(`#${id}`).click()
    await expect(dialog).toContainText(ELSEWHERE)
    await expect(dialog).toContainText(`${NAME}-links`)
    if (answer === 'stay') {
      await dialog.getByRole('button', { name: 'Stay here' }).click()
      return null
    }
    const accept = dialog.getByRole('button', { name: 'Open the link' })
    return (await Promise.all([newTab(), accept.click()]))[0]
  }

  test('a link to another site asks first, and opens in a new tab once agreed', async () => {
    test.skip(!apps.links, 'the links app was not created')
    const app = await open(`/app/${apps.links}`)
    const tabs = viewer.context().pages().length

    expect(await leaveBy(app, 'site', 'stay')).toBeNull()
    await viewer.waitForTimeout(1000)
    expect(viewer.context().pages()).toHaveLength(tabs)

    const tab = await leaveBy(app, 'site', 'open')
    await tab!.waitForURL(ELSEWHERE)
    // The new tab cannot reach back to @Human.
    expect(await tab!.evaluate(() => window.opener)).toBeNull()
    await tab!.close()
    await expect(viewer.locator('iframe[srcdoc]')).toHaveCount(1)
  })

  test('human.open asks the same way, and answers whether the link opened', async () => {
    test.skip(!apps.links, 'the links app was not created')
    const app = await open(`/app/${apps.links}`)
    await app.locator('#opener').waitFor({ timeout: 20000 })

    await leaveBy(app, 'opener', 'stay')
    await expect(app.locator('#log')).toHaveText('opened false')

    const tab = await leaveBy(app, 'opener', 'open')
    await tab!.waitForURL(ELSEWHERE)
    await tab!.close()
    await expect(app.locator('#log')).toHaveText('opened true')
  })

  test('an app that never asks opens a link straight away', async () => {
    test.skip(!apps.quietLinks, 'the quiet links app was not created')
    const app = await open(`/app/${apps.quietLinks}`)
    for (const id of ['site', 'opener']) {
      const tab = await leaveBy(app, id)
      await tab.waitForURL(ELSEWHERE)
      await tab.close()
    }
    await expect(viewer.getByRole('alertdialog')).toHaveCount(0)
  })

  test('an app that does not allow links opens none, and refuses human.open', async () => {
    test.skip(!apps.noLinks, 'the no-links app was not created')
    const app = await open(`/app/${apps.noLinks}`)
    const tabs = viewer.context().pages().length

    await app.locator('#site').click()
    await viewer.waitForTimeout(1000)
    await expect(viewer.getByRole('alertdialog')).toHaveCount(0)
    await expect(viewer.locator('iframe[srcdoc]')).toHaveCount(1)

    await app.locator('#opener').click()
    await expect(app.locator('#log')).toHaveText(/does not allow links/)
    expect(viewer.context().pages()).toHaveLength(tabs)
  })

  test('a link to a page of @Human opens it in @Human, without asking', async () => {
    test.skip(!apps.links, 'the links app was not created')
    const app = await open(`/app/${apps.links}`)
    await app.locator('#human').click()
    await expect(viewer).not.toHaveURL(new RegExp(`/app/${apps.links}`))
    await expect(viewer.getByRole('alertdialog')).toHaveCount(0)
    expect(new URL(viewer.url()).origin).toBe(new URL(BASE_URL).origin)
  })

  // The sandbox saves no file of its own; @Human does it for the app.
  test('an app hands the viewer a file', async () => {
    test.skip(!apps.links, 'the links app was not created')
    const app = await open(`/app/${apps.links}`)
    await app.locator('#download').waitFor({ timeout: 20000 })

    const [download] = await Promise.all([
      viewer.waitForEvent('download', { timeout: 20000 }),
      app.locator('#download').click(),
    ])
    expect(download.suggestedFilename()).toBe('probe.csv')
  })

  test('a page that navigates itself by script is stopped', async () => {
    test.skip(!apps.links, 'the links app was not created')
    await viewer.goto(`/app/${apps.links}`)
    await appFrame(viewer).locator('#scripted').click()
    await expect(viewer.locator('iframe[srcdoc]')).toHaveCount(0)
    await expect(
      viewer.getByText('This app tried to leave the sandbox and was stopped.'),
    ).toBeVisible()
  })

  // A change asks the person first: the dialog belongs to @Human, outside the
  // sandbox, so the app can neither draw it nor answer it.
  async function runWrites(page: Page, answer: RegExp) {
    await page.goto(`/app/${apps.writes}`)
    const dialog = page.getByRole('alertdialog')
    await dialog.waitFor({ timeout: 20000 })
    await dialog.getByRole('button', { name: answer }).click()
    const out = appFrame(page).locator('#out')
    await expect(out).not.toBeEmpty({ timeout: 20000 })
    return JSON.parse(await out.innerText())
  }

  test('with the viewer agreeing, a record is created and changed in place', async ({ page }) => {
    test.skip(!apps.writes, 'the writes app was not created')
    const out = await runWrites(page, /Allow/)

    expect(out.create.ok.record.values).toMatchObject({ name: 'written by the app', flag: true })
    // The update names one field; the rest of the record stays as it was.
    expect(out.update.ok.record.values).toMatchObject({ name: 'written by the app', flag: false })
  })

  test('a refusal stops the change, and a module it may only read is refused', async ({ page }) => {
    test.skip(!apps.writes, 'the writes app was not created')
    const out = await runWrites(page, /Do not allow/)

    expect(out.create.error).toContain('did not agree')
    expect(out.readOnlyModule.error).toBe(
      'module "e2e_companies" is not declared as one this app may change',
    )
  })

  // A form is how anyone builds a form. The sandbox has to let it fire its own
  // submit, or the page renders perfectly and quietly saves nothing.
  test('a form saves through its own submit handler', async ({ page }) => {
    test.skip(!apps.form, 'the form app was not created')
    await page.goto(`/app/${apps.form}`)
    const dialog = page.getByRole('alertdialog')
    await appFrame(page).locator('#form button').click()
    await dialog.waitFor({ timeout: 20000 })
    await dialog.getByRole('button', { name: /^Allow/ }).click()
    const out = appFrame(page).locator('#out')
    await expect(out).not.toBeEmpty({ timeout: 20000 })
    expect(JSON.parse(await out.innerText()).ok).toBeTruthy()
  })

  // Each mode asks as often as it says over two actions, and the change goes
  // through once the viewer agrees.
  for (const [mode, asks] of [
    ['writesNever', 0],
    ['writesOnce', 1],
    ['writesAlways', 2],
    ['deletesNever', 0],
    ['deletesOnce', 1],
    ['deletesAlways', 2],
  ] as const) {
    test(`${mode} asks ${asks} times over two actions`, async () => {
      await viewer.goto(`/app/${apps[mode]}`)
      const frame = appFrame(viewer)
      const button = frame.locator(mode.startsWith('writes') ? '#create' : '#delete')
      const dialog = viewer.getByRole('alertdialog')
      let asked = 0
      for (const nth of [1, 2]) {
        await button.click()
        const done = frame.locator('#log', { hasText: `${nth}:` })
        // The question is outside the frame and the log inside it, so the
        // two are polled rather than combined into one locator.
        await expect
          .poll(async () => (await dialog.isVisible()) || (await done.isVisible()))
          .toBe(true)
        if (await dialog.isVisible()) {
          asked++
          await dialog.getByRole('button').last().click()
        }
        await expect(done).toHaveText(`${nth}:done`)
      }
      expect(asked).toBe(asks)
    })
  }
})
