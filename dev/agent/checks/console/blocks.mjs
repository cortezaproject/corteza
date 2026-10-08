import { check, drive } from '../../drive.mjs'
import { fileURLToPath } from 'node:url'
import { mkdirSync, readFileSync, writeFileSync } from 'node:fs'
import {
  api,
  applied,
  forceNext,
  gone,
  holds,
  next,
  openCompanion,
  pick,
  step,
  still,
  throwawayProject,
  companionAt,
} from './_shared.mjs'

// The page-block companions (flows 6.9, 6.12, 6.13, 6.15, 6.16, 6.17, 6.19),
// end to end on a throwaway draft project made through the API: two modules
// (Student with number and URL fields, Course), 6.1 run for Student only,
// then each block added through the Page builder's palette. Every apply is
// read back over the API, and the pages are opened in the namespace's
// runtime to see each block draw.
const SP = fileURLToPath(new URL('../../.state/console-checks', import.meta.url))
const SHOTS = `${SP}/blocks/shots`
const STATE = `${SP}/blocks/blocks.state.json`
const NAME = `Blocks drive ${Date.now().toString(36)}`
mkdirSync(SHOTS, { recursive: true })

const tid = id => `[data-test-id="${id}"]`
const count = (page, sel) => page.raw.locator(sel).count()
const text = async (page, sel) => (await page.text(sel)).replace(/\s+/g, ' ').trim()
const safeState = () => {
  try {
    return JSON.parse(readFileSync(STATE, 'utf8'))
  } catch {
    return {}
  }
}
const state = () => safeState()
const save = patch => writeFileSync(STATE, JSON.stringify({ ...safeState(), ...patch }))
const url = (pageID = '') =>
  `/projects/${state().projectID}/build/pages${pageID ? `?page=${pageID}` : ''}`
const title = page => text(page, tid('companion-title'))
const shot = (page, name) => page.raw.screenshot({ path: `${SHOTS}/${name}.png` })

const ns = () => state().namespaceID
const numeric = id => /^[1-9]\d*$/.test(String(id || ''))
// JSON with every object's keys sorted, so stored options compare as written.
const canon = v =>
  JSON.stringify(v, (k, x) =>
    x && typeof x === 'object' && !Array.isArray(x)
      ? Object.fromEntries(
          Object.keys(x)
            .sort()
            .map(key => [key, x[key]]),
        )
      : x,
  )
const pageNow = id => api('GET', `/compose/namespace/${ns()}/page/${id}`)
const pagesNow = () => api('GET', `/compose/namespace/${ns()}/page/?limit=500`).set
const primaryOf = id =>
  (api('GET', `/compose/namespace/${ns()}/page-layout?limit=500`).set || []).find(
    l => String(l.pageID) === String(id) && l.handle === 'primary',
  )
const field = key => tid(`companion-field-${key}`)
const fill = (page, key, value, tag = 'input') =>
  page.raw
    .locator(`${field(key)} ${tag}`)
    .first()
    .fill(value)
const sw = key => tid(`companion-switch-${key}`)
const switchOn = async (page, key) =>
  (await page.raw.locator(sw(key)).getAttribute('data-state')) === 'on'
const flip = async (page, key) => {
  const was = await switchOn(page, key)
  await page.raw.locator(`${sw(key)} ${tid('companion-switch-toggle')}`).click()
  await holds(
    page,
    ([s, w]) => document.querySelector(s)?.getAttribute('data-state') === (w ? 'off' : 'on'),
    [sw(key), was],
  )
}
const reviewValue = (page, key) =>
  text(page, `${tid(`companion-review-row-${key}`)} ${tid('companion-review-value')}`)
const hint = page => text(page, tid('companion-hint'))
const bodyHas = (page, ...res) =>
  holds(
    page,
    rs => rs.every(r => new RegExp(r).test(document.body.innerText)),
    res.map(r => r.source),
    20000,
  )

// Opens page `id` from its row in the page tree and the companion of `kind`
// from its builder's palette.
async function openBlock(page, id, kind) {
  await page.open(url(), { until: tid('pg-rows') })
  await page.click(`[data-test-id="page-tree-node"][data-key="${id}"] ${tid('page-tree-title')}`, {
    until: tid('pgb-palette'),
  })
  check(
    `the row opens page ${id} in the builder`,
    new URL(page.raw.url()).searchParams.get('page') === String(id),
    page.raw.url(),
  )
  await page.click(tid(`pgb-block-${kind}`), { until: tid('companion-title') })
  await still(page)
}

