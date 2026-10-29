// Build › Automations, end to end on a throwaway draft project made through
// the API, with its TAQs, workflows and workflow triggers made through the API
// too. One register lists both kinds, TAQs first. The workflow editor may be
// switched off on this instance: then the register offers no way into it and
// says why, and the checks that open it check that instead. The read-only pass
// shows the same project as published by rewriting its reads.
//
// Run: node dev/agent/drive.mjs dev/agent/checks/console/automations.mjs
import { mkdirSync } from 'node:fs'
import { checkDir } from './_state.mjs'
import { check, drive } from '../../drive.mjs'
import { api, holds, newInTab, still, throwawayProject, tid } from './_shared.mjs'

const SHOTS = checkDir('au')
mkdirSync(SHOTS, { recursive: true })
const NAME = `Automations drive ${Date.now().toString(36)}`

const S = {}

// The workflow application, and whether it is switched on.
const WF_APP = (api('GET', '/system/application/?limit=200').set || []).find(
  a => String(a.unify?.url || '').replace(/^\/|\/$/g, '') === 'workflow',
)
const WF_ON = !WF_APP || !!WF_APP.enabled

const url = (sub = '') => `/projects/${S.projectID}/build/automations${sub ? `?sub=${sub}` : ''}`
const count = (page, sel) => page.raw.locator(sel).count()
const text = async (page, sel) => (await page.text(sel)).replace(/\s+/g, ' ').trim()
const shot = (page, name) => page.raw.screenshot({ path: `${SHOTS}/${name}.png` })

// A card or row is keyed by its kind and ID: `taq-<id>` or `workflow-<id>`.
const taq = id => `taq-${id}`
const wf = id => `workflow-${id}`
const inCard = (key, part) => `${tid(`au-card-${key}`)} ${tid(`au-card-${part}`)}`

const CARD = /^au-card-(taq|workflow)-\d+$/
const cardIds = page =>
  page.raw.evaluate(
    re =>
      [...document.querySelectorAll('[data-test-id^="au-card-"]')]
        .map(e => e.getAttribute('data-test-id'))
        .filter(id => new RegExp(re).test(id))
        .map(id => id.replace('au-card-', '')),
    CARD.source,
  )
const cardsAre = (page, keys) =>
  holds(
    page,
    ([want, re]) => {
      const have = [...document.querySelectorAll('[data-test-id^="au-card-"]')]
        .map(e => e.getAttribute('data-test-id'))
        .filter(id => new RegExp(re).test(id))
        .map(id => id.replace('au-card-', ''))
      return JSON.stringify(have) === JSON.stringify(want)
    },
    [keys, CARD.source],
  )
const all = () => [
  taq(S.record),
  taq(S.manual),
  taq(S.nightly),
  wf(S.wfRecord),
  wf(S.sub),
  wf(S.wfDisabled),
]

// The first URL matching `pattern` that the tab opened by clicking `sel`
// visits (a fresh tab may pass through the auth handshake first), else the
// last one; the tab is closed.
async function opensTab(page, sel, pattern) {
  const seen = []
  const popup = page.raw.context().waitForEvent('page', { timeout: 8000 })
  await page.raw.locator(sel).first().click()
  const tab = await popup
  tab.on('framenavigated', f => f === tab.mainFrame() && seen.push(f.url()))
  seen.push(tab.url())
  await tab.waitForURL(pattern, { timeout: 20000 }).catch(() => {})
  seen.push(tab.url())
  await tab.close()
  return seen.find(u => pattern.test(u)) || seen[seen.length - 1]
}

// New automation opens a menu; its item for `kind` opens the New dialog.
const openNew = async (page, kind) => {
  await page.click(`${tid('au-toolbar')} ${tid('au-new')}`, { until: tid(`au-new-${kind}`) })
  return tid(`au-new-${kind}`)
}

const listTAQs = (more = '') =>
  api('GET', `/automation/ng-automation/?projectID=${S.projectID}&limit=100${more}`).set || []
const listWorkflows = (more = '') =>
  api('GET', `/automation/workflows/?projectID=${S.projectID}&limit=100&subWorkflow=1${more}`)
    .set || []

const trigger = (eventType, resourceType, constraints = []) => ({
  triggerID: '1',
  handle: 'trigger_1',
  enabled: true,
  resourceType,
  eventType,
  constraints,
})

const createTAQ = body =>
  String(
    api('POST', '/automation/ng-automation/', {
      projectID: S.projectID,
      steps: [],
      paths: [],
      ...body,
    }).automationID,
  )

