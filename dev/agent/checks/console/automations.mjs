// Build › Automations › TAQ automations, end to end on a throwaway draft
// project made through the API, with its TAQs made through the API too. The
// read-only pass shows the same project as published by rewriting its reads.
//
// Run: node dev/agent/drive.mjs dev/agent/checks/console/automations.mjs
import { mkdirSync } from 'node:fs'
import { fileURLToPath } from 'node:url'
import { check, drive } from '../../drive.mjs'
import { api, gone, holds, still, throwawayProject, tid } from './_shared.mjs'

const SHOTS = fileURLToPath(new URL('../../.state/console-checks/au', import.meta.url))
mkdirSync(SHOTS, { recursive: true })
const NAME = `Automations drive ${Date.now().toString(36)}`

const S = {}
const url = () => `/projects/${S.projectID}/build/automations`
const count = (page, sel) => page.raw.locator(sel).count()
const text = async (page, sel) => (await page.text(sel)).replace(/\s+/g, ' ').trim()
const shot = (page, name) => page.raw.screenshot({ path: `${SHOTS}/${name}.png` })
const inCard = (id, part) => `${tid(`au-card-${id}`)} ${tid(`au-card-${part}`)}`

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

const listTAQs = (more = '') =>
  api('GET', `/automation/ng-automation/?projectID=${S.projectID}&limit=100${more}`).set || []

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

drive('an empty Automations page shows TAQ automations, its first sub-item', async page => {
  await page.open(url(), { until: tid('au-empty') })
  check('empty text', (await text(page, tid('au-empty'))).startsWith('No automations yet.'))
  check(
    'New automation in the toolbar while empty',
    (await count(page, `${tid('au-toolbar')} ${tid('au-new')}`)) === 1,
  )
  check(
    'New automation in the toolbar while empty, none in the empty state',
    (await count(page, `${tid('au-toolbar')} ${tid('au-new')}`)) === 1 &&
      (await count(page, `${tid('au-empty')} button`)) === 0,
  )
  check('no dashed create card', (await count(page, '.border-dashed')) === 0)
  check(
    'no Dependency graph pill',
    !(await page.raw.locator(tid('section-pane')).textContent()).includes('Dependency graph'),
  )
  const subs = await page.raw.locator(`${tid('section-subs-automations')} button`).allTextContents()
  check(
    'two sub-items, TAQ automations current',
    JSON.stringify(subs.map(s => s.trim())) ===
      JSON.stringify(['TAQ automations', 'Workflow automations']) &&
      (await page.raw.locator(tid('section-sub-taq')).getAttribute('aria-current')) === 'page',
    JSON.stringify(subs),
  )
  check('counts', (await text(page, tid('au-counts'))) === 'No automations · 0 enabled')
  await shot(page, '00-empty')

  const at = await opensTab(page, `${tid('au-toolbar')} ${tid('au-new')}`, /\/taq\/builder/)
  const opened = new URL(at)
  check(
    'New automation opens the builder on this project, in a new tab',
    opened.pathname.endsWith('/taq/builder') &&
      opened.searchParams.get('projectID') === S.projectID,
    at,
  )
  check('opening the builder makes no TAQ', listTAQs('&disabled=1').length === 0)
})

drive('TAQs made elsewhere show up when the window regains focus', async page => {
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
  S.disabled = createTAQ({
    handle: 'nightly_sweep',
    meta: { short: 'Nightly sweep' },
    enabled: false,
    triggers: [
      trigger('onInterval', 'system', [
        { name: 'interval', op: '=', values: [{ '@type': 'String', '@value': '0 0 * * *' }] },
      ]),
      { ...trigger('onManual', 'compose:record'), triggerID: '2', handle: 'trigger_2' },
    ],
  })
  check('the page has not read them yet', (await count(page, tid('au-grid'))) === 0)
  await page.raw.evaluate(() => window.dispatchEvent(new Event('focus')))
  check(
    'three cards, in creation order',
    await cardsAre(page, [S.record, S.manual, S.disabled]),
    JSON.stringify(await cardIds(page)),
  )
  check(
    'counts',
    (await text(page, tid('au-counts'))) === '3 automations · 2 enabled',
    await text(page, tid('au-counts')),
  )
  check(
    'toolbar holds New automation',
    (await count(page, `${tid('au-toolbar')} ${tid('au-new')}`)) === 1,
  )
  await still(page)
  await shot(page, '01-cards')
})