// The blocks of page `id` placed on its primary layout, and the checks every
// apply answers: numeric IDs, a real footprint, no two blocks overlapping.
function checkLayout(label, id) {
  const p = pageNow(id)
  const layout = primaryOf(id)
  const placed = (layout?.blocks || []).map(lb => ({
    ...lb,
    block: p.blocks.find(b => String(b.blockID) === String(lb.blockID)),
  }))
  check(
    `${label}: every block has a numeric ID`,
    p.blocks.every(b => numeric(b.blockID)),
  )
  check(
    `${label}: every block is placed on the primary layout, none at [0,0,0,0]`,
    p.blocks.every(b =>
      placed.some(x => String(x.blockID) === String(b.blockID) && x.xywh[2] > 0 && x.xywh[3] > 0),
    ),
    JSON.stringify(placed.map(x => [x.blockID, x.xywh])),
  )
  const overlap = (a, b) =>
    a.xywh[0] < b.xywh[0] + b.xywh[2] &&
    b.xywh[0] < a.xywh[0] + a.xywh[2] &&
    a.xywh[1] < b.xywh[1] + b.xywh[3] &&
    b.xywh[1] < a.xywh[1] + a.xywh[3]
  const clash = placed.flatMap((a, i) =>
    placed
      .slice(i + 1)
      .filter(b => overlap(a, b))
      .map(b => [a.blockID, b.blockID]),
  )
  check(`${label}: no two blocks overlap`, !clash.length, JSON.stringify(clash))
  return { page: p, layout, placed }
}

// The one block of `kind` titled `title` on page `id`, and where it is placed.
const added = (id, kind, title) => {
  const { page: p, placed } = checkLayout(`${kind} on ${id}`, id)
  const blocks = p.blocks.filter(b => b.kind === kind && (b.title || '') === title)
  check(`one ${kind} titled “${title}”`, blocks.length === 1, JSON.stringify(blocks))
  const b = blocks[0]
  return { block: b, xywh: placed.find(x => String(x.blockID) === String(b?.blockID))?.xywh }
}

drive('a draft project with Student (number and URL fields) and Course', async () => {
  const { projectID, namespaceID } = throwawayProject(NAME, 'Track students and their courses')
  check('the project exists, with a namespace', !!projectID && numeric(namespaceID))
  save({ projectID, namespaceID })
  const student = api('POST', `/compose/namespace/${ns()}/module/`, {
    name: 'Student',
    handle: 'Student',
    fields: [
      { name: 'Name', label: 'Name', kind: 'String' },
      { name: 'Score', label: 'Score', kind: 'Number' },
      { name: 'Site', label: 'Site', kind: 'Url' },
    ],
  })
  const course = api('POST', `/compose/namespace/${ns()}/module/`, {
    name: 'Course',
    handle: 'Course',
    fields: [{ name: 'Title', label: 'Title', kind: 'String' }],
  })
  check('modules made', numeric(student.moduleID) && numeric(course.moduleID))
  check(
    'Student keeps no revisions yet',
    !student.config?.recordRevisions?.enabled,
    JSON.stringify(student.config?.recordRevisions),
  )
  const records = [
    ['Ada', '10', 'https://example.org/ada'],
    ['Brian', '20', 'https://example.org/brian'],
    ['Cleo', '30', 'https://example.org/cleo'],
  ].map(
    ([n, s, u]) =>
      api('POST', `/compose/namespace/${ns()}/module/${student.moduleID}/record/`, {
        values: [
          { name: 'Name', value: n },
          { name: 'Score', value: s },
          { name: 'Site', value: u },
        ],
      }).recordID,
  )
  for (const t of ['Algebra', 'Biology'])
    api('POST', `/compose/namespace/${ns()}/module/${course.moduleID}/record/`, {
      values: [{ name: 'Title', value: t }],
    })
  save({ student: student.moduleID, course: course.moduleID, ada: records[0] })
})