const createWorkflow = body =>
  String(
    api('POST', '/automation/workflows/', {
      projectID: S.projectID,
      runAs: '0',
      ownedBy: S.userID,
      steps: [],
      paths: [],
      ...body,
    }).workflowID,
  )

const createTrigger = (workflowID, resourceType, eventType, constraints = []) =>
  api('POST', '/automation/triggers/', {
    workflowID,
    resourceType,
    eventType,
    constraints,
    enabled: true,
    ownedBy: S.userID,
  })

const UNATTENDED =
  'Runs unattended when its trigger fires. Open it in the builder to see the trigger, the steps and what each one is allowed to touch.'
const WF_UNATTENDED =
  'Runs unattended when its trigger fires. Open it in the workflow editor to see the trigger, the steps and what each one does.'

drive('a draft project with a Students module is made through the API', async () => {
  const { projectID, namespaceID } = throwawayProject(NAME, 'Enrol students')
  Object.assign(S, { projectID, namespaceID })
  const mod = api('POST', `/compose/namespace/${namespaceID}/module/`, {
    name: 'Students',
    handle: 'students',
    meta: {},
    fields: [{ name: 'name', kind: 'String', label: 'Name' }],
  })
  S.moduleID = String(mod.moduleID)
  const me = (api('GET', '/system/users/?handle=agent_dev').set || [])[0]
  S.userID = String(me?.userID || '')
  S.userName = me?.name || ''
  check('project, module and run-as user', !!projectID && !!mod.moduleID && !!S.userID)
})

drive('an empty Automations page offers a New TAQ and a New workflow', async page => {
  await page.open(url(), { until: tid('au-empty') })
  check('empty text', (await text(page, tid('au-empty'))).startsWith('No automations yet.'))
  check(
    'New automation in the toolbar while empty, none in the empty state',
    (await count(page, `${tid('au-toolbar')} ${tid('au-new')}`)) === 1 &&
      (await count(page, `${tid('au-empty')} button`)) === 0,
  )
  check('no dashed create card', (await count(page, '.border-dashed')) === 0)
  check('Dependency graph in the header', (await count(page, tid('dependency-graph-open'))) === 1)
  check(
    'the lead names TAQs and workflows',
    (await text(page, tid('pane-header'))).includes('TAQs fire on events and schedules') &&
      (await text(page, tid('pane-header'))).includes('workflows are flows of steps'),
    await text(page, tid('pane-header')),
  )
  check('counts', (await text(page, tid('au-counts'))) === 'No automations · 0 enabled')
  check(
    WF_ON ? 'no app-off note' : 'a note says the workflow app is off',
    (await count(page, tid('au-app-off-workflow'))) === (WF_ON ? 0 : 1),
  )
  await page.click(`${tid('au-toolbar')} ${tid('au-new')}`, { until: tid('au-new-taq') })
  const items = await page.raw.locator('#au-new-menu [data-test-id^="au-new-"]').allInnerTexts()
  check(
    WF_ON ? 'the menu offers New TAQ, then New workflow' : 'the menu offers New TAQ alone',
    JSON.stringify(items.map(s => s.trim())) ===
      JSON.stringify(WF_ON ? ['New TAQ', 'New workflow'] : ['New TAQ']),
    JSON.stringify(items),
  )
  await page.raw.keyboard.press('Escape')
  await shot(page, '00-empty')
})

drive('New TAQ makes a disabled TAQ and opens its builder in a new tab', async page => {
  await page.open(url(), { until: tid('au-empty') })
  const made = await newInTab(
    page,
    await openNew(page, 'taq'),
    'au-new-dialog',
    { name: 'Notify owner', description: 'On every new order' },
    /\/taq\/builder\/\d+/,
  )
  check('the dialog offers TAQ 1', made.defaultName === 'TAQ 1', made.defaultName)
  const taqs = listTAQs('&disabled=1')
  check(
    'Create makes a disabled, empty TAQ with the name and description',
    taqs.length === 1 &&
      taqs[0].enabled === false &&
      taqs[0].meta?.short === 'Notify owner' &&
      taqs[0].meta?.description === 'On every new order',
    JSON.stringify(taqs.map(x => x.meta)),
  )
  check(
    'and opens its builder in a new tab',
    made.url.includes(`/taq/builder/${taqs[0]?.automationID}`),
    made.url,
  )
  api('DELETE', `/automation/ng-automation/${taqs[0].automationID}`)
})

