// Build › Custom apps, end to end on a throwaway draft project made through
// the API: a Tickets module with two records, the default End user role and an
// end-user holding it. One custom app is built with the project MCP tools,
// another through REST in the project. Cards name the modules an app reads,
// one opens in the app view rendering the records, and Disable / Enable takes
// one out of the menu and back; there is no Link or Unlink. The Permissions
// matrix lists each app, and granting Open (with App access and Records View)
// lets the end-user open it. The published pass sets the project live in this
// checkout's database: no New or Disable, and REST and MCP writes are refused;
// a revision branched from it carries the apps onto its own namespace.
//
// Run: node dev/agent/drive.mjs dev/agent/checks/console/custom-app.mjs
import { execFileSync } from 'node:child_process'
import { checkDir } from './_state.mjs'
import { mkdirSync, readFileSync } from 'node:fs'
import { fileURLToPath } from 'node:url'
import { after, check, drive } from '../../drive.mjs'
import { stack } from '../../stack.mjs'
import { api, deleteAfter, holds, throwawayProject, tid } from './_shared.mjs'

const SHOTS = checkDir('custom-app')
mkdirSync(SHOTS, { recursive: true })
const AGENT = fileURLToPath(new URL('../../', import.meta.url))
const ENV = fileURLToPath(new URL('../../../../server/.env', import.meta.url))
const DSN = readFileSync(ENV, 'utf8')
  .match(/^DB_DSN=(.*)$/m)?.[1]
  .trim()
const { HUMAN_API, HUMAN_WEBAPP } = stack()

const STAMP = Date.now().toString(36)
const HANDLE = `capp${STAMP}`
const PASSWORD = `Capp-Passw0rd!${STAMP}`
const S = {}
const madeUsers = []
// Applications the suite made (copies included), deleted after it.
const madeApps = new Set()

const shot = (page, name) => page.raw.screenshot({ path: `${SHOTS}/${name}.png`, fullPage: true })

const setStatus = status =>
  execFileSync('psql', [
    DSN,
    '-tAc',
    `update projects set status='${status}' where id=${S.projectID}`,
  ])

const userToken = () => {
  const out = execFileSync(
    'bash',
    [
      '-c',
      'source "$0/common.sh" && server_cli auth jwt "$1" --scope profile --scope api 2>&1',
      AGENT,
      S.email,
    ],
    { encoding: 'utf8' },
  )
  return out.match(/ey[\w-]+\.[\w-]+\.[\w-]+/)?.[0] || ''
}

const asUser = async (method, path) => {
  const res = await fetch(`${HUMAN_API}${path}`, {
    method,
    headers: { Authorization: `Bearer ${S.token}` },
  })
  const text = await res.text()
  try {
    const out = JSON.parse(text)
    return out.error ? { error: out.error.message } : { response: out.response }
  } catch {
    return { error: text.split('\n')[0] }
  }
}

const refusal = (method, path, body) => {
  try {
    api(method, path, body)
    return 'accepted'
  } catch (err) {
    return `${err.stdout || ''} ${err.message}`
  }
}

/** One project MCP tool call: the parsed result, or the error text. */
const mcp = (tool, args) => {
  try {
    const out = execFileSync('python3', [`${AGENT}mcp.py`, 'call', tool, JSON.stringify(args)], {
      encoding: 'utf8',
      stdio: ['ignore', 'pipe', 'pipe'],
    })
    try {
      return { result: JSON.parse(out) }
    } catch {
      return { error: out }
    }
  } catch (err) {
    return { error: `${err.stdout || ''} ${err.message}` }
  }
}

// A page listing the Tickets records' titles through the bridge.
const SOURCE = `<!doctype html>
<html><body>
<h1>Ticket board</h1>
<p id="mode"></p>
<ul id="out"></ul>
<script>
window.SAMPLE = { 'records.list': function () { return { records: [], refs: {}, nextPageCursor: null } } };
async function main() {
  var live = await window.human.ready
  document.getElementById('mode').textContent = live ? 'live data' : 'sample data'
  var res = await window.human.records.list({ module: 'tickets' })
  var out = document.getElementById('out')
  res.records.forEach(function (r) {
    var li = document.createElement('li')
    li.textContent = r.values.title
    out.appendChild(li)
  })
}
main().catch(function (e) { document.getElementById('mode').textContent = 'failed: ' + e.message })
</script>
</body></html>`

const url = (section, projectID = S.projectID) => `/projects/${projectID}/build/${section}`

