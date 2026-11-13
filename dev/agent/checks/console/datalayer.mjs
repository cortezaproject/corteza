import { check, drive } from '../../drive.mjs'
import { checkDir } from './_state.mjs'
import { mkdirSync, readFileSync, writeFileSync } from 'node:fs'
import {
  api,
  draftRevision,
  gone,
  liveProject,
  pick,
  saved,
  setLive,
  still,
  throwawayProject,
  tid,
} from './_shared.mjs'

// Build › Data Layer, end to end on a throwaway draft project made through the
// API; read-only checks on a throwaway live project (never written). A field
// edits in its dialog, Apply hands it back to the module, and the header's
// Save writes the module.
const SP = checkDir()
mkdirSync(SP, { recursive: true })
const STATE = `${SP}/datalayer.state.json`
const ACTIVE = liveProject(`Live ${Date.now().toString(36)}`).projectID
const NAME = `Data layer drive ${Date.now().toString(36)}`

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
const squash = s => s.replace(/\s+/g, ' ').trim()
const text = async (page, sel) => squash(await page.text(sel))
const texts = async (page, sel) => (await page.raw.locator(sel).allInnerTexts()).map(squash)
// The modules the relation chips among the `field` chips under `sel` link to.
const linkTargets = (page, sel, field) =>
  page.raw
    .locator(`${sel} ${tid(field)}[data-target]`)
    .evaluateAll(els => els.map(e => e.dataset.target))
const url = (projectID, record) =>
  `/projects/${projectID}/build/dataLayer${record ? `?panel=${record}` : ''}`

const cardIds = page =>
  page.raw.evaluate(() =>
    [...document.querySelectorAll('[data-test-id^="dl-card-"]')]
      .map(e => e.getAttribute('data-test-id'))
      .filter(id => /^dl-card-\d+$/.test(id))
      .map(id => id.replace('dl-card-', '')),
  )

// A module's name and description sit above its fields on Basics, the tab it
// opens on.
const details = page => page.click(tid('dl-tab-basics'), { until: tid('dl-module-name') })
const fieldsTab = page => page.click(tid('dl-tab-basics'), { until: tid('dl-fields') })

const saveOn = page => page.raw.locator(`${tid('panel-head')} ${tid('panel-save')}`).isEnabled()

// Presses the header's Save and waits for the module write it sets off.
const saves = async (page, what) => {
  const resp = page.raw
    .waitForResponse(
      r =>
        r.request().method() === 'POST' &&
        /\/namespace\/\d+\/module\//.test(r.url()) &&
        !r.url().includes('/consequences'),
      { timeout: 10000 },
    )
    .catch(() => null)
  await page.click(`${tid('panel-head')} ${tid('panel-save')}`)
  const r = await resp
  check(`${what} reached the server`, !!r && r.ok(), r ? `HTTP ${r.status()}` : 'no request')
  await saved(page)
}

// --- the field dialog ----------------------------------------------------------

// A field's key is its label in snake case: Name is name, Score is score.
const key = label => label.toLowerCase()
const fieldRow = label => tid(`dl-field-${key(label)}`)
const dialog = tid('dl-field-dialog')
const inDialog = id => `${dialog} ${tid(id)}`

// Clicks a row by its label column, clear of anything else in it.
const clickRow = async (page, sel, until) => {
  await page.raw.locator(sel).click({ position: { x: 24, y: 20 } })
  if (until) await page.raw.locator(until).first().waitFor({ timeout: 10000 })
  await still(page)
}

const openField = (page, name) => clickRow(page, fieldRow(name), dialog)

const applyField = async page => {
  await page.click(inDialog('dl-field-apply'), { settle: 0 })
  await gone(page, dialog)
}

const cancelField = async page => {
  await page.click(inDialog('dl-field-cancel'), { settle: 0 })
  await gone(page, dialog)
}

// Add field, then the label and type the dialog asks for.
const addField = async (page, label, kind) => {
  await page.click(tid('dl-add-field'), { until: dialog })
  await still(page)
  await page.fill(inDialog('dl-field-label-input'), label)
  if (kind) await pick(page, inDialog('dl-field-kind'), kind)
}

const isOn = (page, id) => page.raw.locator(`${inDialog(id)} input`).isChecked()
const rowLabel = (page, name) => text(page, `${fieldRow(name)} ${tid('dl-field-label')}`)

// The fields of the open module, as their rows list them.
const rowNames = page =>
  page.raw.evaluate(() =>
    [...document.querySelectorAll('[data-test-id="dl-field-label"]')]
      .map(e =>
        e.parentElement.closest('[data-test-id^="dl-field-"]')?.getAttribute('data-test-id'),
      )
      .filter(Boolean)
      .map(id => id.replace('dl-field-', '')),
  )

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
  check('Dependency graph in the header', (await count(page, tid('dependency-graph-open'))) === 1)
  check('Cards/List toggle in the header', (await count(page, tid('view-list'))) === 1)
})

