import { check, drive } from '../../drive.mjs'
import { checkDir } from './_state.mjs'
import { mkdirSync, readFileSync, writeFileSync } from 'node:fs'
import {
  api,
  applied,
  closeBy,
  forceNext,
  gone,
  holds,
  next,
  openCompanion as open,
  pick,
  step,
  throwawayProject,
  companionAt,
} from './_shared.mjs'

// Build › Pages (the page tree, one page in the builder) and companion flow 6.1, end
// to end on a throwaway draft project made through the API. Two
// modules are made over the API (the first with a Select field), then 6.1 runs
// once per landing choice; every apply is read back over the API and the
// landing and a list page are opened in the namespace's runtime.
const SP = checkDir()
mkdirSync(SP, { recursive: true })
const SHOTS = `${SP}/pg/shots`
const STATE = `${SP}/pg/pages.state.json`
const NAME = `Pages drive ${Date.now().toString(36)}`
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
const queryPage = page => new URL(page.raw.url()).searchParams.get('page') || ''
const title = page => text(page, tid('companion-title'))
const shot = (page, name) => page.raw.screenshot({ path: `${SHOTS}/${name}.png` })

const ns = () => state().namespaceID
const pagesNow = () => api('GET', `/compose/namespace/${ns()}/page/?limit=500`).set
const layoutsNow = () => api('GET', `/compose/namespace/${ns()}/page-layout?limit=500`).set
const chartsNow = () => api('GET', `/compose/namespace/${ns()}/chart/?limit=500`).set
const numeric = id => /^[1-9]\d*$/.test(String(id || ''))
const top = pages => pages.filter(p => String(p.selfID) === '0').sort((a, b) => a.weight - b.weight)
// The page people land on: the first visible, top-level, non-record page by weight.
const landingOf = pages => top(pages).find(p => p.visible && String(p.moduleID) === '0')

const openCompanion = page => open(page, tid('pg-companion'))
const field = key => tid(`companion-field-${key}`)
// Until the page's text matches every one of `res` (regex sources); the
// namespace runtime draws its blocks one fetch at a time.
const bodyHas = (page, ...res) =>
  holds(
    page,
    rs => rs.every(r => new RegExp(r).test(document.body.innerText)),
    res.map(r => r.source),
    20000,
  )
const textIs = (page, sel, want) =>
  holds(
    page,
    ([s, w]) => document.querySelector(s)?.textContent.replace(/\s+/g, ' ').trim() === w,
    [sel, want],
  )
const pickLanding = (page, label) =>
  pick(page, `${field('landing')} ${tid('companion-field-select')}`, label)
const reviewValue = (page, key) =>
  text(page, `${tid(`companion-review-row-${key}`)} ${tid('companion-review-value')}`)
const treeNames = page =>
  page.raw.evaluate(() =>
    [...document.querySelectorAll('[data-test-id="companion-page-tree-name"]')].map(e =>
      e.textContent.trim(),
    ),
  )
const apply = applied
// A row of the page tree (Compose's page tree branch), by title or by page ID.
const ROW = tid('page-tree-node')
const rowByName = (page, name) =>
  page.raw.locator(`${ROW}:has(${tid('page-tree-title')}:text-is("${name}"))`).first()
const rowOf = id => `${ROW}[data-key="${id}"]`
const rowTag = async row => ((await row.locator('.p-tag').allTextContents()).join(' ') || '').trim()
// The rows of the tree, depth first: [title, depth].
const treeRows = page =>
  page.raw.evaluate(() =>
    [...document.querySelectorAll('[data-test-id="page-tree-node"]')].map(e => [
      e.querySelector('[data-test-id="page-tree-title"]').textContent.trim(),
      Number(e.dataset.depth),
    ]),
  )
// Opens a row's actions menu and reads its items: [testId, href, target].
const rowActions = async (page, id) => {
  await page.raw.locator(`${rowOf(id)} ${tid('page-tree-actions')}`).click()
  const menu = page.raw.locator('.p-menu-overlay')
  await menu.waitFor({ timeout: 8000 })
  const items = await menu.evaluate(m =>
    [...m.querySelectorAll('[data-test-id^="pg-action-"]')].map(a => [
      a.dataset.testId,
      a.getAttribute('href') || '',
      a.getAttribute('target') || '',
    ]),
  )
  return items
}
const closeMenu = async page => {
  await page.raw.keyboard.press('Escape')
  await page.raw
    .locator('.p-menu-overlay')
    .waitFor({ state: 'detached', timeout: 5000 })
    .catch(() => {})
}
// The row keys of the tree, depth first: [key, parent key].
const treeKeys = page =>
  page.raw.evaluate(() =>
    [...document.querySelectorAll('[data-test-id="page-tree-node"]')].map(e => [
      e.dataset.key,
      e.dataset.parent,
    ]),
  )
// Carries row `id` by its grip to the point `to(rows)` returns, given every
// row's box by key, in paced steps (a single jump moves nothing). Reports
// whether the drop line and the carried card were up before the release,
// then releases and waits for the reorder and for the card to settle.
const dragRow = async (page, id, to) => {
  const grip = await page.raw.locator(`${rowOf(id)} .page-grip`).boundingBox()
  const boxes = await page.raw.evaluate(() =>
    Object.fromEntries(
      [...document.querySelectorAll('[data-test-id="page-tree-node"]')].map(e => {
        const r = e.getBoundingClientRect()
        return [e.dataset.key, { x: r.left, y: r.top, w: r.width, h: r.height }]
      }),
    ),
  )
  const [sx, sy] = [grip.x + grip.width / 2, grip.y + grip.height / 2]
  const [tx, ty] = to(boxes, { x: sx, y: sy })
  await page.raw.mouse.move(sx, sy)
  await page.raw.mouse.down()
  const steps = Math.max(4, Math.ceil(Math.hypot(tx - sx, ty - sy) / 8))
  for (let i = 1; i <= steps; i++) {
    await page.raw.mouse.move(sx + ((tx - sx) * i) / steps, sy + ((ty - sy) * i) / steps)
    await page.raw.waitForTimeout(25)
  }
  const shown = {
    line: await page.raw.locator(tid('page-drop-line')).isVisible(),
    card: await page.raw.locator(tid('page-carry')).isVisible(),
  }
  const reorder = page.raw
    .waitForResponse(
      r => /\/page\/\d+\/reorder$/.test(r.url()) && r.request().method() === 'POST',
      {
        timeout: 15000,
      },
    )
    .catch(() => null)
  await page.raw.mouse.up()
  const resp = await reorder
  await gone(page, tid('page-carry'))
  return { ...shown, saved: !!resp && resp.ok() }
}

