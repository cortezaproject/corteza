import { check, drive } from '../../drive.mjs'
import { fileURLToPath } from 'node:url'
import { mkdirSync, readFileSync, writeFileSync } from 'node:fs'
import { holds, saved, throwawayProject, valueIs } from './_shared.mjs'

// Build › Data Layer, end to end on a throwaway draft project made through the
// API; read-only checks on the active CRM project (never written).
const SP = fileURLToPath(new URL('../../.state/console-checks', import.meta.url))
mkdirSync(SP, { recursive: true })
const STATE = `${SP}/datalayer.state.json`
const ACTIVE = '506684529449828353' // CRM: active, read only
const NAME = `Data layer drive ${Date.now().toString(36)}`

const tid = id => `[data-test-id="${id}"]`
const count = (page, sel) => page.raw.locator(sel).count()
const state = () => JSON.parse(readFileSync(STATE, 'utf8'))
const save = patch => writeFileSync(STATE, JSON.stringify({ ...safeState(), ...patch }))
const safeState = () => {
  try {
    return state()
  } catch {
    return {}
  }
}
const text = async (page, sel) => (await page.text(sel)).replace(/\s+/g, ' ').trim()
const url = (projectID, record) =>
  `/projects/${projectID}/build/dataLayer${record ? `?record=${record}` : ''}`

const cardIds = page =>
  page.raw.evaluate(() =>
    [...document.querySelectorAll('[data-test-id^="dl-card-"]')]
      .map(e => e.getAttribute('data-test-id'))
      .filter(id => /^dl-card-\d+$/.test(id))
      .map(id => id.replace('dl-card-', '')),
  )

// Runs `act` and waits for the module write it sets off.
const writes = async (page, act, what) => {
  let seen = true
  const resp = page.raw
    .waitForResponse(
      r => r.request().method() === 'POST' && /\/namespace\/\d+\/module\//.test(r.url()),
      { timeout: 10000 },
    )
    .catch(() => (seen = false))
  await act()
  const r = await resp
  check(
    `${what} reached the server`,
    seen && r && r.ok(),
    seen && r ? `HTTP ${r.status()}` : 'no request',
  )
  await saved(page)
}

const pickOption = async (page, select, label) => {
  await page.click(tid(select), { until: '.p-select-option' })
  await page.raw.locator('.p-select-option', { hasText: label }).first().click()
}

const fieldRow = name => tid(`dl-field-${name}`)

drive('a new draft project is made through the API', async () => {
  const { projectID } = throwawayProject(NAME)
  check('the project exists', !!projectID, projectID)
  writeFileSync(STATE, JSON.stringify({ projectID }))
})

drive('an empty data layer offers the single New module action', async page => {
  const { projectID } = state()
  await page.open(url(projectID), { until: `${tid('dl-empty')}, ${tid('dl-no-namespace')}` })
  check('empty state, not "no namespace"', (await count(page, tid('dl-empty'))) === 1)
  check('empty text', (await text(page, tid('dl-empty'))).startsWith('No modules yet.'))
  check(
    'exactly one New module, inside the empty state',
    (await count(page, tid('dl-new'))) === 1 &&
      (await count(page, `${tid('dl-empty')} ${tid('dl-new')}`)) === 1,
  )
  check(
    'Co-pilot in the toolbar',
    (await count(page, `${tid('dl-toolbar')} ${tid('copilot-open')}`)) === 1,
  )
  check('no Dependency graph', (await page.raw.getByText('Dependency graph').count()) === 0)
  check('Cards/List toggle in the header', (await count(page, tid('view-list'))) === 1)
})

