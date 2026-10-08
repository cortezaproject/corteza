import { check, drive } from '../../drive.mjs'
import { fileURLToPath } from 'node:url'
import { mkdirSync, readFileSync, writeFileSync } from 'node:fs'
import {
  api,
  applied,
  closeBy,
  companionAt,
  holds,
  next,
  openCompanion,
  pick,
  step,
  still,
  throwawayProject,
} from './_shared.mjs'

// Companion flow 6.2, This page, end to end on a throwaway draft project made
// through the API: Student (with a Select field) and Course, pages drawn by
// 6.1, then the Student list designed from the builder's Page companion —
// Metric and Chart set up through their own companions, each coming back to
// 6.2, RecordList left unset. The page is read back over the API and opened
// in the namespace's runtime; 6.1's banner leads to 6.2 too, and a published
// version offers no Page companion.
const SP = fileURLToPath(new URL('../../.state/console-checks', import.meta.url))
const SHOTS = `${SP}/page-companion/shots`
const STATE = `${SP}/page-companion/page-companion.state.json`
const NAME = `Page Companion drive ${Date.now().toString(36)}`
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
const pageNow = id => api('GET', `/compose/namespace/${ns()}/page/${id}`)
const pagesNow = () => api('GET', `/compose/namespace/${ns()}/page/?limit=500`).set
const chartsNow = () => api('GET', `/compose/namespace/${ns()}/chart/?limit=500`).set || []
const primaryOf = id =>
  (api('GET', `/compose/namespace/${ns()}/page-layout?limit=500`).set || []).find(
    l => String(l.pageID) === String(id) && l.handle === 'primary',
  )

const cardOn = (page, key) =>
  page.raw.locator(tid(`companion-card-${key}`)).getAttribute('data-state')
const row = kind => tid(`companion-check-${kind}`)
const rowState = (page, kind) => page.raw.locator(row(kind)).getAttribute('data-state')
const rowValue = (page, kind) => text(page, `${row(kind)} ${tid('companion-check-value')}`)
const reviewValue = (page, key) =>
  text(page, `${tid(`companion-review-row-${key}`)} ${tid('companion-review-value')}`)
const stage = page => companionAt(page)
const atStep = (page, n) =>
  holds(
    page,
    sel => !!document.querySelector(sel),
    `${tid(`companion-step-${n}`)}[data-state="current"]`,
    20000,
  )

// Clicks a card and waits for it to turn.
async function flipCard(page, key) {
  const was = await cardOn(page, key)
  await page.raw.locator(tid(`companion-card-${key}`)).click()
  await holds(page, ([s, w]) => document.querySelector(s)?.getAttribute('data-state') !== w, [
    tid(`companion-card-${key}`),
    was,
  ])
}

// Set it up on `kind`'s row: its block companion opens, on its first step.
async function setUp(page, kind) {
  await page.click(`${row(kind)} ${tid('companion-check-toggle')}`, {
    until: `${tid('companion-step-5')}`,
  })
  await atStep(page, 1)
  await still(page)
}

// Applies the block companion open, which goes back to 6.2 on step 3.
async function applyBlock(page) {
  await page.click(tid('companion-apply'), { settle: 0 })
  await holds(
    page,
    () =>
      !document.querySelector('[data-test-id="companion-step-5"]') &&
      !!document.querySelector('[data-test-id="companion-step-3"][data-state="current"]'),
    null,
    20000,
  )
}

drive('a draft project with Student (a Select field) and Course', async () => {
  const { projectID, namespaceID } = throwawayProject(NAME, 'Track students and their courses')
  check('the project exists, with a namespace', !!projectID && numeric(namespaceID))
  save({ projectID, namespaceID })
  const student = api('POST', `/compose/namespace/${ns()}/module/`, {
    name: 'Student',
    handle: 'Student',
    fields: [
      { name: 'Name', label: 'Name', kind: 'String' },
      {
        name: 'Status',
        label: 'Status',
        kind: 'Select',
        options: {
          options: [
            { value: 'Active', text: 'Active' },
            { value: 'Paused', text: 'Paused' },
          ],
        },
      },
    ],
  })
  const course = api('POST', `/compose/namespace/${ns()}/module/`, {
    name: 'Course',
    handle: 'Course',
    fields: [{ name: 'Title', label: 'Title', kind: 'String' }],
  })
  check('modules made', numeric(student.moduleID) && numeric(course.moduleID))
  for (const [n, s] of [
    ['Ada', 'Active'],
    ['Brian', 'Active'],
    ['Cleo', 'Paused'],
  ])
    api('POST', `/compose/namespace/${ns()}/module/${student.moduleID}/record/`, {
      values: [
        { name: 'Name', value: n },
        { name: 'Status', value: s },
      ],
    })
  save({ student: student.moduleID, course: course.moduleID })
})

