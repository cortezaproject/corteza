// Build › Automations › Workflow automations, end to end on a throwaway draft
// project made through the API, with its workflows and their triggers made
// through the API too. The workflow editor may be switched off on this
// instance, so opening one asserts the URL the console opens, not the editor.
// The read-only pass shows the same project as published by rewriting its
// reads. When the workflow application is switched off, the register offers
// no way into the editor and says why, and the checks that open it check that
// instead.
//
// Run: node dev/agent/drive.mjs dev/agent/checks/console/automations-wf.mjs
import { mkdirSync } from 'node:fs'
import { fileURLToPath } from 'node:url'
import { check, drive } from '../../drive.mjs'
import { api, gone, holds, still, throwawayProject, tid } from './_shared.mjs'

const SHOTS = fileURLToPath(new URL('../../.state/console-checks/au-wf', import.meta.url))
mkdirSync(SHOTS, { recursive: true })
const NAME = `Workflow automations drive ${Date.now().toString(36)}`

const S = {}

// The workflow application, and whether it is switched on.
const WF_APP = (api('GET', '/system/application/?limit=200').set || []).find(
  a => String(a.unify?.url || '').replace(/^\/|\/$/g, '') === 'workflow',
)
const WF_ON = !WF_APP || !!WF_APP.enabled
const url = (sub = 'workflow') => `/projects/${S.projectID}/build/automations?sub=${sub}`
const count = (page, sel) => page.raw.locator(sel).count()
const text = async (page, sel) => (await page.text(sel)).replace(/\s+/g, ' ').trim()
const shot = (page, name) => page.raw.screenshot({ path: `${SHOTS}/${name}.png` })
const inCard = (id, part) => `${tid(`au-card-${id}`)} ${tid(`au-card-${part}`)}`
const kindIs = (page, kind) =>
  holds(page, k => document.querySelector('[data-test-id="au-register"]')?.dataset.kind === k, kind)

const cardIds = page =>
  page.raw.evaluate(() =>
    [...document.querySelectorAll('[data-test-id^="au-card-"]')]
      .map(e => e.getAttribute('data-test-id'))
      .filter(id => /^au-card-\d+$/.test(id))
      .map(id => id.replace('au-card-', '')),
  )
const cardsAre = (page, ids) =>
  holds(
    page,
    want => {
      const have = [...document.querySelectorAll('[data-test-id^="au-card-"]')]
        .map(e => e.getAttribute('data-test-id'))
        .filter(id => /^au-card-\d+$/.test(id))
        .map(id => id.replace('au-card-', ''))
      return JSON.stringify(have) === JSON.stringify(want)
    },
    ids,
  )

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

const listWorkflows = (more = '') =>
  api('GET', `/automation/workflows/?projectID=${S.projectID}&limit=100&subWorkflow=1${more}`)
    .set || []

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
  'Runs unattended when its trigger fires. Open it in the workflow editor to see the trigger, the steps and what each one does.'

drive('a draft project with a Students module and one TAQ is made through the API', async () => {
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
  S.taq = String(
    api('POST', '/automation/ng-automation/', {
      projectID,
      handle: 'by_hand',
      meta: { short: 'By hand' },
      enabled: true,
      steps: [],
      paths: [],
      triggers: [
        {
          triggerID: '1',
          handle: 'trigger_1',
          enabled: true,
          resourceType: 'compose:record',
          eventType: 'onManual',
          constraints: [],
        },
      ],
    }).automationID,
  )
  check(
    'project, module, run-as user and TAQ',
    !!projectID && !!mod.moduleID && !!S.userID && !!S.taq,
  )
})