// Every block of `p` placed on its primary layout at the xywh the page holds.
const checkPlaced = (label, p, layouts) => {
  const layout = layouts.find(l => l.pageID === p.pageID && l.handle === 'primary')
  check(
    `${label}: has a primary layout`,
    !!layout,
    JSON.stringify(layouts.filter(l => l.pageID === p.pageID).map(l => l.handle)),
  )
  if (!layout) return
  for (const b of p.blocks) {
    const lb = (layout.blocks || []).find(x => String(x.blockID) === String(b.blockID))
    check(
      `${label}: ${b.kind} placed`,
      !!lb && JSON.stringify(lb.xywh) === JSON.stringify(b.xywh),
      JSON.stringify({ page: b.xywh, layout: lb?.xywh }),
    )
    check(
      `${label}: ${b.kind} not at [0,0,0,0]`,
      !!lb && lb.xywh.some(n => n !== 0) && lb.xywh[2] > 0 && lb.xywh[3] > 0,
      JSON.stringify(lb?.xywh),
    )
  }
}

drive('a new draft project is made through the API', async () => {
  const { projectID, namespaceID } = throwawayProject(
    NAME,
    'Track how students do in their assessments',
  )
  check('the project exists', !!projectID, projectID)
  check('it has a data namespace', numeric(namespaceID), namespaceID)
  save({ projectID, namespaceID })
})

drive('two modules with records: Assessment (with a Select field) and Student', async () => {
  const assessment = api('POST', `/compose/namespace/${ns()}/module/`, {
    name: 'Assessment',
    handle: 'Assessment',
    fields: [
      { name: 'Title', label: 'Title', kind: 'String' },
      {
        name: 'Status',
        label: 'Status',
        kind: 'Select',
        options: {
          options: [
            { value: 'Open', text: 'Open' },
            { value: 'Marked', text: 'Marked' },
          ],
        },
      },
    ],
  })
  const student = api('POST', `/compose/namespace/${ns()}/module/`, {
    name: 'Student',
    handle: 'Student',
    fields: [{ name: 'Name', label: 'Name', kind: 'String' }],
  })
  check('modules made', numeric(assessment.moduleID) && numeric(student.moduleID))
  for (const [t, s] of [
    ['Essay', 'Open'],
    ['Quiz', 'Marked'],
    ['Exam', 'Marked'],
  ])
    api('POST', `/compose/namespace/${ns()}/module/${assessment.moduleID}/record/`, {
      values: [
        { name: 'Title', value: t },
        { name: 'Status', value: s },
      ],
    })
  for (const n of ['Ada', 'Brian'])
    api('POST', `/compose/namespace/${ns()}/module/${student.moduleID}/record/`, {
      values: [{ name: 'Name', value: n }],
    })
  save({ assessment: assessment.moduleID, student: student.moduleID })
})

drive('an empty Page tree; Pages has no sub-items', async page => {
  await page.raw.setViewportSize({ width: 1440, height: 900 })
  await page.open(url(), { until: tid('pg-empty') })
  check('empty text', (await text(page, tid('pg-empty'))).startsWith('No pages yet.'))
  check('no sub-items under Pages', (await count(page, tid('section-subs-pages'))) === 0)
  check(
    'no sub-item anywhere in the nav',
    (await count(page, '[data-test-id^="section-sub-"]')) === 0,
  )
  check(
    'Companion offered in the toolbar',
    (await count(page, `${tid('pg-toolbar')} ${tid('companion-open')}`)) === 1,
  )
  check(
    'New page in the toolbar while empty, none in the empty state',
    (await count(page, `${tid('pg-toolbar')} ${tid('pg-new')}`)) === 1 &&
      (await count(page, `${tid('pg-empty')} button`)) === 0,
  )
  check('no dashed create card', (await count(page, '.border-dashed')) === 0)
  check('no Dependency graph', (await page.raw.getByText('Dependency graph').count()) === 0)
  check(
    'counts',
    (await text(page, tid('pg-counts'))) === 'No pages · 0 in the menu',
    await text(page, tid('pg-counts')),
  )
  await shot(page, '00-empty-tree')
  await page.open(url('999999999999999999'), { until: tid('pgb-missing') })
  check(
    'a page not in the namespace says so',
    (await text(page, tid('pgb-missing'))).startsWith('This page is not in this project version'),
  )
  await shot(page, '01-missing-page')
  await page.click(tid('pgb-back'), { until: tid('pg-empty') })
  check('All pages goes back to the tree', queryPage(page) === '')
})