drive('6.1 draws the map; its banner leads to 6.2 on the landing page', async page => {
  await page.raw.setViewportSize({ width: 1440, height: 900 })
  await page.open(url(), { until: tid('pg-empty') })
  check('no Page Companion on the page tree', (await count(page, tid('pgb-companion'))) === 0)
  await openCompanion(page, tid('pg-companion'))
  await step(page, 4)
  await pick(
    page,
    `${tid('companion-field-landing')} ${tid('companion-field-select')}`,
    'The busiest list page',
  )
  await step(page, 5)
  await applied(page)
  const pages = pagesNow()
  const list = pages.find(p => p.title === 'Student')
  const detail = pages.find(p => String(p.moduleID) === state().student)
  check(
    'a Student list and its record page',
    !!list && !!detail && !chartsNow().length,
    JSON.stringify(pages.map(p => [p.title, p.moduleID])),
  )
  save({ list: String(list?.pageID), detail: String(detail?.pageID) })
  check(
    'banner: the map is drawn',
    (await text(page, tid('companion-banner-text'))) ===
      'Your map is drawn. Next: pick a screen and decide what people see on it.',
    await text(page, tid('companion-banner-text')),
  )
  check(
    'banner: Design Student, the landing page',
    (await text(page, tid('pg-design-next'))) === 'Design Student',
    await text(page, tid('pg-design-next')),
  )
  await shot(page, '01-banner')
  await page.click(tid('pg-design-next'), { until: tid('companion-title') })
  await still(page)
  check(
    'the builder shows the Student list',
    new URL(page.raw.url()).searchParams.get('page') === state().list &&
      (await text(page, tid('pgb-title'))) === 'Student',
    page.raw.url(),
  )
  check('stage 6.2 · Page', (await stage(page)) === 'STAGE 6.2 · PAGE', await stage(page))
  check(
    'four steps on the rail',
    (await count(page, '[data-test-id^="companion-step-"][data-state]')) === 4,
  )
  check('step 1 asks which screen', (await title(page)) === 'Which screen are you designing?')
  check('the Student list is picked', (await cardOn(page, state().list)) === 'on')
  await closeBy(page, 'companion-close')
  check('closed', (await count(page, tid('companion'))) === 0)
})