const cell = (row, roleID = S.roleID) => tid(`perm-cell-${row}-${roleID}`)
const stateIs = (page, row, want) =>
  holds(page, ([s, w]) => document.querySelector(s)?.dataset.state === w, [cell(row), want])

const openMatrix = async page => {
  await page.open(url('permissions'), { until: tid('perm-matrix') })
  await holds(page, () => !document.querySelector('[data-test-id="perm-tracing"]'))
}

const toggle = async (page, row, want) => {
  await page.raw.locator(cell(row)).click()
  return stateIs(page, row, want)
}

/** The text of the app view's frame (whichever frame renders the page)
 *  once it lists `want`, or '' after 20s. */
const frameText = async (p, want) => {
  const until = Date.now() + 20000
  while (Date.now() < until) {
    for (const f of p.frames()) {
      if (f === p.mainFrame()) continue
      const text = await f.evaluate(() => document.body?.innerText || '').catch(() => '')
      if (text.includes(want)) return text.replace(/\s+/g, ' ')
    }
    await p.waitForTimeout(250)
  }
  return ''
}

drive('a draft project with records, an end-user and two custom apps', async () => {
  const project = api('POST', '/system/projects', {
    status: 'draft',
    handle: HANDLE,
    meta: { short: `Custom app drive ${STAMP}`, icon: 'pi pi-folder', color: 'blue' },
  })
  S.projectID = String(project.projectID)
  deleteAfter(S.projectID)
  S.namespaceID = String(project.config.namespaceID)
  const ns = S.namespaceID

  const mod = api('POST', `/compose/namespace/${ns}/module/`, {
    name: 'Tickets',
    handle: 'tickets',
    meta: {},
    fields: [{ name: 'title', kind: 'String', label: 'Title' }],
  })
  S.moduleID = String(mod.moduleID)
  for (const title of ['Printer jammed', 'Badge expired']) {
    api('POST', `/compose/namespace/${ns}/module/${S.moduleID}/record/`, {
      values: [{ name: 'title', value: title }],
    })
  }

  // Built with the project tools: the app joins the project and reads its namespace.
  const made = mcp('system_project_application_create', {
    projectID: S.projectID,
    name: `Ticket board ${STAMP}`,
    enabled: true,
    unify: JSON.stringify({ listed: true }),
  })
  S.mcpAppID = String(made.result?.applicationID || '')
  if (S.mcpAppID) madeApps.add(S.mcpAppID)
  check('the project tool creates a custom app', !!S.mcpAppID, made.error)
  const stored = mcp('system_project_application_source_set', {
    projectID: S.projectID,
    application: S.mcpAppID,
    source: SOURCE,
    modules: JSON.stringify(['tickets']),
  })
  check('the project tool stores its source', !!stored.result?.hash, stored.error)
  const viaMcp = api('GET', `/system/application/${S.mcpAppID}`)
  check(
    'it belongs to the project and reads its namespace',
    viaMcp.projectID === S.projectID &&
      viaMcp.unify?.kind === 'custom' &&
      viaMcp.sourceMeta?.namespaceID === S.namespaceID &&
      viaMcp.sourceMeta?.namespace === HANDLE,
    JSON.stringify(viaMcp),
  )

  // Built through REST in the project, declaring its namespace.
  const own = api('POST', '/system/application/', {
    projectID: S.projectID,
    name: `Aging tickets ${STAMP}`,
    enabled: true,
    unify: { kind: 'custom', listed: true },
  })
  S.appID = String(own.applicationID)
  madeApps.add(S.appID)
  api('PUT', `/system/application/${S.appID}/source`, {
    source: SOURCE,
    namespace: HANDLE,
    modules: ['tickets'],
    writes: ['tickets'],
  })

  S.roleID = String(api('GET', `/system/roles/?projectID=${S.projectID}`).set[0].roleID)
  S.email = `capp-${STAMP}@example.test`
  S.userID = String(
    api('POST', `/system/projects/${S.projectID}/end-users`, {
      projectID: S.projectID,
      name: 'Casey Custom',
      email: S.email,
      roleIDs: [S.roleID],
      privacyNoticeAccepted: true,
    }).userID,
  )
  madeUsers.push(S.userID)
  api('POST', `/system/users/${S.userID}/password`, { password: PASSWORD })
  S.token = userToken()
  check(
    'project, module, role, end-user and apps',
    Object.values(S).every(Boolean),
    JSON.stringify(S),
  )
})

