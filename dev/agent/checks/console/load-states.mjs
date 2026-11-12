// How a register looks while its list loads and after the load fails: its
// count stays hidden both times rather than reading 0, Changelog and the
// Event log show placeholder rows rather than a spinner, and the Event log's
// empty message is the standard empty state.
//
// Run: node dev/agent/drive.mjs dev/agent/checks/console/load-states.mjs
//
// One throwaway draft project made through the API and deleted after the run.
import { check, drive } from '../../drive.mjs'
import { throwawayProject, tid } from './_shared.mjs'

const REGISTERS = [
  ['context/policies', /\/projects\/\d+\/policies\/(\?|$)/, 'policy'],
  ['govern/aiSystems', /\/projects\/\d+\/ai-systems\/(\?|$)/, 'ais'],
  ['govern/dpia', /\/projects\/\d+\/dpia\/(\?|$)/, 'dpia'],
  ['govern/knowledgeBases', /\/projects\/\d+\/knowledge-register\/(\?|$)/, 'kr'],
  ['govern/riskScenarios', /\/projects\/\d+\/fria-scenarios\/(\?|$)/, 'risk'],
  ['govern/runtimeEnforcement', /\/projects\/\d+\/runtime-enforcements\/(\?|$)/, 'rte'],
  ['govern/sensitiveData', /\/projects\/\d+\/sensitive-data\/(\?|$)/, 'sdr'],
  ['govern/monitoringRules', /\/projects\/\d+\/monitoring-rules\/(\?|$)/, 'mr'],
]

let project = null
const projectID = () =>
  (project ||= throwawayProject(`Load states ${Date.now().toString(36)}`)).projectID

// Holds every GET to `url` until `release()`, then answers it 500.
async function hold(page, url) {
  let release
  const gate = new Promise(r => (release = r))
  await page.raw.route(url, async route => {
    if (route.request().method() !== 'GET') return route.continue()
    await gate
    return route
      .fulfill({
        status: 500,
        contentType: 'application/json',
        body: JSON.stringify({ error: { message: 'refused by the drive suite' } }),
      })
      .catch(() => {})
  })
  return () => release()
}

for (const [section, list, prefix] of REGISTERS) {
  drive(
    `${section}: no count while loading or after a failed load`,
    async page => {
      const release = await hold(page, list)
      await page.open(`/projects/${projectID()}/${section}`, { until: tid(`${prefix}-register`) })
      await page.raw.waitForTimeout(500)
      const loadingCount = await page.raw.locator(tid(`${prefix}-counts`)).count()
      release()
      await page.raw
        .locator(tid(`${prefix}-failed`))
        .first()
        .waitFor({ timeout: 10000 })
      const failedCount = await page.raw.locator(tid(`${prefix}-counts`)).count()
      check('no count while the list loads', loadingCount === 0, `counts shown=${loadingCount}`)
      check('no count once the load failed', failedCount === 0, `counts shown=${failedCount}`)
      await page.raw.unroute(list)
    },
    { allowProblems: true },
  )
}

for (const [path, url, list] of [
  ['changelog', /\/system\/projects\/\d+\/changelog(\?|$)/, 'changelog'],
  ['manage/eventLog', /\/system\/projects\/\d+\/event-log(\?|$)/, 'event-log'],
]) {
  drive(
    `${path}: placeholder rows while loading, not a spinner`,
    async page => {
      const release = await hold(page, url)
      await page.open(`/projects/${projectID()}/${path}`, {
        until: '[data-table-part="skeleton"], [role="status"][aria-busy="true"]',
      })
      await page.raw.waitForTimeout(600)
      const rows = await page.raw.locator('[data-table-part="skeleton-row"]').count()
      const spinners = await page.raw.locator('[role="status"][aria-busy="true"]').count()
      release()
      check('placeholder rows show', rows > 0, `rows=${rows}`)
      check('no spinner shows', spinners === 0, `spinners=${spinners}`)
      await page.raw.unroute(url)
    },
    { allowProblems: true },
  )
}

drive(
  'manage/eventLog: a search that matches nothing shows the standard empty state',
  async page => {
    await page.open(`/projects/${projectID()}/manage/eventLog`, {
      until: tid('event-log-list') + ', ' + tid('event-log-empty'),
    })
    await page.raw
      .locator(`input${tid('event-log-search')}, ${tid('event-log-search')} input`)
      .first()
      .fill('zz-nothing-matches-this-zz')
    await page.raw.locator(tid('event-log-empty')).waitFor({ timeout: 10000 })
    const standard = await page.raw.locator(`${tid('event-log-empty')}[data-empty-size]`).count()
    check('the empty message is a CEmptyState', standard === 1, `standard=${standard}`)
  },
)