drive('New workflow makes a disabled workflow and opens its editor in a new tab', async page => {
  if (!WF_ON) {
    check('no New workflow while the app is off', true)
    return
  }
  await page.open(url(), { until: tid('au-empty') })
  const made = await newInTab(
    page,
    await openNew(page, 'workflow'),
    'au-new-dialog',
    { name: 'Onboard', description: 'Welcomes a new member' },
    /\/workflow\/\d+\/edit/,
  )
  check('the dialog offers Workflow 1', made.defaultName === 'Workflow 1', made.defaultName)
  const wfs = listWorkflows('&disabled=1')
  check(
    'Create makes a disabled, empty workflow with the name and description',
    wfs.length === 1 &&
      wfs[0].enabled === false &&
      wfs[0].meta?.name === 'Onboard' &&
      wfs[0].meta?.description === 'Welcomes a new member',
    JSON.stringify(wfs.map(x => x.meta)),
  )
  check(
    'and opens its editor in a new tab',
    made.url.includes(`/workflow/${wfs[0]?.workflowID}/edit`),
    made.url,
  )
  api('DELETE', `/automation/workflows/${wfs[0].workflowID}`)
})

drive('automations made elsewhere show up when the window regains focus', async page => {
  await page.open(url(), { until: tid('au-empty') })
  S.record = createTAQ({
    handle: 'welcome_student',
    meta: { short: 'Welcome a student' },
    enabled: true,
    triggers: [
      trigger('afterCreate', 'compose:record', [
        { name: 'namespace', op: '=', values: [{ '@type': 'ID', '@value': S.namespaceID }] },
        { name: 'module', op: '=', values: [{ '@type': 'ID', '@value': S.moduleID }] },
      ]),
    ],
  })
  S.manual = createTAQ({
    handle: 'weekly_report',
    meta: { short: 'Weekly report', description: 'Sends the weekly enrolment report' },
    enabled: true,
    runAs: S.userID,
    triggers: [trigger('onManual', 'compose:record')],
  })
  // A scheduled trigger runs as a user.
  S.nightly = createTAQ({
    handle: 'nightly_sweep',
    meta: { short: 'Nightly sweep' },
    enabled: false,
    runAs: S.userID,
    triggers: [
      trigger('onInterval', 'system', [
        { name: 'interval', op: '=', values: [{ '@type': 'String', '@value': '0 0 * * *' }] },
      ]),
      { ...trigger('onManual', 'compose:record'), triggerID: '2', handle: 'trigger_2' },
    ],
  })
  S.wfRecord = createWorkflow({
    handle: 'welcome_student',
    meta: { name: 'Welcome a student' },
    enabled: true,
    runAs: S.userID,
  })
  createTrigger(S.wfRecord, 'compose:record', 'afterCreate', [
    { name: 'namespace.id', op: '=', values: [S.namespaceID] },
    { name: 'module', op: '=', values: ['students'] },
  ])
  S.sub = createWorkflow({
    handle: 'format_name',
    meta: { name: 'Format a name', description: 'Joins first and last name', subWorkflow: true },
    enabled: true,
  })
  S.wfDisabled = createWorkflow({
    handle: 'check_update',
    meta: { name: 'Check an update' },
    enabled: false,
  })
  createTrigger(S.wfDisabled, 'compose:record', 'beforeUpdate', [
    { name: 'module.id', op: '=', values: [S.moduleID] },
  ])
  check('the page has not read them yet', (await count(page, tid('au-grid'))) === 0)
  await page.raw.evaluate(() => window.dispatchEvent(new Event('focus')))
  check(
    'six cards, TAQs then workflows, each in creation order',
    await cardsAre(page, all()),
    JSON.stringify(await cardIds(page)),
  )
  check(
    'counts',
    (await text(page, tid('au-counts'))) === '6 automations · 4 enabled',
    await text(page, tid('au-counts')),
  )
  await still(page)
  await shot(page, '01-cards')
})