drive('New module adds "Module 1" with a Name field and stays on the list', async page => {
  const { projectID } = state()
  await page.open(url(projectID), { until: tid('dl-new') })
  await page.click(tid('dl-new'), { until: tid('dl-grid') })
  let ids = await cardIds(page)
  check('one card', ids.length === 1, ids.join())
  const first = ids[0]
  const card = tid(`dl-card-${first}`)
  check('card name Module 1', (await text(page, `${card} ${tid('dl-card-name')}`)) === 'Module 1')
  check('card count 1 field', (await text(page, `${card} ${tid('dl-card-count')}`)) === '1 field')
  check('excerpt Name', (await text(page, `${card} ${tid('dl-card-excerpt')}`)) === 'Name')
  check('1 field type', (await text(page, `${card} ${tid('dl-card-kinds')}`)) === '1 field type')
  check(
    'No relations',
    (await text(page, `${card} ${tid('dl-card-relations')}`)) === 'No relations',
  )
  check(
    'footer',
    (await text(page, `${card} ${tid('dl-card-footer')}`)) === 'No relations to other modules',
  )
  check('still on the list', !new URL(page.raw.url()).searchParams.get('record'))
  check(
    'New module sits in the toolbar now',
    (await count(page, `${tid('dl-toolbar')} ${tid('dl-new')}`)) === 1,
  )
  check('no dashed create card', (await count(page, `${tid('dl-grid')} .border-dashed`)) === 0)
  await page.click(tid('dl-new'), { settle: 0 })
  await holds(
    page,
    () =>
      [...document.querySelectorAll('[data-test-id^="dl-card-"]')].filter(e =>
        /^dl-card-\d+$/.test(e.getAttribute('data-test-id')),
      ).length === 2,
  )
  ids = await cardIds(page)
  check('second card', ids.length === 2, ids.join())
  const second = ids.find(id => id !== first)
  check(
    'second is Module 2',
    (await text(page, `${tid(`dl-card-${second}`)} ${tid('dl-card-name')}`)) === 'Module 2',
  )
  save({ first, second })
  await page.raw.screenshot({ path: `${SP}/dl-grid.png` })
})

drive('a module opens as a record and renames inline', async page => {
  const { projectID, first } = state()
  await page.open(url(projectID), { until: tid(`dl-card-${first}`) })
  await page.click(tid(`dl-card-${first}`), { until: tid('dl-record') })
  check('record in the url', new URL(page.raw.url()).searchParams.get('record') === first)
  check('toggle hidden on a record', (await count(page, tid('view-list'))) === 0)
  check('count pill', (await text(page, tid('dl-record-count'))) === '1 field')
  check('relations pill', (await text(page, tid('dl-record-relations'))) === 'No relations')
  check('version chip', (await text(page, tid('dl-record-version'))) === 'v1 · Draft')
  check('subtitle', (await text(page, tid('dl-record'))).includes('Module · 1 field'))
  check('Name row shows Text', (await text(page, fieldRow('Name'))).includes('Text'))

  await page.click(tid('dl-module-name'), { until: tid('dl-module-name-input') })
  await page.fill(tid('dl-module-name-input'), 'Students')
  await writes(page, () => page.raw.press(tid('dl-module-name-input'), 'Enter'), 'rename')
  check('renamed', (await text(page, tid('dl-module-name'))) === 'Students')

  await page.click(tid('dl-module-name'), { until: tid('dl-module-name-input') })
  await page.fill(tid('dl-module-name-input'), 'Discarded')
  await page.raw.press(tid('dl-module-name-input'), 'Escape')
  check('Escape keeps the name', (await text(page, tid('dl-module-name'))) === 'Students')

  await page.click(tid('dl-module-name'), { until: tid('dl-module-name-input') })
  await page.fill(tid('dl-module-name-input'), '   ')
  await page.raw.press(tid('dl-module-name-input'), 'Enter')
  check('empty name refused', (await text(page, tid('dl-module-name'))) === 'Students')
  await page.click(tid('dl-back'), { until: tid('dl-grid') })
  check(
    'card carries the new name',
    (await text(page, `${tid(`dl-card-${first}`)} ${tid('dl-card-name')}`)) === 'Students',
  )
})