drive('Workflow automations is the second sub-item and starts empty', async page => {
  await page.open(url(), { until: tid('au-empty') })
  check('the register shows workflows', await kindIs(page, 'workflow'))
  const subs = await page.raw.locator(`${tid('section-subs-automations')} button`).allTextContents()
  check(
    'two sub-items, Workflow automations current',
    JSON.stringify(subs.map(s => s.trim())) ===
      JSON.stringify(['TAQ automations', 'Workflow automations']) &&
      (await page.raw.locator(tid('section-sub-workflow')).getAttribute('aria-current')) === 'page',
    JSON.stringify(subs),
  )
  check('empty text', (await text(page, tid('au-empty'))).startsWith('No workflows yet.'))
  if (!WF_ON) {
    check(
      'the workflow app is off: no New workflow, and a note says why',
      (await count(page, tid('au-new'))) === 0 &&
        (await text(page, tid('au-app-off'))).startsWith(
          `${WF_APP.name} is switched off on this instance`,
        ),
      await text(page, tid('au-register')),
    )
    await shot(page, '00-empty-app-off')
    return
  }
  check('no note while the workflow app is on', (await count(page, tid('au-app-off'))) === 0)
  check(
    'New workflow in the empty state',
    (await text(page, `${tid('au-toolbar')} ${tid('au-new')}`)) === 'New workflow',
  )
  check(
    'no New workflow in the toolbar while empty',
    (await count(page, `${tid('au-toolbar')} ${tid('au-new')}`)) === 0,
  )
  check('counts', (await text(page, tid('au-counts'))) === 'No workflows · 0 enabled')
  check(
    'its own lead',
    (await text(page, tid('au-register'))).includes('Flows of steps drawn in the workflow editor.'),
  )
  await shot(page, '00-empty')

  const at = await opensTab(page, `${tid('au-toolbar')} ${tid('au-new')}`, /\/workflow\/new/)
  const opened = new URL(at)
  check(
    'New workflow opens the editor on this project, in a new tab',
    opened.pathname.endsWith('/workflow/new') &&
      opened.searchParams.get('projectID') === S.projectID,
    at,
  )
  check('opening the editor makes no workflow', listWorkflows('&disabled=1').length === 0)
})

drive('workflows made elsewhere show up when the window regains focus', async page => {
  await page.open(url(), { until: tid('au-empty') })
  S.record = createWorkflow({
    handle: 'welcome_student',
    meta: { name: 'Welcome a student' },
    enabled: true,
    runAs: S.userID,
  })
  createTrigger(S.record, 'compose:record', 'afterCreate', [
    { name: 'namespace.id', op: '=', values: [S.namespaceID] },
    { name: 'module', op: '=', values: ['students'] },
  ])
  S.sub = createWorkflow({
    handle: 'format_name',
    meta: { name: 'Format a name', description: 'Joins first and last name', subWorkflow: true },
    enabled: true,
  })
  S.disabled = createWorkflow({
    handle: 'check_update',
    meta: { name: 'Check an update' },
    enabled: false,
  })
  createTrigger(S.disabled, 'compose:record', 'beforeUpdate', [
    { name: 'module.id', op: '=', values: [S.moduleID] },
  ])
  check('the page has not read them yet', (await count(page, tid('au-grid'))) === 0)
  await page.raw.evaluate(() => window.dispatchEvent(new Event('focus')))
  check(
    'three cards, in creation order',
    await cardsAre(page, [S.record, S.sub, S.disabled]),
    JSON.stringify(await cardIds(page)),
  )
  check(
    'counts',
    (await text(page, tid('au-counts'))) === '3 workflows · 2 enabled',
    await text(page, tid('au-counts')),
  )
  check(
    WF_ON ? 'toolbar holds New workflow' : 'no New workflow while the app is off',
    (await count(page, `${tid('au-toolbar')} ${tid('au-new')}`)) === (WF_ON ? 1 : 0),
  )
  await still(page)
  await shot(page, '01-cards')
})

