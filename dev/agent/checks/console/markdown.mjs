// Long texts written in Markdown show formatted, on a throwaway draft project
// filled through the project tools: a policy's body in its editor, written
// formatted and kept as Markdown,
// a sensitive data entry's and a risk scenario's description on their cards,
// an end-user role's description on its card, a DPIA's and an AI system's
// purpose on their cards and in their editors, an incident's description, an
// enforcement's message and the privacy notice. Plain text written before
// opens unchanged and saves nothing. HTML that would run is removed everywhere.
//
// Run: node dev/agent/drive.mjs dev/agent/checks/console/markdown.mjs
import { execFileSync } from 'node:child_process'
import { fileURLToPath } from 'node:url'
import { check, drive } from '../../drive.mjs'
import { api, throwawayProject, tid } from './_shared.mjs'

const AGENT = fileURLToPath(new URL('../../', import.meta.url))
const S = {}

const XSS = '<img src="x" onerror="window.__mdXss = 1">'

// Text written before it was Markdown: line breaks and characters that mean
// something in HTML, and nothing formatted.
const PLAIN = 'Routes tickets by topic.\nFees < 50 & VAT > 0 stay with billing.'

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
    S.dpiaID = String(
      mcp('system_project_dpia_create', {
        projectID: S.projectID,
        name: 'Ticket triage',
        purpose: `To route **every** ticket:\n\n- by topic\n- by urgency\n\n${XSS}`,
      }).dpiaID || '',
    )
    S.aisID = String(
      mcp('system_project_ai_system_create', {
        projectID: S.projectID,
        name: 'Triage assistant',
        intendedPurpose: PLAIN,
      }).aiSystemID || '',
    )
    S.rteID = String(
      mcp('system_project_runtime_enforcement_create', {
        projectID: S.projectID,
        title: 'No account numbers',
        message: `**Withheld**: see the [policy](https://example.test/policy) ${XSS}`,
      }).runtimeEnforcementID || '',
    )
    S.requestID = String(
      mcp('system_project_request_create', {
        projectID: S.projectID,
        type: 'incident',
        title: 'Wrong routing',
        description: `Tickets went to the *wrong* queue:\n\n1. billing\n2. support\n\n${XSS}`,
      }).requestID || '',
    )
    mcp('system_project_end_user_notice_update', {
      projectID: S.projectID,
      title: 'Notice',
      body: `## What we keep\n\nYour **name**.\n\n${XSS}`,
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

drive('a DPIA purpose shows formatted on its card and in its editor', async page => {
  await page.open(`/projects/${S.projectID}/govern/dpia`, { until: tid(`dpia-card-${S.dpiaID}`) })
  const card = await rendered(page, tid(`dpia-card-${S.dpiaID}`), ['strong', 'li'])
  check(
    'the card: bold and list, nothing ran',
    card.strong === 1 && card.li === 2 && !card.onerror && !card.ran,
    JSON.stringify(card),
  )
  await page.open(`/projects/${S.projectID}/govern/dpia?panel=${S.dpiaID}`, {
    until: tid('dpia-purpose'),
  })
  const editor = await rendered(page, tid('dpia-purpose'), ['strong', 'li'])
  check(
    'the editor: bold and list, not their Markdown',
    editor.strong === 1 &&
      editor.li === 2 &&
      !editor.ran &&
      !(await page.raw.locator(tid('dpia-purpose')).innerText()).includes('**'),
    JSON.stringify(editor),
  )
})

drive('plain text written before opens unchanged and saves nothing', async page => {
  await page.open(`/projects/${S.projectID}/govern/aiSystems?panel=${S.aisID}`, {
    until: tid('ais-purpose'),
  })
  await page.raw.waitForTimeout(3000)
  const shown = await page.raw.locator(tid('ais-purpose')).innerText()
  const stored = mcp('system_project_ai_system_lookup', {
    projectID: S.projectID,
    aiSystemID: S.aisID,
  })
  const purpose =
    stored.intendedPurpose ?? stored.aiSystem?.intendedPurpose ?? stored.meta?.intendedPurpose
  check(
    'the line break and the characters show as written',
    shown.includes('Routes tickets by topic.\nFees < 50 & VAT > 0 stay with billing.'),
    JSON.stringify(shown),
  )
  check(
    'opening it saved nothing',
    (await page.raw.locator(tid('panel-status')).count()) === 0 && purpose === PLAIN,
    JSON.stringify({ purpose }),
  )

  // An edit stores what was typed, with the characters as written.
  // The editor takes focus a frame after it is asked to, and keys typed
  // before that are lost.
  await page.raw.evaluate(
    sel => document.querySelector(sel).editor.commands.focus('end'),
    tid('ais-purpose'),
  )
  await page.raw.waitForFunction(sel => {
    const el = document.querySelector(sel)
    const { state } = el.editor
    return document.activeElement === el && state.selection.from === state.doc.content.size - 1
  }, tid('ais-purpose'))
  await page.raw.keyboard.press('Enter')
  await page.raw.keyboard.type('Q&A <3')
  await page.raw.locator(tid('panel-save')).click()
  let after = ''
  for (let i = 0; i < 20 && !after.includes('Q&A'); i++) {
    await page.raw.waitForTimeout(500)
    const r = mcp('system_project_ai_system_lookup', {
      projectID: S.projectID,
      aiSystemID: S.aisID,
    })
    after = r.intendedPurpose ?? r.aiSystem?.intendedPurpose ?? r.meta?.intendedPurpose ?? ''
  }
  check('an edit keeps &, < and > as typed', after === `${PLAIN}\n\nQ&A <3`, JSON.stringify(after))
})

drive('an incident description shows formatted', async page => {
  await page.open(`/projects/${S.projectID}/manage/incidents?panel=${S.requestID}`, {
    until: tid('request-description-text'),
  })
  const got = await rendered(page, tid('request-description-text'), ['em', 'ol li'])
  check(
    'emphasis and numbered list, nothing ran',
    got.em === 1 && got['ol li'] === 2 && !got.onerror && !got.ran,
    JSON.stringify(got),
  )
})

drive('an enforcement message is written formatted', async page => {
  await page.open(`/projects/${S.projectID}/govern/runtimeEnforcement?panel=${S.rteID}`, {
    until: tid('rte-message-text'),
  })
  const got = await rendered(page, tid('rte-message-text'), ['strong', 'a'])
  check(
    'bold and the link, nothing ran',
    got.strong === 1 && got.a === 1 && !got.onerror && !got.ran,
    JSON.stringify(got),
  )
  check(
    'with the toolbar',
    (await page.raw.locator(`${tid('rte-message')} ${tid('markdown-toolbar')}`).count()) === 1,
  )
  const preview = await rendered(page, tid('rte-message-preview'), ['strong', 'a'])
  check(
    'what the user sees: bold and the link, not their Markdown',
    preview.strong === 1 &&
      preview.a === 1 &&
      !preview.onerror &&
      !preview.ran &&
      !(await page.raw.locator(tid('rte-message-preview')).innerText()).includes('**'),
    JSON.stringify(preview),
  )
})

drive('the privacy notice is edited formatted', async page => {
  await page.open(`/projects/${S.projectID}/context/privacyNotice?notice=edit`, {
    until: tid('pn-editor-body'),
  })
  const got = await rendered(page, tid('pn-editor-body'), ['h2', 'strong'])
  check(
    'heading and bold, not their Markdown',
    got.h2 === 1 &&
      got.strong === 1 &&
      !got.ran &&
      !(await page.raw.locator(tid('pn-editor-body')).innerText()).includes('##'),
    JSON.stringify(got),
  )
})

drive("an approval's title is its note's first line as words", async page => {
  api('POST', `/system/projects/${S.projectID}/gates/requests`, {
    gate: 'comply',
    note: '## Conformity **record** updated\n\nThe [record](https://example.test/r) changed.',
  })
  await page.open(`/projects/${S.projectID}/manage/approvals`, { until: tid('approvals-inbox') })
  await page.click(tid('approvals-filter-scope-all'), { until: '[data-test-id^="approval-card-"]' })
  const card = page.raw.locator('[data-test-id^="approval-card-"]').first()
  const cardText = await card.innerText()
  check(
    'the card: words, not Markdown',
    cardText.includes('Conformity record updated') && !/[#*]/.test(cardText),
    cardText.slice(0, 120),
  )
  await card.click()
  await page.raw.locator(tid('approval-panel-back')).waitFor()
  check(
    'the panel title reads the same',
    (await page.text(tid('panel-title'))).trim() === 'Conformity record updated',
  )
})
