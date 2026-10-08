import { check, drive } from '../../drive.mjs'
import { checkDir } from './_state.mjs'
import { mkdirSync, readFileSync, writeFileSync } from 'node:fs'
import { api, holds, liveProject, saved, throwawayProject, valueIs } from './_shared.mjs'

// Build › Data Layer, end to end on a throwaway draft project made through the
// API; read-only checks on the active CRM project (never written).
const SP = checkDir()
mkdirSync(SP, { recursive: true })
const STATE = `${SP}/datalayer.state.json`
const ACTIVE = liveProject(`Live ${Date.now().toString(36)}`).projectID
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
  await act()
  let seen = true
  const resp = page.raw
    .waitForResponse(
      r => r.request().method() === 'POST' && /\/namespace\/\d+\/module\//.test(r.url()),
      { timeout: 10000 },
    )
    .catch(() => (seen = false))
  await page.click(`${tid('record-header')} ${tid('record-save')}`)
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
    'exactly one New module, in the toolbar',
    (await count(page, tid('dl-new'))) === 1 &&
      (await count(page, `${tid('dl-toolbar')} ${tid('dl-new')}`)) === 1,
  )
  check(
    'Companion in the toolbar',
    (await count(page, `${tid('dl-toolbar')} ${tid('companion-open')}`)) === 1,
  )
  check('no Dependency graph', (await page.raw.getByText('Dependency graph').count()) === 0)
  check('Cards/List toggle in the header', (await count(page, tid('view-list'))) === 1)
})

drive('New module makes "Module 1" with a Name field and opens it in the pane', async page => {
  const { projectID } = state()
  await page.open(url(projectID), { until: tid('dl-new') })
  await page.click(tid('dl-new'), { until: tid('dl-record') })
  const first = new URL(page.raw.url()).searchParams.get('record')
  check('the new module is in the URL', /^\d+$/.test(first || ''), first)
  check(
    'its name is ready to change',
    (await page.raw.locator(tid('dl-module-name')).inputValue()) === 'Module 1',
  )
  check('nothing to save yet', await page.raw.locator(tid('record-save')).isDisabled())
  await page.click(tid('dl-back'), { until: tid('dl-grid') })
  let ids = await cardIds(page)
  check('one card', ids.length === 1, ids.join())
  const card = tid(`dl-card-${first}`)
  check('card name Module 1', (await text(page, `${card} ${tid('dl-card-name')}`)) === 'Module 1')
  check('card count 1 field', (await text(page, `${card} ${tid('dl-card-count')}`)) === '1 field')
  check('excerpt Name', (await text(page, `${card} ${tid('dl-card-excerpt')}`)) === 'Name')
  check('1 field type', (await text(page, `${card} ${tid('dl-card-kinds')}`)) === '1 field type')
  check(
    'No relations',
    (await text(page, `${card} ${tid('dl-card-relations')}`)) === 'No relations',
  )
  check('no relations footer', (await count(page, `${card} ${tid('dl-card-footer')}`)) === 0)
  check(
    'New module sits in the toolbar now',
    (await count(page, `${tid('dl-toolbar')} ${tid('dl-new')}`)) === 1,
  )
  check('no dashed create card', (await count(page, `${tid('dl-grid')} .border-dashed`)) === 0)
  await page.click(tid('dl-new'), { until: tid('dl-record') })
  const second = new URL(page.raw.url()).searchParams.get('record')
  check(
    'second is Module 2',
    (await page.raw.locator(tid('dl-module-name')).inputValue()) === 'Module 2',
  )
  await page.click(tid('dl-back'), { until: tid('dl-grid') })
  ids = await cardIds(page)
  check('two cards', ids.length === 2 && ids.includes(second), ids.join())
  save({ first, second })
  await page.raw.screenshot({ path: `${SP}/dl-grid.png` })
})