drive('each card states its type, what starts it, its state and who it runs as', async page => {
  await page.open(url(), { until: tid('au-grid') })
  const runsAsMe = `Runs as ${S.userName} · borrows that account's access`
  const starter = 'Runs as the person or event that starts it'
  const want = {
    [taq(S.record)]: {
      name: 'Welcome a student',
      kind: 'on a record created in Students',
      status: 'Enabled',
      excerpt: UNATTENDED,
      meta: starter,
    },
    [taq(S.manual)]: {
      name: 'Weekly report',
      kind: 'run by hand (button or agent)',
      status: 'Enabled',
      excerpt: 'Sends the weekly enrolment report',
      meta: runsAsMe,
    },
    [taq(S.nightly)]: {
      name: 'Nightly sweep',
      kind: '2 triggers',
      status: 'Disabled',
      excerpt: UNATTENDED,
      meta: runsAsMe,
    },
    [wf(S.wfRecord)]: {
      name: 'Welcome a student',
      kind: 'on a record created in Students',
      status: 'Enabled',
      excerpt: WF_UNATTENDED,
      meta: runsAsMe,
    },
    [wf(S.sub)]: {
      name: 'Format a name',
      kind: 'when another workflow calls it',
      status: 'Enabled',
      excerpt: 'Joins first and last name',
      meta: starter,
    },
    [wf(S.wfDisabled)]: {
      name: 'Check an update',
      kind: 'before a record is updated in Students',
      status: 'Disabled',
      excerpt: WF_UNATTENDED,
      meta: starter,
    },
  }
  for (const [key, parts] of Object.entries(want)) {
    const kind = key.split('-')[0]
    const label = `${parts.name} (${kind})`
    for (const [part, value] of Object.entries(parts)) {
      const got = await text(page, inCard(key, part))
      check(`${label}: ${part}`, got === value, got)
    }
    check(`${label}: its type icon`, (await count(page, inCard(key, `type-${kind}`))) === 1)
    check(`${label}: no version chip`, (await count(page, inCard(key, 'version'))) === 0)
    const opens = kind === 'taq' || WF_ON ? 1 : 0
    check(
      `${label}: ${opens ? 'open' : 'no open while the app is off'}, and no delete`,
      (await count(page, inCard(key, 'open'))) === opens &&
        (await count(page, inCard(key, 'delete'))) === 0,
    )
  }
  check(
    'the sub-workflow alone carries the Sub-workflow tag',
    (await count(page, tid('au-card-sub'))) === 1 &&
      (await text(page, inCard(wf(S.sub), 'sub'))) === 'Sub-workflow',
  )
  const tones = await page.raw.evaluate(
    keys =>
      keys.map(key =>
        document
          .querySelector(`[data-test-id="au-card-${key}"] [data-test-id="au-card-status"]`)
          ?.getAttribute('data-tone'),
      ),
    [taq(S.record), taq(S.nightly)],
  )
  check('Enabled is green, Disabled grey', JSON.stringify(tones) === '["green","neutral"]', tones)
})

drive('a card and its open icon open its builder or editor, in a new tab', async page => {
  await page.open(url(), { until: tid('au-grid') })
  const build = new RegExp(`/taq/builder/${S.record}`)
  const byIcon = await opensTab(page, inCard(taq(S.record), 'open'), build)
  check('a TAQ open icon opens the builder on it', build.test(new URL(byIcon).pathname), byIcon)
  const byCard = await opensTab(page, inCard(taq(S.manual), 'name'), /\/taq\/builder\/\d+/)
  check(
    'a TAQ card opens the builder on it',
    new URL(byCard).pathname.endsWith(`/taq/builder/${S.manual}`),
    byCard,
  )
  if (!WF_ON) {
    let tabs = 0
    page.raw.context().on('page', () => tabs++)
    await page.raw.locator(inCard(wf(S.sub), 'name')).click()
    await page.raw.waitForTimeout(800)
    check('a workflow card opens nothing while the app is off', tabs === 0, String(tabs))
    return
  }
  const edit = new RegExp(`/workflow/${S.wfRecord}/edit`)
  const wfIcon = await opensTab(page, inCard(wf(S.wfRecord), 'open'), edit)
  check('a workflow open icon opens the editor on it', edit.test(new URL(wfIcon).pathname), wfIcon)
  const wfCard = await opensTab(page, inCard(wf(S.sub), 'name'), /\/workflow\/\d+\/edit/)
  check(
    'a workflow card opens the editor on it',
    new URL(wfCard).pathname.endsWith(`/workflow/${S.sub}/edit`),
    wfCard,
  )
})

drive('ones deleted in their editors leave the list, and Refresh reads it again', async page => {
  await page.open(url(), { until: tid('au-grid') })
  check('no card delete', (await count(page, '[data-test-id="au-card-delete"]')) === 0)
  api('DELETE', `/automation/ng-automation/${S.manual}`)
  api('DELETE', `/automation/workflows/${S.sub}`)
  await page.open(url(), { until: tid('au-grid') })
  check(
    'both cards are gone',
    (await count(page, tid(`au-card-${taq(S.manual)}`))) === 0 &&
      (await count(page, tid(`au-card-${wf(S.sub)}`))) === 0 &&
      (await text(page, tid('au-counts'))) === '4 automations · 2 enabled',
    await text(page, tid('au-counts')),
  )
  api('POST', `/automation/ng-automation/${S.manual}/undelete`)
  api('POST', `/automation/workflows/${S.sub}/undelete`)
  await page.click(tid('au-refresh'))
  check(
    'Refresh brings both back',
    await cardsAre(page, all()),
    JSON.stringify(await cardIds(page)),
  )
})