drive('New page opens a hidden "Page 1" in the pane; Visible/Hidden flips it', async page => {
  await page.raw.setViewportSize({ width: 1440, height: 900 })
  await page.open(url(), { until: tid('pg-empty') })
  await page.click(`${tid('pg-toolbar')} ${tid('pg-new')}`, { until: tid('pgb-details') })
  check('the new page is in the URL', /^\d+$/.test(queryPage(page)), queryPage(page))
  check(
    'its title is ready to change',
    (await page.raw.locator(tid('pgb-page-title')).inputValue()) === 'Page 1',
  )
  check('nothing to save yet', await page.raw.locator(tid('record-save')).isDisabled())
  await page.fill(tid('pgb-page-description'), 'Where the team starts the day')
  await page.click(tid('record-save'))
  await page.raw.locator(`${tid('record-status')}[data-status="saved"]`).waitFor({ timeout: 10000 })
  check(
    'the description under the title',
    (await text(page, tid('record-subtitle'))) === 'Where the team starts the day',
  )
  check(
    'stored',
    pagesNow().find(p => p.title === 'Page 1')?.description === 'Where the team starts the day',
  )
  await page.click(tid('pgb-back'), { until: tid('pg-rows') })
  const row = rowByName(page, 'Page 1')
  check(
    'one row, Page 1',
    (await count(page, `${tid('pg-rows')} ${ROW}`)) === 1 && (await row.count()) === 1,
  )
  check('Hidden', (await rowTag(row)) === 'Hidden', await rowTag(row))
  check(
    'toolbar now holds New page then Companion',
    (await page.raw.locator(`${tid('pg-toolbar')} > *`).count()) === 2,
  )
  const stored = pagesNow().find(p => p.title === 'Page 1')
  check(
    'stored hidden, top level, empty',
    stored &&
      stored.visible === false &&
      String(stored.selfID) === '0' &&
      !(stored.blocks || []).length,
    JSON.stringify(stored),
  )
  save({ page1: stored.pageID })
  check(
    'with a primary layout',
    layoutsNow().some(l => l.pageID === stored.pageID && l.handle === 'primary'),
  )
  const id = stored.pageID
  const actions = await rowActions(page, id)
  check(
    'actions: Open in the Compose page builder, then Show',
    JSON.stringify(actions.map(a => a[0])) ===
      JSON.stringify(['pg-action-compose', 'pg-action-visibility']),
    JSON.stringify(actions),
  )
  check(
    'the visibility action reads Show',
    (await text(page, `.p-menu-overlay ${tid('pg-action-visibility')}`)) ===
      'Show this page in the menu',
  )
  await page.click(`.p-menu-overlay ${tid('pg-action-visibility')}`, { settle: 0 })
  await holds(page, () => !document.querySelector('[data-test-id="page-tree-node"] .p-tag'))
  check('the Hidden tag goes', (await rowTag(rowByName(page, 'Page 1'))) === '')
  check('stored visible', pagesNow().find(p => p.pageID === id).visible === true)
  check('the click opened no builder', queryPage(page) === '')
  await rowActions(page, id)
  check(
    'the visibility action now reads Hide',
    (await text(page, `.p-menu-overlay ${tid('pg-action-visibility')}`)) ===
      'Hide this page from the menu',
  )
  await page.click(`.p-menu-overlay ${tid('pg-action-visibility')}`, { settle: 0 })
  await holds(page, () => !!document.querySelector('[data-test-id="page-tree-node"] .p-tag'))
  check('reads Hidden again', (await rowTag(rowByName(page, 'Page 1'))) === 'Hidden')
  check('stored hidden again', pagesNow().find(p => p.pageID === id).visible === false)
  await page.raw.reload()
  await page.raw.locator(tid('pg-rows')).waitFor()
  check('survives a reload', (await rowTag(rowByName(page, 'Page 1'))) === 'Hidden')
})

