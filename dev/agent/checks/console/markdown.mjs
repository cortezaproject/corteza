// Long texts written in Markdown show formatted, on a throwaway draft project
// filled through the project tools: a policy's body in its editor, written
// formatted and kept as Markdown,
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

drive('a policy body is edited formatted and kept as Markdown', async page => {
  await page.open(`/projects/${S.projectID}/context/policies?panel=${S.policyID}`, {
    until: tid('policy-body'),
  })
  const body = page.raw.locator(tid('policy-body'))
  const got = await rendered(page, tid('policy-body'), ['h2', 'strong', 'li'])
  check(
    'the editor shows the heading, bold and list, not their Markdown',
    got.h2 === 1 &&
      got.strong === 1 &&
      got.li === 2 &&
      !got.onerror &&
      !got.ran &&
      !(await body.innerText()).includes('**'),
    JSON.stringify(got),
  )

  // Bold with nothing selected turns bold on for what is typed next. The
  // editor takes a click's caret a moment after the click, so the caret is
  // waited for at the end before typing.
  await body.click()
  await page.raw.keyboard.press('Control+End')
  await page.raw.waitForFunction(sel => {
    const { state } = document.querySelector(sel).editor
    return state.selection.from === state.doc.content.size - 1
  }, tid('policy-body'))
  await page.raw.keyboard.press('Enter')
  await page.raw.locator(tid('markdown-toolbar-bold')).click()
  await page.raw.keyboard.type('typed bold')
  check(
    'the bold button shows bold is on',
    (await page.raw.locator(tid('markdown-toolbar-bold')).getAttribute('aria-pressed')) === 'true',
  )
  await page.raw.locator(tid('panel-save')).click()
  let stored = ''
  for (let i = 0; i < 20 && !stored.includes('**typed bold**'); i++) {
    await page.raw.waitForTimeout(500)
    stored =
      mcp('system_project_policy_lookup', { projectID: S.projectID, policyID: S.policyID }).body ||
      ''
  }
  check(
    'it is stored as Markdown',
    stored.includes('**typed bold**') &&
      stored.includes('## Scope') &&
      stored.includes('- Log every export'),
    stored.slice(0, 160),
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