drive(
  '6.2 from the builder: Metric and Chart set up through their Companions, RecordList left',
  async page => {
    await page.raw.setViewportSize({ width: 1440, height: 1000 })
    const s = state()
    await page.open(url(s.list), { until: tid('pgb-companion') })
    check(
      'the header offers the Page Companion',
      (await text(page, tid('pgb-companion'))) === 'Page Companion',
    )
    await page.click(tid('pgb-companion'), { until: tid('companion-title') })
    await still(page)

    // Step 1: the page.
    check('the builder’s page is picked', (await cardOn(page, s.list)) === 'on')
    check('the record page is not', (await cardOn(page, s.detail)) === 'off')
    const pageCards = await page.raw.evaluate(() =>
      [...document.querySelectorAll('[data-test-id^="companion-card-"]')].map(e =>
        e.innerText.replace(/\s+/g, ' ').trim(),
      ),
    )
    check(
      'each page in tree order says what it is; record pages are reached from elsewhere',
      JSON.stringify(pageCards) ===
        JSON.stringify([
          'Student A screen people find things on · about Student · 1 part on it so far',
          'Student Details Opens when someone picks a row on Student · about Student · 1 part on it so far Reached from elsewhere',
          'Course A screen people find things on · about Course · 1 part on it so far',
          'Course Details Opens when someone picks a row on Course · about Course · 1 part on it so far Reached from elsewhere',
        ]),
      JSON.stringify(pageCards),
    )
    await shot(page, '02-step1')

    // Step 2: the block types.
    await next(page)
    check('step 2 asks what goes on it', (await title(page)) === 'What goes on Student?')
    const picked = await page.raw.evaluate(() =>
      [...document.querySelectorAll('[data-test-id^="companion-card-"][data-state="on"]')].map(e =>
        e.getAttribute('data-test-id').replace('companion-card-', ''),
      ),
    )
    check(
      'picked to start with: the first three suggestions not on it',
      picked.join() === 'Metric,Chart,Navigation',
      picked.join(),
    )
    const cardText = key => text(page, tid(`companion-card-${key}`))
    check(
      'RecordList is already on it; Metric is where to start',
      (await cardText('RecordList')).endsWith('Already on it') &&
        (await cardText('Metric')).endsWith('I’d start here') &&
        (await cardText('Navigation')).endsWith('I’d start here'),
      `${await cardText('RecordList')} | ${await cardText('Metric')}`,
    )
    check(
      'Record is offered only on a record page',
      (await page.raw.locator(tid('companion-card-Record')).getAttribute('aria-disabled')) ===
        'true',
    )
    await flipCard(page, 'Navigation')
    await flipCard(page, 'RecordList')
    await shot(page, '03-step2')

    // Drawing is refused before anything is set up.
    await step(page, 4)
    await page.raw.locator(tid('companion-apply')).click({ force: true })
    await holds(page, () => !!document.querySelector('[data-test-id="companion-hint"]'))
    check(
      'nothing set up: drawing is refused',
      (await text(page, tid('companion-hint'))) ===
        'Set up at least one of them first — a block only goes on the page through its own Companion.',
      await text(page, tid('companion-hint')),
    )

    // Step 3: each one set up.
    await step(page, 3)
    check('step 3: set each one up', (await title(page)) === 'Set each one up')
    const rows = await page.raw.evaluate(() =>
      [...document.querySelectorAll('[data-test-id^="companion-check-"][data-state]')].map(e => [
        e.getAttribute('data-test-id').replace('companion-check-', ''),
        e.querySelector('[data-test-id="companion-check-value"]').textContent.trim(),
      ]),
    )
    check(
      'three rows, none set up',
      JSON.stringify(rows) ===
        JSON.stringify([
          ['RecordList', 'Not set up'],
          ['Metric', 'Not set up'],
          ['Chart', 'Not set up'],
        ]),
      JSON.stringify(rows),
    )
    await shot(page, '04-step3')

    // RecordList's companion, closed without applying: back on step 3.
    await setUp(page, 'RecordList')
    check('RecordList’s Companion opens', (await stage(page)) === 'STAGE 6.17 · RECORD TABLE')
    await page.click(tid('companion-close'), { settle: 0 })
    check('closed, it comes back to step 3', await atStep(page, 3))
    check('still 6.2', (await stage(page)) === 'STAGE 6.2 · PAGE', await stage(page))
    check('RecordList still not set up', (await rowState(page, 'RecordList')) === 'off')

    // Metric.
    await setUp(page, 'Metric')
    check('Metric’s Companion opens', (await stage(page)) === 'STAGE 6.13 · NUMBER TILE')
    check(
      'on the Student list',
      (await title(page)) === 'What do you want this part of Student to do?',
      await title(page),
    )
    await step(page, 5)
    await applyBlock(page)
    check('applied, it comes back to step 3', (await stage(page)) === 'STAGE 6.2 · PAGE')
    check('Metric added', (await rowState(page, 'Metric')) === 'on')
    check(
      'Metric: added, named by its label',
      (await rowValue(page, 'Metric')) === 'Metric — “Total: Student”',
      await rowValue(page, 'Metric'),
    )
    check(
      'no Set it up on Metric now',
      (await count(page, `${row('Metric')} ${tid('companion-check-toggle')}`)) === 0,
    )
    check(
      'the page is drawn with it',
      (await text(page, tid('companion-block-grid-chip'))) === '2 parts · 50 rows deep',
      await text(page, tid('companion-block-grid-chip')),
    )
    await shot(page, '05-metric-added')

    // Chart, with a new chart made with it.
    await setUp(page, 'Chart')
    check('Chart’s Companion opens', (await stage(page)) === 'STAGE 6.6 · CHART')
    await next(page)
    check(
      'a new chart will be set up with it',
      (await text(page, `${tid('companion-check-chart')} ${tid('companion-check-value')}`)) ===
        'A new chart, “Student by Status” — will be set up with this block',
      await text(page, `${tid('companion-check-chart')} ${tid('companion-check-value')}`),
    )
    await step(page, 5)
    await applyBlock(page)
    check('Chart added', (await rowState(page, 'Chart')) === 'on')
    check(
      'Chart: added, with its title',
      (await rowValue(page, 'Chart')) === 'Chart — “Student by Status”',
      await rowValue(page, 'Chart'),
    )
    check('RecordList is still to set up', (await rowState(page, 'RecordList')) === 'off')
    await shot(page, '06-chart-added')

    // Review.
    await next(page)
    check('review', (await title(page)) === 'Ready to draw Student', await title(page))
    const review = {
      page: await reviewValue(page, 'page'),
      chosen: await reviewValue(page, 'chosen'),
      added: await reviewValue(page, 'added'),
      left: await reviewValue(page, 'left'),
    }
    check(
      'review: the two added and RecordList not placed',
      JSON.stringify(review) ===
        JSON.stringify({
          page: 'Student · A screen people find things on',
          chosen: 'RecordList · Metric · Chart',
          added: 'Metric — “Total: Student” · Chart — “Student by Status”',
          left: 'RecordList: Not placed — set it up first',
        }),
      JSON.stringify(review),
    )
    check('apply label', (await text(page, tid('companion-apply'))) === 'Draw the screen')
    await shot(page, '07-review')
    const before = JSON.stringify(pageNow(s.list).blocks)
    await applied(page)
    check(
      'banner says what was added and what was not',
      (await text(page, tid('companion-banner-text'))) ===
        'Student now has 2 new parts on it: Metric — “Total: Student”, Chart — “Student by Status”. Not placed, because they were not set up: RecordList.',
      await text(page, tid('companion-banner-text')),
    )
    check('drawing wrote nothing more', JSON.stringify(pageNow(s.list).blocks) === before)
    check(
      'the builder shows the page with three parts',
      (await text(page, tid('pgb-note'))).endsWith('3 parts on it'),
      await text(page, tid('pgb-note')),
    )
    await shot(page, '08-drawn')

    const stored = pageNow(s.list)
    const kinds = stored.blocks.map(b => b.kind)
    check(
      'the page holds its list and exactly the two new blocks',
      JSON.stringify(kinds) === JSON.stringify(['RecordList', 'Metric', 'Chart']),
      JSON.stringify(kinds),
    )
    const layout = primaryOf(s.list)
    const placed = (layout?.blocks || []).map(b => String(b.blockID))
    check(
      'every block placed on the primary layout',
      stored.blocks.every(b => placed.includes(String(b.blockID))) && placed.length === 3,
      JSON.stringify(layout?.blocks),
    )
    const charts = chartsNow()
    const chartBlock = stored.blocks.find(b => b.kind === 'Chart')
    check(
      'one chart made, and the Chart block shows it',
      charts.length === 1 &&
        charts[0].name === 'Student by Status' &&
        String(chartBlock?.options?.chartID) === String(charts[0].chartID),
      JSON.stringify(charts.map(c => c.name)),
    )
    save({
      metric: String(stored.blocks.find(b => b.kind === 'Metric')?.blockID),
      chart: String(chartBlock?.blockID),
    })
  },
)