drive('the Companion, landing on a dashboard with a chart', async page => {
  await page.raw.setViewportSize({ width: 1440, height: 900 })
  await page.open(url(), { until: tid('pg-rows') })
  await openCompanion(page)
  check(
    'stage line',
    (await companionAt(page)) === 'STAGE 6.1 · PAGES',
    await text(page, tid('companion-stage')),
  )
  check(
    'five steps on the rail',
    (await count(page, '[data-test-id^="companion-step-"][data-state]')) === 5,
  )
  check('step 1 title', (await title(page)) === 'What is it called, and what is it for?')
  check('no canned areas', (await count(page, '[data-test-id^="companion-card-"]')) === 0)
  check(
    'name defaults to the project name',
    (await page.raw.locator(`${field('name')} input`).inputValue()) === NAME,
  )
  check(
    'purpose defaults to the project description',
    (await page.raw.locator(`${field('purpose')} textarea`).inputValue()) ===
      'Track how students do in their assessments',
  )
  await page.raw.locator(`${field('name')} input`).fill('')
  await forceNext(page)
  check(
    'a name is required',
    (await text(page, tid('companion-hint'))) === 'Give the application a name first.' &&
      (await title(page)).startsWith('What is it called'),
  )
  await page.raw.locator(`${field('name')} input`).fill('School')
  await shot(page, '10-step1')
  await next(page)

  check('step 2 title', (await title(page)) === 'What does it keep track of?')
  const cards = await page.raw.evaluate(() =>
    [...document.querySelectorAll('[data-test-id^="companion-card-"]')].map(e => [
      e.querySelector('.font-semibold').textContent.trim(),
      e.getAttribute('data-state'),
      e.textContent.includes('Have it'),
    ]),
  )
  check(
    'the two existing modules, ticked, Have it',
    JSON.stringify(cards) ===
      JSON.stringify([
        ['Assessment', 'on', true],
        ['Student', 'on', true],
      ]),
    JSON.stringify(cards),
  )
  check('no add box', (await count(page, tid('companion-add'))) === 0)
  check(
    'the tree is drawn',
    (await text(page, tid('companion-page-tree-label'))) === 'PAGE TREE · SCHOOL',
    await text(page, tid('companion-page-tree-label')),
  )
  check(
    'tree chip',
    (await text(page, tid('companion-page-tree-chip'))) === '5 pages · 2 list and detail pairs',
    await text(page, tid('companion-page-tree-chip')),
  )
  check(
    'tree rows',
    JSON.stringify(await treeNames(page)) ===
      JSON.stringify([
        'School Dashboard',
        'Assessment',
        'Assessment Details',
        'Student',
        'Student Details',
      ]),
    JSON.stringify(await treeNames(page)),
  )
  await shot(page, '11-step2')
  await next(page)

  check('step 3 title', (await title(page)) === 'The screens people will open')
  check(
    'a pair per subject',
    (await text(
      page,
      `${tid(`companion-check-${state().assessment}`)} ${tid('companion-check-value')}`,
    )) === 'Assessment: a list of every record, and a screen for one record',
  )
  await page.click(
    `${tid(`companion-check-${state().student}`)} ${tid('companion-check-toggle')}`,
    {
      settle: 0,
    },
  )
  await textIs(
    page,
    `${tid(`companion-check-${state().student}`)} ${tid('companion-check-value')}`,
    'No screens',
  )
  check(
    'Student left without pages',
    (await text(
      page,
      `${tid(`companion-check-${state().student}`)} ${tid('companion-check-value')}`,
    )) === 'No screens',
  )
  check('tree drops Student', !(await treeNames(page)).includes('Student'))
  await page.click(
    `${tid(`companion-check-${state().student}`)} ${tid('companion-check-toggle')}`,
    {
      settle: 0,
    },
  )
  await holds(page, () =>
    [...document.querySelectorAll('[data-test-id="companion-page-tree-name"]')].some(
      e => e.textContent.trim() === 'Student Details',
    ),
  )
  check('Student back', (await treeNames(page)).includes('Student Details'))
  await shot(page, '12-step3')
  await next(page)

  check('step 4 title', (await title(page)) === 'The first thing they see')
  check(
    'dashboard by default',
    (await text(page, `${field('landing')} .p-select-label`)) === 'A dashboard page',
  )
  check('no How they move around', (await page.raw.getByText(/move around/i).count()) === 0)
  await page.click(`${field('landing')} ${tid('companion-field-select')}`, {
    until: '.p-select-option',
  })
  const options = await page.raw.locator('.p-select-option').allTextContents()
  check(
    'three landings',
    JSON.stringify(options.map(o => o.trim())) ===
      JSON.stringify(['A dashboard page', 'The busiest list page', 'A content page']),
    JSON.stringify(options),
  )
  await page.raw.keyboard.press('Escape')
  await gone(page, '.p-select-overlay')
  await shot(page, '13-step4')
  await next(page)

  check('step 5 title', (await title(page)) === 'Ready to draw the map')
  check('review: application', (await reviewValue(page, 'name')) === 'School')
  check('review: subjects', (await reviewValue(page, 'subjects')) === 'Assessment · Student')
  check(
    'review: screens',
    (await reviewValue(page, 'screens')) ===
      '5 new: 2 lists, 2 single-item screens, the landing page',
    await reviewValue(page, 'screens'),
  )
  check('review: landing', (await reviewValue(page, 'landing')) === 'A dashboard page')
  check('no Moving around row', (await page.raw.getByText('Moving around').count()) === 0)
  check('apply label', (await text(page, tid('companion-apply'))) === 'Draw the map')
  await shot(page, '14-review')
  await apply(page)
  check(
    'banner',
    (await text(page, tid('companion-banner-text'))) ===
      'Your map is drawn. Next: pick a screen and decide what people see on it.',
    await text(page, tid('companion-banner-text')),
  )
  check('the tree reloads', (await rowByName(page, 'School Dashboard').count()) === 1)
  await shot(page, '15-applied-tree')
})

drive('what the dashboard run stored', async () => {
  const { assessment, student } = state()
  const pages = pagesNow()
  const layouts = layoutsNow()
  const by = t => pages.filter(p => p.title === t)
  check(
    'one page per title',
    ['School Dashboard', 'Assessment', 'Assessment Details', 'Student', 'Student Details'].every(
      t => by(t).length === 1,
    ),
    JSON.stringify(pages.map(p => p.title)),
  )
  const list = by('Assessment')[0]
  const detail = by('Assessment Details')[0]
  const dash = by('School Dashboard')[0]
  check(
    'list: visible, top level, a RecordList of the module',
    list.visible &&
      String(list.selfID) === '0' &&
      list.blocks[0].kind === 'RecordList' &&
      String(list.blocks[0].options.moduleID) === assessment,
    JSON.stringify(list.blocks),
  )
  check(
    'detail: hidden, under its list, module on the page',
    !detail.visible &&
      String(detail.selfID) === list.pageID &&
      String(detail.moduleID) === assessment &&
      detail.blocks[0].kind === 'Record',
  )
  check(
    'Student detail under Student list',
    String(by('Student Details')[0].selfID) === by('Student')[0].pageID &&
      String(by('Student Details')[0].moduleID) === student,
  )
  check(
    'dashboard blocks',
    JSON.stringify(dash.blocks.map(b => b.kind)) ===
      JSON.stringify(['Metric', 'Chart', 'RecordList']),
    JSON.stringify(dash.blocks.map(b => b.kind)),
  )
  const metrics = dash.blocks[0].options.metrics
  check(
    'a count tile per subject, numeric module IDs',
    metrics.length === 2 &&
      metrics.every(m => numeric(m.moduleID) && m.metricField === 'count') &&
      metrics.map(m => m.label).join() === 'Total: Assessment,Total: Student',
    JSON.stringify(metrics),
  )
  const chartID = String(dash.blocks[1].options.chartID)
  const chart = chartsNow().find(c => c.chartID === chartID)
  check('the chart exists, numeric ID', numeric(chartID) && !!chart, chartID)
  check(
    'chart: Assessment by Status, doughnut of count',
    chart?.name === 'Assessment by Status' &&
      String(chart.config.reports[0].moduleID) === assessment &&
      chart.config.reports[0].dimensions[0].field === 'Status' &&
      chart.config.reports[0].metrics[0].type === 'doughnut',
    JSON.stringify(chart?.config),
  )
  check(
    'dashboard list of the first subject',
    String(dash.blocks[2].options.moduleID) === assessment,
  )
  for (const p of [list, detail, dash, by('Student')[0], by('Student Details')[0]])
    checkPlaced(p.title, p, layouts)
  check(
    'xywh as planned',
    JSON.stringify(dash.blocks.map(b => b.xywh)) ===
      JSON.stringify([
        [0, 0, 48, 20],
        [0, 20, 24, 30],
        [24, 20, 24, 30],
      ]),
  )
  check(
    'the dashboard is where people land',
    landingOf(pages)?.pageID === dash.pageID,
    JSON.stringify(top(pages).map(p => [p.title, p.weight])),
  )
  check(
    'Page 1 kept its place after the landing',
    top(pages)[1]?.title === 'Page 1',
    JSON.stringify(top(pages).map(p => p.title)),
  )
  save({
    dashboard: dash.pageID,
    list: list.pageID,
    detail: detail.pageID,
    chart: chartID,
    count: pages.length,
  })
})