drive('6.1 maps Student only, landing on its list; New page adds Page 1', async page => {
  await page.raw.setViewportSize({ width: 1440, height: 900 })
  await page.open(url(), { until: tid('pg-empty') })
  await openCompanion(page, tid('pg-companion'))
  await step(page, 3)
  await page.click(`${tid(`companion-check-${state().course}`)} ${tid('companion-check-toggle')}`, {
    until: `${tid(`companion-check-${state().course}`)}[data-state="off"]`,
  })
  await step(page, 4)
  await pick(page, `${field('landing')} ${tid('companion-field-select')}`, 'The busiest list page')
  await step(page, 5)
  await applied(page)
  await page.click(tid('pg-new'), { until: `${tid('pg-rows')} :text("Page 1")` })
  const pages = pagesNow()
  const list = pages.find(p => p.title === 'Student')
  const detail = pages.find(p => String(p.moduleID) === state().student)
  const page1 = pages.find(p => p.title === 'Page 1')
  check(
    'a Student list, its record page and Page 1; nothing for Course',
    !!list && !!detail && !!page1 && !pages.some(p => String(p.moduleID) === state().course),
    JSON.stringify(pages.map(p => [p.title, p.moduleID])),
  )
  save({ list: list.pageID, detail: detail.pageID, page1: page1.pageID })
})

drive('Content on the Student list: the steps, the gate, then on top of the list', async page => {
  await page.raw.setViewportSize({ width: 1440, height: 900 })
  await openBlock(page, state().list, 'Content')
  check(
    'stage line names the block',
    (await companionAt(page)) === 'STAGE 6.9 · TEXT',
    await text(page, tid('companion-stage')),
  )
  check(
    'five steps on the rail',
    (await count(page, '[data-test-id^="companion-step-"][data-state]')) === 5,
  )
  check(
    'step 1 asks about the page',
    (await title(page)) === 'What do you want this part of Student to do?',
    await title(page),
  )
  const cards = await page.raw.evaluate(() =>
    [...document.querySelectorAll('[data-test-id^="companion-card-"]')].map(e => [
      e.getAttribute('data-test-id'),
      e.getAttribute('data-state'),
    ]),
  )
  check(
    'three intents, the first ticked',
    JSON.stringify(cards) ===
      JSON.stringify([
        ['companion-card-explain', 'on'],
        ['companion-card-rule', 'off'],
        ['companion-card-divide', 'off'],
      ]),
    JSON.stringify(cards),
  )
  check(
    'the page is drawn with the block lit',
    (await text(page, tid('companion-block-grid-label'))) === 'HOW THE CONTENT SITS ON STUDENT' &&
      (await count(
        page,
        `${tid('companion-block-grid')} [data-lit="true"][data-kind="Content"]`,
      )) === 1 &&
      (await count(page, `${tid('companion-block-grid')} [data-lit="false"]`)) === 1,
    await text(page, tid('companion-block-grid-label')),
  )
  await shot(page, '01-content-step1')
  await next(page)
  check('step 2: nothing else needed', (await title(page)) === 'This one needs nothing else')
  check(
    'two rows, both fine',
    (await count(page, '[data-test-id^="companion-check-"][data-state="on"]')) === 2,
  )
  await shot(page, '02-content-step2')
  await next(page)
  check('step 3 title', (await title(page)) === 'What it shows, and how much room it gets')
  await forceNext(page)
  check(
    'an empty panel is refused',
    (await hint(page)) === 'Write what the panel says first.',
    await hint(page),
  )
  await fill(page, 'title', 'Read me first')
  await fill(page, 'body', 'Open a row to see a student\nScores are out of 100', 'textarea')
  await shot(page, '03-content-step3')
  await next(page)
  check('step 4 title', (await title(page)) === 'What people can do with it')
  check(
    'list and top both on by default',
    (await switchOn(page, 'bullets')) && (await switchOn(page, 'top')),
  )
  await shot(page, '04-content-step4')
  await next(page)
  check('review title', (await title(page)) === 'Ready to put it on the screen')
  check(
    'review: the page with it on, counted',
    (await text(page, tid('companion-block-grid-label'))) === 'STUDENT · WITH IT ON' &&
      (await text(page, tid('companion-block-grid-chip'))) === '2 parts · 50 rows deep',
    `${await text(page, tid('companion-block-grid-label'))} / ${await text(page, tid('companion-block-grid-chip'))}`,
  )
  check(
    'review: what it is',
    (await reviewValue(page, 'what')) === 'Content block · 24 columns × 20 rows',
    await reviewValue(page, 'what'),
  )
  check(
    'review: set up with',
    (await reviewValue(page, 'setup')) === '“Read me first” · 2 lines',
    await reviewValue(page, 'setup'),
  )
  check('apply label', (await text(page, tid('companion-apply'))) === 'Put it on the page')
  await shot(page, '05-content-review')
  await applied(page)
  check(
    'banner',
    (await text(page, tid('companion-banner'))) === 'Content added to Student.',
    await text(page, tid('companion-banner')),
  )
  const { block, xywh } = added(state().list, 'Content', 'Read me first')
  check(
    'body written as a list',
    block?.options?.body ===
      '<ul><li>Open a row to see a student</li><li>Scores are out of 100</li></ul>',
    JSON.stringify(block?.options),
  )
  check('on top', JSON.stringify(xywh) === '[0,0,24,20]', JSON.stringify(xywh))
  const list = primaryOf(state().list).blocks.find(b => {
    const p = pageNow(state().list)
    return p.blocks.find(x => String(x.blockID) === String(b.blockID))?.kind === 'RecordList'
  })
  check('the list moved down', JSON.stringify(list?.xywh) === '[0,20,48,30]', JSON.stringify(list))
  await holds(
    page,
    () => document.querySelectorAll('[data-test-id^="pgb-cell-"][data-kind]').length === 2,
  )
  check(
    'the builder draws it',
    (await count(page, '[data-test-id^="pgb-cell-"][data-kind="Content"]')) === 1,
  )
  await shot(page, '06-content-applied')
  save({ content: block?.blockID })
})

