// Console smoke: every built section of a fresh draft project renders its
// body. The quick pass to run while iterating; the full suites in this folder
// are the pass before a commit (run.mjs runs them one after another).
//
// Run: node dev/agent/drive.mjs dev/agent/checks/console/smoke.mjs
import { check, drive } from '../../drive.mjs'
import { throwawayProject, tid } from './_shared.mjs'

// Section path → the element its body renders once loaded.
const SECTIONS = [
  ['setup/members', 'roles-card'],
  ['context/policies', 'policy-register'],
  ['context/sensitiveData', 'sdr-register'],
  ['context/riskScenarios', 'risk-register'],
  ['build/dataLayer', 'dl-register'],
  ['build/automations', 'au-register'],
  ['build/automations?sub=workflow', 'au-register'],
  ['build/agents', 'ag-register'],
  ['build/chatbots', 'cb-register'],
  ['build/pages', 'pg-empty'],
  ['build/roles', 'eur-grid'],
  ['build/permissions', 'perm-matrix'],
  ['build/users', 'eu-register'],
  ['build/customApp', 'ca-register'],
]

let projectID

drive('the landing lists projects', async page => {
  await page.open('/projects', { until: tid('project-grid') })
  check('project grid', await page.raw.locator(tid('project-grid')).isVisible())
  projectID = throwawayProject(`Smoke ${Date.now().toString(36)}`).projectID
  check('a draft project to visit', !!projectID)
})

for (const [path, body] of SECTIONS) {
  drive(`${path} renders its body`, async page => {
    await page.open(`/projects/${projectID}/${path}`, { until: tid(body) })
    check(`${body} visible`, await page.raw.locator(tid(body)).first().isVisible())
  })
}