drive('fields are added, relabelled, retyped and made Multiple', async page => {
  const { projectID, first } = state()
  await page.open(url(projectID, first), { until: tid('dl-add-field') })
  await writes(page, () => page.click(tid('dl-add-field')), 'add field')
  check('new row is open', (await count(page, `${fieldRow('NewField')}[data-editing]`)) === 1)
  const focused = await page.raw.evaluate(() =>
    document.activeElement?.getAttribute('data-test-id'),
  )
  check('its label has the focus', focused === 'dl-field-label-input', focused)
  check(
    'label reads New field',
    (await page.raw.locator(tid('dl-field-label-input')).inputValue()) === 'New field',
  )

  await page.fill(tid('dl-field-label-input'), 'Score')
  await writes(page, () => page.raw.press(tid('dl-field-label-input'), 'Enter'), 'relabel')
  await writes(page, () => pickOption(page, 'dl-field-kind', 'Number'), 'retype to Number')
  check('Multiple offered for Number', (await count(page, tid('dl-field-multi'))) === 1)
  await writes(page, () => page.click(tid('dl-field-multi')), 'Multiple on')
  await page.raw.screenshot({ path: `${SP}/dl-record-editing.png` })
  await page.click(tid('dl-field-done'))
  const row = await text(page, fieldRow('NewField'))
  check(
    'row keeps its key and shows Score · Number · Multiple',
    row.includes('Score') && row.includes('Number') && row.includes('Multiple'),
    row,
  )

  await writes(page, () => page.click(tid('dl-add-field')), 'add second field')
  await page.fill(tid('dl-field-label-input'), 'Active')
  await writes(page, () => page.raw.press(tid('dl-field-label-input'), 'Enter'), 'label Active')
  await writes(
    page,
    () => pickOption(page, 'dl-field-kind', 'Checkbox (Y/N)'),
    'retype to Checkbox',
  )
  check('no Multiple for a checkbox', (await count(page, tid('dl-field-multi'))) === 0)
  check(
    'second field keyed NewField2',
    (await count(page, `${fieldRow('NewField2')}[data-editing]`)) === 1,
  )
  await page.raw.press(tid('dl-field-label-input'), 'Escape')
  check('Escape closes the row', (await count(page, '[data-editing]')) === 0)
  check('header counts 3 fields', (await text(page, tid('dl-record-count'))) === '3 fields')
})

drive('a Relation field points at another module and counts as a relation', async page => {
  const { projectID, first, second } = state()
  await page.open(url(projectID, first), { until: tid('dl-add-field') })
  await writes(page, () => page.click(tid('dl-add-field')), 'add field')
  await page.fill(tid('dl-field-label-input'), 'Counsellor')
  await writes(page, () => page.raw.press(tid('dl-field-label-input'), 'Enter'), 'label Counsellor')
  await writes(page, () => pickOption(page, 'dl-field-kind', 'Relation'), 'retype to Relation')
  check(
    'relation without target is not counted',
    (await text(page, tid('dl-record-relations'))) === 'No relations',
  )
  await writes(page, () => pickOption(page, 'dl-field-module', 'Module 2'), 'target Module 2')
  check(
    'relations pill reads 1 relation',
    (await text(page, tid('dl-record-relations'))) === '1 relation',
  )
  await page.click(tid('dl-field-done'))
  check('row names the target', (await text(page, fieldRow('NewField3'))).includes('Module 2'))
  await page.click(tid('dl-back'), { until: tid('dl-grid') })
  const card = tid(`dl-card-${first}`)
  check(
    'card relations pill',
    (await text(page, `${card} ${tid('dl-card-relations')}`)) === '1 relation',
  )
  check(
    'card footer',
    (await text(page, `${card} ${tid('dl-card-footer')}`)) === '1 relation to another module',
  )
  check(
    'card field types',
    (await text(page, `${card} ${tid('dl-card-kinds')}`)) === '4 field types',
  )
  check(
    'Module 2 has none',
    (await text(page, `${tid(`dl-card-${second}`)} ${tid('dl-card-relations')}`)) ===
      'No relations',
  )
})