drive('IFrame on the Student list: a web address only, under every block', async page => {
  await page.raw.setViewportSize({ width: 1440, height: 900 })
  await openBlock(page, state().list, 'IFrame')
  check('stage', (await companionAt(page)) === 'STAGE 6.12 · EMBEDDED WEB PAGE')
  await step(page, 3)
  await fill(page, 'src', 'example.org')
  await forceNext(page)
  check(
    'not a web address is refused',
    (await hint(page)) ===
      'The address has to be a full web address, starting with http:// or https://.',
    await hint(page),
  )
  await fill(page, 'src', 'https://example.org/')
  await fill(page, 'title', 'Example site')
  check(
    'the framing note',
    (await text(page, tid('companion-fields-note'))).startsWith(
      'The site you embed decides whether it may be shown',
    ),
  )
  await next(page)
  const keys = await page.raw.evaluate(() =>
    [...document.querySelectorAll('[data-test-id^="companion-switch-"][data-state]')].map(e =>
      e.getAttribute('data-test-id'),
    ),
  )
  check(
    'no address from the record on a list page',
    JSON.stringify(keys) === JSON.stringify(['companion-switch-refresh']),
    JSON.stringify(keys),
  )
  await step(page, 5)
  await applied(page)
  const { block, xywh } = added(state().list, 'IFrame', 'Example site')
  check(
    'options',
    canon(block?.options) ===
      canon({
        src: 'https://example.org/',
        srcField: '',
        refreshRate: 0,
        showRefresh: true,
      }),
    JSON.stringify(block?.options),
  )
  check('under the list', JSON.stringify(xywh) === '[0,50,24,30]', JSON.stringify(xywh))
  save({ iframe: block?.blockID })
})

