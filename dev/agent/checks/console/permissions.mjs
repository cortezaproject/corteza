// Build › Permissions, end to end on a throwaway draft project made through
// the API: a Tickets module with two records, a list page, an agent, a TAQ,
// the default End user role and an end-user holding it. The matrix grants
// App access, Records View and Page View; the end-user then signs in and sees
// the records, through the API and in the browser. Revoking View refuses
// them; a fold changed through the API shows as Partial; Create and Edit
// share their field writes. The server refuses a rule outside the project.
// The published pass sets the project live in this checkout's database: the
// matrix is read only and rule writes are refused. A revision branched from
// it carries the role's permissions, live at once. A version with no end-user
// role points to End-user roles.
//
// Run: node dev/agent/drive.mjs dev/agent/checks/console/permissions.mjs
import { execFileSync } from 'node:child_process'
import { mkdirSync, readFileSync, writeFileSync } from 'node:fs'
import { fileURLToPath } from 'node:url'
import { after, check, drive } from '../../drive.mjs'
import { stack } from '../../stack.mjs'
import { api, deleteAfter, gone, holds, still, throwawayProject, tid } from './_shared.mjs'

const SHOTS = fileURLToPath(new URL('../../.state/console-checks/perm', import.meta.url))
mkdirSync(SHOTS, { recursive: true })
const AGENT = fileURLToPath(new URL('../../', import.meta.url))
const ENV = fileURLToPath(new URL('../../../../server/.env', import.meta.url))
const DSN = readFileSync(ENV, 'utf8')
  .match(/^DB_DSN=(.*)$/m)?.[1]
  .trim()
const { HUMAN_API, HUMAN_WEBAPP } = stack()

const STAMP = Date.now().toString(36)
const HANDLE = `perm${STAMP}`
const PASSWORD = `Perm-Passw0rd!${STAMP}`
const S = {}
// End-users the suite made, deleted after it.
const madeUsers = []

const shot = (page, name) => page.raw.screenshot({ path: `${SHOTS}/${name}.png`, fullPage: true })

const setStatus = status =>
  execFileSync('psql', [
    DSN,
    '-tAc',
    `update projects set status='${status}' where id=${S.projectID}`,
  ])

// A token for the end-user, minted by the server CLI the way token.sh mints
// the agent's.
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

/** One call as the end-user: the response, or the error message. */
const asUser = async (method, path, body) => {
  const res = await fetch(`${HUMAN_API}${path}`, {
    method,
    headers: { Authorization: `Bearer ${S.token}`, 'Content-Type': 'application/json' },
    body: body ? JSON.stringify(body) : undefined,
  })
  const text = await res.text()
  try {
    const out = JSON.parse(text)
    return out.error ? { error: out.error.message } : { response: out.response }
  } catch {
    return { error: text.split('\n')[0] }
  }
}

/** The API error a call is refused with, or 'accepted'. */
const refusal = (method, path, body) => {
  try {
    api(method, path, body)
    return 'accepted'
  } catch (err) {
    return `${err.stdout || ''} ${err.message}`
  }
}

const cell = (row, roleID = S.roleID) => tid(`perm-cell-${row}-${roleID}`)
const stateOf = (page, row) => page.raw.locator(cell(row)).getAttribute('data-state')
const stateIs = (page, row, want) =>
  holds(page, ([s, w]) => document.querySelector(s)?.dataset.state === w, [cell(row), want])

const ROW = {}
const url = (projectID = S.projectID) => `/projects/${projectID}/build/permissions`

// Opens the matrix and waits until every cell has been read.
const openMatrix = async (page, projectID) => {
  await page.open(url(projectID), { until: tid('perm-matrix') })
  await holds(page, () => !document.querySelector('[data-test-id="perm-tracing"]'))
}

const toggle = async (page, row, want) => {
  await page.raw.locator(cell(row)).click()
  return stateIs(page, row, want)
}

const pickVerb = (page, verb) => page.click(tid(`perm-verb-${verb}`))