drive(
  'the runtime draws the dashboard and a list page with data',
  async page => {
    await page.raw.setViewportSize({ width: 1440, height: 900 })
    await page.open(`/compose/namespace/${ns()}/pages/${state().dashboard}`, { settle: 0 })
    await bodyHas(page, /Total: Assessment\s*3/, /Total: Student\s*2/, /Essay/, /Quiz/)
    await page.raw
      .locator('canvas')
      .first()
      .waitFor({ timeout: 10000 })
      .catch(() => {})
    const body = await page.raw.locator('body').innerText()
    check('no "No module selected"', !/No module selected/i.test(body))
    check(
      'Summary metric tiles with counts',
      body.includes('Total: Assessment') && body.includes('Total: Student'),
      body.slice(0, 400),
    )
    check(
      'metric values 3 and 2',
      /Total: Assessment\s*3/.test(body) && /Total: Student\s*2/.test(body),
      body.slice(0, 600),
    )
    check('the chart draws', (await page.raw.locator('canvas').count()) > 0)
    check('the list shows records', body.includes('Essay') && body.includes('Quiz'))
    await shot(page, '20-runtime-dashboard')
    await page.open(`/compose/namespace/${ns()}/pages/${state().list}`, { settle: 0 })
    await bodyHas(page, /Essay/, /Exam/)
    const listBody = await page.raw.locator('body').innerText()
    check(
      'list page: records listed',
      listBody.includes('Essay') &&
        listBody.includes('Exam') &&
        !/No module selected/i.test(listBody),
    )
    await shot(page, '21-runtime-list')
  },
  { allowProblems: true },
)

drive('a tree row opens that page in the builder; back and forward follow', async page => {
  await page.raw.setViewportSize({ width: 1440, height: 900 })
  const { dashboard, list, detail, page1 } = state()
  await page.open(url(), { until: tid('pg-rows') })
  await page.click(`${rowOf(dashboard)} ${tid('page-tree-title')}`, { until: tid('record-title') })
  check('the row click puts the page in the URL', queryPage(page) === dashboard, page.raw.url())
  check('no page list beside the builder', (await count(page, tid('pgb-pages'))) === 0)
  check('dashboard title', (await text(page, tid('record-title'))) === 'School Dashboard')
  check(
    'dashboard note',
    (await text(page, tid('pgb-note'))) === 'A screen of its own · 3 parts on it',
    await text(page, tid('pgb-note')),
  )
  check('50 rows deep', (await text(page, tid('pgb-rows'))) === '50 rows deep')
  const cells = await page.raw.evaluate(() =>
    [...document.querySelectorAll('[data-test-id^="pgb-cell-"][data-kind]')].map(e => [
      e.dataset.kind,
      e.dataset.xywh,
    ]),
  )
  check(
    'tiles as placed',
    JSON.stringify(cells) ===
      JSON.stringify([
        ['Metric', '0,0,48,20'],
        ['Chart', '0,20,24,30'],
        ['RecordList', '24,20,24,30'],
      ]),
    JSON.stringify(cells),
  )
  check('axis', (await text(page, tid('pgb-axis'))) === 'col 1 12 24 36 48')
  check(
    'palette of 18, no SocialFeed',
    (await count(page, '[data-test-id^="pgb-block-"]')) === 18 &&
      (await count(page, tid('pgb-block-SocialFeed'))) === 0,
  )
  check(
    'on a draft, every one of the 18 kinds has a Companion and is a button',
    JSON.stringify(
      await page.raw.evaluate(() =>
        [...document.querySelectorAll('[data-test-id="pgb-palette"] button')].map(b =>
          b.getAttribute('data-test-id'),
        ),
      ),
    ) ===
      JSON.stringify(
        [
          'AgentChat',
          'Automation',
          'Calendar',
          'Chart',
          'ChatbotInbox',
          'Comment',
          'Content',
          'File',
          'Geometry',
          'IFrame',
          'Metric',
          'Navigation',
          'Progress',
          'Record',
          'RecordList',
          'RecordOrganizer',
          'RecordRevisions',
          'Tabs',
        ].map(k => `pgb-block-${k}`),
      ),
  )
  const link = async id => [
    await page.raw.locator(tid(id)).getAttribute('href'),
    await page.raw.locator(tid(id)).getAttribute('target'),
  ]
  const [viewHref, viewTarget] = await link('pgb-view')
  check(
    'View page opens the dashboard in the namespace, in a new tab',
    viewHref?.endsWith(`/compose/namespace/${ns()}/pages/${dashboard}`) && viewTarget === '_blank',
    `${viewHref} ${viewTarget}`,
  )
  const [openHref, openTarget] = await link('pgb-open')
  check(
    'Open in the Compose page builder, in a new tab',
    openHref?.endsWith(`/compose/namespace/${ns()}/admin/pages/${dashboard}/builder`) &&
      openTarget === '_blank',
    `${openHref} ${openTarget}`,
  )
  await shot(page, '30-builder-dashboard')

  await page.click(tid('pgb-back'), { until: tid('pg-rows') })
  check('All pages: back on the tree, no page in the URL', queryPage(page) === '')
  await page.click(`${rowOf(list)} ${tid('page-tree-title')}`, { settle: 0 })
  await textIs(page, tid('record-title'), 'Assessment')
  check('list title', (await text(page, tid('record-title'))) === 'Assessment')
  check('the list in the URL', queryPage(page) === list)
  check(
    'list note',
    (await text(page, tid('pgb-note'))) ===
      'Where people find things · about Assessment · 1 part on it',
    await text(page, tid('pgb-note')),
  )
  check('30 rows deep', (await text(page, tid('pgb-rows'))) === '30 rows deep')
  const [listView] = await link('pgb-view')
  check(
    'View page on a list page',
    listView?.endsWith(`/compose/namespace/${ns()}/pages/${list}`),
    listView,
  )
  await shot(page, '31-builder-list')

  // Back and forward walk the tree and the page shown.
  await page.raw.goBack()
  await page.raw.locator(tid('pg-rows')).waitFor({ timeout: 10000 })
  check('Back: the tree', queryPage(page) === '' && (await count(page, tid('pgb'))) === 0)
  await page.raw.goBack()
  await textIs(page, tid('record-title'), 'School Dashboard')
  check('Back again: the dashboard', queryPage(page) === dashboard)
  await page.raw.goForward()
  await page.raw.locator(tid('pg-rows')).waitFor({ timeout: 10000 })
  check('Forward: the tree', queryPage(page) === '')
  await page.raw.goForward()
  await textIs(page, tid('record-title'), 'Assessment')
  check('Forward again: the list', queryPage(page) === list)

  await page.open(url(detail), { until: tid('record-title') })
  check(
    'a link to a page opens it',
    (await text(page, tid('record-title'))) === 'Assessment Details',
  )
  check(
    'record page note',
    (await text(page, tid('pgb-note'))) ===
      'Opens from Assessment · about Assessment · 1 part on it',
    await text(page, tid('pgb-note')),
  )
  check('no View page on a record page', (await count(page, tid('pgb-view'))) === 0)
  check(
    'a note says why',
    (await text(page, tid('pgb-view-note'))).startsWith('A record page shows one record'),
  )
  check('Open in the Compose page builder still there', (await count(page, tid('pgb-open'))) === 1)
  await shot(page, '32-builder-detail')

  await page.open(url(page1), { until: tid('pgb-empty') })
  check(
    'empty page copy',
    (await count(page, tid('pgb-empty'))) === 1 &&
      (await text(page, tid('pgb-rows'))) === '0 rows deep',
  )
  check('View page on a hidden page too', (await count(page, tid('pgb-view'))) === 1)
  await shot(page, '33-builder-empty-page')
})