drive('Metric on the Student list: a count, then a sum of Score', async page => {
  await page.raw.setViewportSize({ width: 1440, height: 900 })
  await openBlock(page, state().list, 'Metric')
  await next(page)
  check(
    'step 2: the module is there',
    (await text(page, `${tid('companion-check-modules')} ${tid('companion-check-value')}`)) ===
      'Student — one of your modules',
  )
  await next(page)
  check(
    'label follows the module',
    (await page.raw.locator(`${field('label')} input`).inputValue()) === 'Total: Student',
  )
  check('no number field for a count', (await count(page, field('field'))) === 0)
  await step(page, 5)
  await applied(page)
  const count1 = added(state().list, 'Metric', '')
  check(
    'a count of Student',
    canon(count1.block?.options?.metrics?.[0]) ===
      canon({
        label: 'Total: Student',
        moduleID: state().student,
        metricField: 'count',
        operation: '',
        filter: '',
        comparison: { enabled: false, type: 'period', period: 'month', customFilter: '' },
      }),
    JSON.stringify(count1.block?.options),
  )
  check(
    'a quarter wide, beside the bottom row where it fits',
    JSON.stringify(count1.xywh) === '[24,50,12,20]',
    JSON.stringify(count1.xywh),
  )

  await openBlock(page, state().list, 'Metric')
  await step(page, 3)
  await pick(page, `${field('moduleID')} ${tid('companion-field-select')}`, 'Course')
  await pick(page, `${field('op')} ${tid('companion-field-select')}`, 'The total of a number field')
  await forceNext(page)
  check(
    'a module with no number field is refused',
    (await hint(page)) ===
      'Course has no number field to work this out from. Count its records instead, or add a number field in Build › Data Layer.',
    await hint(page),
  )
  await pick(page, `${field('moduleID')} ${tid('companion-field-select')}`, 'Student')
  check(
    'only number fields offered, Score picked',
    (await text(page, `${field('field')} .p-select-label`)) === 'Score',
  )
  await fill(page, 'label', 'Total score')
  await shot(page, '10-metric-sum')
  await step(page, 5)
  await applied(page)
  const pages = pageNow(state().list).blocks.filter(b => b.kind === 'Metric')
  const sum = pages.find(b => b.options.metrics[0].label === 'Total score')
  check(
    'a sum of Score',
    sum?.options.metrics[0].metricField === 'Score' &&
      sum?.options.metrics[0].operation === 'sum' &&
      sum?.options.metrics[0].moduleID === state().student,
    JSON.stringify(sum?.options),
  )
  const xy = primaryOf(state().list).blocks.find(b => String(b.blockID) === String(sum?.blockID))
  check('beside the first tile', JSON.stringify(xy?.xywh) === '[36,50,12,20]', JSON.stringify(xy))
  checkLayout('after both metrics', state().list)
  save({ metricCount: count1.block?.blockID, metricSum: sum?.blockID })
})

drive('Progress on the Student list: a ceiling of 10, warning from 8', async page => {
  await page.raw.setViewportSize({ width: 1440, height: 900 })
  await openBlock(page, state().list, 'Progress')
  await step(page, 3)
  await fill(page, 'max', 'lots')
  await forceNext(page)
  check(
    'a ceiling that is not a number is refused',
    (await hint(page)) === 'The ceiling has to be a number above zero.',
  )
  await fill(page, 'max', '10')
  await next(page)
  check(
    'the warning starts at 80% of the ceiling',
    (await page.raw.locator(`${tid('companion-switch-threshold-input')} input`).inputValue()) ===
      '8',
  )
  await shot(page, '11-progress-step4')
  await step(page, 5)
  await applied(page)
  const { block } = added(state().list, 'Progress', 'Student against its ceiling')
  const o = block?.options || {}
  check(
    'counts Student against 10, warns from 8, shows the share',
    o.value?.moduleID === state().student &&
      o.value?.field === 'count' &&
      o.maxValue?.default === 10 &&
      JSON.stringify(o.display?.thresholds) === '[{"value":8,"variant":"warning"}]' &&
      o.display?.showRelative === true,
    JSON.stringify(o),
  )
  save({ progress: block?.blockID })
})