drive('a module opens in the pane; name and description save on Save', async page => {
  const { projectID, first } = state()
  await page.open(url(projectID), { until: tid(`dl-card-${first}`) })
  await page.click(tid(`dl-card-${first}`), { until: tid('dl-record') })
  check('record in the url', new URL(page.raw.url()).searchParams.get('record') === first)
  check('toggle hidden on a record', (await count(page, tid('view-list'))) === 0)
  check('count pill', (await text(page, tid('dl-record-count'))) === '1 field')
  check('relations pill', (await text(page, tid('dl-record-relations'))) === 'No relations')
  check('version chip', (await text(page, tid('dl-record-version'))) === 'v1 · Draft')
  check(
    'no description: its handle under the name, not the counts the tags show',
    /^Handle: \S+$/.test(await text(page, tid('record-subtitle'))),
  )
  check('one header band', (await count(page, tid('pane-header'))) === 0)
  check('Name row shows Text', (await text(page, fieldRow('Name'))).includes('Text'))
  check('Save waits for a change', await page.raw.locator(tid('record-save')).isDisabled())

  await page.fill(tid('dl-module-name'), '   ')
  check('an empty name cannot be saved', await page.raw.locator(tid('record-save')).isDisabled())
  await page.fill(tid('dl-module-name'), 'Students')
  await page.fill(tid('dl-module-description'), 'One row per enrolled student')
  check('the header follows the edit', (await text(page, tid('record-title'))) === 'Students')
  await writes(page, async () => {}, 'name and description')
  check(
    'the description under the name',
    (await text(page, tid('record-subtitle'))) === 'One row per enrolled student',
  )
  check('Save off again', await page.raw.locator(tid('record-save')).isDisabled())
  await page.click(tid('dl-back'), { until: tid('dl-grid') })
  check(
    'card carries the new name',
    (await text(page, `${tid(`dl-card-${first}`)} ${tid('dl-card-name')}`)) === 'Students',
  )
})

drive('an unsaved change asks before it is dropped', async page => {
  const { projectID, first } = state()
  await page.open(`${url(projectID)}?record=${first}`, { until: tid('dl-record') })
  await page.fill(tid('dl-module-description'), 'Not kept')
  await page.click(tid('dl-back'), { until: tid('record-discard-confirm') })
  await page.raw.locator('.p-confirmdialog-reject-button').click()
  check('kept editing', (await count(page, tid('dl-record'))) === 1)
  await page.click(tid('dl-back'), { until: tid('record-discard-confirm') })
  await page.click(tid('record-discard-confirm'), { until: tid('dl-grid') })
  await page.click(tid(`dl-card-${first}`), { until: tid('dl-record') })
  check(
    'the old description stands',
    (await page.raw.locator(tid('dl-module-description')).inputValue()) ===
      'One row per enrolled student',
  )
})