drive('the section lists both apps, with New app and no Link', async page => {
  await page.open(url('customApp'), { until: tid('ca-grid') })
  check(
    'both apps are cards',
    (await page.raw.locator(tid(`ca-card-${S.mcpAppID}`)).isVisible()) &&
      (await page.raw.locator(tid(`ca-card-${S.appID}`)).isVisible()),
  )
  check('the count', (await page.text(tid('ca-counts'))) === '2 custom apps')
  check('New app is offered', await page.raw.locator(tid('ca-new')).isVisible())
  check('no Link', !(await page.raw.locator(tid('ca-link')).count()))
  check('no Unlink', !(await page.raw.locator(tid('ca-card-unlink')).count()))
  await shot(page, '01-register')

  const card = tid(`ca-card-${S.appID}`)
  check('the linked app is a card', await page.raw.locator(card).isVisible())
  check(
    'the card names the module it reads and changes',
    (await page.text(`${card} ${tid('ca-card-module-tickets')}`)) === 'Tickets (reads and changes)',
  )
  check(
    'the card says when its source changed',
    (await page.text(`${card} ${tid('ca-card-updated')}`)).startsWith('Source changed'),
  )
  check(
    'the app is the project’s',
    api('GET', `/system/application/${S.appID}`).projectID === S.projectID,
  )
  await shot(page, '02-cards')
})

drive('a card opens the app view, which renders the records', async page => {
  await page.open(url('customApp'), { until: tid(`ca-card-${S.appID}`) })
  const [tab] = await Promise.all([
    page.raw.context().waitForEvent('page'),
    page.raw.locator(`${tid(`ca-card-${S.appID}`)} ${tid('ca-card-open')}`).click(),
  ])
  // A fresh tab passes through the auth handshake first.
  const seen = [tab.url()]
  tab.on('framenavigated', f => f === tab.mainFrame() && seen.push(f.url()))
  const text = await frameText(tab, 'Printer jammed')
  seen.push(tab.url())
  check(
    'a new tab on /app/<id>',
    seen.some(u => new URL(u).pathname.endsWith(`/app/${S.appID}`)),
    seen.join(' '),
  )
  check(
    'the app lists the records, live',
    text.includes('live data') && text.includes('Printer jammed') && text.includes('Badge expired'),
    text,
  )
  await tab.screenshot({ path: `${SHOTS}/03-app-view.png` })
  await tab.close()
})

drive(
  'the editor saves on its header, asks before dropping a change, and keeps to the pane width',
  async page => {
    await page.raw.setViewportSize({ width: 1600, height: 900 })
    const at = `${url('customApp')}?panel=${S.appID}`
    await page.open(at, { until: tid('ca-name') })
    check('one header band', (await page.raw.locator(tid('pane-header')).count()) === 0)
    check('Save waits for a change', await page.raw.locator(tid('ca-save')).isDisabled())
    const body = await page.raw.locator(`${tid('ca-body')} [data-panel-body-main]`).boundingBox()
    check(
      'the form keeps to the 1392px panel column',
      !!body && body.width <= 1392,
      JSON.stringify(body),
    )

    const was = (await page.raw.locator(tid('ca-description')).textContent()).trim()
    await page.fill(tid('ca-description'), 'Tickets for the front desk')
    check('Save is on', !(await page.raw.locator(tid('ca-save')).isDisabled()))
    await page.click(tid('panel-back'), { until: tid('leave-discard') })
    await page.raw.locator(tid('leave-keep')).click()
    check('kept editing', new URL(page.raw.url()).searchParams.get('panel') === S.appID)

    await page.click(tid('ca-save'))
    await page.raw
      .locator(`${tid('panel-status')}[data-status="saved"]`)
      .waitFor({ timeout: 10000 })
    check(
      'the description is the second line',
      (await page.text(tid('panel-subtitle'))).trim() === 'Tickets for the front desk',
    )
    check(
      'stored',
      api('GET', `/system/application/${S.appID}`).meta?.description ===
        'Tickets for the front desk',
    )
    // An empty fill on the Markdown editor can select its text and leave it.
    if (was) await page.fill(tid('ca-description'), was)
    else {
      await page.raw.locator(tid('ca-description')).click()
      await page.raw.keyboard.press('ControlOrMeta+a')
      await page.raw.keyboard.press('Backspace')
    }
    await page.click(tid('ca-save'))
    await page.raw
      .locator(`${tid('panel-status')}[data-status="saved"]`)
      .waitFor({ timeout: 10000 })
    await page.click(tid('panel-back'), { until: tid('ca-grid') })
    check(
      'back without a prompt once saved',
      (await page.raw.locator('.p-confirmdialog').count()) === 0,
    )

    await page.open(`${url('customApp')}?panel=1`, { until: tid('panel-missing') })
    check(
      'a missing app keeps the back arrow',
      (await page.raw.locator(tid('panel-back')).count()) === 1,
    )
    await page.click(tid('panel-back'), { until: tid('ca-grid') })
  },
)