drive('RecordList for Course on Page 1, with the Course record page made for it', async page => {
  await page.raw.setViewportSize({ width: 1440, height: 900 })
  await openBlock(page, state().page1, 'RecordList')
  await step(page, 3)
  await pick(page, `${field('moduleID')} ${tid('companion-field-select')}`, 'Course')
  await pick(page, `${field('perPage')} ${tid('companion-field-select')}`, '5 rows')
  check(
    'title follows the module',
    (await page.raw.locator(`${field('title')} input`).inputValue()) === 'All Course records',
  )
  await step(page, 2)
  check(
    'no record page for Course: set up with the block',
    (await text(page, `${tid('companion-check-detailPage')} ${tid('companion-check-value')}`)) ===
      'No record page for Course — its rows could be seen but not opened — will be set up with this block',
    await text(page, `${tid('companion-check-detailPage')} ${tid('companion-check-value')}`),
  )
  await shot(page, '12-recordlist-step2')
  await step(page, 5)
  check(
    'review: set up with it',
    (await reviewValue(page, 'made')) === 'the “Course Details” page',
    await reviewValue(page, 'made'),
  )
  await applied(page)
  check(
    'banner names the page made',
    (await text(page, tid('companion-banner'))) ===
      'RecordList added to Page 1 — the “Course Details” page set up with it.',
    await text(page, tid('companion-banner')),
  )
  const { block, xywh } = added(state().page1, 'RecordList', 'All Course records')
  check(
    'options',
    canon(block?.options) ===
      canon({
        moduleID: state().course,
        fields: [],
        perPage: 5,
        hideAddButton: false,
        hideImportButton: true,
        allowExport: false,
        enableRecordPageNavigation: true,
      }),
    JSON.stringify(block?.options),
  )
  check('on the empty page, at the top', JSON.stringify(xywh) === '[0,0,48,30]')
  const details = pagesNow().filter(p => String(p.moduleID) === state().course)
  check(
    'one Course record page, under Page 1, hidden, with its Record block',
    details.length === 1 &&
      String(details[0].selfID) === String(state().page1) &&
      details[0].visible === false &&
      details[0].title === 'Course Details' &&
      details[0].blocks.some(b => b.kind === 'Record'),
    JSON.stringify(details.map(p => [p.title, p.selfID, p.visible])),
  )
  checkLayout('Course Details', details[0]?.pageID)

  await openBlock(page, state().page1, 'RecordList')
  await step(page, 3)
  await pick(page, `${field('moduleID')} ${tid('companion-field-select')}`, 'Course')
  await step(page, 2)
  check(
    'reopened: the record page is now there',
    (await text(page, `${tid('companion-check-detailPage')} ${tid('companion-check-value')}`)) ===
      '“Course Details” opens its rows',
  )
  await page.click(tid('companion-close'), { settle: 0 })
  await gone(page, tid('companion'))
  save({ courseList: block?.blockID, courseDetails: details[0]?.pageID })
})

drive('Record and RecordRevisions only work on a record page', async page => {
  await page.raw.setViewportSize({ width: 1440, height: 900 })
  for (const kind of ['Record', 'RecordRevisions']) {
    await openBlock(page, state().list, kind)
    await next(page)
    await forceNext(page)
    check(
      `${kind} on a list page is refused at step 2`,
      (await hint(page)).startsWith('This block only works on a record page') &&
        (await title(page)) === 'What this needs before it will work',
      await hint(page),
    )
    if (kind === 'Record') await shot(page, '13-record-refused')
    await page.click(tid('companion-close'), { settle: 0 })
    await gone(page, tid('companion'))
  }
})

drive('Record on Student Details: a subset of Name and Score', async page => {
  await page.raw.setViewportSize({ width: 1440, height: 900 })
  await openBlock(page, state().detail, 'Record')
  await next(page)
  check(
    'step 2: the page module',
    (await text(page, `${tid('companion-check-pageModule')} ${tid('companion-check-value')}`)) ===
      'Student is set on Student Details',
  )
  await next(page)
  check(
    'warns that the page already has a Record block for Student',
    (await page.raw.locator(tid('companion-fields-note')).allInnerTexts()).some(n =>
      n.startsWith('This page already has a Record block for Student.'),
    ),
    JSON.stringify(await page.raw.locator(tid('companion-fields-note')).allInnerTexts()),
  )
  await fill(page, 'title', 'Key facts')
  await pick(page, `${field('mode')} ${tid('companion-field-select')}`, 'The fields picked here')
  await forceNext(page)
  check(
    'a subset of nothing is refused',
    (await hint(page)) === 'Pick at least one field, or show them all.',
  )
  await page.click(`${field('fields')} ${tid('companion-field-multiselect')}`, {
    until: '.p-multiselect-option',
  })
  for (const label of ['Name', 'Score'])
    await page.raw.locator('.p-multiselect-option', { hasText: label }).first().click()
  await page.raw.keyboard.press('Escape')
  await gone(page, '.p-multiselect-overlay')
  await shot(page, '14-record-step3')
  await step(page, 5)
  check(
    'review: the fields',
    (await reviewValue(page, 'setup')) === 'Name, Score of Student',
    await reviewValue(page, 'setup'),
  )
  await applied(page)
  const { block, xywh } = added(state().detail, 'Record', 'Key facts')
  check(
    'options',
    canon(block?.options) ===
      canon({
        fields: [{ name: 'Name' }, { name: 'Score' }],
        inlineRecordEditEnabled: true,
      }),
    JSON.stringify(block?.options),
  )
  check(
    'under the record form, as tall as its two fields need',
    JSON.stringify(xywh) === '[0,30,48,24]',
    JSON.stringify(xywh),
  )
  save({ record: block?.blockID })
})