drive('fields are added, relabelled, retyped and made Multiple', async page => {
  const { projectID, first } = state()
  await page.open(url(projectID, first), { until: tid('dl-add-field') })
  await page.click(tid('dl-add-field'), { until: `${fieldRow('NewField')}[data-editing]` })
  check('new row is open', (await count(page, `${fieldRow('NewField')}[data-editing]`)) === 1)
  const focused = await page.raw.evaluate(() =>
    document.activeElement?.getAttribute('data-test-id'),
  )
  check('its label has the focus', focused === 'dl-field-label-input', focused)
  await writes(page, async () => {}, 'add field')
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
  const row = await text(page, fieldRow('Score'))
  check(
    'row is keyed from its first label and shows Score · Number · Multiple',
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
    'second field keyed from its label',
    (await count(page, `${fieldRow('Active')}[data-editing]`)) === 1,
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
  check('row names the target', (await text(page, fieldRow('Counsellor'))).includes('Module 2'))
  await page.click(tid('dl-back'), { until: tid('dl-grid') })
  const card = tid(`dl-card-${first}`)
  check(
    'card relations pill',
    (await text(page, `${card} ${tid('dl-card-relations')}`)) === '1 relation',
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
  check('row lists the options', (await text(page, fieldRow('Level'))).includes('Low, High'))

  await page.click(`${fieldRow('Active')} ${tid('dl-field-edit')}`, {
    until: tid('dl-field-delete'),
  })
  await page.click(tid('dl-field-delete'), { until: tid('dl-field-delete-confirm') })
  check(
    'confirmation names the field',
    (await page.raw.locator('.p-confirmdialog').innerText()).includes('“Active”'),
  )
  await writes(page, () => page.click(tid('dl-field-delete-confirm')), 'delete field')
  check('Active row gone', (await count(page, fieldRow('Active'))) === 0)
})

drive('everything survives a reload', async page => {
  const { projectID, first } = state()
  await page.open(url(projectID, first), { until: tid('dl-record') })
  check('name', (await page.raw.locator(tid('dl-module-name')).inputValue()) === 'Students')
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
      JSON.stringify(['dl-field-Name', 'dl-field-Score', 'dl-field-Counsellor', 'dl-field-Level']),
    rows.join(),
  )
  const score = await text(page, fieldRow('Score'))
  check(
    'Score · Number · Multiple',
    score.includes('Score') && score.includes('Number') && score.includes('Multiple'),
    score,
  )
  const rel = await text(page, fieldRow('Counsellor'))
  check(
    'Counsellor · Relation → Module 2',
    rel.includes('Counsellor') && rel.includes('Relation') && rel.includes('Module 2'),
    rel,
  )
  const sel = await text(page, fieldRow('Level'))
  check(
    'Level · Select · Low, High',
    sel.includes('Level') && sel.includes('Select') && sel.includes('Low, High'),
    sel,
  )
  await page.raw.screenshot({ path: `${SP}/dl-record.png` })
})

// The stored module, read straight from the API.
const stored = () => {
  const { projectID, first } = state()
  const ns = api('GET', `/system/projects/${projectID}`).config.namespaceID
  return { ns, module: api('GET', `/compose/namespace/${ns}/module/${first}`) }
}
const storedField = name => stored().module.fields.find(f => f.name === name)
const writeStored = edit => {
  const { ns, module } = stored()
  edit(module)
  api('POST', `/compose/namespace/${ns}/module/${module.moduleID}`, module)
}
const tabCount = (page, key) => text(page, tid(`dl-tab-${key}-count`))
const openTab = (page, key) => page.click(tid(`dl-tab-${key}`), { until: tid(`dl-rules-${key}`) })
const ruleCard = (name, i) => tid(`dl-rule-${name}-${i}`)
const typeExpr = async (page, expr) => {
  await page.raw.locator(`${tid('dl-rule-editor')} .cm-content`).click()
  await page.raw.keyboard.type(expr)
}

drive('the record opens on Fields, with a count on every tab', async page => {
  const { projectID, first } = state()
  await page.open(url(projectID, first), { until: tid('dl-tab-fields') })
  check(
    'Fields is selected',
    (await page.raw.getAttribute(tid('dl-tab-fields'), 'aria-selected')) === 'true',
  )
  check('Fields counts 4', (await tabCount(page, 'fields')) === '4')
  for (const key of ['sanitization', 'validation', 'formatting']) {
    check(`${key} counts 0`, (await tabCount(page, key)) === '0')
  }
  await openTab(page, 'sanitization')
  const flow = await text(page, tid('dl-rules-flow'))
  check('flow strip', flow === 'Value entered Sanitize Validate Stored', flow)
  check('empty state', (await count(page, tid('dl-rules-empty'))) === 1)
  check('fields list hidden', (await count(page, tid('dl-fields'))) === 0)
})

drive('a sanitizer preset is one click and stores its expression', async page => {
  const { projectID, first } = state()
  await page.open(url(projectID, first), { until: tid('dl-tab-sanitization') })
  await openTab(page, 'sanitization')
  check('Text field offers its presets', (await count(page, tid('dl-rules-add-trim'))) === 1)
  await writes(page, () => page.click(tid('dl-rules-add-trim')), 'add Trim spaces')
  const card = ruleCard('Name', 0)
  check('card is the Trim preset', (await page.raw.getAttribute(card, 'data-preset')) === 'trim')
  check(
    'card says it',
    (await text(page, `${card} ${tid('dl-rule-says')}`)) ===
      'Remove spaces before and after the value',
  )
  check(
    'card shows the expression',
    (await text(page, `${card} ${tid('dl-rule-expr')}`)) === 'trim(value)',
  )
  check('tab counts 1', (await tabCount(page, 'sanitization')) === '1')
  const f = storedField('Name')
  check(
    'stored',
    JSON.stringify(f.expressions.sanitizers) === '["trim(value)"]',
    JSON.stringify(f.expressions),
  )
  await pickOption(page, 'dl-rules-field', 'Score')
  check('a Number field has no text presets', (await count(page, tid('dl-rules-add-trim'))) === 0)
  check('but can take a custom one', (await count(page, tid('dl-rules-add-custom'))) === 1)
})

drive('validation takes Required, a parameter preset and a custom rule', async page => {
  const { projectID, first } = state()
  await page.open(url(projectID, first), { until: tid('dl-tab-validation') })
  await openTab(page, 'validation')
  check('intro', (await text(page, tid('dl-rules-validation'))).includes('Checked on every save'))

  await writes(page, () => page.click(tid('dl-rules-add-required')), 'Required on Name')
  check(
    'Required card',
    (await page.raw.getAttribute(ruleCard('Name', 'required'), 'data-preset')) === 'required',
  )
  check('Required offered no more', (await count(page, tid('dl-rules-add-required'))) === 0)
  check('Required is the field flag', storedField('Name').isRequired === true)

  await pickOption(page, 'dl-rules-field', 'Score')
  await page.click(tid('dl-rules-add-range'), { until: tid('dl-rules-params') })
  check('Add waits for both bounds', await page.raw.isDisabled(tid('dl-rules-param-add')))
  await page.fill(`${tid('dl-rules-param-min')} input`, '1')
  await page.fill(`${tid('dl-rules-param-max')} input`, '5')
  await page.raw.keyboard.press('Tab')
  await writes(page, () => page.click(tid('dl-rules-param-add')), 'add Between 1 and 5')
  const range = storedField('Score').expressions.validators[0]
  check(
    'range stored as its rejection',
    range.test === 'values.Score < 1 || values.Score > 5',
    range.test,
  )
  check('range message', range.error === 'Score must be between 1 and 5', range.error)
  check(
    'card reads it back',
    (await text(page, `${ruleCard('Score', 0)} ${tid('dl-rule-says')}`)) ===
      'it is below 1 or above 5',
  )

  await pickOption(page, 'dl-rules-field', 'Level')
  await page.click(tid('dl-rules-add-custom'), { until: tid('dl-rule-editor') })
  check('a blank custom rule cannot be saved', await page.raw.isDisabled(tid('dl-rule-save')))
  await typeExpr(page, 'value == "Mid"')
  check('nor one without a message', await page.raw.isDisabled(tid('dl-rule-save')))
  await page.fill(tid('dl-rule-error-input'), 'Mid is retired')
  await writes(page, () => page.click(tid('dl-rule-save')), 'save custom validator')
  const custom = storedField('Level').expressions.validators[0]
  check(
    'custom stored',
    custom.test === 'value == "Mid"' && custom.error === 'Mid is retired',
    JSON.stringify(custom),
  )
  check(
    'custom card',
    (await page.raw.getAttribute(ruleCard('Level', 0), 'data-preset')) === 'custom',
  )
  check('tab counts 3', (await tabCount(page, 'validation')) === '3')
  await page.raw.screenshot({ path: `${SP}/dl-validation.png` })
})

drive('a rule written through the API shows as Custom and edits into a preset', async page => {
  const { projectID, first } = state()
  writeStored(m => {
    m.fields.find(f => f.name === 'Name').expressions.sanitizers.push('toUpper(trim(value))')
  })
  await page.open(url(projectID, first), { until: tid('dl-tab-sanitization') })
  check('counted', (await tabCount(page, 'sanitization')) === '2')
  await openTab(page, 'sanitization')
  const card = ruleCard('Name', 1)
  check('shown as Custom', (await page.raw.getAttribute(card, 'data-preset')) === 'custom')
  check(
    'with its expression',
    (await text(page, `${card} ${tid('dl-rule-expr')}`)) === 'toUpper(trim(value))',
  )
  await page.click(`${card} ${tid('dl-rule-edit')}`, { until: tid('dl-rule-editor') })
  await page.raw.locator(`${tid('dl-rule-editor')} .cm-content`).click()
  await page.raw.keyboard.press('ControlOrMeta+a')
  await page.raw.keyboard.type('toLower(value)')
  await writes(page, () => page.click(tid('dl-rule-save')), 'save edited sanitizer')
  check('now the Lowercase preset', (await page.raw.getAttribute(card, 'data-preset')) === 'lower')
  check(
    'stored in place',
    JSON.stringify(storedField('Name').expressions.sanitizers) ===
      '["trim(value)","toLower(value)"]',
  )
})

drive('a formatter is added and deleted', async page => {
  const { projectID, first } = state()
  await page.open(url(projectID, first), { until: tid('dl-tab-formatting') })
  await openTab(page, 'formatting')
  check('formatting flow', (await text(page, tid('dl-rules-flow'))) === 'Stored Format Shown')
  await writes(page, () => page.click(tid('dl-rules-add-upper')), 'add Uppercase')
  check(
    'stored',
    JSON.stringify(storedField('Name').expressions.formatters) === '["toUpper(value)"]',
  )
  const { ns, module } = stored()
  const rec = api('POST', `/compose/namespace/${ns}/module/${module.moduleID}/record/`, {
    values: [{ name: 'Name', value: '  Ana ' }],
  })
  check(
    'a record keeps its sanitized value',
    rec.values.find(v => v.name === 'Name')?.value === 'ana',
    JSON.stringify(rec.values),
  )
  check(
    'and is shown formatted beside it',
    JSON.stringify(rec.formatted?.Name) === '["ANA"]',
    JSON.stringify(rec.formatted),
  )
  api('DELETE', `/compose/namespace/${ns}/module/${module.moduleID}/record/${rec.recordID}`)
  await writes(
    page,
    () => page.click(`${ruleCard('Name', 0)} ${tid('dl-rule-delete')}`),
    'delete formatter',
  )
  check('gone from the tab', (await count(page, ruleCard('Name', 0))) === 0)
  check('gone from the module', !(storedField('Name').expressions.formatters || []).length)
})

drive('Must be unique: Exact is the field flag, the other modes a strict rule', async page => {
  const { projectID, first } = state()
  await page.open(url(projectID, first), { until: fieldRow('Name') })
  const row = fieldRow('Name')
  await writes(page, () => page.click(`${row} ${tid('dl-field-unique-toggle')}`), 'unique on')
  check('Exact stored as isUnique', storedField('Name').options.isUnique === true)
  await writes(page, () => pickOption(page, 'dl-field-unique-mode', 'Ignore case'), 'Ignore case')
  let { module } = stored()
  const rules = module.config.recordDeDup?.rules || []
  check('isUnique cleared', !module.fields.find(f => f.name === 'Name').options.isUnique)
  check(
    'one strict ignore-case rule on Name',
    rules.length === 1 &&
      rules[0].strict &&
      rules[0].constraints[0].attribute === 'Name' &&
      rules[0].constraints[0].modifier === 'ignore-case',
    JSON.stringify(rules),
  )
  await page.open(url(projectID, first), { until: fieldRow('Name') })
  check(
    'mode survives a reload',
    (await text(page, `${row} ${tid('dl-field-unique-mode')}`)).includes('Ignore case'),
  )
  await writes(page, () => page.click(`${row} ${tid('dl-field-unique-toggle')}`), 'unique off')
  ;({ module } = stored())
  check('rule removed', !(module.config.recordDeDup?.rules || []).length)
  check('flag still off', !module.fields.find(f => f.name === 'Name').options.isUnique)
})

drive('a field shows its default value and whether it is calculated', async page => {
  const { projectID, first } = state()
  writeStored(m => {
    m.fields.find(f => f.name === 'Level').defaultValue = [{ name: 'Level', value: 'Low' }]
    ;(m.fields.find(f => f.name === 'Counsellor').expressions ||= {}).value = 'null'
  })
  await page.open(url(projectID, first), { until: fieldRow('Level') })
  check(
    'Default chip',
    (await text(page, `${fieldRow('Level')} ${tid('dl-field-default')}`)) === 'Default: Low',
  )
  check(
    'Calculated chip',
    (await count(page, `${fieldRow('Counsellor')} ${tid('dl-field-calculated')}`)) === 1,
  )
  check(
    'no chips where there is nothing to say',
    (await count(
      page,
      `${fieldRow('Score')} ${tid('dl-field-default')}, ${fieldRow('Score')} ${tid('dl-field-calculated')}`,
    )) === 0,
  )
  await page.raw.screenshot({ path: `${SP}/dl-fields-tab.png` })
  writeStored(m => {
    ;(m.fields.find(f => f.name === 'Counsellor').expressions ||= {}).value = ''
  })
})

drive(
  'a refused save shows the error toast and keeps the edit to retry or discard',
  async page => {
    const { projectID, first } = state()
    await page.open(url(projectID, first), { until: fieldRow('Level') })
    await page.raw.route(/\/namespace\/\d+\/module\/\d+$/, route =>
      route.request().method() === 'POST'
        ? route.fulfill({
            status: 400,
            contentType: 'application/json',
            body: JSON.stringify({ error: { message: 'refused by the drive suite' } }),
          })
        : route.continue(),
    )
    await page.click(`${fieldRow('Level')} ${tid('dl-field-edit')}`, {
      until: tid('dl-field-label-input'),
    })
    await page.fill(tid('dl-field-label-input'), 'Refused label')
    await page.raw.press(tid('dl-field-label-input'), 'Enter')
    await page.click(`${tid('record-header')} ${tid('record-save')}`)
    await page.raw
      .locator('.p-toast-message')
      .first()
      .waitFor({ timeout: 10000 })
      .catch(() => {})
    check('error toast shown', (await page.raw.locator('.p-toast-message').count()) > 0)
    check(
      'the header says it failed',
      (await count(page, `${tid('record-status')}[data-status="error"]`)) === 1,
    )
    check(
      'the edit is kept',
      (await page.raw.locator(tid('dl-field-label-input')).inputValue()) === 'Refused label',
    )
    await page.raw.unroute(/\/namespace\/\d+\/module\/\d+$/)
    await page.click(tid('dl-back'), { until: tid('record-discard-confirm') })
    await page.click(tid('record-discard-confirm'), { until: tid('dl-grid') })
    await page.open(url(projectID, first), { until: fieldRow('Level') })
    check('server kept Level', (await text(page, fieldRow('Level'))).startsWith('Level'))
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
  'an active version offers no New module',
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
  check('name cannot be changed', await page.raw.locator(tid('dl-module-name')).isDisabled())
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
  check('fields still listed', (await text(page, fieldRow('Score'))).includes('Score'))
  check(
    'unique toggles are disabled',
    await page.raw.isDisabled(`${fieldRow('Name')} ${tid('dl-field-unique-toggle')} input`),
  )
  await page.click(tid('dl-tab-validation'), { until: tid('dl-rules-validation') })
  check('rules are listed', (await count(page, ruleCard('Level', 0))) === 1)
  check('no add bar', (await count(page, tid('dl-rules-add'))) === 0)
  check(
    'no rule delete or edit',
    (await count(page, `${tid('dl-rule-delete')}, ${tid('dl-rule-edit')}`)) === 0,
  )
  await page.raw.screenshot({ path: `${SP}/dl-record-readonly.png` })
})
