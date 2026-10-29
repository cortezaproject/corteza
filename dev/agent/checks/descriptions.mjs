// Descriptions and notes written in Markdown show formatted: a role's, an
// agent's, a TAQ's, a workflow's and a project's description as one line in
// their lists, and a project chatbot's on its card, inline formatting only;
// a reminder's notes in full in its toast. A description written before it
// was Markdown shows as written, opens without making the editor dirty, and
// an edit keeps it while storing what was added as Markdown. HTML that would
// run is removed everywhere; tags typed as text show as text.
//
// Run: node dev/agent/drive.mjs dev/agent/checks/descriptions.mjs
import { after, check, drive } from '../drive.mjs'
import { api, throwawayProject, tid } from './console/_shared.mjs'

const S = {}
const stamp = Date.now().toString(36)

const XSS = '<img src="x" onerror="window.__mdXss = 1">'

const MARKDOWN = `Reads **every** \`audit log\`; see [Policy](https://example.test/p)\n\n- one\n- two\n\nSend to <email> ${XSS}`

// Text written before it was Markdown: a line break and characters that mean
// something in HTML.
const PLAIN = 'Routes tickets by topic.\nFees < 50 & VAT > 0 stay with billing.'

const NOTES = `Call **Ana** about:\n\n- the invoice\n- the contract\n\nSend to <email> ${XSS}`

const role = (name, handle, description) =>
  String(api('POST', '/system/roles/', { name, handle, meta: { description } }).roleID)

const ran = page => page.raw.evaluate(() => !!window.__mdXss)

drive('two roles and a due reminder', async () => {
  S.mdName = `Mdauditor ${stamp}`
  S.plainName = `Mdrouter ${stamp}`
  S.mdRole = role(S.mdName, `md_auditor_${stamp}`, MARKDOWN)
  S.plainRole = role(S.plainName, `md_router_${stamp}`, PLAIN)
  S.userID = String(
    api('GET', '/system/users/?email=agent@local.dev').set.find(u => u.email === 'agent@local.dev')
      .userID,
  )
  S.reminderID = String(
    api('POST', '/system/reminder/', {
      resource: 'compose:namespace',
      assignedTo: S.userID,
      payload: { title: `Md reminder ${stamp}`, notes: NOTES },
      remindAt: new Date(Date.now() - 60000).toISOString(),
    }).reminderID,
  )
  check('made', Object.values(S).every(Boolean), JSON.stringify(S))
})

drive('a role list row shows the description as one formatted line', async page => {
  await page.open(`/admin/system/roles?query=${stamp}`, { until: `text=${S.plainName}` })
  const row = page.raw.locator('tr', { hasText: S.mdName })
  const count = async sel => row.locator(sel).count()
  const got = {
    strong: await count('strong'),
    code: await count('code'),
    a: await count('a[href="https://example.test/p"][target="_blank"]'),
    blocks: await count('ul, ol, li, h1, h2, p, br'),
    img: await count('img'),
    text: (await row.innerText()).replace(/\s+/g, ' '),
  }
  check(
    'bold, code and the link show; the list runs into the line',
    got.strong === 1 && got.code === 1 && got.a === 1 && got.blocks === 0 && got.text.includes('one two'),
    JSON.stringify(got),
  )
  check(
    'a tag typed as text shows as text, and nothing ran',
    got.text.includes('Send to <email>') && got.img === 0 && !(await ran(page)),
    JSON.stringify(got.text),
  )
  const plain = (await page.raw.locator('tr', { hasText: S.plainName }).innerText()).replace(/\s+/g, ' ')
  check(
    'plain text written before shows as written',
    plain.includes('Routes tickets by topic. Fees < 50 & VAT > 0 stay with billing.'),
    JSON.stringify(plain),
  )
})