drive('New module makes "Module 1" with a Name field and opens it in the pane', async page => {
  const { projectID } = state()
  await page.open(url(projectID), { until: tid('dl-new') })
  await page.click(tid('dl-new'), { until: tid('dl-panel') })
  const first = new URL(page.raw.url()).searchParams.get('panel')
  check('the new module is in the URL', /^\d+$/.test(first || ''), first)
  await details(page)
  check(
    'its name is ready to change',
    (await page.raw.locator(tid('dl-module-name')).inputValue()) === 'Module 1',
  )
  check('nothing to save yet', !(await saveOn(page)))
  await page.click(tid('dl-back'), { until: tid('dl-grid') })
  let ids = await cardIds(page)
  check('one card', ids.length === 1, ids.join())
  const card = tid(`dl-card-${first}`)
  check('card name Module 1', (await text(page, `${card} ${tid('dl-card-name')}`)) === 'Module 1')
  check('card count 1 field', (await text(page, `${card} ${tid('dl-card-count')}`)) === '1 field')
  const chips = await texts(page, `${card} ${tid('dl-card-field')}`)
  check('card names its one field, Name', JSON.stringify(chips) === '["Name"]', chips.join())
  check('no relations', (await linkTargets(page, card, 'dl-card-field')).length === 0)
  check('no description', (await count(page, `${card} ${tid('dl-card-description')}`)) === 0)
  check('last change', (await text(page, `${card} ${tid('dl-card-updated')}`)).length > 0)
  check(
    'New module sits in the toolbar now',
    (await count(page, `${tid('dl-toolbar')} ${tid('dl-new')}`)) === 1,
  )
  check('no dashed create card', (await count(page, `${tid('dl-grid')} .border-dashed`)) === 0)
  await page.click(tid('dl-new'), { until: tid('dl-panel') })
  const second = new URL(page.raw.url()).searchParams.get('panel')
  await details(page)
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
  await page.click(tid(`dl-card-${first}`), { until: tid('dl-panel') })
  check('record in the url', new URL(page.raw.url()).searchParams.get('panel') === first)
  check('toggle hidden on a record', (await count(page, tid('view-list'))) === 0)
  check('count pill', (await text(page, tid('dl-panel-count'))) === '1 field')
  check('relations pill', (await text(page, tid('dl-panel-relations'))) === 'No relations')
  check('version chip', (await text(page, tid('dl-panel-version'))) === 'v1 · Draft')
  check(
    'no description: its handle under the name, not the counts the tags show',
    /^Handle: \S+$/.test(await text(page, tid('panel-subtitle'))),
  )
  check('one header band', (await count(page, tid('pane-header'))) === 0)
  check('Name row shows Text', (await text(page, fieldRow('Name'))).includes('Text'))
  check('Save waits for a change', !(await saveOn(page)))

  await details(page)
  await page.fill(tid('dl-module-name'), '   ')
  check('an empty name cannot be saved', !(await saveOn(page)))
  await page.fill(tid('dl-module-name'), 'Students')
  await page.fill(tid('dl-module-description'), 'One row per enrolled student')
  check('the header follows the edit', (await text(page, tid('panel-title'))) === 'Students')
  await saves(page, 'name and description')
  check(
    'the description under the name',
    (await text(page, tid('panel-subtitle'))) === 'One row per enrolled student',
  )
  check('Save off again', !(await saveOn(page)))
  await page.click(tid('dl-back'), { until: tid('dl-grid') })
  const card = tid(`dl-card-${first}`)
  check(
    'card carries the new name',
    (await text(page, `${card} ${tid('dl-card-name')}`)) === 'Students',
  )
  check(
    'and the description',
    (await text(page, `${card} ${tid('dl-card-description')}`)) === 'One row per enrolled student',
  )
})

drive('an unsaved change asks before it is dropped', async page => {
  const { projectID, first } = state()
  await page.open(`${url(projectID)}?panel=${first}`, { until: tid('dl-panel') })
  await details(page)
  await page.fill(tid('dl-module-description'), 'Not kept')
  await page.click(tid('dl-back'), { until: tid('leave-discard') })
  await page.raw.locator(tid('leave-keep')).click()
  check('kept editing', (await count(page, tid('dl-panel'))) === 1)
  await page.click(tid('dl-back'), { until: tid('leave-discard') })
  await page.click(tid('leave-discard'), { until: tid('dl-grid') })
  await page.click(tid(`dl-card-${first}`), { until: tid('dl-panel') })
  await details(page)
  check(
    'the old description stands',
    (await page.raw.locator(tid('dl-module-description')).textContent()).trim() ===
      'One row per enrolled student',
  )
})

// The stored module, read straight from the API.
const stored = () => {
  const { projectID, first } = state()
  const ns = api('GET', `/system/projects/${projectID}`).config.namespaceID
  return { ns, module: api('GET', `/compose/namespace/${ns}/module/${first}`) }
}
const storedField = label => stored().module.fields.find(f => f.name === key(label))
const writeStored = edit => {
  const { ns, module } = stored()
  edit(module)
  api('POST', `/compose/namespace/${ns}/module/${module.moduleID}`, module)
}

drive('fields are added in their dialog, labelled, typed and made Multiple', async page => {
  const { projectID, first } = state()
  await page.open(url(projectID, first), { until: tid('dl-add-field') })
  await page.click(tid('dl-add-field'), { until: dialog })
  await still(page)
  const focused = await page.raw.evaluate(() =>
    document.activeElement?.getAttribute('data-test-id'),
  )
  check('its label has the focus', focused === 'dl-field-label-input', focused)
  check(
    'label reads New field',
    (await page.raw.locator(inDialog('dl-field-label-input')).inputValue()) === 'New field',
  )
  check('a new field offers no Delete', (await count(page, inDialog('dl-field-delete'))) === 0)
  await cancelField(page)
  check('Cancel drops the new field', JSON.stringify(await rowNames(page)) === '["name"]')
  check('and leaves nothing to save', !(await saveOn(page)))

  await addField(page, 'Score', 'Number')
  check('Multiple offered for Number', (await count(page, inDialog('dl-field-multi'))) === 1)
  await page.click(inDialog('dl-field-multi'))
  check('Multiple on', await isOn(page, 'dl-field-multi'))
  await page.raw.screenshot({ path: `${SP}/dl-field-dialog.png` })
  await applyField(page)
  const row = await text(page, fieldRow('Score'))
  check(
    'row is keyed from its first label and shows Score · Number · Multiple',
    row.includes('Score') &&
      row.includes('Number') &&
      (await count(page, `${fieldRow('Score')} ${tid('dl-field-multiple')}`)) === 1,
    row,
  )
  check('Apply leaves the write to Save', await saveOn(page))
  await saves(page, 'Score')
  const score = storedField('Score')
  check(
    'stored as a Multiple Number labelled Score',
    score?.kind === 'Number' && score.isMulti === true && score.label === 'Score',
    JSON.stringify(score && { kind: score.kind, isMulti: score.isMulti, label: score.label }),
  )

  await addField(page, 'Active', 'Checkbox (Y/N)')
  check('no Multiple for a checkbox', (await count(page, inDialog('dl-field-multi'))) === 0)
  await applyField(page)
  check('second field keyed from its label', (await count(page, fieldRow('Active'))) === 1)
  check('header counts 3 fields', (await text(page, tid('dl-panel-count'))) === '3 fields')
  await saves(page, 'Active')
  check('stored as a checkbox', storedField('Active')?.kind === 'Bool')

  await openField(page, 'Active')
  await page.fill(inDialog('dl-field-label-input'), 'Not applied')
  await page.raw.press(inDialog('dl-field-label-input'), 'Escape')
  await gone(page, dialog)
  check('Escape closes the dialog', (await count(page, dialog)) === 0)
  check('and drops its edit', (await rowLabel(page, 'Active')) === 'Active')
  check('so nothing is left to save', !(await saveOn(page)))
})