drive(
  'the tree nests record pages, names their module and opens Compose’s page builder',
  async page => {
    await page.raw.setViewportSize({ width: 1440, height: 900 })
    await page.open(url(), { until: tid('pg-rows') })
    const { list, detail } = state()
    const rows = await treeRows(page)
    check(
      'pages depth first, record pages one level down',
      JSON.stringify(rows) ===
        JSON.stringify([
          ['School Dashboard', 0],
          ['Page 1', 0],
          ['Assessment', 0],
          ['Assessment Details', 1],
          ['Student', 0],
          ['Student Details', 1],
        ]),
      JSON.stringify(rows),
    )
    check(
      'Assessment Details hangs under Assessment',
      (await page.raw.locator(rowOf(detail)).getAttribute('data-parent')) === list,
    )
    const detailRow = page.raw.locator(rowOf(detail))
    const chip = (await detailRow.locator(tid('page-tree-record-chip')).allTextContents())
      .join(' ')
      .trim()
    check('module type chip, worded as Compose words it', chip === 'Assessment · Record page', chip)
    check(
      'and a Hidden status tag',
      (await rowTag(detailRow)) === 'Hidden',
      await rowTag(detailRow),
    )
    check(
      'every page has a grip on the draft',
      (await count(page, '.page-grip')) === rows.length,
      `${await count(page, '.page-grip')} grips, ${rows.length} rows`,
    )
    check(
      'the hint says pages are dragged',
      (await text(page, tid('pg-tree-hint'))).includes('Drag a page by its grip'),
    )
    const ids = await page.raw.evaluate(() =>
      [...document.querySelectorAll('[data-test-id="page-tree-node"]')].map(e => e.dataset.key),
    )
    for (const id of ids) {
      const actions = await rowActions(page, id)
      const compose = actions.find(a => a[0] === 'pg-action-compose')
      check(
        `row ${id}: Open in the Compose page builder, new tab`,
        compose?.[1].endsWith(`/compose/namespace/${ns()}/admin/pages/${id}/builder`) &&
          compose?.[2] === '_blank',
        JSON.stringify(actions),
      )
      await closeMenu(page)
    }
    await rowActions(page, list)
    const seen = []
    const popup = page.raw.context().waitForEvent('page', { timeout: 8000 })
    await page.raw.locator(`.p-menu-overlay ${tid('pg-action-compose')}`).click()
    const tab = await popup
    seen.push(tab.url())
    tab.on('framenavigated', f => seen.push(f.url()))
    await tab.waitForURL(/\/admin\/pages\/\d+\/builder/, { timeout: 20000 }).catch(() => {})
    seen.push(tab.url())
    check(
      'opens the page builder in a new tab',
      seen.some(u => u.includes(`/compose/namespace/${ns()}/admin/pages/${list}/builder`)),
      seen.join(' '),
    )
    await tab.close()
    check('and leaves the tree where it was', queryPage(page) === '')
    await shot(page, '16-tree')
  },
  { allowProblems: true },
)

