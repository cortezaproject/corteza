// Long texts written in Markdown show formatted, on a throwaway draft project
// filled through the project tools: a policy's body in its record (Preview),
// a sensitive data entry's and a risk scenario's description on their cards,
// and an end-user role's description on its card. HTML that would run is
// removed everywhere.
//
// Run: node dev/agent/drive.mjs dev/agent/checks/console/markdown.mjs
import { execFileSync } from 'node:child_process'
import { fileURLToPath } from 'node:url'
import { check, drive } from '../../drive.mjs'
import { api, throwawayProject, tid } from './_shared.mjs'

const AGENT = fileURLToPath(new URL('../../', import.meta.url))
const S = {}

const XSS = '<img src="x" onerror="window.__mdXss = 1">'

const mcp = (tool, args) => {
  const out = execFileSync(
    'python3',
    [`${AGENT}mcp.py`, '--group', 'project', 'call', tool, JSON.stringify(args)],
    { encoding: 'utf8', stdio: ['ignore', 'pipe', 'pipe'] },
  )
  return JSON.parse(out)
}

// The element count of each selector inside `scope`, and whether nothing ran.
const rendered = async (page, scope, selectors) => {
  const counts = {}
  for (const sel of selectors) counts[sel] = await page.raw.locator(`${scope} ${sel}`).count()
  counts.onerror = await page.raw.locator(`${scope} img[onerror]`).count()
  counts.ran = !!(await page.raw.evaluate(() => window.__mdXss))
  return counts
}

drive(
  'a draft project with a policy, a sensitive data entry, a risk scenario and a role',
  async () => {
    const p = throwawayProject(`Markdown drive ${Date.now().toString(36)}`)
    S.projectID = p.projectID
    S.policyID = String(
      mcp('system_project_policy_create', {
        projectID: S.projectID,
        title: 'Acceptable use',
        body: `## Scope\n\nApplies to **every** caseworker.\n\n- Read only what you need\n- Log every export\n\n${XSS}`,
      }).policyID || '',
    )
    S.sdrID = String(
      mcp('system_project_sensitive_data_create', {
        projectID: S.projectID,
        name: 'Medical notes',
        description: `**Health** data from:\n\n- sick notes\n- GP letters\n\n${XSS}`,
      }).sensitiveDataID || '',
    )
    S.riskID = String(
      mcp('system_project_risk_scenario_create', {
        projectID: S.projectID,
        title: 'Wrong denial',
        description: `A *wrongful* denial of:\n\n1. housing\n2. benefits\n\n${XSS}`,
      }).riskScenarioID || '',
    )
    S.roleID = String(api('GET', `/system/roles/?projectID=${S.projectID}`).set[0].roleID)
    const role = api('GET', `/system/roles/${S.roleID}`)
    api('PUT', `/system/roles/${S.roleID}`, {
      ...role,
      meta: { ...(role.meta || {}), description: `Reads **their own** tickets ${XSS}` },
    })
    check('made', Object.values(S).every(Boolean), JSON.stringify(S))
  },
)

drive('a policy body shows formatted in Preview', async page => {
  await page.open(`/projects/${S.projectID}/context/policies?record=${S.policyID}`, {
    until: tid('policy-body'),
  })
  check('Write is the starting mode', await page.raw.locator(tid('policy-body')).isVisible())
  await page.click(tid('policy-body-mode-preview'), { until: tid('policy-body-preview') })
  const got = await rendered(page, tid('policy-body-preview'), ['h2', 'strong', 'li'])
  check(
    'heading, bold and list',
    got.h2 === 1 && got.strong === 1 && got.li === 2 && !got.onerror && !got.ran,
    JSON.stringify(got),
  )
  await page.click(tid('policy-body-mode-write'), { until: tid('policy-body') })
  check(
    'back in Write the text is the Markdown as written',
    (await page.raw.locator(tid('policy-body')).inputValue()).startsWith('## Scope'),
  )

  // The toolbar writes the Markdown a person would type, around the selection.
  const box = page.raw.locator(tid('policy-body'))
  await box.evaluate(el => {
    el.focus()
    el.setSelectionRange(3, 8) // "Scope" in "## Scope"
  })
  await page.raw.locator(tid('markdown-toolbar-bold')).click()
  await page.raw.waitForTimeout(300)
  check(
    'Bold wraps the selection in **',
    (await box.inputValue()).startsWith('## **Scope**'),
    (await box.inputValue()).slice(0, 20),
  )
  await page.raw.locator(tid('markdown-toolbar-bold')).click()
  await page.raw.waitForTimeout(300)
  check('Bold again takes it off', (await box.inputValue()).startsWith('## Scope'))

  // With nothing selected, Bold turns bold on: what is typed next is bold.
  await box.evaluate(el => {
    el.focus()
    el.setSelectionRange(el.value.length, el.value.length)
  })
  await page.raw.locator(tid('markdown-toolbar-bold')).click()
  await page.raw.waitForTimeout(300)
  await box.pressSequentially('typed bold')
  check(
    'with no selection, what is typed after Bold is bold',
    (await box.inputValue()).endsWith('**typed bold**'),
    (await box.inputValue()).slice(-20),
  )
})

drive('sensitive data and risk cards show their description formatted', async page => {
  await page.open(`/projects/${S.projectID}/context/sensitiveData`, {
    until: tid(`sdr-card-${S.sdrID}`),
  })
  const sdr = await rendered(page, tid(`sdr-card-${S.sdrID}`), ['strong', 'li'])
  check(
    'sensitive data: bold and list',
    sdr.strong === 1 && sdr.li === 2 && !sdr.onerror && !sdr.ran,
    JSON.stringify(sdr),
  )

  await page.open(`/projects/${S.projectID}/context/riskScenarios`, {
    until: tid(`risk-card-${S.riskID}`),
  })
  const risk = await rendered(page, tid(`risk-card-${S.riskID}`), ['em', 'ol li'])
  check(
    'risk: emphasis and numbered list',
    risk.em === 1 && risk['ol li'] === 2 && !risk.onerror && !risk.ran,
    JSON.stringify(risk),
  )
})

drive('an end-user role card shows its description formatted', async page => {
  await page.open(`/projects/${S.projectID}/build/roles`, {
    until: tid(`eur-card-${S.roleID}`),
  })
  const role = await rendered(page, tid(`eur-card-${S.roleID}`), ['strong'])
  check('bold, nothing ran', role.strong === 1 && !role.onerror && !role.ran, JSON.stringify(role))
})