drive('a Relation field points at another module and counts as a relation', async page => {
  const { projectID, first, second } = state()
  await page.open(url(projectID, first), { until: tid('dl-add-field') })
  await addField(page, 'Counsellor', 'Relation')
  check('a relation asks for its module', (await count(page, inDialog('dl-field-module'))) === 1)
  await applyField(page)
  check(
    'relation without target is not counted',
    (await text(page, tid('dl-panel-relations'))) === 'No relations',
  )
  check(
    'its row says no module is chosen',
    (await text(page, `${fieldRow('Counsellor')} ${tid('dl-field-target')}`)) ===
      'No module chosen',
  )
  await openField(page, 'Counsellor')
  await pick(page, inDialog('dl-field-module'), 'Module 2')
  await applyField(page)
  check(
    'relations pill reads 1 relation',
    (await text(page, tid('dl-panel-relations'))) === '1 relation',
  )
  check(
    'row names the target',
    (await text(page, `${fieldRow('Counsellor')} ${tid('dl-relation-target')}`)) === 'Module 2',
  )
  await saves(page, 'Counsellor')
  const f = storedField('Counsellor')
  check(
    'stored as a Record field on Module 2',
    f?.kind === 'Record' && String(f.options?.moduleID) === second,
    JSON.stringify(f?.options),
  )
  await page.click(tid('dl-back'), { until: tid('dl-grid') })
  const card = tid(`dl-card-${first}`)
  const targets = await linkTargets(page, card, 'dl-card-field')
  check('card names the related module', JSON.stringify(targets) === '["Module 2"]', targets.join())
  const chips = await texts(page, `${card} ${tid('dl-card-field')}`)
  check(
    'card names the four fields',
    JSON.stringify(chips) === '["Name","Score","Active","Counsellor"]',
    chips.join(),
  )
  check(
    'card counts 4 fields',
    (await text(page, `${card} ${tid('dl-card-count')}`)) === '4 fields',
  )
  check(
    'Module 2 has none',
    (await linkTargets(page, tid(`dl-card-${second}`), 'dl-card-field')).length === 0,
  )
  const linked = id => page.raw.locator(tid(`dl-card-${id}`)).getAttribute('data-linked')
  await page.raw.locator(`${card} ${tid('dl-card-field')}[data-target="Module 2"]`).hover()
  check(
    'hovering Counsellor lights up Module 2',
    (await linked(second)) === 'target' && (await linked(first)) === 'source',
  )
  await page.raw.mouse.move(1, 1)
  check('leaving it clears the light', (await linked(second)) === null)
})

drive('a Select field takes options, and a field is deleted after confirmation', async page => {
  const { projectID, first } = state()
  await page.open(url(projectID, first), { until: tid('dl-add-field') })
  await addField(page, 'Level', 'Select')
  await page.fill(inDialog('dl-field-option-new'), 'Low')
  await page.raw.press(inDialog('dl-field-option-new'), 'Enter')
  await page.fill(inDialog('dl-field-option-new'), 'High')
  await page.click(inDialog('dl-field-option-add'))
  const values = await texts(page, `${dialog} ${tid('dl-field-option-value')}`)
  check(
    'each option stored as a value made from its label',
    JSON.stringify(values) ===
      '["Stored as low — click to change","Stored as high — click to change"]',
    values.join(' | '),
  )
  await applyField(page)
  const options = await texts(page, `${fieldRow('Level')} ${tid('dl-field-option-item')}`)
  check('row lists the options', JSON.stringify(options) === '["Low","High"]', options.join())

  await openField(page, 'Active')
  await page.click(inDialog('dl-field-delete'), { until: tid('dl-field-delete-confirm') })
  check(
    'confirmation names the field',
    (await page.raw.locator('.p-confirmdialog').innerText()).includes('“Active”'),
  )
  await page.click(tid('dl-field-delete-confirm'), { settle: 0 })
  await gone(page, dialog)
  check('Active row gone', (await count(page, fieldRow('Active'))) === 0)
  check('header counts 4 fields', (await text(page, tid('dl-panel-count'))) === '4 fields')
  await saves(page, 'Level and the deletion')
  const { module } = stored()
  check('Active gone from the module', !module.fields.some(f => f.name === 'active'))
  const level = module.fields.find(f => f.name === 'level')
  const kept = (level?.options?.options || []).map(o => `${o.value}:${o.text}`)
  check('options stored', JSON.stringify(kept) === '["low:Low","high:High"]', kept.join())
})

drive('everything survives a reload', async page => {
  const { projectID, first } = state()
  await page.open(url(projectID, first), { until: fieldRow('Name') })
  check('name', (await text(page, tid('panel-title'))) === 'Students')
  check('4 fields', (await text(page, tid('dl-panel-count'))) === '4 fields')
  check('1 relation', (await text(page, tid('dl-panel-relations'))) === '1 relation')
  const rows = await rowNames(page)
  check(
    'rows in order',
    JSON.stringify(rows) === '["name","score","counsellor","level"]',
    rows.join(),
  )
  const score = await text(page, fieldRow('Score'))
  check(
    'Score · Number · Multiple',
    score.includes('Score') &&
      score.includes('Number') &&
      (await count(page, `${fieldRow('Score')} ${tid('dl-field-multiple')}`)) === 1,
    score,
  )
  const rel = await text(page, fieldRow('Counsellor'))
  check(
    'Counsellor · Relation → Module 2',
    rel.includes('Counsellor') &&
      rel.includes('Relation') &&
      (await text(page, `${fieldRow('Counsellor')} ${tid('dl-relation-target')}`)) === 'Module 2',
    rel,
  )
  const sel = await text(page, fieldRow('Level'))
  const options = await texts(page, `${fieldRow('Level')} ${tid('dl-field-option-item')}`)
  check(
    'Level · Select · Low, High',
    sel.includes('Level') && sel.includes('Select') && options.join() === 'Low,High',
    sel,
  )
  await openField(page, 'Score')
  check(
    'the dialog opens on the stored field',
    (await page.raw.locator(inDialog('dl-field-label-input')).inputValue()) === 'Score' &&
      (await isOn(page, 'dl-field-multi')),
  )
  await cancelField(page)
  await page.raw.screenshot({ path: `${SP}/dl-panel.png` })
})

// --- rule tabs -------------------------------------------------------------------

const tabCount = (page, key) => text(page, tid(`dl-tab-${key}-count`))
const openTab = (page, key) => page.click(tid(`dl-tab-${key}`), { until: tid(`dl-rules-${key}`) })
const ruleRow = label => tid(`dl-rules-row-${key(label)}`)
const chipsOf = (page, name) => texts(page, `${ruleRow(name)} ${tid('dl-rules-chip')}`)
const lit = page => texts(page, `${tid('dl-rules-flow')} .bg-primary`)
const ruleRows = page =>
  page.raw.evaluate(() =>
    [...document.querySelectorAll('[data-test-id^="dl-rules-row-"]')]
      .map(e => e.getAttribute('data-test-id'))
      .filter(id => /^dl-rules-row-[a-z][a-z0-9_]*$/.test(id) && id !== 'dl-rules-row-add'),
  )