drive('Disable takes an app out of the menu, and Enable puts it back', async page => {
  await page.open(url('customApp'), { until: tid(`ca-card-${S.mcpAppID}`) })
  const card = tid(`ca-card-${S.mcpAppID}`)
  await page.click(`${card} ${tid('ca-card-toggle')}`)
  check(
    'the card says Disabled',
    await holds(
      page,
      s => document.querySelector(s)?.textContent.trim() === 'Disabled',
      `${card} ${tid('ca-card-status')}`,
    ),
  )
  check('the server disabled it', !api('GET', `/system/application/${S.mcpAppID}`).enabled)
  check(
    'it stays in the project',
    api('GET', `/system/application/${S.mcpAppID}`).projectID === S.projectID,
  )
  await page.click(`${card} ${tid('ca-card-toggle')}`)
  check(
    'the card says Enabled again',
    await holds(
      page,
      s => document.querySelector(s)?.textContent.trim() === 'Enabled',
      `${card} ${tid('ca-card-status')}`,
    ),
  )
  check('the server enabled it', !!api('GET', `/system/application/${S.mcpAppID}`).enabled)
})

drive('the end-user opens the app once Open is granted', async page => {
  const before = await asUser('GET', `/system/application/${S.appID}/source`)
  check('the source is refused before', !!before.error, JSON.stringify(before))

  await openMatrix(page)
  const groups = await page.raw.$$eval('[data-test-id^="perm-group-"]', els =>
    els.map(e => e.dataset.testId.replace('perm-group-', '')),
  )
  check('a Custom apps group, last', groups.at(-1) === 'customApps', groups.join())
  const row = `customApp:${S.appID}`
  check(
    'one row per app',
    (await page.raw.locator(tid(`perm-row-customApp:${S.mcpAppID}`)).count()) === 1 &&
      (await page.text(`${tid(`perm-row-${row}`)} ${tid('perm-row-name')}`)) ===
        `Aging tickets ${STAMP}`,
  )
  check('denied at first', await stateIs(page, row, 'deny'))
  check('Open allowed', await toggle(page, row, 'allow'))
  check('App access allowed', await toggle(page, 'app', 'allow'))
  check('Records View allowed', await toggle(page, `module:${S.moduleID}`, 'allow'))
  const rules = api(
    'GET',
    `/system/permissions/${S.roleID}/rules?resource=${encodeURIComponent(`corteza::system:application/${S.appID}`)}`,
  )
  check(
    'read and access on the app',
    rules
      .map(r => `${r.operation}:${r.access}`)
      .sort()
      .join() === 'access:allow,read:allow',
    JSON.stringify(rules),
  )
  await shot(page, '04-permissions')

  const source = await asUser('GET', `/system/application/${S.appID}/source`)
  check(
    'the end-user reads the source',
    !!source.response?.source,
    JSON.stringify(source).slice(0, 300),
  )

  const context = await page.raw
    .context()
    .browser()
    .newContext({ viewport: { width: 1440, height: 900 } })
  const p = await context.newPage()
  try {
    await p.goto(`${HUMAN_WEBAPP}/app/${S.appID}`)
    await p.waitForURL(/\/auth\//, { timeout: 20000 })
    await p.locator('input[name="email"]').waitFor({ timeout: 30000 })
    await p.fill('input[name="email"]', S.email)
    if (!(await p.locator('input[name="password"]').count())) await p.click('button[type="submit"]')
    await p.fill('input[name="password"]', PASSWORD)
    await p.click('button[type="submit"]')
    await p.waitForURL(u => !u.href.includes('/auth/'), { timeout: 20000 })
    const text = await frameText(p, 'Printer jammed')
    check(
      'the end-user sees the records in the app',
      text.includes('Printer jammed') && text.includes('Badge expired'),
      `${p.url()} ${text}`,
    )
    check('the app view stays where it was opened', p.url().endsWith(`/app/${S.appID}`), p.url())
    await p.screenshot({ path: `${SHOTS}/05-end-user.png` })
  } finally {
    await context.close()
  }
})

drive('a published version shows no New or Disable and refuses writes', async page => {
  check('the database is reachable', !!DSN)
  setStatus('active')
  try {
    await page.open(url('customApp'), { until: tid(`ca-card-${S.appID}`) })
    check('read-only note', await page.raw.locator(tid('read-only-note')).isVisible())
    check('no New app', !(await page.raw.locator(tid('ca-new')).count()))
    check('no Disable', !(await page.raw.locator(tid('ca-card-toggle')).count()))
    await shot(page, '06-published')

    const unlink = refusal('DELETE', `/system/application/${S.appID}/project`)
    check('REST unlink refused', /read-only|projectLocked/.test(unlink), unlink)
    const update = refusal('PUT', `/system/application/${S.appID}`, { name: 'Renamed' })
    check('REST update refused', /read-only|projectLocked/.test(update), update)
    const source = refusal('PUT', `/system/application/${S.appID}/source`, {
      source: SOURCE,
      namespace: HANDLE,
      modules: ['tickets'],
    })
    check('REST source refused', /read-only|projectLocked/.test(source), source)
    const viaMcp = mcp('system_project_application_update', {
      projectID: S.projectID,
      application: S.appID,
      name: 'Renamed',
    })
    check('the project tool refuses too', !!viaMcp.error, JSON.stringify(viaMcp))
    check(
      'the app is unchanged',
      api('GET', `/system/application/${S.appID}`).name === `Aging tickets ${STAMP}`,
    )

    const rev = api('POST', `/system/projects/${S.projectID}/revision`)
    S.revisionID = String(rev.projectID)
    deleteAfter(S.revisionID)
    const copies = api('GET', `/system/application/?projectID=${S.revisionID}&limit=10`).set
    for (const c of copies) madeApps.add(String(c.applicationID))
    const copy = copies.find(c => c.name === `Aging tickets ${STAMP}`)
    const revMod = api('GET', `/compose/namespace/${rev.config.namespaceID}/module/?limit=10`)
      .set[0]
    check('the draft holds a copy of each app', copies.length === 2, JSON.stringify(copies))
    check(
      'the copy reads the draft’s namespace and module',
      copy &&
        copy.applicationID !== S.appID &&
        !copy.enabled &&
        copy.sourceMeta?.namespaceID === String(rev.config.namespaceID) &&
        copy.sourceMeta?.namespace === `${HANDLE}-rev1` &&
        copy.sourceMeta?.moduleIDs?.tickets === String(revMod.moduleID),
      JSON.stringify(copy),
    )
    await page.open(url('customApp', S.revisionID), {
      until: tid(`ca-card-${copy?.applicationID}`),
    })
    check(
      'the draft lists the copies with New app',
      (await page.raw.locator('[data-test-id^="ca-card-"][role="button"]').count()) === 2 &&
        (await page.raw.locator(tid('ca-new')).isVisible()),
    )
    await shot(page, '07-revision')
  } finally {
    setStatus('draft')
  }
})

drive('a version with no custom apps says how they are made', async page => {
  const bare = throwawayProject(`Custom app bare ${STAMP}`)
  await page.open(url('customApp', bare.projectID), { until: tid('ca-empty') })
  const text = await page.text(tid('ca-empty'))
  check(
    'the empty state says in plain words that Claude builds them',
    text.includes('This version has no custom apps yet.') &&
      text.includes('that Claude builds for you') &&
      !text.includes('MCP') &&
      !text.includes('custom_app'),
    text,
  )
  const box = await page.raw.locator(`${tid('ca-empty')} [data-empty-part="message"]`).boundingBox()
  const outer = await page.raw.locator(tid('ca-empty')).boundingBox()
  check(
    'the empty state is centred',
    Math.abs(box.x - outer.x - (outer.x + outer.width - box.x - box.width)) < 4,
    JSON.stringify({ box, outer }),
  )
  check(
    'New app, and no Link',
    (await page.raw.locator(tid('ca-new')).count()) === 1 &&
      !(await page.raw.locator(tid('ca-link')).count()),
  )
})

after('delete the custom apps and end-users', () => {
  if (process.env.DRIVE_KEEP) return
  for (const id of madeApps) {
    // A project app can be deleted only while its version is a draft; the
    // project delete runs after, so unlink first.
    try {
      api('DELETE', `/system/application/${id}/project`)
    } catch {}
    api('DELETE', `/system/application/${id}`)
  }
  for (const id of madeUsers) api('DELETE', `/system/users/${id}`)
  check(
    'the apps and end-users are deleted',
    [...madeApps].every(id => !!api('GET', `/system/application/${id}`).deletedAt) &&
      madeUsers.every(id => !!api('GET', `/system/users/${id}`).deletedAt),
  )
})