drive('RecordRevisions on Student Details switches revisions on for Student', async page => {
  await page.raw.setViewportSize({ width: 1440, height: 900 })
  await openBlock(page, state().detail, 'RecordRevisions')
  await next(page)
  check(
    'revisions are off: set up with the block',
    (await text(page, `${tid('companion-check-revisions')} ${tid('companion-check-value')}`)) ===
      'Not switched on for Student — will be set up with this block',
  )
  await shot(page, '15-revisions-step2')
  await next(page)
  await page.click(`${field('displayedFields')} ${tid('companion-field-multiselect')}`, {
    until: '.p-multiselect-option',
  })
  await page.raw.locator('.p-multiselect-option', { hasText: 'Score' }).first().click()
  await page.raw.keyboard.press('Escape')
  await gone(page, '.p-multiselect-overlay')
  await step(page, 5)
  await applied(page)
  check(
    'banner names revisions',
    (await text(page, tid('companion-banner'))) ===
      'RecordRevisions added to Student Details — record revisions on Student set up with it.',
    await text(page, tid('companion-banner')),
  )
  const { block, xywh } = added(state().detail, 'RecordRevisions', 'Changes to Student')
  check(
    'options',
    canon(block?.options) ===
      canon({
        displayedFields: ['Score'],
        sortDirection: 'desc',
        preload: false,
        refreshRate: 0,
        showRefresh: false,
      }),
    JSON.stringify(block?.options),
  )
  check('half wide, under the rest', JSON.stringify(xywh) === '[0,54,24,30]', JSON.stringify(xywh))
  const student = api('GET', `/compose/namespace/${ns()}/module/${state().student}`)
  check(
    'Student keeps revisions now, its fields untouched',
    student.config?.recordRevisions?.enabled === true &&
      student.fields.map(f => f.name).join() === 'Name,Score,Site',
    JSON.stringify(student.config?.recordRevisions),
  )
  api('POST', `/compose/namespace/${ns()}/module/${state().student}/record/${state().ada}`, {
    values: [
      { name: 'Name', value: 'Ada' },
      { name: 'Score', value: '15' },
      { name: 'Site', value: 'https://example.org/ada' },
    ],
  })
  save({ revisions: block?.blockID })
})

const POST_LAYOUT = /\/page\/\d+\/layout\/\d+$/
const POST_PAGE = /\/namespace\/\d+\/page\/\d+$/

drive(
  'a retry after a failure adds no second block',
  async page => {
    await page.raw.setViewportSize({ width: 1440, height: 900 })
    const run = async (titleText, pattern, fail) => {
      await openBlock(page, state().page1, 'Content')
      await step(page, 3)
      await fill(page, 'title', titleText)
      await fill(page, 'body', 'Written once', 'textarea')
      await step(page, 5)
      let failed = false
      await page.raw.route(pattern, async route => {
        if (route.request().method() !== 'POST' || failed) return route.continue()
        failed = true
        return fail(route)
      })
      await page.click(tid('companion-apply'), { settle: 0 })
      await holds(page, () => !!document.querySelector('[data-test-id="companion-hint"]'))
      check(
        `${titleText}: the failure is reported and the Companion stays open`,
        (await hint(page)).includes('Stopped at') &&
          (await count(page, tid('companion-title'))) === 1,
        await hint(page),
      )
      await page.raw.unroute(pattern)
      await applied(page)
      const blocks = pageNow(state().page1).blocks.filter(b => b.title === titleText)
      check(`${titleText}: one block`, blocks.length === 1, JSON.stringify(blocks))
      const placed = primaryOf(state().page1).blocks.filter(
        b => String(b.blockID) === String(blocks[0]?.blockID),
      )
      check(`${titleText}: placed once`, placed.length === 1, JSON.stringify(placed))
    }
    await run('Layout lost', POST_LAYOUT, route => route.abort())
    await run('Answer lost', POST_PAGE, async route => {
      await route.fetch()
      return route.fulfill({ status: 502, body: 'bad gateway' })
    })
    checkLayout('Page 1 after the retries', state().page1)
  },
  { allowProblems: true },
)