const tooltipOf = async (page, sel) => {
  await page.raw.mouse.move(0, 0)
  await gone(page, '.p-tooltip')
  await page.raw.locator(sel).hover()
  const tip = page.raw.locator('.p-tooltip').first()
  await tip.waitFor({ timeout: 5000 }).catch(() => {})
  const out = ((await tip.textContent().catch(() => '')) || '').trim()
  await page.raw.mouse.move(0, 0)
  return out
}

const roleRules = (component, resource) =>
  api('GET', `/${component}/permissions/${S.roleID}/rules?resource=${encodeURIComponent(resource)}`)

drive('a draft project with records, a page, an agent, a TAQ and an end-user', async () => {
  const project = api('POST', '/system/projects', {
    status: 'draft',
    handle: HANDLE,
    meta: { short: `Permissions drive ${STAMP}`, icon: 'pi pi-folder', color: 'blue' },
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

  const spec = `${SHOTS}/pages.json`
  writeFileSync(
    spec,
    JSON.stringify({
      pages: [
        {
          handle: 'tickets_list',
          title: 'Ticket desk',
          visible: true,
          weight: 0,
          blocks: [
            {
              kind: 'RecordList',
              title: 'All tickets',
              xywh: [0, 0, 48, 40],
              options: { module: 'tickets', fields: [] },
            },
          ],
        },
      ],
    }),
  )
  execFileSync('python3', [`${AGENT}pagebuild.py`, HANDLE, spec], { encoding: 'utf8' })
  S.pageID = String(api('GET', `/compose/namespace/${ns}/page/?limit=10`).set[0].pageID)

  S.agentID = String(
    api('POST', '/system/agents', {
      projectID: S.projectID,
      handle: `helper_${STAMP}`,
      status: 'inactive',
      meta: { short: 'Helper' },
    }).agentID,
  )
  S.taqID = String(
    api('POST', '/automation/ng-automation/', {
      projectID: S.projectID,
      handle: `notify_${STAMP}`,
      meta: { short: 'Notify' },
      enabled: false,
      steps: [],
      paths: [],
    }).automationID,
  )

  S.roleID = String(api('GET', `/system/roles/?projectID=${S.projectID}`).set[0].roleID)
  S.email = `perm-${STAMP}@example.test`
  S.userID = String(
    api('POST', `/system/projects/${S.projectID}/end-users`, {
      projectID: S.projectID,
      name: 'Pat Permission',
      email: S.email,
      roleIDs: [S.roleID],
      privacyNoticeAccepted: true,
    }).userID,
  )
  madeUsers.push(S.userID)
  api('POST', `/system/users/${S.userID}/password`, { password: PASSWORD })
  S.token = userToken()

  Object.assign(ROW, {
    app: 'app',
    module: `module:${S.moduleID}`,
    page: `page:${S.pageID}`,
    agent: `agent:${S.agentID}`,
    taq: `taq:${S.taqID}`,
  })
  check(
    'project, module, page, agent, TAQ, role and end-user',
    Object.values(S).every(Boolean),
    JSON.stringify(S),
  )
})

drive('before anything is granted the end-user reaches nothing', async () => {
  const ns = await asUser('GET', '/compose/namespace/?limit=10')
  check('namespaces refused', /not allowed/.test(ns.error || ''), JSON.stringify(ns))
  const recs = await asUser(
    'GET',
    `/compose/namespace/${S.namespaceID}/module/${S.moduleID}/record/`,
  )
  check('records refused', /not allowed/.test(recs.error || ''), JSON.stringify(recs))
  const taq = await asUser('POST', `/automation/ng-automation/${S.taqID}/exec`, {})
  check(
    'the TAQ is refused on read',
    /not allowed to read this ngAutomation|permission to view this TAQ/.test(taq.error || ''),
    JSON.stringify(taq),
  )
})

drive('the matrix lists the role and every resource, all denied', async page => {
  await openMatrix(page)
  check('the role is a column', (await page.text(tid(`perm-role-${S.roleID}`))) === 'End user')
  const groups = await page.raw.$$eval('[data-test-id^="perm-group-"]', els =>
    els.map(e => e.dataset.testId.replace('perm-group-', '')),
  )
  check('groups in order', groups.join() === 'app,records,pages,agents,automations', groups.join())
  const legend = await page.raw.$$eval('[data-test-id^="perm-legend-"]', els =>
    els.map(e => e.textContent.trim()),
  )
  check('legend', legend.join() === 'Allowed,Denied,Partial,Unknown', legend.join())
  for (const [name, row] of Object.entries(ROW)) {
    check(`${name} denied`, (await stateOf(page, row)) === 'deny', await stateOf(page, row))
  }
  check(
    'a denied cell says what a click does',
    (await tooltipOf(page, cell(ROW.module))) === 'Denied — click to allow',
  )
  for (const verb of ['create', 'edit', 'delete']) {
    await pickVerb(page, verb)
    check(`records ${verb} denied`, await stateIs(page, ROW.module, 'deny'))
    check(
      `the page row keeps its one capability under ${verb}`,
      (await page.text(`${tid(`perm-row-${ROW.page}`)} ${tid('perm-row-verb')}`)) === 'View',
    )
  }
  await page.click(`${tid(`perm-row-${ROW.module}`)} ${tid('perm-row-ops-toggle')}`)
  const ops = await page.text(`${tid(`perm-row-${ROW.module}`)} ${tid('perm-row-ops')}`)
  check(
    'the row says which permissions it writes',
    ops.includes('delete on corteza::compose:record/') && ops.endsWith('/*'),
    ops,
  )
  await shot(page, '01-denied')
})

drive('App access, Records View and Page View are granted from the matrix', async page => {
  await openMatrix(page)
  check('app access allowed', await toggle(page, ROW.app, 'allow'))
  check('records view allowed', await toggle(page, ROW.module, 'allow'))
  check('page view allowed', await toggle(page, ROW.page, 'allow'))
  check(
    'an allowed cell says what a click does',
    (await tooltipOf(page, cell(ROW.page))) === 'Allowed — click to deny',
  )

  const ns = S.namespaceID
  const field = roleRules('compose', `corteza::compose:module-field/${ns}/${S.moduleID}/*`)
  check(
    'field values readable, one rule',
    field.length === 1 && field[0].operation === 'record.value.read' && field[0].access === 'allow',
    JSON.stringify(field),
  )
  const apps = api('GET', '/system/application/?limit=100').set
  const entry = apps.find(a => a.unify?.url === 'compose/')
  const app = roleRules('system', `corteza::system:application/${entry.applicationID}`)
  check(
    'the Namespaces app opens',
    app
      .map(r => r.operation)
      .sort()
      .join() === 'access,read',
    JSON.stringify(app),
  )

  await page.open(url(), { until: tid('perm-matrix') })
  await holds(page, () => !document.querySelector('[data-test-id="perm-tracing"]'))
  for (const row of [ROW.app, ROW.module, ROW.page]) {
    check(`${row} allowed after a reload`, (await stateOf(page, row)) === 'allow')
  }
  check('the agent still denied', (await stateOf(page, ROW.agent)) === 'deny')
  await shot(page, '02-granted')
})

drive('the end-user lists the records through the API', async () => {
  const recs = await asUser(
    'GET',
    `/compose/namespace/${S.namespaceID}/module/${S.moduleID}/record/?limit=10`,
  )
  const titles = (recs.response?.set || []).flatMap(r => r.values.map(v => v.value)).sort()
  check(
    'both records with their values',
    titles.join() === 'Badge expired,Printer jammed',
    JSON.stringify(recs),
  )
  const pages = await asUser('GET', `/compose/namespace/${S.namespaceID}/page/?limit=10`)
  check('the page is listed', (pages.response?.set || []).length === 1, JSON.stringify(pages))
})

drive('the end-user signs in and the namespace page lists the records', async page => {
  const context = await page.raw
    .context()
    .browser()
    .newContext({ viewport: { width: 1440, height: 900 } })
  const p = await context.newPage()
  try {
    await p.goto(`${HUMAN_WEBAPP}/compose/namespace/${HANDLE}/pages/${S.pageID}`)
    await p.waitForURL(/\/auth\//, { timeout: 20000 })
    await p.locator('input[name="email"]').waitFor({ timeout: 30000 })
    await p.fill('input[name="email"]', S.email)
    if (!(await p.locator('input[name="password"]').count())) await p.click('button[type="submit"]')
    await p.fill('input[name="password"]', PASSWORD)
    await p.click('button[type="submit"]')
    await p.waitForURL(u => !u.href.includes('/auth/'), { timeout: 20000 })
    const listed = await p
      .waitForFunction(() => document.body.innerText.includes('Badge expired'), null, {
        timeout: 20000,
      })
      .then(
        () => true,
        () => false,
      )
    check(
      'the page lists the records',
      listed && (await p.locator('body').innerText()).includes('Printer jammed'),
    )
    check('the page stays where it was opened', p.url().includes(`/pages/${S.pageID}`), p.url())
    await p.screenshot({ path: `${SHOTS}/03-end-user.png` })
  } finally {
    await context.close()
  }
})

drive('revoking Records View refuses the records', async page => {
  await openMatrix(page)
  check('records view denied', await toggle(page, ROW.module, 'deny'))
  const left = roleRules('compose', `corteza::compose:module/${S.namespaceID}/${S.moduleID}`)
  check('no rule left on the module', left.length === 0, JSON.stringify(left))
  const recs = await asUser(
    'GET',
    `/compose/namespace/${S.namespaceID}/module/${S.moduleID}/record/`,
  )
  check('records refused', /not allowed/.test(recs.error || ''), JSON.stringify(recs))
  check(
    'the page still opens',
    !(await asUser('GET', `/compose/namespace/${S.namespaceID}/page/${S.pageID}`)).error,
  )
})

drive('one folded permission changed through the API shows as Partial', async page => {
  api('PATCH', `/compose/permissions/${S.roleID}/rules`, {
    rules: [
      {
        resource: `corteza::compose:record/${S.namespaceID}/${S.moduleID}/*`,
        operation: 'read',
        access: 'allow',
      },
    ],
  })
  await openMatrix(page)
  check('records view partial', (await stateOf(page, ROW.module)) === 'partial')
  check(
    'partial says a click allows all of it',
    (await tooltipOf(page, cell(ROW.module))) === 'Partly allowed — click to allow all of it',
  )
  check('a click allows all of it', await toggle(page, ROW.module, 'allow'))
  await shot(page, '04-partial-then-allowed')
})

drive('Create and Edit share their field writes', async page => {
  await openMatrix(page)
  await pickVerb(page, 'edit')
  check('edit allowed', await toggle(page, ROW.module, 'allow'))
  await pickVerb(page, 'create')
  check('create allowed', await toggle(page, ROW.module, 'allow'))
  check('create denied again', await toggle(page, ROW.module, 'deny'))
  await pickVerb(page, 'edit')
  check('edit is still allowed', (await stateOf(page, ROW.module)) === 'allow')
  const values = roleRules(
    'compose',
    `corteza::compose:module-field/${S.namespaceID}/${S.moduleID}/*`,
  )
  check(
    'field values are still writable',
    values.some(r => r.operation === 'record.value.update' && r.access === 'allow'),
    JSON.stringify(values),
  )
})

drive('Run on the TAQ lets the end-user past read and execute', async page => {
  await openMatrix(page)
  check('TAQ run allowed', await toggle(page, ROW.taq, 'allow'))
  const taq = await asUser('POST', `/automation/ng-automation/${S.taqID}/exec`, {})
  check(
    'the run gets as far as the TAQ being disabled',
    /disabled ngAutomation|turned off/.test(taq.error || ''),
    JSON.stringify(taq),
  )
  check('TAQ run denied', await toggle(page, ROW.taq, 'deny'))
  const again = await asUser('POST', `/automation/ng-automation/${S.taqID}/exec`, {})
  check(
    'refused again',
    /not allowed to read this ngAutomation|permission to view this TAQ/.test(again.error || ''),
    JSON.stringify(again),
  )
})

drive('the server refuses a rule outside the project', async () => {
  const other = throwawayProject(`Permissions other ${STAMP}`)
  const outside = refusal('PATCH', `/compose/permissions/${S.roleID}/rules`, {
    rules: [
      {
        resource: `corteza::compose:namespace/${other.namespaceID}`,
        operation: 'read',
        access: 'allow',
      },
    ],
  })
  check(
    'another project’s namespace refused',
    /ruleOutsideProject|own project version/.test(outside),
    outside,
  )
  const every = refusal('PATCH', `/system/permissions/${S.roleID}/rules`, {
    rules: [{ resource: 'corteza::system:agent/*', operation: 'read', access: 'allow' }],
  })
  check('every agent refused', /ruleOutsideProject|own project version/.test(every), every)
})

drive('a published version shows the matrix read only and refuses rule writes', async page => {
  check('the database is reachable', !!DSN)
  setStatus('active')
  try {
    await openMatrix(page)
    check('read-only note', await page.raw.locator(tid('read-only-note')).isVisible())
    const before = await stateOf(page, ROW.page)
    check('page view still allowed', before === 'allow', before)
    check(
      'cells are not actionable',
      (await page.raw.locator(cell(ROW.page)).getAttribute('aria-disabled')) === 'true',
    )
    check('the tooltip only states', (await tooltipOf(page, cell(ROW.page))) === 'Allowed')
    await page.raw.locator(cell(ROW.page)).click({ force: true })
    await still(page)
    check('a click changes nothing', (await stateOf(page, ROW.page)) === 'allow')
    const write = refusal('PATCH', `/compose/permissions/${S.roleID}/rules`, {
      rules: [
        {
          resource: `corteza::compose:page/${S.namespaceID}/${S.pageID}`,
          operation: 'read',
          access: 'inherit',
        },
      ],
    })
    check('REST rule write refused', /no longer a draft/.test(write), write)
    await shot(page, '05-published')

    const rev = api('POST', `/system/projects/${S.projectID}/revision`)
    S.revisionID = String(rev.projectID)
    deleteAfter(S.revisionID)
    const copy = api('GET', `/system/roles/?projectID=${S.revisionID}`).set[0]
    const revMod = api('GET', `/compose/namespace/${rev.config.namespaceID}/module/?limit=10`)
      .set[0]
    const revPage = api('GET', `/compose/namespace/${rev.config.namespaceID}/page/?limit=10`).set[0]
    check('the draft has its own page', revPage.pageID !== S.pageID, revPage.pageID)
    await openMatrix(page, S.revisionID)
    const states = await Promise.all(
      ['app', `module:${revMod.moduleID}`, `page:${revPage.pageID}`].map(row =>
        page.raw.locator(tid(`perm-cell-${row}-${copy.roleID}`)).getAttribute('data-state'),
      ),
    )
    check(
      'the draft revision’s copied role holds App access, Records View and Page View at once',
      states.join() === 'allow,allow,allow',
      states.join(),
    )
    await shot(page, '06-revision')
  } finally {
    setStatus('draft')
  }
})

drive('a version with no end-user roles points to End-user roles', async page => {
  const bare = throwawayProject(`Permissions bare ${STAMP}`)
  for (const r of api('GET', `/system/roles/?projectID=${bare.projectID}`).set) {
    api('DELETE', `/system/roles/${r.roleID}`)
  }
  await page.open(url(bare.projectID), { until: tid('perm-empty') })
  check(
    'empty text',
    (await page.text(tid('perm-empty'))).startsWith('This version has no end-user roles yet.'),
  )
  await page.click(tid('perm-go-roles'), { until: tid('eur-empty') })
  check(
    'End-user roles opens',
    page.raw.url().endsWith(`/projects/${bare.projectID}/build/roles`),
    page.raw.url(),
  )
})

after('delete the end-users', () => {
  if (process.env.DRIVE_KEEP) return
  for (const id of madeUsers) api('DELETE', `/system/users/${id}`)
  check(
    'the end-users are deleted',
    madeUsers.every(id => !!api('GET', `/system/users/${id}`).deletedAt),
  )
})