const menu = '.p-menu-overlay'

// Opens a rule row's Add menu and reads its items.
const openMenu = async (page, name) => {
  await page.click(`${ruleRow(name)} ${tid('dl-rules-row-add')}`, {
    until: `${menu} .p-menu-item`,
  })
  return texts(page, `${menu} .p-menu-item-label`)
}
const closeMenu = async page => {
  await page.raw.keyboard.press('Escape')
  await gone(page, menu)
}

// Picks `label` from a rule row's Add menu.
const addRule = async (page, name, label) => {
  await openMenu(page, name)
  await page.raw.locator(`${menu} .p-menu-item`, { hasText: label }).first().click()
  await gone(page, menu)
}

const ruleDialog = tid('dl-rule-dialog')
const typeExpr = async (page, scope, expr) => {
  await page.raw.locator(`${scope} ${tid('dl-rule-editor')} .cm-content`).click()
  await page.raw.keyboard.type(expr)
}

// A rule as the field's dialog lists it under its step.
const dialogRule = (tab, label, i) =>
  `${inDialog(`dl-field-rules-${tab}`)} ${tid(`dl-rule-${key(label)}-${i}`)}`

drive('the record opens on Basics, with a count on every tab', async page => {
  const { projectID, first } = state()
  await page.open(url(projectID, first), { until: tid('dl-tab-basics') })
  check(
    'Basics is selected',
    (await page.raw.getAttribute(tid('dl-tab-basics'), 'aria-selected')) === 'true',
  )
  check(
    'the details sit above the fields',
    (await count(page, `${tid('dl-basics')} > ${tid('dl-details')} + ${tid('dl-fields')}`)) === 1,
  )
  check('no Details tab', (await count(page, tid('dl-tab-details'))) === 0)
  check('field rows show no key', (await count(page, `${tid('dl-fields')} .font-mono`)) === 0)
  check('Basics counts 4', (await tabCount(page, 'basics')) === '4')
  for (const key of ['sanitization', 'validation', 'formatting']) {
    check(`${key} counts 0`, (await tabCount(page, key)) === '0')
  }
  await openTab(page, 'sanitization')
  const flow = await text(page, tid('dl-rules-flow'))
  check('flow strip', flow === 'Value entered Sanitize Validate Stored Format Shown', flow)
  check('its own step lit', JSON.stringify(await lit(page)) === '["Sanitize"]')
  const rows = await ruleRows(page)
  check('a row per field', rows.length === 4, rows.join())
  check('no rules yet', (await count(page, tid('dl-rules-chip'))) === 0)
  check('every row can add one', (await count(page, tid('dl-rules-row-add'))) === 4)
  check('fields list hidden', (await count(page, tid('dl-fields'))) === 0)
  check('details hidden', (await count(page, tid('dl-details'))) === 0)
  check(
    'rule rows keep the key',
    (await count(page, `${tid('dl-rules-sanitization')} .font-mono`)) === 4,
  )
})

drive('a sanitizer preset is one click and stores its expression', async page => {
  const { projectID, first } = state()
  await page.open(url(projectID, first), { until: tid('dl-tab-sanitization') })
  await openTab(page, 'sanitization')
  const items = await openMenu(page, 'Name')
  check(
    'a Text field offers its presets',
    JSON.stringify(items) === '["Trim spaces","Uppercase","Lowercase","Custom expression…"]',
    items.join(' | '),
  )
  await closeMenu(page)
  await addRule(page, 'Name', 'Trim spaces')
  check('the row shows it', JSON.stringify(await chipsOf(page, 'Name')) === '["Trim spaces"]')
  check('tab counts 1', (await tabCount(page, 'sanitization')) === '1')
  await saves(page, 'Trim spaces')
  const f = storedField('Name')
  check(
    'stored',
    JSON.stringify(f.expressions.sanitizers) === '["trim(value)"]',
    JSON.stringify(f.expressions),
  )
  await clickRow(page, ruleRow('Name'), dialog)
  const card = dialogRule('sanitization', 'Name', 0)
  check(
    'the field dialog lists the Trim preset',
    (await page.raw.getAttribute(card, 'data-preset')) === 'trim',
  )
  check(
    'and says what it does',
    (await text(page, `${card} ${tid('dl-rule-says')}`)) ===
      'Remove spaces before and after the value',
  )
  await cancelField(page)
  const number = await openMenu(page, 'Score')
  check(
    'a Number field has no text presets, only a custom one',
    JSON.stringify(number) === '["Custom expression…"]',
    number.join(' | '),
  )
  await closeMenu(page)
})

drive('validation takes Required, a parameter preset and a custom rule', async page => {
  const { projectID, first } = state()
  await page.open(url(projectID, first), { until: tid('dl-tab-validation') })
  await openTab(page, 'validation')
  check('intro', (await text(page, tid('dl-rules-validation'))).includes('Checked on every save'))
  check('its own step lit', JSON.stringify(await lit(page)) === '["Validate"]')

  await addRule(page, 'Name', 'Required')
  check('Required chip', JSON.stringify(await chipsOf(page, 'Name')) === '["Required"]')
  check(
    'the row marks it required',
    (await count(page, `${ruleRow('Name')} ${tid('dl-rules-required')}`)) === 1,
  )
  const again = await openMenu(page, 'Name')
  check('Required offered no more', !again.includes('Required'), again.join(' | '))
  await closeMenu(page)
  await saves(page, 'Required on Name')
  check('Required is the field flag', storedField('Name').isRequired === true)

  await addRule(page, 'Score', 'Between')
  await page.raw.locator(`${ruleDialog} ${tid('dl-rules-params')}`).waitFor({ timeout: 10000 })
  await still(page)
  check('Add waits for both bounds', await page.raw.isDisabled(tid('dl-rules-param-add')))
  await page.fill(`${tid('dl-rules-param-min')} input`, '1')
  await page.fill(`${tid('dl-rules-param-max')} input`, '5')
  await page.raw.keyboard.press('Tab')
  await page.click(tid('dl-rules-param-add'), { settle: 0 })
  await gone(page, ruleDialog)
  check('Between chip', JSON.stringify(await chipsOf(page, 'Score')) === '["Between"]')
  await saves(page, 'Between 1 and 5')
  const range = storedField('Score').expressions.validators[0]
  check(
    'range stored as its rejection',
    range?.test === 'values.score < 1 || values.score > 5',
    range?.test,
  )
  check('range message', range?.error === 'Score must be between 1 and 5', range?.error)
  await clickRow(page, ruleRow('Score'), dialog)
  check(
    'the field dialog reads it back',
    (await text(page, `${dialogRule('validation', 'Score', 0)} ${tid('dl-rule-says')}`)) ===
      'it is below 1 or above 5',
  )
  await cancelField(page)

  await addRule(page, 'Level', 'Custom expression')
  await page.raw.locator(`${ruleDialog} ${tid('dl-rule-editor')}`).waitFor({ timeout: 10000 })
  await still(page)
  const ruleSave = `${ruleDialog} ${tid('dl-rule-save')}`
  check('a blank custom rule cannot be saved', await page.raw.isDisabled(ruleSave))
  await typeExpr(page, ruleDialog, 'value == "Mid"')
  check('nor one without a message', await page.raw.isDisabled(ruleSave))
  await page.fill(`${ruleDialog} ${tid('dl-rule-error-input')}`, 'Mid is retired')
  await page.click(ruleSave, { settle: 0 })
  await gone(page, ruleDialog)
  check('Custom chip', JSON.stringify(await chipsOf(page, 'Level')) === '["Custom"]')
  check('tab counts 3', (await tabCount(page, 'validation')) === '3')
  await saves(page, 'custom validator')
  const custom = storedField('Level').expressions.validators[0]
  check(
    'custom stored',
    custom?.test === 'value == "Mid"' && custom?.error === 'Mid is retired',
    JSON.stringify(custom),
  )
  await page.raw.screenshot({ path: `${SP}/dl-validation.png` })
})