drive('each card states what starts it, its state and who it runs as', async page => {
  await page.open(url(), { until: tid('au-grid') })
  const want = {
    [S.record]: {
      name: 'Welcome a student',
      kind: 'Automation · on a record created in Students',
      status: 'Enabled',
      excerpt:
        'Runs unattended when its trigger fires. Open it in the builder to see the trigger, the steps and what each one is allowed to touch.',
      meta: 'Runs as the person or event that starts it',
    },
    [S.manual]: {
      name: 'Weekly report',
      kind: 'Automation · run by hand (button or agent)',
      status: 'Enabled',
      excerpt: 'Sends the weekly enrolment report',
      meta: `Runs as ${S.userName} · borrows that account's access`,
    },
    [S.disabled]: {
      name: 'Nightly sweep',
      kind: 'Automation · 2 triggers',
      status: 'Disabled',
      excerpt:
        'Runs unattended when its trigger fires. Open it in the builder to see the trigger, the steps and what each one is allowed to touch.',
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
      `${parts.name}: open and delete`,
      (await count(page, inCard(id, 'open'))) === 1 &&
        (await count(page, inCard(id, 'delete'))) === 1,
    )
  }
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

drive('a card and its open icon open the TAQ in the builder, in a new tab', async page => {
  await page.open(url(), { until: tid('au-grid') })
  const edit = new RegExp(`/taq/builder/${S.record}`)
  const byIcon = await opensTab(page, inCard(S.record, 'open'), edit)
  check('the open icon opens the builder on it', edit.test(new URL(byIcon).pathname), byIcon)
  const byCard = await opensTab(page, inCard(S.manual, 'name'), /\/taq\/builder\/\d+/)
  check(
    'the card opens the builder on it',
    new URL(byCard).pathname.endsWith(`/taq/builder/${S.manual}`),
    byCard,
  )
})

drive('delete asks first, says it can be restored, and soft-deletes the TAQ', async page => {
  await page.open(url(), { until: tid('au-grid') })
  await page.click(inCard(S.manual, 'delete'), { until: tid('au-delete-confirm') })
  await still(page)
  const dialog = (await text(page, '.p-confirmdialog')).replace(/\s+/g, ' ')
  check('asks about this automation', dialog.includes('Delete this automation?'), dialog)
  check(
    'names it and says it can be restored',
    dialog.includes(
      '“Weekly report” and its triggers and steps will be removed from this project. It is not erased: it can be restored later from the TAQ list, under its Deleted filter.',
    ),
    dialog,
  )
  check('does not claim it cannot be undone', !dialog.includes('cannot be undone'))
  await shot(page, '02-delete')
  await page.click(tid('au-delete-confirm'), { settle: 0 })
  await gone(page, tid(`au-card-${S.manual}`))
  check(
    'the card is gone',
    (await count(page, tid(`au-card-${S.manual}`))) === 0 &&
      (await text(page, tid('au-counts'))) === '2 automations · 1 enabled',
    await text(page, tid('au-counts')),
  )
  const stored = api('GET', `/automation/ng-automation/${S.manual}`)
  check('soft-deleted: it still reads, with deletedAt', !!stored.deletedAt, stored.deletedAt)
  check(
    'and the project list leaves it out',
    !listTAQs('&disabled=1').some(a => String(a.automationID) === S.manual),
  )
})

drive('Refresh reads the list again', async page => {
  await page.open(url(), { until: tid('au-grid') })
  api('POST', `/automation/ng-automation/${S.manual}/undelete`)
  await page.click(tid('au-refresh'))
  check(
    'the restored TAQ is back',
    await cardsAre(page, [S.record, S.manual, S.disabled]),
    JSON.stringify(await cardIds(page)),
  )
})

drive('the list view shows a row per TAQ', async page => {
  await page.open(url(), { until: tid('au-grid') })
  await page.click(tid('view-list'), { until: tid('au-table') })
  const rows = await page.raw.evaluate(
    () =>
      [...document.querySelectorAll('[data-test-id^="au-row-"]')].filter(e =>
        /^au-row-\d+$/.test(e.getAttribute('data-test-id')),
      ).length,
  )
  check('a row per TAQ', rows === 3, rows)
  const row = (await text(page, `tr:has(${tid(`au-row-${S.record}`)})`)).replace(/\s+/g, ' ')
  check(
    'the row states start and runs-as',
    row.includes('on a record created in Students') &&
      row.includes('Runs as the person or event that starts it'),
    row,
  )
  check('a delete per row', (await count(page, '[data-test-id^="au-row-delete-"]')) === 3)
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

drive('a published version lists its TAQs with no New and no delete', async page => {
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
  check('still opens', (await count(page, '[data-test-id="au-card-open"]')) === 3)
  check(
    'version chip reads Current',
    (await text(page, inCard(S.record, 'version'))) === 'v1 · Current',
    await text(page, inCard(S.record, 'version')),
  )
  await page.click(tid('view-list'), { until: tid('au-table') })
  check('no row delete', (await count(page, '[data-test-id^="au-row-delete-"]')) === 0)
  await page.click(tid('view-cards'), { until: tid('au-grid') })
  await shot(page, '04-readonly')
})
