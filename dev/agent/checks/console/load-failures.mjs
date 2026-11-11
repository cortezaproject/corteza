// A register whose list fails to load says so, rather than that it holds
// nothing yet: the nine registers of Context, Govern and Manage, each opened
// with its list request answered 500, show "<prefix>-failed" and not
// "<prefix>-empty".
//
// Run: node dev/agent/drive.mjs dev/agent/checks/console/load-failures.mjs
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
  ['manage/incidents', /\/project-requests\/(\?|$)/, 'requests'],
]

let project = null
const projectID = () =>
  (project ||= throwawayProject(`Load failures ${Date.now().toString(36)}`)).projectID

for (const [section, list, prefix] of REGISTERS) {
  drive(
    `${section}: a failed load says so, not that it is empty`,
    async page => {
      await page.raw.route(list, route =>
        route.request().method() === 'GET'
          ? route.fulfill({
              status: 500,
              contentType: 'application/json',
              body: JSON.stringify({ error: { message: 'refused by the drive suite' } }),
            })
          : route.continue(),
      )
      await page.open(`/projects/${projectID()}/${section}`, {
        until: `${tid(`${prefix}-failed`)}, ${tid(`${prefix}-empty`)}`,
      })
      check('the failure shows', (await page.raw.locator(tid(`${prefix}-failed`)).count()) > 0)
      check(
        'the empty message does not',
        (await page.raw.locator(tid(`${prefix}-empty`)).count()) === 0,
      )
      await page.raw.unroute(list)
      // The refused list is the point: its 500 and the toast's console error
      // are expected.
    },
    { allowProblems: true },
  )
}