drive('a rule written through the API shows as Custom and edits into a preset', async page => {
  const { projectID, first } = state()
  writeStored(m => {
    m.fields.find(f => f.name === 'name').expressions.sanitizers.push('toUpper(trim(value))')
  })
  await page.open(url(projectID, first), { until: tid('dl-tab-sanitization') })
  check('counted', (await tabCount(page, 'sanitization')) === '2')
  await openTab(page, 'sanitization')
  check(
    'shown as Custom beside the preset',
    JSON.stringify(await chipsOf(page, 'Name')) === '["Trim spaces","Custom"]',
  )
  await clickRow(page, ruleRow('Name'), dialog)
  const card = dialogRule('sanitization', 'Name', 1)
  check(
    'the dialog shows it as Custom',
    (await page.raw.getAttribute(card, 'data-preset')) === 'custom',
  )
  check(
    'with its expression',
    (await text(page, `${card} ${tid('dl-rule-expr')}`)) === 'toUpper(trim(value))',
  )
  await page.click(`${card} ${tid('dl-rule-edit')}`, { until: `${card} ${tid('dl-rule-editor')}` })
  await page.raw.locator(`${card} ${tid('dl-rule-editor')} .cm-content`).click()
  await page.raw.keyboard.press('ControlOrMeta+a')
  await page.raw.keyboard.type('toLower(value)')
  await page.click(`${card} ${tid('dl-rule-save')}`)
  check('now the Lowercase preset', (await page.raw.getAttribute(card, 'data-preset')) === 'lower')
  await applyField(page)
  check(
    'the row follows',
    JSON.stringify(await chipsOf(page, 'Name')) === '["Trim spaces","Lowercase"]',
  )
  await saves(page, 'edited sanitizer')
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
  check('its own step lit', JSON.stringify(await lit(page)) === '["Format"]')
  await addRule(page, 'Name', 'Uppercase')
  check('Uppercase chip', JSON.stringify(await chipsOf(page, 'Name')) === '["Uppercase"]')
  await saves(page, 'Uppercase')
  check(
    'stored',
    JSON.stringify(storedField('Name').expressions.formatters) === '["toUpper(value)"]',
  )
  const { ns, module } = stored()
  const rec = api('POST', `/compose/namespace/${ns}/module/${module.moduleID}/record/`, {
    values: [{ name: 'name', value: '  Ana ' }],
  })
  check(
    'a record keeps its sanitized value',
    rec.values.find(v => v.name === 'name')?.value === 'ana',
    JSON.stringify(rec.values),
  )
  check(
    'and is shown formatted beside it',
    JSON.stringify(rec.formatted?.name) === '["ANA"]',
    JSON.stringify(rec.formatted),
  )
  api('DELETE', `/compose/namespace/${ns}/module/${module.moduleID}/record/${rec.recordID}`)
  await clickRow(page, ruleRow('Name'), dialog)
  await page.click(`${dialogRule('formatting', 'Name', 0)} ${tid('dl-rule-delete')}`)
  check('gone from the dialog', (await count(page, dialogRule('formatting', 'Name', 0))) === 0)
  await applyField(page)
  check('gone from the tab', (await chipsOf(page, 'Name')).length === 0)
  await saves(page, 'deleted formatter')
  check('gone from the module', !(storedField('Name').expressions.formatters || []).length)
})

drive('Must be unique: Exact is the field flag, the other modes a strict rule', async page => {
  const { projectID, first } = state()
  const mode = `${fieldRow('Name')} ${tid('dl-field-unique-mode')}`
  await page.open(url(projectID, first), { until: fieldRow('Name') })
  await openField(page, 'Name')
  check('off: no mode to pick', (await count(page, inDialog('dl-field-unique-mode'))) === 0)
  await page.click(inDialog('dl-field-unique'), { until: inDialog('dl-field-unique-mode') })
  check(
    'on: Exact match first',
    (await text(page, inDialog('dl-field-unique-mode'))) === 'Exact match',
  )
  await applyField(page)
  check('the row says Exact match', (await text(page, mode)) === 'Exact match')
  await saves(page, 'unique on')
  check('Exact stored as isUnique', storedField('Name').options.isUnique === true)

  await openField(page, 'Name')
  await pick(page, inDialog('dl-field-unique-mode'), 'Ignore case')
  await applyField(page)
  await saves(page, 'Ignore case')
  let { module } = stored()
  const rules = module.config.recordDeDup?.rules || []
  check('isUnique cleared', !module.fields.find(f => f.name === 'name').options.isUnique)
  check(
    'one strict ignore-case rule on Name',
    rules.length === 1 &&
      rules[0].strict &&
      rules[0].constraints[0].attribute === 'name' &&
      rules[0].constraints[0].modifier === 'ignore-case',
    JSON.stringify(rules),
  )
  await page.open(url(projectID, first), { until: fieldRow('Name') })
  check('mode survives a reload', (await text(page, mode)) === 'Ignore case')
  await openField(page, 'Name')
  check(
    'and opens in the dialog',
    (await isOn(page, 'dl-field-unique')) &&
      (await text(page, inDialog('dl-field-unique-mode'))) === 'Ignore case',
  )
  await page.click(inDialog('dl-field-unique'))
  check('off hides the mode', (await count(page, inDialog('dl-field-unique-mode'))) === 0)
  await applyField(page)
  await saves(page, 'unique off')
  ;({ module } = stored())
  check('rule removed', !(module.config.recordDeDup?.rules || []).length)
  check('flag still off', !module.fields.find(f => f.name === 'name').options.isUnique)
  check('the row says nothing', (await count(page, mode)) === 0)
})