drive('each card states what starts it, its state, its tag and who it runs as', async page => {
  await page.open(url(), { until: tid('au-grid') })
  const want = {
    [S.record]: {
      name: 'Welcome a student',
      kind: 'Workflow · on a record created in Students',
      status: 'Enabled',
      excerpt: UNATTENDED,
      meta: `Runs as ${S.userName} · borrows that account's access`,
    },
    [S.sub]: {
      name: 'Format a name',
      kind: 'Workflow · when another workflow calls it',
      status: 'Enabled',
      excerpt: 'Joins first and last name',
      meta: 'Runs as the person or event that starts it',
    },
    [S.disabled]: {
      name: 'Check an update',
      kind: 'Workflow · before a record is updated in Students',
      status: 'Disabled',
      excerpt: UNATTENDED,
      meta: 'Runs as the person or event that starts it',
    },
  }
  for (const [id, parts] of Object.entries(want)) {
    for (const [part, value] of Object.entries(parts)) {
      const got = await text(page, inCard(id, part))
      check(`${parts.name}: ${part}`, got === value, got)
    }
    check(
      `${parts.name}: version chip`,
      (await text(page, inCard(id, 'version'))) === 'v1 · Draft',
      await text(page, inCard(id, 'version')),
    )
    check(
      `${parts.name}: ${WF_ON ? 'open and delete' : 'delete, and no open while the app is off'}`,
      (await count(page, inCard(id, 'open'))) === (WF_ON ? 1 : 0) &&
        (await count(page, inCard(id, 'delete'))) === 1,
    )
  }
  check(
    'the sub-workflow alone carries the Sub-workflow tag',
    (await count(page, tid('au-card-sub'))) === 1 &&
      (await text(page, inCard(S.sub, 'sub'))) === 'Sub-workflow',
  )
  const tones = await page.raw.evaluate(
    ids =>
      ids.map(id =>
        document
          .querySelector(`[data-test-id="au-card-${id}"] [data-test-id="au-card-status"]`)
          ?.getAttribute('data-tone'),
      ),
    [S.record, S.disabled],
  )
  check('Enabled is green, Disabled grey', JSON.stringify(tones) === '["green","neutral"]', tones)
})

drive('a card and its open icon open the workflow editor, in a new tab', async page => {
  await page.open(url(), { until: tid('au-grid') })
  if (!WF_ON) {
    check('no open icon while the app is off', (await count(page, inCard(S.record, 'open'))) === 0)
    let tabs = 0
    page.raw.context().on('page', () => tabs++)
    await page.raw.locator(inCard(S.sub, 'name')).click()
    await page.raw.waitForTimeout(800)
    check('a card opens nothing while the app is off', tabs === 0, String(tabs))
    return
  }
  const edit = new RegExp(`/workflow/${S.record}/edit`)
  const byIcon = await opensTab(page, inCard(S.record, 'open'), edit)
  check('the open icon opens the editor on it', edit.test(new URL(byIcon).pathname), byIcon)
  const byCard = await opensTab(page, inCard(S.sub, 'name'), /\/workflow\/\d+\/edit/)
  check(
    'the card opens the editor on it',
    new URL(byCard).pathname.endsWith(`/workflow/${S.sub}/edit`),
    byCard,
  )
})

drive('delete asks first, says it can be restored, and soft-deletes the workflow', async page => {
  await page.open(url(), { until: tid('au-grid') })
  await page.click(inCard(S.sub, 'delete'), { until: tid('au-delete-confirm') })
  await still(page)
  const dialog = (await text(page, '.p-confirmdialog')).replace(/\s+/g, ' ')
  check('asks about this workflow', dialog.includes('Delete this workflow?'), dialog)
  check(
    'names it and says it can be restored',
    dialog.includes(
      '“Format a name” will be removed from this project, and nothing starts it any more. It is not erased: it can be restored later from the workflow list, under its Deleted filter.',
    ),
    dialog,
  )
  check('does not claim it cannot be undone', !dialog.includes('cannot be undone'))
  await shot(page, '02-delete')
  await page.click(tid('au-delete-confirm'), { settle: 0 })
  await gone(page, tid(`au-card-${S.sub}`))
  check(
    'the card is gone',
    (await count(page, tid(`au-card-${S.sub}`))) === 0 &&
      (await text(page, tid('au-counts'))) === '2 workflows · 1 enabled',
    await text(page, tid('au-counts')),
  )
  check(
    'soft-deleted: the deleted list holds it',
    listWorkflows('&disabled=1&deleted=2').some(w => String(w.workflowID) === S.sub),
  )
  check(
    'and the project list leaves it out',
    !listWorkflows('&disabled=1').some(w => String(w.workflowID) === S.sub),
  )
})

drive('Refresh reads the list again', async page => {
  await page.open(url(), { until: tid('au-grid') })
  api('POST', `/automation/workflows/${S.sub}/undelete`)
  await page.click(tid('au-refresh'))
  check(
    'the restored workflow is back',
    await cardsAre(page, [S.record, S.sub, S.disabled]),
    JSON.stringify(await cardIds(page)),
  )
})

