import { check, drive } from '../../drive.mjs'
import { checkDir } from './_state.mjs'
import { mkdirSync, readFileSync, writeFileSync } from 'node:fs'
import {
  addRow,
  api,
  applied,
  closeBy,
  companionAt,
  forceNext,
  gone,
  holds,
  liveProject,
  moves,
  newThenBack,
  next,
  openCompanion as open,
  pick,
  step,
  still,
  throwawayProject,
  valueIs,
} from './_shared.mjs'

// Companion flow 3.1 (Data Layer), end to end on a throwaway draft project made
// through the API; the read-only check runs on the active CRM project (never
// written).
const SP = checkDir()
mkdirSync(SP, { recursive: true })
const SHOTS = `${SP}/cp31`
const STATE = `${SP}/companion-dl.state.json`
const ACTIVE = liveProject(`Live ${Date.now().toString(36)}`).projectID
const NAME = `Companion DL drive ${Date.now().toString(36)}`
const PURPOSE = 'Advise students and the counselors who look after them'
mkdirSync(SHOTS, { recursive: true })

const tid = id => `[data-test-id="${id}"]`
const count = (page, sel) => page.raw.locator(sel).count()
const text = async (page, sel) => (await page.text(sel)).replace(/\s+/g, ' ').trim()
const state = () => JSON.parse(readFileSync(STATE, 'utf8'))
const save = patch => writeFileSync(STATE, JSON.stringify({ ...safeState(), ...patch }))
const safeState = () => {
  try {
    return state()
  } catch {
    return {}
  }
}
const url = record =>
  `/projects/${state().projectID}/build/dataLayer${record ? `?panel=${record}` : ''}`
const title = page => text(page, tid('companion-title'))
const shot = (page, name) => page.raw.screenshot({ path: `${SHOTS}/${name}.png` })
const row = i => tid(`companion-row-${i}`)
const inRow = (i, id) => `${row(i)} ${tid(id)}`

const openCompanion = page => open(page, tid('dl-companion'))
const selected = id => `${tid(id)}[aria-checked="true"]`
const addModule = (page, name) => addRow(page, 'companion-add', name)
const addField = (page, name) => addRow(page, 'companion-rows-add', name)
// Applies, then waits for the module list the register reads again after an
// apply, which remounts the open module.
const applyAndReload = async page => {
  const reread = page.raw
    .waitForResponse(
      r => r.request().method() === 'GET' && /\/namespace\/\d+\/module\/(\?|$)/.test(r.url()),
      { timeout: 20000 },
    )
    .then(r => r.finished())
    .catch(() => {})
  await applied(page)
  await reread
  await still(page)
}
// Turns the field pager by `id` and waits for it to name another module.
const turn = async (page, id) => {
  const from = await text(page, tid('companion-pager-step'))
  await page.click(tid(id), { settle: 0 })
  await holds(
    page,
    ([sel, f]) => document.querySelector(sel)?.textContent.replace(/\s+/g, ' ').trim() !== f,
    [tid('companion-pager-step'), from],
  )
}
const kindOf = async (page, i) => text(page, inRow(i, 'companion-row-kind'))
const rowNames = page =>
  page.raw.evaluate(() =>
    [
      ...document.querySelectorAll(
        '[data-test-id^="companion-row-"] [data-test-id="companion-row-name"]',
      ),
    ].map(e => e.value),
  )
const cardIds = page =>
  page.raw.evaluate(() =>
    [...document.querySelectorAll('[data-test-id^="dl-card-"]')]
      .map(e => e.getAttribute('data-test-id'))
      .filter(id => /^dl-card-\d+$/.test(id))
      .map(id => id.replace('dl-card-', '')),
  )
const cardNames = page =>
  page.raw.evaluate(() =>
    [...document.querySelectorAll('[data-test-id="dl-card-name"]')].map(e => e.textContent.trim()),
  )
const reviewValue = (page, key) =>
  text(page, `${tid(`companion-review-row-${key}`)} ${tid('companion-review-value')}`)

drive('a new draft project with a purpose is made through the API', async () => {
  const { projectID } = throwawayProject(NAME, PURPOSE)
  check('the project exists', !!projectID, projectID)
  save({ projectID })
})