drive('a field takes a default value and a calculated one', async page => {
  const { projectID, first } = state()
  await page.open(url(projectID, first), { until: fieldRow('Level') })
  await openField(page, 'Level')
  await pick(page, inDialog('dl-field-default-input'), 'Low')
  await applyField(page)
  await openField(page, 'Counsellor')
  check(
    'a relation takes no default',
    (await count(page, inDialog('dl-field-default-input'))) === 0,
  )
  await page.fill(inDialog('dl-field-calculated-input'), 'null')
  await applyField(page)
  check(
    'Default column',
    (await text(page, `${fieldRow('Level')} ${tid('dl-field-default')}`)) === 'Low',
  )
  check(
    'Calculated column',
    (await text(page, `${fieldRow('Counsellor')} ${tid('dl-field-calculated')}`)) === 'null',
  )
  check(
    'a dash where there is nothing to say',
    (await text(page, `${fieldRow('Score')} ${tid('dl-field-default')}`)) === '—' &&
      (await text(page, `${fieldRow('Score')} ${tid('dl-field-calculated')}`)) === '—',
  )
  await saves(page, 'default and calculated')
  const { module } = stored()
  const level = module.fields.find(f => f.name === 'level')
  const counsellor = module.fields.find(f => f.name === 'counsellor')
  check(
    'default stored as the option value',
    level.defaultValue?.[0]?.value === 'low',
    JSON.stringify(level.defaultValue),
  )
  check(
    'calculation stored',
    counsellor.expressions?.value === 'null',
    JSON.stringify(counsellor.expressions),
  )
  await page.raw.screenshot({ path: `${SP}/dl-fields-tab.png` })
  await openField(page, 'Counsellor')
  await page.fill(inDialog('dl-field-calculated-input'), '')
  await applyField(page)
  await saves(page, 'calculation cleared')
  check('calculation cleared', !storedField('Counsellor').expressions?.value)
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
    await openField(page, 'Level')
    await page.fill(inDialog('dl-field-label-input'), 'Refused label')
    await applyField(page)
    await page.click(`${tid('panel-head')} ${tid('panel-save')}`)
    await page.raw
      .locator('[data-toast="error"]')
      .first()
      .waitFor({ timeout: 10000 })
      .catch(() => {})
    check('error toast shown', (await page.raw.locator('[data-toast="error"]').count()) > 0)
    check(
      'the header says it failed',
      (await count(page, `${tid('panel-status')}[data-status="error"]`)) === 1,
    )
    check('the edit is kept', (await rowLabel(page, 'Level')) === 'Refused label')
    check('and can be saved again', await saveOn(page))
    await page.raw.unroute(/\/namespace\/\d+\/module\/\d+$/)
    await page.click(tid('dl-back'), { until: tid('leave-discard') })
    await page.click(tid('leave-discard'), { until: tid('dl-grid') })
    await page.open(url(projectID, first), { until: fieldRow('Level') })
    check('server kept Level', (await rowLabel(page, 'Level')) === 'Level')
  },
  { allowProblems: true },
)

drive('Cards/List toggles to a table with the same facts', async page => {
  const { projectID, first } = state()
  await page.open(url(projectID), { until: tid('dl-grid') })
  const card = tid(`dl-card-${first}`)
  const onCard = {
    name: await text(page, `${card} ${tid('dl-card-name')}`),
    description: await text(page, `${card} ${tid('dl-card-description')}`),
    fields: await texts(page, `${card} ${tid('dl-card-field')}`),
    relations: await linkTargets(page, card, 'dl-card-field'),
    updated: await text(page, `${card} ${tid('dl-card-updated')}`),
  }
  check(
    'the card',
    onCard.name === 'Students' &&
      onCard.description === 'One row per enrolled student' &&
      onCard.fields.length === 4 &&
      JSON.stringify(onCard.relations) === '["Module 2"]',
    JSON.stringify(onCard),
  )
  await page.click(tid('view-list'), { until: tid('dl-table') })
  const row = `${tid('dl-table')} tr:has(${tid(`dl-row-${first}`)})`
  await page.raw.locator(tid(`dl-row-${first}`)).waitFor({ timeout: 10000 })
  const cell = await text(page, tid(`dl-row-${first}`))
  const onRow = {
    name: cell.startsWith(`${onCard.name} `) ? onCard.name : cell,
    description: await text(page, `${row} ${tid('dl-row-description')}`),
    fields: await texts(page, `${row} ${tid('dl-row-field')}`),
    relations: await linkTargets(page, row, 'dl-row-field'),
    updated: await text(page, `${row} ${tid('dl-row-updated')}`),
  }
  check('the row', JSON.stringify(onRow) === JSON.stringify(onCard), JSON.stringify(onRow))
  await page.raw.screenshot({ path: `${SP}/dl-list.png` })
  await page.click(row, { until: tid('dl-panel') })
  check('row opens the record', new URL(page.raw.url()).searchParams.get('panel') === first)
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
  await page.click(tid(`dl-card-${first}`), { until: tid('dl-panel') })
  await details(page)
  check('name cannot be changed', await page.raw.locator(tid('dl-module-name')).isDisabled())
  await fieldsTab(page)
  check('no Add field', (await count(page, tid('dl-add-field'))) === 0)
  check('no Save', (await count(page, tid('panel-save'))) === 0)
  check('no save status', (await count(page, tid('panel-status'))) === 0)
  check('version chip reads Live', (await text(page, tid('dl-panel-version'))) === 'v1 · Live')
  check('fields still listed', (await rowLabel(page, 'Score')) === 'Score')
  check(
    'field rows are not buttons',
    (await count(page, '[data-test-id^="dl-field-"][role="button"]')) === 0,
  )
  await page.raw.locator(fieldRow('Score')).click({ position: { x: 24, y: 20 } })
  await page.raw.waitForTimeout(500)
  check('a row opens no dialog', (await count(page, dialog)) === 0)
  await page.click(tid('dl-tab-validation'), { until: tid('dl-rules-validation') })
  check('rules are listed', JSON.stringify(await chipsOf(page, 'Level')) === '["Custom"]')
  check('no Add on any row', (await count(page, tid('dl-rules-row-add'))) === 0)
  check(
    'rule rows are not buttons',
    (await count(page, '[data-test-id^="dl-rules-row-"][role="button"]')) === 0,
  )
  await page.raw.screenshot({ path: `${SP}/dl-panel-readonly.png` })
})