drive(
  'the runtime draws every block with what it was given',
  async page => {
    await page.raw.setViewportSize({ width: 1440, height: 1400 })
    const inBlock = (id, re) =>
      holds(
        page,
        ([i, r]) => new RegExp(r).test(document.getElementById(i)?.innerText || ''),
        [String(id), re.source],
        20000,
      )
    const s = state()
    await page.open(`/compose/namespace/${ns()}/pages/${s.list}`, { settle: 0 })
    check(
      'Content: the list',
      await inBlock(s.content, /Open a row to see a student[\s\S]*Scores are out of 100/),
    )
    check(
      'IFrame: frames the address',
      await holds(
        page,
        id => document.getElementById(id)?.querySelector('iframe')?.src === 'https://example.org/',
        String(s.iframe),
        20000,
      ),
    )
    check('Metric: three students', await inBlock(s.metricCount, /Total: Student\s*3/))
    check(
      'Metric: scores add up to 65 (Ada now 15)',
      await inBlock(s.metricSum, /Total score\s*65/),
    )
    check('Progress: 3 of 10 is 30%', await inBlock(s.progress, /30%/))
    await shot(page, '20-runtime-list')
    await page.open(`/compose/namespace/${ns()}/pages/${s.page1}`, { settle: 0 })
    check(
      'RecordList: the courses',
      await inBlock(s.courseList, /Algebra[\s\S]*Biology|Biology[\s\S]*Algebra/),
    )
    await shot(page, '21-runtime-page1')
    await page.open(`/compose/namespace/${ns()}/pages/${s.detail}/records/${s.ada}`, { settle: 0 })
    check('Record: Name and Score', await inBlock(s.record, /NAME[\s\S]*Ada[\s\S]*SCORE/i))
    const recordText = await page.raw.evaluate(
      id => document.getElementById(id)?.innerText,
      String(s.record),
    )
    check('Record: not Site', !/Site/i.test(recordText || ''), recordText)
    const show = page.raw.locator(`[id="${s.revisions}"] button`, { hasText: /revision/i })
    await show.waitFor({ timeout: 20000 }).catch(() => {})
    check('RecordRevisions: offers to load the history', (await show.count()) === 1)
    await show.click().catch(() => {})
    check(
      'RecordRevisions: the update is listed',
      (await inBlock(s.revisions, /Updated[\s\S]*1 change/)) &&
        !(await page.raw.evaluate(
          id => /not enabled|disabled/i.test(document.getElementById(id)?.innerText || ''),
          String(s.revisions),
        )),
      await page.raw.evaluate(id => document.getElementById(id)?.innerText, String(s.revisions)),
    )
    await shot(page, '22-runtime-record')
  },
  { allowProblems: true },
)

const publish = (node, projectID) => {
  if (Array.isArray(node)) return node.forEach(n => publish(n, projectID))
  if (!node || typeof node !== 'object') return
  if (String(node.projectID) === projectID && 'status' in node) node.status = 'published'
  Object.values(node).forEach(v => publish(v, projectID))
}

drive('a published version: no block opens a Companion', async page => {
  const { projectID } = state()
  await page.raw.setViewportSize({ width: 1440, height: 900 })
  await page.raw.route(/\/system\/projects/, async route => {
    if (route.request().method() !== 'GET') return route.continue()
    const resp = await route.fetch()
    const body = await resp.json()
    publish(body, projectID)
    await route.fulfill({ response: resp, json: body })
  })
  await page.open(url(state().list), { until: tid('pgb-palette') })
  check('no palette buttons', (await count(page, `${tid('pgb-palette')} button`)) === 0)
  await page.raw.locator(tid('pgb-block-Content')).click()
  check('clicking a block opens nothing', (await count(page, tid('companion'))) === 0)
})