drive(
  'the runtime draws the two blocks',
  async page => {
    await page.raw.setViewportSize({ width: 1440, height: 1400 })
    const s = state()
    const inBlock = (id, re) =>
      holds(
        page,
        ([i, r]) => new RegExp(r).test(document.getElementById(i)?.innerText || ''),
        [String(id), re.source],
        20000,
      )
    const has = (id, sel) =>
      holds(
        page,
        ([i, q]) => !!document.getElementById(i)?.querySelector(q),
        [String(id), sel],
        20000,
      )
    await page.open(`/compose/namespace/${ns()}/pages/${s.list}`, { settle: 0 })
    check('Metric: three students', await inBlock(s.metric, /Total: Student\s*3/))
    check('Chart: drawn on a canvas', await has(s.chart, 'canvas'))
    await shot(page, '09-runtime')
  },
  { allowProblems: true },
)

const publish = (node, projectID) => {
  if (Array.isArray(node)) return node.forEach(n => publish(n, projectID))
  if (!node || typeof node !== 'object') return
  if (String(node.projectID) === projectID && 'status' in node) node.status = 'published'
  Object.values(node).forEach(v => publish(v, projectID))
}

drive('a published version offers no Page Companion', async page => {
  const { projectID } = state()
  await page.raw.setViewportSize({ width: 1440, height: 900 })
  await page.raw.route(/\/system\/projects/, async route => {
    if (route.request().method() !== 'GET') return route.continue()
    const resp = await route.fetch()
    const body = await resp.json()
    publish(body, projectID)
    await route.fulfill({ response: resp, json: body })
  })
  await page.open(url(state().list), { until: tid('pgb-title') })
  check('the builder shows the page', (await text(page, tid('pgb-title'))) === 'Student')
  check('no Page Companion button', (await count(page, tid('pgb-companion'))) === 0)
})