drive('the list view shows a row per workflow', async page => {
  await page.open(url(), { until: tid('au-grid') })
  await page.click(tid('view-list'), { until: tid('au-table') })
  const rows = await page.raw.evaluate(
    () =>
      [...document.querySelectorAll('[data-test-id^="au-row-"]')].filter(e =>
        /^au-row-\d+$/.test(e.getAttribute('data-test-id')),
      ).length,
  )
  check('a row per workflow', rows === 3, rows)
  check('column header', (await text(page, `${tid('au-table')} th`)) === 'Workflow')
  const row = (await text(page, `tr:has(${tid(`au-row-${S.record}`)})`)).replace(/\s+/g, ' ')
  check(
    'the row states start and runs-as',
    row.includes('on a record created in Students') && row.includes(`Runs as ${S.userName}`),
    row,
  )
  check(
    'the sub-workflow row carries its tag',
    (await count(page, '[data-test-id^="au-row-sub-"]')) === 1 &&
      (await text(page, tid(`au-row-sub-${S.sub}`))) === 'Sub-workflow',
  )
  check('a delete per row', (await count(page, '[data-test-id^="au-row-delete-"]')) === 3)
  await still(page)
  await shot(page, '03-list')
  await page.click(tid('view-cards'), { until: tid('au-grid') })
})

drive('the sub-items switch between TAQs and workflows', async page => {
  await page.open(url(), { until: tid('au-grid') })
  await page.click(tid('section-sub-taq'), { until: tid(`au-card-${S.taq}`) })
  check('the TAQ sub-item is in the URL', new URL(page.raw.url()).searchParams.get('sub') === 'taq')
  check('the register shows TAQs', await kindIs(page, 'taq'))
  check('one TAQ card', JSON.stringify(await cardIds(page)) === JSON.stringify([S.taq]))
  check(
    'worded as a TAQ',
    (await text(page, inCard(S.taq, 'kind'))) === 'Automation · run by hand (button or agent)',
    await text(page, inCard(S.taq, 'kind')),
  )
  check('TAQ counts', (await text(page, tid('au-counts'))) === '1 automation · 1 enabled')
  await page.click(tid('section-sub-workflow'), { until: tid(`au-card-${S.record}`) })
  check('back on workflows', await cardsAre(page, [S.record, S.sub, S.disabled]))
})

// Marks every copy of `projectID` in a JSON body as published.
const publish = (node, projectID) => {
  if (Array.isArray(node)) return node.forEach(n => publish(n, projectID))
  if (!node || typeof node !== 'object') return
  if (String(node.projectID) === projectID && 'status' in node) node.status = 'published'
  Object.values(node).forEach(v => publish(v, projectID))
}

drive('a published version lists its workflows with no New and no delete', async page => {
  await page.raw.route(/\/system\/projects/, async route => {
    if (route.request().method() !== 'GET') return route.continue()
    const resp = await route.fetch()
    const body = await resp.json()
    publish(body, S.projectID)
    await route.fulfill({ response: resp, json: body })
  })
  await page.open(url(), { until: tid('au-grid') })
  check('read-only note', (await count(page, tid('read-only-note'))) === 1)
  check('no New workflow', (await count(page, tid('au-new'))) === 0)
  check('no delete', (await count(page, '[data-test-id="au-card-delete"]')) === 0)
  check(
    WF_ON ? 'still opens' : 'no open while the workflow app is off',
    (await count(page, '[data-test-id="au-card-open"]')) === (WF_ON ? 3 : 0),
  )
  check(
    'version chip reads Current',
    (await text(page, inCard(S.record, 'version'))) === 'v1 · Current',
    await text(page, inCard(S.record, 'version')),
  )
  if (WF_ON) {
    const edit = new RegExp(`/workflow/${S.record}/edit`)
    const at = await opensTab(page, inCard(S.record, 'open'), edit)
    check('opens the editor on it, which is read-only there', edit.test(new URL(at).pathname), at)
  }
  await page.click(tid('view-list'), { until: tid('au-table') })
  check('no row delete', (await count(page, '[data-test-id^="au-row-delete-"]')) === 0)
  await page.click(tid('view-cards'), { until: tid('au-grid') })
  await shot(page, '04-readonly')
})