// Whether the open dialog's type select is disabled.
const kindLocked = async page =>
  (await count(
    page,
    `${inDialog('dl-field-kind')}.p-disabled, ${inDialog('dl-field-kind')} .p-disabled`,
  )) > 0

drive("a draft locks a saved field's type when its live module holds records", async page => {
  const live = throwawayProject(`Locked ${Date.now().toString(36)}`)
  const mod = api('POST', `/compose/namespace/${live.namespaceID}/module/`, {
    name: 'Invoice',
    handle: 'invoice',
    meta: {},
    fields: [{ name: 'amount', label: 'Amount', kind: 'String', options: {} }],
  })
  api('POST', `/compose/namespace/${live.namespaceID}/module/${mod.moduleID}/record/`, {
    values: [{ name: 'amount', value: '120.00' }],
  })
  setLive(live.projectID)
  const draftID = draftRevision(live.projectID)
  const ns = api('GET', `/system/projects/${draftID}`).config.namespaceID
  const draftMod = api('GET', `/compose/namespace/${ns}/module/?handle=invoice`).set[0]

  await page.open(url(draftID, draftMod.moduleID), { until: fieldRow('Amount') })
  await openField(page, 'Amount')
  check('the type is locked', await kindLocked(page))
  check('the reason is shown', (await text(page, dialog)).includes("so its type can't be changed"))
  await page.fill(inDialog('dl-field-label-input'), 'Total amount')
  await applyField(page)
  await saves(page, 'the relabelled field')
  check('the label saved', (await rowLabel(page, 'Amount')) === 'Total amount')

  await page.click(tid('dl-add-field'), { until: dialog })
  await still(page)
  check("a new field's type is free", !(await kindLocked(page)))
  await cancelField(page)
})

const consequences = tid('consequences-dialog')
const inConsequences = id => `${consequences} ${tid(id)}`

drive('deleting a used field on a draft shows its live values and uses first', async page => {
  const live = throwawayProject(`Consequences ${Date.now().toString(36)}`)
  const mod = api('POST', `/compose/namespace/${live.namespaceID}/module/`, {
    name: 'Invoice',
    handle: 'invoice',
    meta: {},
    fields: [
      { name: 'amount', label: 'Amount', kind: 'String', options: {} },
      { name: 'note', label: 'Note', kind: 'String', options: {} },
    ],
  })
  api('POST', `/compose/namespace/${live.namespaceID}/module/${mod.moduleID}/record/`, {
    values: [{ name: 'amount', value: '120.00' }],
  })
  setLive(live.projectID)
  const draftID = draftRevision(live.projectID)
  const ns = api('GET', `/system/projects/${draftID}`).config.namespaceID
  const draftMod = api('GET', `/compose/namespace/${ns}/module/?handle=invoice`).set[0]
  api('POST', `/compose/namespace/${ns}/page/`, {
    title: 'Invoices',
    blocks: [
      {
        kind: 'RecordList',
        title: 'Invoices',
        options: { moduleID: draftMod.moduleID, fields: ['amount'] },
        xywh: [0, 0, 48, 24],
      },
    ],
  })
  const storedFields = () =>
    api('GET', `/compose/namespace/${ns}/module/${draftMod.moduleID}`).fields.map(f => f.name)

  await page.open(url(draftID, draftMod.moduleID), { until: fieldRow('Amount') })
  await openField(page, 'Amount')
  await page.click(inDialog('dl-field-delete'), { until: consequences })
  await still(page)
  check(
    'the live record holding a value is counted',
    (await text(page, inConsequences('consequences-live-records'))).startsWith(
      'One record in the live version holds a value in it',
    ),
  )
  const uses = await texts(page, inConsequences('consequences-use'))
  check(
    'the list page using it is named',
    uses.some(u => u.includes('Invoices')),
    uses.join(' | '),
  )
  check(
    'nothing goes before the values are dropped',
    !(await page.raw.locator(inConsequences('consequences-confirm')).isEnabled()),
  )

  await page.click(inConsequences('consequences-discard'), { settle: 0 })
  await gone(page, consequences)
  check('Discard keeps the field', (await count(page, fieldRow('Amount'))) === 1)
  check("Discard leaves the field's dialog open", (await count(page, dialog)) === 1)

  await page.click(inDialog('dl-field-delete'), { until: consequences })
  await still(page)
  await page.raw.locator(`${inConsequences('consequences-drop')} input`).check()
  await page.click(inConsequences('consequences-confirm'), {
    until: inConsequences('consequences-still-broken'),
  })
  check('Delete anyway asks once more', (await count(page, consequences)) === 1)
  await page.click(inConsequences('consequences-confirm'), { settle: 0 })
  await gone(page, consequences)
  check('the field leaves the draft', (await count(page, fieldRow('Amount'))) === 0)
  await saves(page, 'the module without the used field')
  check('the save dropped it', !storedFields().includes('amount'), storedFields().join(','))

  await openField(page, 'Note')
  await page.click(inDialog('dl-field-delete'), { until: tid('dl-field-delete-confirm') })
  check('an unused field takes the plain confirm', (await count(page, consequences)) === 0)
  await page.click(tid('dl-field-delete-confirm'), { settle: 0 })
  await gone(page, dialog)
  await saves(page, 'the module without the unused field')
  check('the unused field is dropped', !storedFields().includes('note'), storedFields().join(','))
})