drive('rerunning with the busiest list makes no page and lands on the first list', async page => {
  await page.raw.setViewportSize({ width: 1440, height: 900 })
  await page.open(url(), { until: tid('pg-rows') })
  await openCompanion(page)
  check(
    'after a reload the name follows the project again',
    (await page.raw.locator(`${field('name')} input`).inputValue()) === NAME,
  )
  await page.raw.locator(`${field('name')} input`).fill('School')
  await step(page, 3)
  const tag = await text(
    page,
    `${tid(`companion-check-${state().assessment}`)} ${tid('companion-check-tag')}`,
  )
  check('existing screens marked Exists', tag === 'Exists', tag)
  check(
    'no toggle when both exist',
    (await count(
      page,
      `${tid(`companion-check-${state().assessment}`)} ${tid('companion-check-toggle')}`,
    )) === 0,
  )
  await shot(page, '17-rerun-step3')
  await step(page, 4)
  await pickLanding(page, 'The busiest list page')
  await step(page, 5)
  check(
    'nothing new to create',
    (await reviewValue(page, 'screens')) === 'Nothing new — every screen is already there',
    await reviewValue(page, 'screens'),
  )
  await apply(page)
  const pages = pagesNow()
  check('no new page', pages.length === state().count, `${pages.length} vs ${state().count}`)
  check(
    'the Assessment list is where people land',
    landingOf(pages)?.pageID === state().list,
    JSON.stringify(top(pages).map(p => [p.title, p.weight])),
  )
})

drive(
  'rerunning with a content page adds a Welcome that lands first',
  async page => {
    await page.raw.setViewportSize({ width: 1440, height: 900 })
    await page.open(url(), { until: tid('pg-rows') })
    await openCompanion(page)
    await page.raw.locator(`${field('name')} input`).fill('School')
    await step(page, 4)
    await pickLanding(page, 'A content page')
    check('the tree shows Welcome', (await treeNames(page))[0] === 'Welcome')
    await step(page, 5)
    check(
      'one new screen',
      (await reviewValue(page, 'screens')) === '1 new: the landing page',
      await reviewValue(page, 'screens'),
    )
    await apply(page)
    const pages = pagesNow()
    const welcome = pages.filter(p => p.title === 'Welcome')
    check('exactly one Welcome', welcome.length === 1)
    check('no other new page', pages.length === state().count + 1)
    check(
      'Welcome lands first',
      landingOf(pages)?.pageID === welcome[0]?.pageID,
      JSON.stringify(top(pages).map(p => [p.title, p.weight])),
    )
    const body = welcome[0]?.blocks[0]?.options?.body || ''
    check(
      'Welcome says what it is for and names the lists',
      body.includes('Track how students do in their assessments') &&
        body.includes('<li>Assessment</li>') &&
        body.includes('<li>Student</li>'),
      body,
    )
    checkPlaced('Welcome', welcome[0], layoutsNow())
    await page.open(`/compose/namespace/${ns()}/pages/${welcome[0].pageID}`, { settle: 0 })
    await bodyHas(page, /Track how students do in their assessments/)
    const text2 = await page.raw.locator('body').innerText()
    check(
      'runtime shows the welcome text',
      text2.includes('Track how students do in their assessments'),
    )
    await shot(page, '22-runtime-welcome')
    // A dashboard rerun finds the dashboard and the chart already there.
    await page.open(url(), { until: tid('pg-rows') })
    await openCompanion(page)
    await page.raw.locator(`${field('name')} input`).fill('School')
    await step(page, 4)
    await pickLanding(page, 'A dashboard page')
    await step(page, 5)
    await apply(page)
    const after = pagesNow()
    check('dashboard rerun: no new page', after.length === state().count + 1, `${after.length}`)
    check('dashboard rerun: no second chart', chartsNow().length === 1)
    check('dashboard lands first again', landingOf(after)?.pageID === state().dashboard)
  },
  { allowProblems: true },
)

drive('dragging a page above the first one moves it there and changes the landing', async page => {
  await page.raw.setViewportSize({ width: 1440, height: 900 })
  await page.open(url(), { until: tid('pg-rows') })
  const before = pagesNow()
  const { list } = state()
  const firstKey = (await treeKeys(page))[0][0]
  check(
    'the Assessment list is not first, nor where people land',
    firstKey !== list && landingOf(before)?.pageID !== list,
    JSON.stringify(top(before).map(p => [p.title, p.weight])),
  )
  const moved = await dragRow(page, list, (boxes, start) => [start.x, boxes[firstKey].y + 3])
  check('the drop line showed while carrying', moved.line)
  check('the carried card followed the pointer', moved.card)
  check('the reorder was saved', moved.saved)
  await holds(
    page,
    k => document.querySelector('[data-test-id="page-tree-node"]')?.dataset.key === k,
    list,
  )
  check('the tree shows it first', (await treeKeys(page))[0][0] === list)
  const after = pagesNow()
  check(
    'stored first among the top-level pages',
    top(after)[0]?.pageID === list,
    JSON.stringify(top(after).map(p => [p.title, p.weight])),
  )
  check('and it is now where people land', landingOf(after)?.pageID === list)
  check(
    'the others kept their order',
    JSON.stringify(
      top(after)
        .slice(1)
        .map(p => p.pageID),
    ) ===
      JSON.stringify(
        top(before)
          .filter(p => p.pageID !== list)
          .map(p => p.pageID),
      ),
  )
  check(
    'record pages stayed under their lists',
    JSON.stringify(
      after
        .filter(p => String(p.selfID) !== '0')
        .map(p => [p.pageID, p.selfID])
        .sort(),
    ) ===
      JSON.stringify(
        before
          .filter(p => String(p.selfID) !== '0')
          .map(p => [p.pageID, p.selfID])
          .sort(),
      ),
  )
  await page.raw.reload()
  await page.raw.locator(tid('pg-rows')).waitFor()
  check('first after a reload', (await treeKeys(page))[0][0] === list)
  await page.open(`/compose/namespace/${ns()}`, { settle: 0 })
  await page.raw.waitForURL(/\/pages\/\d+/, { timeout: 20000 }).catch(() => {})
  check(
    'the namespace opens on it',
    page.raw.url().endsWith(`/compose/namespace/${ns()}/pages/${list}`),
    page.raw.url(),
  )
})