drive('a plain description opens clean and an edit is stored as Markdown', async page => {
  await page.open(`/admin/system/roles/${S.plainRole}`, { until: '#description' })
  await page.raw.waitForTimeout(3000)
  const shown = await page.raw.locator('#description').innerText()
  check(
    'the editor shows the line break and characters as written',
    shown.includes('Routes tickets by topic.\nFees < 50 & VAT > 0 stay with billing.'),
    JSON.stringify(shown),
  )
  check(
    'opening it stored nothing',
    api('GET', `/system/roles/${S.plainRole}`).meta?.description === PLAIN,
  )

  // Leaving at once asks nothing when nothing changed: neither the leave
  // dialog nor a native confirm.
  page.clearDialog()
  await page.raw.locator('[data-testid="editor-back"]').first().click()
  await page.raw.waitForTimeout(2000)
  check(
    'leaving asks nothing',
    (await page.raw.locator(tid('leave-keep')).count()) === 0 && !page.dialog(),
    page.dialog() || page.raw.url(),
  )

  // The editor takes focus a frame after it is asked to, and keys typed
  // before that are lost.
  await page.open(`/admin/system/roles/${S.plainRole}`, { until: '#description' })
  await page.raw.evaluate(() => document.querySelector('#description').editor.commands.focus('end'))
  await page.raw.waitForFunction(() => {
    const el = document.querySelector('#description')
    const { state } = el.editor
    return document.activeElement === el && state.selection.from === state.doc.content.size - 1
  })
  await page.raw.keyboard.press('Enter')
  await page.raw.locator(tid('markdown-toolbar-bold')).click()
  await page.raw.keyboard.type('typed bold')
  await page.raw.locator('button[type="submit"]').click()
  let stored = ''
  for (let i = 0; i < 20 && !stored.includes('typed bold'); i++) {
    await page.raw.waitForTimeout(500)
    stored = api('GET', `/system/roles/${S.plainRole}`).meta?.description || ''
  }
  check(
    'the text before is kept and the addition is Markdown',
    stored === `${PLAIN}\n\n**typed bold**`,
    JSON.stringify(stored),
  )
})

drive("a due reminder's notes show formatted in its toast", async page => {
  await page.open('/compose/namespaces', { until: tid('reminder-notes') })
  const notes = page.raw.locator(tid('reminder-notes')).filter({ hasText: 'Ana' })
  const got = {
    strong: await notes.locator('strong').count(),
    li: await notes.locator('li').count(),
    img: await notes.locator('img').count(),
    text: await notes.innerText(),
  }
  check(
    'bold and the list show, a typed tag is text, nothing ran',
    got.strong === 1 && got.li === 2 && got.img === 0 && got.text.includes('Send to <email>') && !(await ran(page)),
    JSON.stringify(got),
  )
})

// What a one-line description shows: its inline formatting, any block that
// should have run into the line, and its text.
const lineOf = async el => {
  const count = async sel => el.locator(sel).count()
  return {
    strong: await count('strong'),
    blocks: await count('ul, ol, li, h1, h2, p, br'),
    img: await count('img'),
    text: (await el.textContent()).replace(/\s+/g, ' '),
  }
}

const oneLine = async (page, what, el) => {
  await el.first().waitFor({ timeout: 15000 })
  const got = await lineOf(el.first())
  check(
    `${what}: bold shows, the list runs into the line, a typed tag is text, nothing ran`,
    got.strong === 1 &&
      got.blocks === 0 &&
      got.img === 0 &&
      got.text.includes('one two') &&
      got.text.includes('Send to <email>') &&
      !(await ran(page)),
    JSON.stringify(got),
  )
}

drive('an agent, a TAQ, a workflow, a project and its chatbot', async () => {
  S.agentName = `Mdagent ${stamp}`
  S.plainAgentName = `Mdplainagent ${stamp}`
  S.taqName = `Mdtaq ${stamp}`
  S.workflowName = `Mdworkflow ${stamp}`
  S.projectName = `Mdproject ${stamp}`
  // The agent editor saves only with a provider and a model.
  S.providerID = String(api('GET', '/system/llm-providers/').set[0]?.llmProviderID || '')
  const agent = (short, handle, description) =>
    String(
      api('POST', '/system/agents', {
        handle,
        status: 'inactive',
        meta: { short, description },
        behavior: { systemPrompt: 'Route each ticket to its team.' },
        execution: { model: { llmProviderID: S.providerID, model: 'mistral-small-latest' } },
      }).agentID,
    )
  S.agent = agent(S.agentName, `md_agent_${stamp}`, MARKDOWN)
  S.plainAgent = agent(S.plainAgentName, `md_plain_agent_${stamp}`, PLAIN)
  S.taq = String(
    api('POST', '/automation/ng-automation/', {
      handle: `md-taq-${stamp}`,
      meta: { short: S.taqName, description: MARKDOWN },
      // The TAQ and workflow lists show enabled ones unless filtered.
      enabled: true,
      triggers: [
        {
          triggerID: '1',
          handle: 'trigger_1',
          eventType: 'onManual',
          resourceType: 'compose:record',
          enabled: true,
          meta: { short: 'Manual' },
        },
      ],
    }).automationID,
  )
  S.workflow = String(
    api('POST', '/automation/workflows/', {
      handle: `md_workflow_${stamp}`,
      meta: { name: S.workflowName, description: MARKDOWN },
      enabled: true,
      runAs: '0',
      ownedBy: S.userID,
      steps: [],
      paths: [],
    }).workflowID,
  )
  S.project = throwawayProject(S.projectName, MARKDOWN).projectID
  S.chatbot = String(
    api('POST', '/system/chatbots', {
      projectID: S.project,
      handle: `md-bot-${stamp}`,
      name: `Mdbot ${stamp}`,
      description: MARKDOWN,
      enabled: false,
    }).chatbotID,
  )
  check(
    'made',
    [S.agent, S.plainAgent, S.taq, S.workflow, S.project, S.chatbot].every(id => /^\d+$/.test(id)),
    JSON.stringify(S),
  )
})