drive(
  'removing an option live records hold asks where they go, and a link target locks',
  async page => {
    const live = throwawayProject(`Options ${Date.now().toString(36)}`)
    const account = api('POST', `/compose/namespace/${live.namespaceID}/module/`, {
      name: 'Account',
      handle: 'account',
      meta: {},
      fields: [{ name: 'name', label: 'Name', kind: 'String', options: {} }],
    })
    const mod = api('POST', `/compose/namespace/${live.namespaceID}/module/`, {
      name: 'Ticket',
      handle: 'ticket',
      meta: {},
      fields: [
        {
          name: 'status',
          label: 'Status',
          kind: 'Select',
          options: {
            options: [
              { value: 'open', text: 'Open' },
              { value: 'hold', text: 'On hold' },
            ],
          },
        },
        {
          name: 'customer',
          label: 'Customer',
          kind: 'Record',
          options: { moduleID: account.moduleID },
        },
      ],
    })
    api('POST', `/compose/namespace/${live.namespaceID}/module/${mod.moduleID}/record/`, {
      values: [{ name: 'status', value: 'hold' }],
    })
    setLive(live.projectID)
    const draftID = draftRevision(live.projectID)
    const ns = api('GET', `/system/projects/${draftID}`).config.namespaceID
    const draftMod = api('GET', `/compose/namespace/${ns}/module/?handle=ticket`).set[0]
    const stored = () =>
      api('GET', `/compose/namespace/${ns}/module/${draftMod.moduleID}`).fields.find(
        f => f.name === 'status',
      ).options

    await page.open(url(draftID, draftMod.moduleID), { until: fieldRow('Status') })
    await openField(page, 'Customer')
    check(
      "a saved link field's module is locked",
      await page.raw
        .locator(`${inDialog('dl-field-module')}`)
        .evaluate(e =>
          Boolean(
            e.closest('[data-p-disabled="true"], .p-disabled') ||
            e.querySelector('[data-p-disabled="true"]'),
          ),
        ),
    )
    check(
      'and says why',
      (await text(page, dialog)).includes("so the module it links to can't be changed"),
    )
    await cancelField(page)

    await openField(page, 'Status')
    const values = await texts(page, inDialog('dl-field-option-value'))
    const hold = values.findIndex(v => /\bas hold\b/.test(v))
    check('the option is listed by its stored value', hold >= 0, values.join(' | '))
    await page.raw
      .locator(inDialog('dl-field-option'))
      .nth(hold)
      .locator(tid('dl-field-option-remove'))
      .click()
    await page.click(inDialog('dl-field-apply'), { until: consequences })
    await still(page)
    check(
      'the live record holding it is counted',
      (await text(page, inConsequences('consequences-live-records'))).startsWith(
        'One record in the live version holds this option',
      ),
    )
    const asked = await text(page, consequences)
    check(
      'it asks about the one option, by name',
      asked.includes('Remove an option from "Status"?') &&
        asked.includes('The option "On hold" of "Status"'),
      asked.slice(0, 160),
    )
    await page.raw.locator(`${inConsequences('consequences-move')} input`).check()
    check(
      'moving them loses nothing',
      (await text(page, inConsequences('consequences-confirm'))) === 'Apply',
    )
    await page.click(inConsequences('consequences-confirm'), { settle: 0 })
    await gone(page, consequences)
    await gone(page, dialog)
    await saves(page, 'the module without the option')
    const options = stored()
    check('the option is gone', options.options.map(o => o.value).join(',') === 'open')
    check(
      'the draft keeps where its records go',
      JSON.stringify(options.optionMoves) === '{"hold":"open"}',
      JSON.stringify(options.optionMoves),
    )
  },
)

drive('deleting a field can take it out of the lists naming it', async page => {
  const p = throwawayProject(`Fix uses ${Date.now().toString(36)}`)
  const mod = api('POST', `/compose/namespace/${p.namespaceID}/module/`, {
    name: 'Invoice',
    handle: 'invoice',
    meta: {},
    fields: [
      { name: 'amount', label: 'Amount', kind: 'String', options: {} },
      { name: 'note', label: 'Note', kind: 'String', options: {} },
    ],
  })
  const list = api('POST', `/compose/namespace/${p.namespaceID}/page/`, {
    title: 'Invoices',
    blocks: [
      {
        kind: 'RecordList',
        title: 'Invoices',
        options: { moduleID: mod.moduleID, fields: ['amount', 'note'] },
        xywh: [0, 0, 48, 24],
      },
    ],
  })
  const chart = api('POST', `/compose/namespace/${p.namespaceID}/chart/`, {
    name: 'Revenue',
    config: {
      reports: [{ moduleID: mod.moduleID, metrics: [{ field: 'amount', aggregate: 'SUM' }] }],
    },
  })
  const listed = () =>
    api('GET', `/compose/namespace/${p.namespaceID}/page/${list.pageID}`)
      .blocks[0].options.fields.map(f => f.name ?? f)
      .join(',')

  await page.open(url(p.projectID, mod.moduleID), { until: fieldRow('Amount') })
  await openField(page, 'Amount')
  await page.click(inDialog('dl-field-delete'), { until: consequences })
  await still(page)
  const hrefs = Object.fromEntries(
    await page.raw
      .locator(inConsequences('consequences-use-link'))
      .evaluateAll(aa => aa.map(a => [a.textContent.trim(), a.getAttribute('href')])),
  )
  check(
    'the page links to its console screen, the chart to its editor',
    hrefs.Invoices?.endsWith(`/projects/${p.projectID}/build/pages?page=${list.pageID}`) &&
      hrefs.Revenue?.endsWith(`/namespace/${p.namespaceID}/admin/charts/${chart.chartID}/edit`),
    JSON.stringify(hrefs),
  )
  const [tab] = await Promise.all([
    page.raw.context().waitForEvent('page'),
    page.raw
      .locator(inConsequences('consequences-use-link'))
      .filter({ hasText: 'Revenue' })
      .click(),
  ])
  // A new tab signs in through the auth callback first.
  const editor = `${tid('chart-name')}, input#name, .p-inputtext`
  for (
    let waited = 0;
    waited < 60000 && !/\/admin\/charts\/\d+\/edit$/.test(tab.url());
    waited += 500
  ) {
    await new Promise(r => setTimeout(r, 500))
  }
  const opened = await tab
    .locator(editor)
    .first()
    .waitFor({ timeout: 20000 })
    .then(() => true)
    .catch(() => false)
  check("the chart's editor opens in a new tab", opened, tab.url())
  await tab.close()
  check('the dialog stays open', (await count(page, consequences)) === 1)

  await page.raw.locator(`${inConsequences('consequences-fix')} input`).check()
  await still(page)
  const uses = await texts(page, inConsequences('consequences-use'))
  check(
    'the list page is fixed for you',
    uses.some(u => u.includes('Invoices') && u.endsWith('Fixed for you')),
    uses.join(' | '),
  )
  check(
    'the chart still breaks, so it deletes anyway',
    (await text(page, inConsequences('consequences-confirm'))) === 'Delete anyway',
  )
  await page.click(inConsequences('consequences-confirm'), {
    until: inConsequences('consequences-still-broken'),
  })
  await page.click(inConsequences('consequences-confirm'), { settle: 0 })
  await gone(page, consequences)
  check('the page keeps the field until the save', listed() === 'amount,note', listed())
  await saves(page, 'the module without the field')
  check('the save took it out of the list', listed() === 'note', listed())
})
