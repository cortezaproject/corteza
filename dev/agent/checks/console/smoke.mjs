// Console smoke: every built section of a fresh draft project renders its
// body. The quick pass to run while iterating; the full suites in this folder
// are the pass before a commit (run.mjs runs them in parallel).
//
// Run: node dev/agent/drive.mjs dev/agent/checks/console/smoke.mjs
import { check, drive } from '../../drive.mjs'
import { execFileSync } from 'node:child_process'
import { fileURLToPath } from 'node:url'

const API = fileURLToPath(new URL('../../api.sh', import.meta.url))
const tid = id => `[data-test-id="${id}"]`

const api = (method, path, body) => {
  const args = ['--json', method, path]
  if (body) args.push('-H', 'Content-Type: application/json', '-d', JSON.stringify(body))
  const out = JSON.parse(execFileSync(API, args, { encoding: 'utf8' }))
  if (out.error) throw new Error(`${method} ${path}: ${JSON.stringify(out.error)}`)
  return out.response
}

// Section path → the element its body renders once loaded.
const SECTIONS = [
  ['setup/members', 'roles-card'],
  ['context/policies', 'policy-register'],
  ['context/sensitiveData', 'sdr-register'],
  ['context/riskScenarios', 'risk-register'],
  ['build/dataLayer', 'dl-register'],
  ['build/agents', 'ag-register'],
  ['build/chatbots', 'cb-register'],
  ['build/pages', 'pg-empty'],
]

let projectID

drive('the landing lists projects', async page => {
  await page.open('/projects', { until: tid('project-grid') })
  check('project grid', await page.raw.locator(tid('project-grid')).isVisible())
  projectID = api('POST', '/system/projects', {
    meta: { short: `Smoke ${Date.now().toString(36)}` },
  }).projectID
  check('a draft project to visit', !!projectID)
})

for (const [path, body] of SECTIONS) {
  drive(`${path} renders its body`, async page => {
    await page.open(`/projects/${projectID}/${path}`, { until: tid(body) })
    check(`${body} visible`, await page.raw.locator(tid(body)).first().isVisible())
  })
}