drive(
  'the empty Data Layer offers Companion in the toolbar; New module makes an existing module',
  async page => {
    await page.raw.setViewportSize({ width: 1440, height: 900 })
    await page.open(url(), { until: tid('dl-empty') })
    check(
      'Companion in the toolbar',
      (await count(
        page,
        `${tid('dl-toolbar')} ${tid('dl-companion')} ${tid('companion-open')}`,
      )) === 1,
    )
    check('reads Companion', (await text(page, tid('companion-open'))) === 'Companion')
    check(
      'New module in the toolbar, beside Companion',
      (await count(page, `${tid('dl-toolbar')} ${tid('dl-new')}`)) === 1,
    )
    await newThenBack(page, `${tid('dl-toolbar')} ${tid('dl-new')}`, 'dl-back', tid('dl-grid'))
    const ids = await cardIds(page)
    check('one module', ids.length === 1, ids.join())
    save({ existing: ids[0] })
    check(
      'toolbar holds New module then Companion',
      (await page.raw.locator(`${tid('dl-toolbar-actions')} > div > *`).count()) === 2 &&
        (await count(page, `${tid('dl-toolbar')} ${tid('dl-new')}`)) === 1,
    )
    await still(page)
    await shot(page, '00-page')
  },
)

drive(
  'the flow end to end: brief, modules, fields, review, manual close, apply, reopen',
  async page => {
    await page.raw.setViewportSize({ width: 1440, height: 900 })
    await page.open(url(), { until: tid('dl-grid') })
    await openCompanion(page)
    check(
      'stage line',
      (await companionAt(page)) === 'STAGE 3.1 · DATA LAYER',
      await text(page, tid('companion-stage')),
    )
    check(
      'four steps on the rail',
      (await count(page, '[data-test-id^="companion-step-"][data-state]')) === 4,
    )
    check('step 1 title', (await title(page)) === 'What should the system manage?')
    check(
      'blurb',
      (await text(page, tid('companion-blurb'))).startsWith(
        'One or two sentences on what this system keeps records about.',
      ),
    )
    check(
      'placeholder',
      (await page.raw.locator(tid('companion-prompt')).getAttribute('placeholder')).startsWith(
        'e.g. Manage the students we advise',
      ),
    )
    check('one idea chip', (await count(page, tid('companion-prompt-chip'))) === 1)
    check(
      'chip reads The project’s purpose',
      (await text(page, tid('companion-prompt-chip'))) === "The project's purpose",
    )
    check('no Suggest more anywhere', (await page.raw.getByText(/Suggest more/).count()) === 0)
    await page.click(tid('companion-prompt-chip'), { settle: 0 })
    await valueIs(page, tid('companion-prompt'), PURPOSE)
    check(
      'the chip fills the brief',
      (await page.raw.locator(tid('companion-prompt')).inputValue()) === PURPOSE,
    )
    await page.raw
      .locator(tid('companion-prompt'))
      .fill('Students, their counselors and the module we already have')
    await page.click(tid('companion-why'), { until: tid('companion-why-body') })
    check(
      'Why title',
      (await text(page, tid('companion-why'))) === 'Why a description beats a list of screens',
    )
    await page.click(tid('companion-depth-technical'), {
      until: selected('companion-depth-technical'),
    })
    check(
      'technical Why describes our flow',
      (await text(page, tid('companion-why-text'))).startsWith(
        'The brief stays with this Companion draft',
      ),
    )
    await page.click(tid('companion-depth-plain'), { until: selected('companion-depth-plain') })
    await page.click(tid('companion-why'), { settle: 0 })
    await gone(page, tid('companion-why-body'))
    await shot(page, '01-prompt')

    // Step 2
    await next(page)
    check('step 2 title', (await title(page)) === 'The modules')
    const existing = tid(`companion-card-${state().existing}`)
    check('existing module card tagged Exists', (await text(page, existing)).includes('Exists'))
    check(
      'existing note',
      (await text(page, existing)).includes(
        'Already exists in the data layer — only your field edits are folded in.',
      ),
    )
    check(
      'existing starts unticked',
      (await page.raw.locator(existing).getAttribute('data-state')) === 'off',
    )
    await forceNext(page)
    check(
      'gate hint',
      (await text(page, tid('companion-hint'))) ===
        'Tick at least one module, or name one of your own.',
    )
    check('still on step 2', (await title(page)) === 'The modules')
    await addModule(page, 'Student')
    await addModule(page, 'Counselor')
    await addModule(page, 'student')
    check(
      'two cards of your own',
      (await count(page, '[data-test-id^="companion-card-new-"]')) === 2,
    )
    check(
      'Yours tag and ticked',
      (await text(page, tid('companion-card-new-1'))).includes('Yours') &&
        (await page.raw.locator(tid('companion-card-new-1')).getAttribute('data-state')) === 'on',
    )
    check(
      'the add input cleared',
      (await page.raw.locator(tid('companion-add-input')).inputValue()) === '',
    )
    await page.click(existing, { until: `${existing}[data-state="on"]` })
    check('existing ticked', (await page.raw.locator(existing).getAttribute('data-state')) === 'on')
    await shot(page, '02-modules')

    // Step 3
    await next(page)
    check('step 3 title', (await title(page)) === 'Fields for each module')
    check(
      'pager MODULE 1 OF 3',
      (await text(page, tid('companion-pager-step'))) === 'MODULE 1 OF 3',
      await text(page, tid('companion-pager-step')),
    )
    check('existing module first', (await text(page, tid('companion-pager-title'))) === 'Module 1')
    check(
      'Previous disabled on the first',
      await page.raw.locator(tid('companion-pager-prev')).isDisabled(),
    )
    check(
      'note names the eleven types',
      (await text(page, tid('companion-rows-note'))).includes(
        '@Human has eleven field types: Text, Number, Date and Time, Checkbox (Y/N), Relation, Select, Email, File, User, URL and Location.',
      ),
    )
    check(
      'the old five-type sentence is gone',
      !(await text(page, tid('companion-rows-note'))).includes('supports Text, Number'),
    )
    check(
      'existing Name field as a row',
      (await page.raw.locator(inRow(0, 'companion-row-name')).inputValue()) === 'Name',
    )
    check(
      'its name is read-only',
      await page.raw.locator(inRow(0, 'companion-row-name')).isDisabled(),
    )
    check(
      'no delete on an existing field',
      (await count(page, inRow(0, 'companion-row-delete'))) === 0,
    )
    await pick(page, inRow(0, 'companion-row-kind'), 'Email')
    check('type change on the existing field', (await kindOf(page, 0)) === 'Email')
    await addField(page, 'Score')
    check('Score guessed Number', (await kindOf(page, 1)) === 'Number')
    check('a new field can be deleted', (await count(page, inRow(1, 'companion-row-delete'))) === 1)

    await turn(page, 'companion-pager-next')
    check(
      'MODULE 2 OF 3 Student',
      (await text(page, tid('companion-pager-step'))) === 'MODULE 2 OF 3' &&
        (await text(page, tid('companion-pager-title'))) === 'Student',
    )
    await addField(page, 'Date of birth')
    check(
      'Date of birth guessed Date and Time',
      (await kindOf(page, 0)) === 'Date and Time',
      await kindOf(page, 0),
    )
    await addField(page, 'Active')
    check(
      'Active guessed Checkbox (Y/N), with no Multiple',
      (await kindOf(page, 1)) === 'Checkbox (Y/N)' &&
        (await count(page, inRow(1, 'companion-row-multi'))) === 0,
    )
    await addField(page, 'Counselor')
    check(
      'three rows',
      (await rowNames(page)).join() === 'Date of birth,Active,Counselor',
      (await rowNames(page)).join(),
    )
    await page.click(inRow(1, 'companion-row-delete'), { settle: 0 })
    await holds(
      page,
      () => document.querySelectorAll('[data-test-id="companion-row-name"]').length === 2,
    )
    check(
      'Active deleted',
      (await rowNames(page)).join() === 'Date of birth,Counselor',
      (await rowNames(page)).join(),
    )
    await pick(page, inRow(1, 'companion-row-kind'), 'Relation')
    check('a relation offers a target', (await count(page, inRow(1, 'companion-row-target'))) === 1)
    await page.click(inRow(1, 'companion-row-target'), { until: '.p-select-option' })
    const targets = await page.raw.locator('.p-select-option').allInnerTexts()
    check(
      'targets: existing and new modules',
      targets.map(s => s.trim()).join() === 'Module 1,Student,Counselor',
      targets.join(),
    )
    await page.raw.locator('.p-select-option', { hasText: 'Counselor' }).first().click()
    await gone(page, '.p-select-overlay')
    check(
      'Multiple offered on a relation',
      (await count(page, inRow(1, 'companion-row-multi'))) === 1,
    )
    await page.click(inRow(1, 'companion-row-multi'), { settle: 0 })
    await holds(
      page,
      sel => document.querySelector(sel)?.checked,
      `${inRow(1, 'companion-row-multi')} input`,
    )
    check(
      'Multiple on',
      await page.raw.locator(`${inRow(1, 'companion-row-multi')} input`).isChecked(),
    )
    await addField(page, 'Level')
    await pick(page, inRow(2, 'companion-row-kind'), 'Select')
    check(
      'a Select field offers options',
      (await count(page, inRow(2, 'companion-row-options'))) === 1,
    )
    await forceNext(page)
    check(
      'Continue waits for an option',
      (await text(page, tid('companion-hint'))) ===
        'Give each Select field at least one option to choose from: Level.',
      await text(page, tid('companion-hint')),
    )
    await page.raw.locator(inRow(2, 'companion-row-options-input')).fill('First year')
    await page.raw.locator(inRow(2, 'companion-row-options-input')).press('Enter')
    await holds(page, sel => !document.querySelector(sel), tid('companion-hint'))
    check(
      'the option is kept',
      (await text(page, inRow(2, 'companion-row-options'))).startsWith('First year'),
      await text(page, inRow(2, 'companion-row-options')),
    )
    await shot(page, '03-fields')

    await turn(page, 'companion-pager-next')
    check(
      'MODULE 3 OF 3 Counselor, Last module disabled',
      (await text(page, tid('companion-pager-title'))) === 'Counselor' &&
        (await page.raw.locator(tid('companion-pager-next')).isDisabled()) &&
        (await text(page, tid('companion-pager-next'))) === 'Last module',
    )
    check(
      'a new module with no fields has no rows',
      (await count(page, '[data-test-id^="companion-row-"][data-test-id$="0"]')) === 0,
    )
    await turn(page, 'companion-pager-prev')
    check(
      'Previous goes back to Student',
      (await text(page, tid('companion-pager-title'))) === 'Student',
    )

    // Step 4
    await next(page)
    check('step 4 title', (await title(page)) === 'Create the modules')
    check(
      'no STARTING POINT row',
      !(await text(page, tid('companion-review'))).includes('Starting point'),
    )
    check(
      'what it manages',
      (await reviewValue(page, 'brief')) ===
        'Students, their counselors and the module we already have',
    )
    check(
      'modules',
      (await reviewValue(page, 'modules')) === 'Module 1, Student, Counselor',
      await reviewValue(page, 'modules'),
    )
    check('new modules', (await reviewValue(page, 'new')) === 'Student, Counselor')
    check(
      'fields',
      (await reviewValue(page, 'fields')) === 'Module 1 (2) · Student (4) · Counselor (1)',
      await reviewValue(page, 'fields'),
    )
    check('relations', (await reviewValue(page, 'relations')) === 'Student → Counselor')
    check('apply button', (await text(page, tid('companion-apply'))) === 'Create the modules')
    await still(page)
    await shot(page, '04-review')
    await moves(page, tid('companion-review-edit-3'), { nth: 0 })
    check('Edit on fields goes to step 3', (await title(page)) === 'Fields for each module')
    await step(page, 4)
    await moves(page, tid('companion-review-edit-1'))
    check(
      'Edit on the brief goes to step 1',
      (await title(page)) === 'What should the system manage?',
    )
    check(
      'the brief was kept',
      (await page.raw.locator(tid('companion-prompt')).inputValue()) ===
        'Students, their counselors and the module we already have',
    )

    // Do it manually keeps the draft.
    await closeBy(page, 'companion-manual')
    check('closed', (await count(page, tid('companion'))) === 0)
    check('nothing was created', (await cardIds(page)).length === 1)
    await openCompanion(page)
    await step(page, 4)
    check(
      'reopened draft still has both new modules',
      (await reviewValue(page, 'new')) === 'Student, Counselor',
    )

    // Apply.
    const creates = []
    page.raw.on('request', r => {
      if (r.method() === 'POST' && /\/namespace\/\d+\/module\/$/.test(r.url()))
        creates.push(r.url())
    })
    await applyAndReload(page)
    check('two creates', creates.length === 2, String(creates.length))
    await page.raw
      .locator(tid('dl-panel'))
      .waitFor({ timeout: 10000 })
      .catch(() => {})
    check('lands on a module record', (await count(page, tid('dl-panel'))) === 1)
    check(
      'it is Student',
      (await page.raw.locator(tid('dl-module-name')).inputValue()) === 'Student',
    )
    const banner = await text(page, tid('companion-banner'))
    check(
      'banner on the record view',
      banner === '2 modules created: Student, Counselor · Module 1 updated.',
      banner,
    )
    const studentID = new URL(page.raw.url()).searchParams.get('panel')
    save({ student: studentID })
    await still(page)
    await shot(page, '05-applied-record')

    // Reopening has nothing left to do.
    await page.click(tid('dl-back'), { until: tid('dl-grid') })
    await openCompanion(page)
    check('the banner cleared on open', (await count(page, tid('companion-banner'))) === 0)
    await step(page, 4)
    check(
      'nothing new now',
      (await reviewValue(page, 'new')).startsWith('None — everything picked already exists'),
    )
    await applyAndReload(page)
    check(
      'no-change banner',
      (await text(page, tid('companion-banner'))) ===
        'No change: every module picked already exists with these fields.',
    )
    check('three modules still', (await cardIds(page)).length === 3, (await cardIds(page)).join())
    await still(page)
    await shot(page, '06-list-banner')

    await page.open(url(studentID), { until: tid('dl-panel') })
    check(
      'after reload: Date of birth is a date',
      (await text(page, tid('dl-field-date_of_birth'))).includes('Date and Time'),
    )
    check(
      'after reload: relation points at Counselor',
      (await text(page, `${tid('dl-field-counselor')} ${tid('dl-field-target')}`)) === 'Counselor',
    )
    check(
      'after reload: Multiple',
      (await count(page, `${tid('dl-field-counselor')} ${tid('dl-field-multiple')}`)) === 1,
    )
    const ns = api('GET', `/system/projects/${state().projectID}`).config.namespaceID
    const student = api('GET', `/compose/namespace/${ns}/module/${studentID}`)
    const own = student.fields.filter(f => !f.isSystem)
    check(
      'Student starts with a Name field',
      own.map(f => `${f.name}:${f.kind}`).join() ===
        'name:String,date_of_birth:DateTime,counselor:Record,level:Select',
      own.map(f => `${f.name}:${f.kind}`).join(),
    )
    check(
      'the relation shows a counselor by their name',
      own.find(f => f.name === 'counselor')?.options?.labelField === 'name',
      JSON.stringify(own.find(f => f.name === 'counselor')?.options),
    )
    check(
      'Level offers its option',
      JSON.stringify(
        (own.find(f => f.name === 'level')?.options?.options || []).map(o => o.value ?? o),
      ) === '["First year"]',
      JSON.stringify(own.find(f => f.name === 'level')?.options),
    )

    await page.open(url(), { until: tid('dl-grid') })
    check(
      'three modules in the list',
      (await cardNames(page)).join() === 'Module 1,Student,Counselor',
      (await cardNames(page)).join(),
    )
    await page.open(url(state().existing), { until: tid('dl-panel') })
    check('existing Name became Email', (await text(page, tid('dl-field-name'))).includes('Email'))
    check(
      'existing gained Score (Number)',
      (await text(page, tid('dl-field-score'))).includes('Number'),
    )
  },
)