drive("an agent's description is one formatted line in the agent list", async page => {
  await page.open('/agentic', { until: `text=${S.agentName}` })
  await oneLine(page, 'agent row', page.raw.locator('tr', { hasText: S.agentName }))
})

drive("a TAQ's description is one formatted line in the TAQ list", async page => {
  await page.open('/taq', { until: `text=${S.taqName}` })
  await oneLine(page, 'TAQ row', page.raw.locator('tr', { hasText: S.taqName }))
})

drive("a workflow's description is one formatted line in the workflow list", async page => {
  await page.open('/workflow/list', { until: `text=${S.workflowName}` })
  await oneLine(page, 'workflow row', page.raw.locator('tr', { hasText: S.workflowName }))
})

drive("a project's description is one formatted line on its card and its row", async page => {
  await page.open('/projects', { until: tid(`project-card-${S.project}`) })
  await oneLine(page, 'project card', page.raw.locator(tid(`project-card-${S.project}`)))
  await page.raw.evaluate(() =>
    localStorage.setItem('project.console.views', JSON.stringify({ landing: 'list' })),
  )
  await page.open('/projects', { until: tid(`project-row-${S.project}`) })
  await oneLine(
    page,
    'project row',
    page.raw.locator(`${tid(`project-row-${S.project}`)} [data-entity-part="subtitle"]`),
  )
})

drive("a project chatbot's description is one formatted line on its card", async page => {
  await page.open(`/projects/${S.project}/build/chatbots`, { until: tid(`cb-card-${S.chatbot}`) })
  await oneLine(
    page,
    'chatbot card',
    page.raw.locator(`${tid(`cb-card-${S.chatbot}`)} ${tid('cb-card-description')}`),
  )
})

drive("a plain agent description opens clean and an edit is stored as Markdown", async page => {
  const stored = () => api('GET', `/system/agents/${S.plainAgent}`).meta?.description || ''
  await page.open(`/agentic/${S.plainAgent}/edit`, { until: '#description' })
  await page.raw.waitForTimeout(3000)
  const shown = await page.raw.locator('#description').innerText()
  check(
    'the editor shows the line break and characters as written',
    shown.includes('Routes tickets by topic.\nFees < 50 & VAT > 0 stay with billing.'),
    JSON.stringify(shown),
  )
  check('opening it stored nothing', stored() === PLAIN, JSON.stringify(stored()))

  page.clearDialog()
  await page.raw.locator('[data-testid="editor-back"]').first().click()
  await page.raw.waitForTimeout(2000)
  check(
    'leaving asks nothing',
    (await page.raw.locator(tid('leave-keep')).count()) === 0 && !page.dialog(),
    page.dialog() || page.raw.url(),
  )

  await page.open(`/agentic/${S.plainAgent}/edit`, { until: '#description' })
  await page.raw.evaluate(() => document.querySelector('#description').editor.commands.focus('end'))
  await page.raw.waitForFunction(() => {
    const el = document.querySelector('#description')
    const { state } = el.editor
    return document.activeElement === el && state.selection.from === state.doc.content.size - 1
  })
  await page.raw.keyboard.press('Enter')
  await page.raw.locator(tid('markdown-toolbar-bold')).click()
  await page.raw.keyboard.type('typed bold')
  await page.raw.locator('[data-testid="editor-actions"] button', { hasText: 'Save' }).click()
  let got = ''
  for (let i = 0; i < 20 && !got.includes('typed bold'); i++) {
    await page.raw.waitForTimeout(500)
    got = stored()
  }
  check(
    'the text before is kept and the addition is Markdown',
    got === `${PLAIN}\n\n**typed bold**`,
    JSON.stringify(got),
  )
})

after('delete the agents, the TAQ, the workflow and the chatbot', () => {
  for (const id of [S.agent, S.plainAgent].filter(Boolean)) api('DELETE', `/system/agents/${id}`)
  if (S.taq) api('DELETE', `/automation/ng-automation/${S.taq}`)
  if (S.workflow) api('DELETE', `/automation/workflows/${S.workflow}`)
  if (S.chatbot) api('DELETE', `/system/chatbots/${S.chatbot}`)
  check('deleted', true)
})

after('delete the roles and the reminder', () => {
  for (const id of [S.mdRole, S.plainRole].filter(Boolean)) api('DELETE', `/system/roles/${id}`)
  if (S.reminderID) api('DELETE', `/system/reminder/${S.reminderID}`)
  check('deleted', true)
})