drive('an old link to one type opens on that type', async page => {
  await page.open(url('taq'), { until: tid('au-grid') })
  check(
    '?sub=taq shows the three TAQs',
    await cardsAre(page, all().slice(0, 3)),
    JSON.stringify(await cardIds(page)),
  )
  await page.open(url('workflow'), { until: tid('au-grid') })
  check(
    '?sub=workflow shows the three workflows',
    await cardsAre(page, all().slice(3)),
    JSON.stringify(await cardIds(page)),
  )
  check(
    'the counts stay the whole register',
    (await text(page, tid('au-counts'))) === '6 automations · 4 enabled',
    await text(page, tid('au-counts')),
  )
})

drive('the list view shows a row per automation', async page => {
  await page.open(url(), { until: tid('au-grid') })
  await page.click(tid('view-list'), { until: tid('au-table') })
  const rows = await page.raw.evaluate(
    () =>
      [...document.querySelectorAll('[data-test-id^="au-row-"]')].filter(e =>
        /^au-row-(taq|workflow)-\d+$/.test(e.getAttribute('data-test-id')),
      ).length,
  )
  check('a row per automation', rows === 6, rows)
  const header = await text(page, `${tid('au-table')} th`)
  check('first column header', header.toLowerCase() === 'automation', header)
  const row = await text(page, `tr:has(${tid(`au-row-${taq(S.record)}`)})`)
  check(
    'a TAQ row states start and runs-as',
    row.includes('on a record created in Students') &&
      row.includes('Runs as the person or event that starts it'),
    row,
  )
  const wfRow = await text(page, `tr:has(${tid(`au-row-${wf(S.wfRecord)}`)})`)
  check(
    'a workflow row states start and runs-as',
    wfRow.includes('on a record created in Students') && wfRow.includes(`Runs as ${S.userName}`),
    wfRow,
  )
  check(
    'the sub-workflow row carries its tag',
    (await count(page, '[data-test-id^="au-row-sub-"]')) === 1 &&
      (await text(page, tid(`au-row-sub-${wf(S.sub)}`))) === 'Sub-workflow',
  )
  check('no row delete', (await count(page, '[data-test-id^="au-row-delete-"]')) === 0)
  await still(page)
  await shot(page, '03-list')
  await page.click(tid('view-cards'), { until: tid('au-grid') })
})

// Marks every copy of `projectID` in a JSON body as published.
const publish = (node, projectID) => {
  if (Array.isArray(node)) return node.forEach(n => publish(n, projectID))
  if (!node || typeof node !== 'object') return
  if (String(node.projectID) === projectID && 'status' in node) node.status = 'published'
  Object.values(node).forEach(v => publish(v, projectID))
}

drive('a published version lists its automations with no New and no delete', async page => {
  await page.raw.route(/\/system\/projects/, async route => {
    if (route.request().method() !== 'GET') return route.continue()
    const resp = await route.fetch()
    const body = await resp.json()
    publish(body, S.projectID)
    await route.fulfill({ response: resp, json: body })
  })
  await page.open(url(), { until: tid('au-grid') })
  check('read-only note', (await count(page, tid('read-only-note'))) === 1)
  check('no New automation', (await count(page, tid('au-new'))) === 0)
  check('no delete', (await count(page, '[data-test-id="au-card-delete"]')) === 0)
  check(
    WF_ON ? 'every card still opens' : 'only the TAQs open while the workflow app is off',
    (await count(page, '[data-test-id="au-card-open"]')) === (WF_ON ? 6 : 3),
  )
  if (WF_ON) {
    const edit = new RegExp(`/workflow/${S.wfRecord}/edit`)
    const at = await opensTab(page, inCard(wf(S.wfRecord), 'open'), edit)
    check('opens the editor on it, which is read-only there', edit.test(new URL(at).pathname), at)
  }
  await page.click(tid('view-list'), { until: tid('au-table') })
  check('no row delete', (await count(page, '[data-test-id^="au-row-delete-"]')) === 0)
  await page.click(tid('view-cards'), { until: tid('au-grid') })
  await shot(page, '04-readonly')
})