drive('a Select field takes options, and a field is deleted after confirmation', async page => {
  const { projectID, first } = state()
  await page.open(url(projectID, first), { until: tid('dl-add-field') })
  await writes(page, () => page.click(tid('dl-add-field')), 'add field')
  await page.fill(tid('dl-field-label-input'), 'Level')
  await writes(page, () => page.raw.press(tid('dl-field-label-input'), 'Enter'), 'label Level')
  await writes(page, () => pickOption(page, 'dl-field-kind', 'Select'), 'retype to Select')
  await page.fill(tid('dl-field-options-input'), 'Low')
  await writes(page, () => page.raw.press(tid('dl-field-options-input'), 'Enter'), 'option Low')
  await page.fill(tid('dl-field-options-input'), 'High')
  await writes(page, () => page.raw.press(tid('dl-field-options-input'), 'Enter'), 'option High')
  await page.click(tid('dl-field-done'))
  check('row lists the options', (await text(page, fieldRow('NewField4'))).includes('Low, High'))

  await page.click(`${fieldRow('NewField2')} ${tid('dl-field-edit')}`, {
    until: tid('dl-field-delete'),
  })
  await page.click(tid('dl-field-delete'), { until: tid('dl-field-delete-confirm') })
  check(
    'confirmation names the field',
    (await page.raw.locator('.p-confirmdialog').innerText()).includes('“Active”'),
  )
  await writes(page, () => page.click(tid('dl-field-delete-confirm')), 'delete field')
  check('Active row gone', (await count(page, fieldRow('NewField2'))) === 0)
})

drive('everything survives a reload', async page => {
  const { projectID, first } = state()
  await page.open(url(projectID, first), { until: tid('dl-record') })
  check('name', (await text(page, tid('dl-module-name'))) === 'Students')
  check('4 fields', (await text(page, tid('dl-record-count'))) === '4 fields')
  check('1 relation', (await text(page, tid('dl-record-relations'))) === '1 relation')
  const rows = await page.raw.evaluate(() =>
    [...document.querySelectorAll('[data-test-id^="dl-field-"]')]
      .map(e => e.getAttribute('data-test-id'))
      .filter(id => /^dl-field-[A-Z]/.test(id)),
  )
  check(
    'rows in order',
    JSON.stringify(rows) ===
      JSON.stringify([
        'dl-field-Name',
        'dl-field-NewField',
        'dl-field-NewField3',
        'dl-field-NewField4',
      ]),
    rows.join(),
  )
  const score = await text(page, fieldRow('NewField'))
  check(
    'Score · Number · Multiple',
    score.includes('Score') && score.includes('Number') && score.includes('Multiple'),
    score,
  )
  const rel = await text(page, fieldRow('NewField3'))
  check(
    'Counsellor · Relation → Module 2',
    rel.includes('Counsellor') && rel.includes('Relation') && rel.includes('Module 2'),
    rel,
  )
  const sel = await text(page, fieldRow('NewField4'))
  check(
    'Level · Select · Low, High',
    sel.includes('Level') && sel.includes('Select') && sel.includes('Low, High'),
    sel,
  )
  await page.raw.screenshot({ path: `${SP}/dl-record.png` })
})

drive(
  'a refused save shows the error toast and puts the row back',
  async page => {
    const { projectID, first } = state()
    await page.open(url(projectID, first), { until: fieldRow('NewField4') })
    await page.raw.route(/\/namespace\/\d+\/module\/\d+$/, route =>
      route.request().method() === 'POST'
        ? route.fulfill({
            status: 400,
            contentType: 'application/json',
            body: JSON.stringify({ error: { message: 'refused by the drive suite' } }),
          })
        : route.continue(),
    )
    await page.click(`${fieldRow('NewField4')} ${tid('dl-field-edit')}`, {
      until: tid('dl-field-label-input'),
    })
    await page.fill(tid('dl-field-label-input'), 'Refused label')
    await page.raw.press(tid('dl-field-label-input'), 'Enter')
    await page.raw
      .locator('.p-toast-message')
      .first()
      .waitFor({ timeout: 10000 })
      .catch(() => {})
    await valueIs(page, tid('dl-field-label-input'), 'Level')
    check('error toast shown', (await page.raw.locator('.p-toast-message').count()) > 0)
    check(
      'label reverted',
      (await page.raw.locator(tid('dl-field-label-input')).inputValue()) === 'Level',
    )
    await page.raw.unroute(/\/namespace\/\d+\/module\/\d+$/)
    await page.open(url(projectID, first), { until: fieldRow('NewField4') })
    check('server kept Level', (await text(page, fieldRow('NewField4'))).startsWith('Level'))
  },
  { allowProblems: true },
)