drive(
  'a failure mid-apply reports what went through, and a retry creates nothing twice',
  async page => {
    await page.raw.setViewportSize({ width: 1440, height: 900 })
    await page.open(url(), { until: tid('dl-grid') })
    await openCompanion(page)
    await step(page, 2)
    const ticked = await page.raw.evaluate(() =>
      [...document.querySelectorAll('[data-test-id^="companion-card-"][data-state="on"]')].map(e =>
        e.getAttribute('data-test-id'),
      ),
    )
    check('a fresh page opens with nothing ticked', ticked.length === 0, ticked.join())
    for (const id of ticked) await page.click(tid(id), { until: `${tid(id)}[data-state="off"]` })
    await addModule(page, 'Session')
    await addModule(page, 'Room')
    await step(page, 3)
    check(
      'only the two new modules ticked',
      (await text(page, tid('companion-pager-step'))) === 'MODULE 1 OF 2',
    )
    await addField(page, 'Room')
    await pick(page, inRow(0, 'companion-row-kind'), 'Relation')
    await pick(page, inRow(0, 'companion-row-target'), 'Room')
    await step(page, 4)

    let creates = 0
    let blocked = 0
    await page.raw.route(/\/namespace\/\d+\/module\/$/, route => {
      if (route.request().method() !== 'POST') return route.continue()
      creates++
      if (creates === 2) {
        blocked++
        return route.fulfill({
          status: 400,
          contentType: 'application/json',
          body: JSON.stringify({ error: { message: 'Refused by the drive suite' } }),
        })
      }
      return route.continue()
    })
    await page.click(tid('companion-apply'), { until: tid('companion-hint') })
    check('the second create was refused', blocked === 1)
    check('Companion stays open', (await count(page, tid('companion-title'))) === 1)
    const hint = await text(page, tid('companion-hint'))
    check(
      'hint names what went through',
      hint ===
        'Applied: Create the module Session. Stopped at: Create the module Room — Refused by the drive suite. Nothing after it was tried, and your choices are kept.',
      hint,
    )
    check(
      'no toast covers the buttons',
      (await page.raw.locator('[data-toast]:not([data-toast="reminder"])').count()) === 0,
    )
    await still(page)
    await shot(page, '07-apply-failed')
    check(
      'Session now reads as existing in the review',
      (await reviewValue(page, 'new')) === 'Room',
      await reviewValue(page, 'new'),
    )

    const before = creates
    await applyAndReload(page)
    check('the retry created only Room', creates - before === 1, String(creates - before))
    await page.raw.unroute(/\/namespace\/\d+\/module\/$/)
    const banner = await text(page, tid('companion-banner'))
    check('banner after the retry', banner === '1 module created: Room · Session updated.', banner)
    check('lands on Room', (await page.raw.locator(tid('dl-module-name')).inputValue()) === 'Room')
    await page.open(url(), { until: tid('dl-grid') })
    const names = await cardNames(page)
    check(
      'one Session and one Room',
      names.filter(n => n === 'Session').length === 1 &&
        names.filter(n => n === 'Room').length === 1,
      names.join(),
    )
    const sessionCard = await page.raw
      .locator('[data-test-id^="dl-card-"]', { hasText: 'Session' })
      .first()
      .getAttribute('data-test-id')
    await page.open(url(sessionCard.replace('dl-card-', '')), { until: tid('dl-panel') })
    check(
      'Session’s relation points at the Room created on the retry',
      (await text(page, `${tid('dl-field-room')} ${tid('dl-field-target')}`)) === 'Room',
    )
  },
)

drive('a read-only version offers no Companion', async page => {
  await page.open(`/projects/${ACTIVE}/build/dataLayer`, {
    until: `${tid('dl-grid')}, ${tid('dl-empty')}, ${tid('dl-failed')}, ${tid('dl-no-namespace')}`,
  })
  check('read-only note', (await count(page, tid('read-only-note'))) === 1)
  check('no Companion button', (await count(page, tid('companion-open'))) === 0)
  check(
    'the toolbar keeps only the search',
    (await count(page, `${tid('dl-toolbar-actions')} button`)) === 0,
  )
})
