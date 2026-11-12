// Search and paging past the first page: MCP History counts every session and
// its search finds one that sits on page 2, the Event log's search finds an
// event older than its first 50, and a Service Desk list longer than a page
// shows the register pager.
//
// Run: node dev/agent/drive.mjs dev/agent/checks/console/search-paging.mjs
//
// One throwaway draft project made through the API, with 21 MCP sessions, a
// policy and then 55 incidents, deleted after the run.
import { check, drive } from '../../drive.mjs'
import { api, mcp, throwawayProject, tid } from './_shared.mjs'

const STAMP = Date.now().toString(36)
let project = null
const projectID = () => (project ||= throwawayProject(`Search paging ${STAMP}`)).projectID

// How many elements carry a test id `pattern` matches in full.
const countOf = (page, pattern) =>
  page.raw.$$eval(
    '[data-test-id]',
    (els, source) => els.filter(e => new RegExp(source).test(e.dataset.testId)).length,
    pattern,
  )

// Until exactly `n` elements match `pattern`, or 10 seconds; the count then.
const settlesAt = async (page, pattern, n) => {
  await page.raw
    .waitForFunction(
      ([source, want]) =>
        [...document.querySelectorAll('[data-test-id]')].filter(e =>
          new RegExp(source).test(e.dataset.testId),
        ).length === want,
      [pattern, n],
      { timeout: 10000 },
    )
    .catch(() => {})
  return countOf(page, pattern)
}

const search = async (page, testId, text) => {
  const box = page.raw.locator(`input${tid(`${testId}-search`)}, ${tid(`${testId}-search`)} input`)
  await box.first().fill(text)
}

drive('MCP History: the count is every session, and search finds one on page 2', async page => {
  mcp('system_project_policy_lookup', { projectID: projectID() })
  for (let i = 0; i < 20; i++) mcp('system_project_lookup', { projectID: projectID() })

  await page.open(`/projects/${projectID()}/setup/history`, { until: tid('mcp-history-grid') })
  const count = (await page.text(tid('mcp-history-count'))).replace(/\s+/g, ' ').trim()
  check('the header counts all 21 sessions', count === '21 sessions', count)

  await search(page, 'mcp-history', 'policy')
  const cards = await settlesAt(page, '^mcp-session-\\d+$', 1)
  check('searching "policy" finds the oldest session', cards === 1, `${cards} cards`)
  const after = (await page.text(tid('mcp-history-count'))).replace(/\s+/g, ' ').trim()
  check('and the count follows the search', after === '1 session', after)
})

drive('Event log: search finds an event older than the first page', async page => {
  api('POST', `/system/projects/${projectID()}/policies/`, { title: `Retention ${STAMP}` })
  for (let i = 0; i < 55; i++)
    api('POST', `/system/projects/${projectID()}/requests/`, {
      type: 'incident',
      title: `Outage ${i} ${STAMP}`,
      priority: 'low',
    })

  await page.open(`/projects/${projectID()}/manage/eventLog`, { until: tid('event-log-panel') })
  await search(page, 'event-log', 'policy')
  const entries = await settlesAt(page, '^event-log-entry-\\d+$', 1)
  check(
    'the policy created before 55 incidents is found, and only it',
    entries === 1,
    `${entries} entries`,
  )
})

drive('Service Desk: more requests than a page show the register pager', async page => {
  await page.open(`/projects/${projectID()}/manage/incidents`, { until: tid('requests-grid') })
  const cards = await countOf(page, '^requests-card-\\d+$')
  check('the pager shows', (await page.raw.locator(tid('requests-pager')).count()) === 1)
  check('one page of 20 cards', cards === 20, `${cards} cards`)
})