drive('Cards/List toggles to a table with the same facts', async page => {
  const { projectID, first } = state()
  await page.open(url(projectID), { until: tid('dl-grid') })
  await page.click(tid('view-list'), { until: tid('dl-table') })
  const row = await text(page, tid(`dl-row-${first}`))
  check('row names the module', row.includes('Students'), row)
  const tr = await text(page, `${tid('dl-table')} tr:has(${tid(`dl-row-${first}`)})`)
  check(
    'row facts',
    tr.includes('4 fields') && tr.includes('4 field types') && tr.includes('1 relation'),
    tr,
  )
  await page.raw.screenshot({ path: `${SP}/dl-list.png` })
  await page.click(`${tid('dl-table')} tr:has(${tid(`dl-row-${first}`)})`, {
    until: tid('dl-record'),
  })
  check('row opens the record', new URL(page.raw.url()).searchParams.get('record') === first)
  await page.click(tid('dl-back'), { until: tid('dl-table') })
  await page.click(tid('view-cards'), { until: tid('dl-grid') })
})

// Marks every copy of `projectID` in a JSON body as published.
const publish = (node, projectID) => {
  if (Array.isArray(node)) return node.forEach(n => publish(n, projectID))
  if (!node || typeof node !== 'object') return
  if (String(node.projectID) === projectID && 'status' in node) node.status = 'published'
  Object.values(node).forEach(v => publish(v, projectID))
}

drive(
  'the active CRM version offers no New module',
  async page => {
    await page.open(url(ACTIVE), {
      until: `${tid('dl-grid')}, ${tid('dl-empty')}, ${tid('dl-failed')}, ${tid('dl-no-namespace')}`,
    })
    check('read-only note', (await count(page, tid('read-only-note'))) === 1)
    check('no New module', (await count(page, tid('dl-new'))) === 0)
  },
  { allowProblems: true },
)

drive('a published version shows its modules with no write controls', async page => {
  const { projectID, first } = state()
  await page.raw.route(/\/system\/projects/, async route => {
    if (route.request().method() !== 'GET') return route.continue()
    const resp = await route.fetch()
    const body = await resp.json()
    publish(body, projectID)
    await route.fulfill({ response: resp, json: body })
  })
  await page.open(url(projectID), { until: tid('dl-grid') })
  check('read-only note', (await count(page, tid('read-only-note'))) === 1)
  check('no New module', (await count(page, tid('dl-new'))) === 0)
  await page.click(tid(`dl-card-${first}`), { until: tid('dl-record') })
  check(
    'name is plain text',
    (await page.raw.locator(`span${tid('dl-module-name')}`).count()) === 1,
  )
  check('no Add field', (await count(page, tid('dl-add-field'))) === 0)
  check('no field edit buttons', (await count(page, tid('dl-field-edit'))) === 0)
  check(
    'labels are not buttons',
    (await page.raw.locator(`button${tid('dl-field-label')}`).count()) === 0,
  )
  check('no save status', (await count(page, tid('record-status'))) === 0)
  check(
    'version chip reads Current',
    (await text(page, tid('dl-record-version'))) === 'v1 · Current',
  )
  check('fields still listed', (await text(page, fieldRow('NewField'))).includes('Score'))
  await page.raw.screenshot({ path: `${SP}/dl-record-readonly.png` })
})