drive('dragging a record page onto another page puts it under that page', async page => {
  await page.raw.setViewportSize({ width: 1440, height: 900 })
  await page.open(url(), { until: tid('pg-rows') })
  const before = pagesNow()
  const details = before.find(p => p.title === 'Student Details')
  const { dashboard } = state()
  check(
    'Student Details sits under Student',
    before.find(p => p.pageID === details?.selfID)?.title === 'Student',
  )
  const moved = await dragRow(page, details.pageID, boxes => [
    boxes[dashboard].x + 40,
    boxes[dashboard].y + boxes[dashboard].h / 2,
  ])
  check('the drop line showed while carrying', moved.line)
  check('the save went through', moved.saved)
  await holds(
    page,
    ([k, p]) =>
      document.querySelector(`[data-test-id="page-tree-node"][data-key="${k}"]`)?.dataset.parent ===
      p,
    [details.pageID, dashboard],
  )
  const keys = await treeKeys(page)
  const at = keys.findIndex(([k]) => k === details.pageID)
  check(
    'the tree shows it first under the dashboard',
    keys[at]?.[1] === dashboard && keys[at - 1]?.[0] === dashboard,
    JSON.stringify(keys),
  )
  const stored = pagesNow().find(p => p.pageID === details.pageID)
  check('stored under the dashboard', stored.selfID === dashboard, stored.selfID)
  check(
    'everything else about the page kept',
    stored.title === details.title &&
      stored.handle === details.handle &&
      stored.visible === details.visible &&
      stored.moduleID === details.moduleID &&
      JSON.stringify(stored.blocks) === JSON.stringify(details.blocks) &&
      JSON.stringify(stored.config) === JSON.stringify(details.config),
    JSON.stringify({ before: details, after: stored }),
  )
  check(
    'its layout still places its blocks',
    layoutsNow().some(
      l => l.pageID === details.pageID && (l.blocks || []).length === details.blocks.length,
    ),
  )
  await page.raw.reload()
  await page.raw.locator(tid('pg-rows')).waitFor()
  check(
    'under the dashboard after a reload',
    (await page.raw.locator(rowOf(details.pageID)).getAttribute('data-parent')) === dashboard,
  )
  await page.click(`${rowOf(details.pageID)} ${tid('page-tree-title')}`, { until: tid('pgb-note') })
  check(
    'the builder says it opens from the dashboard',
    (await text(page, tid('pgb-note'))).startsWith('Opens from School Dashboard · about Student'),
    await text(page, tid('pgb-note')),
  )
  save({ studentDetails: details.pageID })
})

drive('Compose’s own page tree drags the same way', async page => {
  await page.raw.setViewportSize({ width: 1440, height: 900 })
  await page.open(`/compose/namespace/${ns()}/admin/pages`, { until: ROW })
  const { dashboard, list } = state()
  const firstKey = (await treeKeys(page))[0][0]
  check('the Assessment list is first', firstKey === list, firstKey)
  check('every page has a grip', (await count(page, '.page-grip')) === (await count(page, ROW)))
  const moved = await dragRow(page, dashboard, (boxes, start) => [start.x, boxes[firstKey].y + 3])
  check('the drop line showed while carrying', moved.line)
  check('the carried card followed the pointer', moved.card)
  check('the reorder was saved', moved.saved)
  await holds(
    page,
    k => document.querySelector('[data-test-id="page-tree-node"]')?.dataset.key === k,
    dashboard,
  )
  check('the dashboard is first again', (await treeKeys(page))[0][0] === dashboard)
  const after = pagesNow()
  check(
    'stored first, where people land',
    top(after)[0]?.pageID === dashboard && landingOf(after)?.pageID === dashboard,
    JSON.stringify(top(after).map(p => [p.title, p.weight])),
  )
  await page.open(url(), { until: tid('pg-rows') })
  check('the console tree follows', (await treeKeys(page))[0][0] === dashboard)
})

// Marks every copy of `projectID` in a JSON body as published.
const publish = (node, projectID) => {
  if (Array.isArray(node)) return node.forEach(n => publish(n, projectID))
  if (!node || typeof node !== 'object') return
  if (String(node.projectID) === projectID && 'status' in node) node.status = 'published'
  Object.values(node).forEach(v => publish(v, projectID))
}

drive('a published version shows the tree and the builder with no write controls', async page => {
  const { projectID } = state()
  await page.raw.setViewportSize({ width: 1440, height: 900 })
  await page.raw.route(/\/system\/projects/, async route => {
    if (route.request().method() !== 'GET') return route.continue()
    const resp = await route.fetch()
    const body = await resp.json()
    publish(body, projectID)
    await route.fulfill({ response: resp, json: body })
  })
  await page.open(url(), { until: tid('pg-rows') })
  check('read-only note', (await count(page, tid('read-only-note'))) === 1)
  check('no toolbar', (await count(page, tid('pg-toolbar'))) === 0)
  check('no New page', (await count(page, tid('pg-new'))) === 0)
  check('no Companion', (await count(page, tid('companion-open'))) === 0)
  check(
    'no grips: pages are not dragged on a published version',
    (await count(page, '.page-grip')) === 0,
  )
  check(
    'the hint says nothing of dragging',
    !(await text(page, tid('pg-tree-hint'))).includes('Drag'),
  )
  const actions = await rowActions(page, state().page1)
  check(
    'a row offers only Open in the Compose page builder',
    JSON.stringify(actions.map(a => a[0])) === JSON.stringify(['pg-action-compose']),
    JSON.stringify(actions),
  )
  await closeMenu(page)
  check('Hidden still shown', (await rowTag(rowByName(page, 'Page 1'))) === 'Hidden')
  await shot(page, '40-readonly-tree')
  await page.click(`${rowOf(state().dashboard)} ${tid('page-tree-title')}`, {
    until: tid('record-title'),
  })
  check('builder still previews', (await count(page, '[data-test-id^="pgb-cell-"][data-kind]')) > 0)
  check(
    'the palette opens no Companion',
    (await count(page, `${tid('pgb-palette')} button`)) === 0 &&
      (await count(page, `${tid('pgb-palette')} [data-test-id^="pgb-block-"]`)) === 18,
  )
  check('View page still offered', (await count(page, tid('pgb-view'))) === 1)
})
