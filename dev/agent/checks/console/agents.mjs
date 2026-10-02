import { check, drive } from '../../drive.mjs'
import { fileURLToPath } from 'node:url'
import { execFileSync } from 'node:child_process'
import { mkdirSync, readFileSync, writeFileSync } from 'node:fs'

// Build › Agents and co-pilot flow 3.4, end to end on a throwaway draft
// project created through the landing; the read-only check runs on the
// active CRM project (never written).
const SP = fileURLToPath(new URL('../../.state/console-checks', import.meta.url))
mkdirSync(SP, { recursive: true })
const SHOTS = `${SP}/ag/shots`
const STATE = `${SP}/ag/agents.state.json`
const ACTIVE = '506684529449828353' // CRM: active, read only
const NAME = `Agents drive ${Date.now().toString(36)}`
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
const url = section => `/projects/${state().projectID}/build/${section || 'agents'}`
const title = page => text(page, tid('copilot-title'))
const shot = (page, name) => page.raw.screenshot({ path: `${SHOTS}/${name}.png` })

const cardIds = page =>
  page.raw.evaluate(() =>
    [...document.querySelectorAll('[data-test-id^="ag-card-"]')]
      .map(e => e.getAttribute('data-test-id'))
      .filter(id => /^ag-card-\d+$/.test(id))
      .map(id => id.replace('ag-card-', '')),
  )
const inCard = (id, part) => `${tid(`ag-card-${id}`)} ${tid(`ag-card-${part}`)}`

drive('a new draft project is created from the landing', async page => {
  await page.raw.setViewportSize({ width: 1440, height: 900 })
  await page.open('/projects', { until: tid('landing-add') })
  await page.click(tid('landing-add'), { until: tid('project-name') })
  await page.fill(tid('project-name'), NAME)
  await page.fill(
    tid('project-description'),
    'Advise students and the counselors who look after them',
  )
  await page.click(tid('project-submit'), { until: tid('stage-bar') })
  const m = page.path().match(/^\/projects\/(\d+)\//)
  check('landed in the new project', !!m, page.path())
  if (m) save({ projectID: m[1] })
})

drive('an empty Agents page; New agent makes an inactive, not invocable Agent 1', async page => {
  await page.raw.setViewportSize({ width: 1440, height: 900 })
  await page.open(url(), { until: tid('ag-empty') })
  check('empty text', (await text(page, tid('ag-empty'))).startsWith('No agents yet.'))
  check(
    'Co-pilot offered in the toolbar',
    (await count(page, `${tid('ag-toolbar')} ${tid('copilot-open')}`)) === 1,
  )
  check(
    'no New agent in the toolbar while empty',
    (await count(page, `${tid('ag-toolbar')} ${tid('ag-new')}`)) === 0,
  )
  await shot(page, '00-empty')
  await page.click(`${tid('ag-empty')} ${tid('ag-new')}`, { until: tid('ag-grid') })
  const ids = await cardIds(page)
  check('one card', ids.length === 1, ids.join())
  const id = ids[0]
  save({ first: id })
  check('named Agent 1', (await text(page, inCard(id, 'name'))) === 'Agent 1')
  check('Inactive', (await text(page, inCard(id, 'status'))) === 'Inactive')
  check('Not invocable', (await text(page, inCard(id, 'invocable'))) === 'Not invocable')
  check(
    'version chip',
    (await text(page, inCard(id, 'version'))) === 'v1 · Draft',
    await text(page, inCard(id, 'version')),
  )
  check(
    'meta',
    (await text(page, inCard(id, 'meta'))) === 'No guardrails set · no tool grants',
    await text(page, inCard(id, 'meta')),
  )
  check('no description', (await text(page, inCard(id, 'description'))) === 'No description yet.')
  check(
    'toolbar now holds New agent then Co-pilot',
    (await page.raw.locator(`${tid('ag-toolbar')} > *`).count()) === 2,
  )
  await page.raw.locator(inCard(id, 'invocable')).hover()
  await page.raw.waitForTimeout(400)
  const tip = await page.raw
    .locator('.p-tooltip')
    .first()
    .textContent()
    .catch(() => '')
  check(
    'tooltip says what is missing',
    /^Not invocable: It is inactive\./.test((tip || '').trim()),
    tip,
  )
  await page.raw.mouse.move(0, 0)
  await page.raw.waitForTimeout(300)
  await shot(page, '01-page')
  const seen = []
  const popup = page.raw.context().waitForEvent('page', { timeout: 8000 })
  await page.raw.locator(tid(`ag-card-${id}`)).click()
  const editor = await popup
  editor.on('framenavigated', f => seen.push(f.url()))
  await editor.waitForURL(/\/agentic\/\d+\/edit/, { timeout: 20000 }).catch(() => {})
  seen.push(editor.url())
  check(
    'the card opens the agent editor in a new tab',
    seen.some(u => u.includes(`/agentic/${id}/edit`)),
    seen.join(' '),
  )
  await editor.close()
})

const API = fileURLToPath(new URL('../../api.sh', import.meta.url))
const api = (method, path, body) => {
  const args = [method, path]
  if (body) args.push('-H', 'Content-Type: application/json', '-d', JSON.stringify(body))
  const out = execFileSync(API, args, { encoding: 'utf8' })
  return JSON.parse(out).response
}

const openCopilot = async page => {
  await page.click(`${tid('ag-copilot')} ${tid('copilot-open')}`, { until: tid('copilot-title') })
  await page.raw.waitForTimeout(400)
}
const next = page => page.click(tid('copilot-continue'), { settle: 300 })
const step = (page, n) => page.click(tid(`copilot-step-${n}`), { settle: 300 })
const field = key => tid(`copilot-field-${key}`)
const input = key => `${field(key)} input, ${field(key)} textarea`
const pick = async (page, select, label) => {
  await page.click(select, { until: '.p-select-option' })
  await page.raw.locator('.p-select-option', { hasText: label }).first().click()
  await page.raw
    .locator('.p-select-overlay')
    .waitFor({ state: 'detached', timeout: 5000 })
    .catch(() => {})
  await page.raw.waitForTimeout(200)
}
const selectText = async (page, key) => text(page, `${field(key)} .p-select-label`)
const optionStates = async (page, select) => {
  await page.click(select, { until: '.p-select-option' })
  const out = await page.raw.evaluate(() =>
    [...document.querySelectorAll('.p-select-option')].map(o => [
      o.textContent.trim(),
      o.getAttribute('data-p-disabled') === 'true',
    ]),
  )
  await page.raw.keyboard.press('Escape')
  await page.raw.waitForTimeout(200)
  return out
}
const reviewValue = (page, key) =>
  text(page, `${tid(`copilot-review-row-${key}`)} ${tid('copilot-review-value')}`)
const hint = page => text(page, tid('copilot-hint'))
const forceNext = async page => {
  await page.raw.locator(tid('copilot-continue')).click({ force: true })
  await page.raw.waitForTimeout(250)
}

drive('two modules and a TAQ to offer', async page => {
  await page.raw.setViewportSize({ width: 1440, height: 900 })
  await page.open(url('dataLayer'), { until: tid('dl-empty') })
  await page.click(`${tid('dl-empty')} ${tid('dl-new')}`, { until: tid('dl-grid') })
  await page.click(tid('dl-new'), { settle: 1200 })
  const modules = await page.raw.evaluate(() =>
    [...document.querySelectorAll('[data-test-id="dl-card-name"]')].map(e => e.textContent.trim()),
  )
  check('two modules', modules.join() === 'Module 1,Module 2', modules.join())
  const taq = api('POST', '/automation/ng-automation/', {
    projectID: state().projectID,
    handle: `sweep-${Date.now().toString(36)}`,
    meta: { short: 'Nightly sweep' },
    enabled: false,
  })
  check('a TAQ of the project', !!taq?.automationID)
  save({ taq: taq.automationID })
})

drive(
  'the co-pilot end to end: preset, identity, model, prompt, topics, access, review',
  async page => {
    await page.raw.setViewportSize({ width: 1440, height: 900 })
    await page.open(url(), { until: tid('ag-grid') })
    await openCopilot(page)
    check(
      'stage line',
      (await text(page, tid('copilot-stage'))) === 'STAGE 3.4 · AGENTS',
      await text(page, tid('copilot-stage')),
    )
    check(
      'seven steps on the rail',
      (await count(page, '[data-test-id^="copilot-step-"][data-state]')) === 7,
    )
    check('no Invocation step', !(await text(page, tid('copilot'))).includes('Invocation'))
    check('step 1 title', (await title(page)) === 'What is this agent for?')
    check(
      'four presets, the first picked',
      (await count(page, '[data-test-id^="copilot-preset-"]')) === 4 &&
        (await page.raw.locator(tid('copilot-preset-answer')).getAttribute('data-state')) === 'on',
    )
    check('iteration tag', (await text(page, tid('copilot-preset-answer'))).includes('1 iteration'))
    check('no idea chips', (await count(page, tid('copilot-prompt-chip'))) === 0)
    check('no Suggest more anywhere', (await page.raw.getByText(/Suggest more/).count()) === 0)
    await shot(page, '10-purpose')

    // A preset seeds the later steps.
    await page.click(tid('copilot-preset-lookup'), { settle: 250 })
    check(
      'Look things up picked',
      (await page.raw.locator(tid('copilot-preset-lookup')).getAttribute('data-state')) === 'on',
    )
    await step(page, 3)
    check(
      'preset seeded 5 iterations',
      (await selectText(page, 'iterations')) === '5',
      await selectText(page, 'iterations'),
    )
    check(
      'preset seeded temperature 0.2',
      (await selectText(page, 'temperature')) === '0.2 · precise',
    )
    await step(page, 6)
    check(
      'preset seeded read-only tools',
      (await selectText(page, 'tools')) === 'Read-only — may look records up',
      await selectText(page, 'tools'),
    )
    check('preset seeded no TAQ', (await selectText(page, 'taq')) === 'None')
    await step(page, 1)
    await page.click(tid('copilot-preset-act'), { settle: 250 })
    await step(page, 3)
    check(
      'Act seeded 10 iterations and 2m',
      (await selectText(page, 'iterations')) === '10' &&
        (await selectText(page, 'timeout')) === '2m',
    )
    await step(page, 6)
    check(
      'Act grants no TAQ on its own',
      (await selectText(page, 'taq')) === 'None',
      await selectText(page, 'taq'),
    )
    check(
      'Act seeded write with confirmation',
      (await selectText(page, 'tools')) === 'Read and write, with confirmation',
    )
    await step(page, 1)
    await page.raw
      .locator(tid('copilot-prompt'))
      .fill('Answer questions about the students and their counselors')

    // Identity.
    await next(page)
    check('step 2 title', (await title(page)) === 'Name it')
    check('default name', (await page.raw.locator(input('name')).inputValue()) === 'Case Agent')
    check(
      'handle follows the name',
      (await page.raw.locator(input('handle')).inputValue()) === 'case-agent',
    )
    check(
      'description defaults to the brief',
      (await page.raw.locator(input('description')).inputValue()) ===
        'Answer questions about the students and their counselors',
    )
    check('status Active', (await selectText(page, 'status')) === 'Active')
    await page.raw.locator(input('name')).fill('Student Helper')
    await page.raw.waitForTimeout(200)
    check(
      'handle follows a new name',
      (await page.raw.locator(input('handle')).inputValue()) === 'student-helper',
    )
    await page.raw.locator(input('handle')).fill('1bad')
    await page.raw.waitForTimeout(200)
    check(
      'an invalid handle errors',
      (await text(page, `${field('handle')} ${tid('copilot-field-error')}`)).startsWith(
        'A handle starts with a letter',
      ),
    )
    await forceNext(page)
    check(
      'gate on the handle',
      (await hint(page)).startsWith('A handle starts with a letter') &&
        (await title(page)) === 'Name it',
    )
    await page.raw.locator(input('handle')).fill('Agent-1')
    await page.raw.waitForTimeout(200)
    check(
      'a taken handle errors',
      (await text(page, `${field('handle')} ${tid('copilot-field-error')}`)) ===
        'Another agent of this project already has this handle.',
    )
    await page.raw.locator(input('handle')).fill('student-helper')
    await page.raw.locator(input('name')).fill('')
    await page.raw.waitForTimeout(200)
    await forceNext(page)
    check('gate on the name', (await hint(page)) === 'Give the agent a name.')
    await page.raw.locator(input('name')).fill('Student Helper')
    await page.raw.locator(`${tid('copilot-field-labels-tags-input')}`).fill('support')
    await page.raw.keyboard.press('Enter')
    await page.raw.waitForTimeout(200)
    await page.raw.waitForTimeout(200)
    await shot(page, '11-identity')

    // Execution.
    await next(page)
    check('step 3 title', (await title(page)) === 'Provider, model and ceilings')
    check(
      'blurb no longer names Foundation',
      !(await text(page, tid('copilot-blurb'))).includes('Foundation'),
    )
    const provider = await selectText(page, 'providerID')
    check('the sole active provider is picked', provider === 'Mistral', provider)
    await forceNext(page)
    check(
      'gate until a model is chosen',
      (await hint(page)) === 'Choose the model this agent runs.',
    )
    await page.click(tid('copilot-field-model-select'), { until: '.p-select-option' })
    const models = await page.raw.locator('.p-select-option').count()
    check('models come from the provider', models > 3, String(models))
    await page.raw
      .locator('.p-select-option', { hasText: /^mistral-small-latest$/ })
      .first()
      .click()
    await page.raw.waitForTimeout(250)
    check(
      'model picked',
      (await text(page, `${tid('copilot-field-model-select')} .p-select-label`)) ===
        'mistral-small-latest',
    )
    await pick(page, `${field('outputTokens')} ${tid('copilot-field-select')}`, '1,000')
    await shot(page, '12-execution')

    // Behaviour.
    await next(page)
    check('step 4 title', (await title(page)) === 'The system prompt')
    const prompt = await page.raw.locator(tid('copilot-draft-text')).inputValue()
    check(
      'prompt drafted from name, trigger and brief',
      prompt.startsWith('You are ‘Student Helper’, an agent inside this project.') &&
        prompt.includes('- When a case needs an action taken on it') &&
        prompt.includes('- Answer questions about the students and their counselors'),
      prompt,
    )
    check('no LIMITS block', !prompt.includes('LIMITS'))
    check(
      'meta counts guardrails',
      (await text(page, tid('copilot-draft-meta'))).endsWith('· 3 guardrails'),
      await text(page, tid('copilot-draft-meta')),
    )
    check(
      'Act preset guardrails on',
      (await page.raw
        .locator(tid('copilot-suggestion-irreversible'))
        .getAttribute('data-state')) === 'on',
    )
    await page.click(
      `${tid('copilot-suggestion-irreversible')} ${tid('copilot-suggestion-toggle')}`,
      { settle: 200 },
    )
    await page.click(`${tid('copilot-suggestion-identify')} ${tid('copilot-suggestion-toggle')}`, {
      settle: 200,
    })
    check(
      'one removed, one added',
      (await page.raw
        .locator(tid('copilot-suggestion-irreversible'))
        .getAttribute('data-state')) === 'off' &&
        (await page.raw.locator(tid('copilot-suggestion-identify')).getAttribute('data-state')) ===
          'on',
    )
    check(
      'still 3 guardrails',
      (await text(page, tid('copilot-draft-meta'))).endsWith('· 3 guardrails'),
    )
    await page.raw.locator(tid('copilot-revise')).fill('Keep every answer to one paragraph.')
    await page.click(tid('copilot-redraft'), { settle: 250 })
    const redrafted = await page.raw.locator(tid('copilot-draft-text')).inputValue()
    check(
      'redraft folds the revision into the brief',
      redrafted.includes(
        '- Answer questions about the students and their counselors Keep every answer to one paragraph.',
      ),
      redrafted,
    )
    check('revise box cleared', (await page.raw.locator(tid('copilot-revise')).inputValue()) === '')
    await page.raw
      .locator(tid('copilot-draft-text'))
      .fill(`${redrafted}\nAlways name the record you used.`)
    await page.raw.waitForTimeout(200)
    await page.raw.locator(tid('copilot-title')).scrollIntoViewIfNeeded()
    await page.raw.waitForTimeout(200)
    await shot(page, '13-behaviour')

    // Knowledge.
    await next(page)
    check('step 5 title', (await title(page)) === 'What it knows')
    check('one card per module', (await count(page, '[data-test-id^="copilot-card-"]')) === 2)
    check('count 0 of 2', (await text(page, tid('copilot-cards-count'))) === '0 of 2')
    check('no System context card', !(await text(page, tid('copilot'))).includes('System context'))
    check(
      'platform context note',
      (await text(page, tid('copilot-cards-note'))).includes(
        'is added by @Human itself whenever the agent is granted tools',
      ),
    )
    await page.raw.locator('[data-test-id^="copilot-card-"]').nth(0).click()
    await page.raw.locator('[data-test-id^="copilot-card-"]').nth(1).click()
    await page.raw.waitForTimeout(200)
    check('count 2 of 2', (await text(page, tid('copilot-cards-count'))) === '2 of 2')
    await shot(page, '14-knowledge')

    // Access.
    await next(page)
    check('step 6 title', (await title(page)) === 'What it may reach')
    check(
      'workflows note',
      (await text(page, tid('copilot-fields-note'))).startsWith(
        'Workflows cannot be granted here yet',
      ),
    )
    check(
      'confirmation note under tools',
      (await text(page, field('tools'))).includes('a write that needs confirmation is refused'),
    )
    await pick(
      page,
      `${field('tools')} ${tid('copilot-field-select')}`,
      'Read and write, no confirmation',
    )
    await pick(
      page,
      `${field('worksIn')} ${tid('copilot-field-select')}`,
      'This project, read-only',
    )
    check(
      'tools clamped to read-only',
      (await selectText(page, 'tools')) === 'Read-only — may look records up',
      await selectText(page, 'tools'),
    )
    check(
      'the select explains the cap',
      (await text(page, field('tools'))).includes(
        'It works in this project read-only, so its tools are capped at read-only.',
      ),
    )
    const states = await optionStates(page, `${field('tools')} ${tid('copilot-field-select')}`)
    check(
      'write levels disabled',
      states
        .filter(s => s[1])
        .map(s => s[0])
        .join('|') === 'Read and write, with confirmation|Read and write, no confirmation',
      JSON.stringify(states),
    )
    await pick(page, `${field('taq')} ${tid('copilot-field-select')}`, 'Nightly sweep')
    check('the TAQ is picked by hand', (await selectText(page, 'taq')) === 'Nightly sweep')
    await shot(page, '15-access')

    // Review.
    await next(page)
    check('step 7 title', (await title(page)) === 'Create the agent')
    check(
      'purpose',
      (await reviewValue(page, 'purpose')).startsWith(
        'Act on records under oversight · Answer questions about the students',
      ),
    )
    check(
      'identity',
      (await reviewValue(page, 'identity')) ===
        'Student Helper · student-helper · active · support',
      await reviewValue(page, 'identity'),
    )
    check(
      'execution',
      (await reviewValue(page, 'execution')) === 'Mistral · mistral-small-latest · temperature 0.2',
      await reviewValue(page, 'execution'),
    )
    check(
      'ceilings',
      (await reviewValue(page, 'ceilings')) ===
        '10 iterations · 1,000,000 tokens · 1,000 per reply · 2m',
      await reviewValue(page, 'ceilings'),
    )
    check(
      'behaviour',
      (await reviewValue(page, 'behaviour')).endsWith(
        'never state an outcome as decided, do not repeat personal data, name yourself as an agent',
      ),
      await reviewValue(page, 'behaviour'),
    )
    check('knowledge', (await reviewValue(page, 'knowledge')) === 'Module 1, Module 2')
    check(
      'access',
      (await reviewValue(page, 'access')) ===
        'Read-only — may look records up · this project, read-only · TAQ: Nightly sweep',
      await reviewValue(page, 'access'),
    )
    check('apply button', (await text(page, tid('copilot-apply'))) === 'Create the agent')
    await shot(page, '16-review')
    await page.click(tid('copilot-review-edit-3'), { settle: 250, nth: 0 })
    check(
      'Edit on execution goes to step 3',
      (await title(page)) === 'Provider, model and ceilings',
    )
    await step(page, 7)
    await page.click(tid('copilot-review-edit-5'), { settle: 250, nth: 0 })
    check('Edit on knowledge goes to step 5', (await title(page)) === 'What it knows')
    await step(page, 7)

    // A failed agent create keeps the knowledge base for the retry.
    let agentPosts = 0
    let kbPosts = 0
    page.raw.on('request', r => {
      if (r.method() === 'POST' && /\/system\/knowledge-bases\/?$/.test(new URL(r.url()).pathname))
        kbPosts++
    })
    await page.raw.route(/\/system\/agents\/?(\?.*)?$/, route => {
      if (route.request().method() !== 'POST') return route.continue()
      agentPosts++
      if (agentPosts === 1)
        return route.fulfill({
          status: 400,
          contentType: 'application/json',
          body: JSON.stringify({ error: { message: 'Refused by the drive suite' } }),
        })
      return route.continue()
    })
    await page.click(tid('copilot-apply'), { until: tid('copilot-hint') })
    check('co-pilot stays open', (await count(page, tid('copilot-title'))) === 1)
    const h = await hint(page)
    check(
      'hint names what went through',
      h ===
        "Applied: Create the knowledge base of Student Helper's topics. Stopped at: Create the agent Student Helper. Nothing after it was tried, and your choices are kept.",
      h,
    )
    check('one knowledge base made', kbPosts === 1, String(kbPosts))
    await page.raw.waitForTimeout(600)
    await shot(page, '17-apply-failed')
    await page.click(tid('copilot-apply'))
    await page.raw.locator(tid('copilot-title')).waitFor({ state: 'detached', timeout: 20000 })
    await page.raw.waitForTimeout(1200)
    await page.raw.unroute(/\/system\/agents\/?(\?.*)?$/)
    check('the retry made no second knowledge base', kbPosts === 1, String(kbPosts))
    check('two agent creates in all', agentPosts === 2, String(agentPosts))
    const banner = await text(page, tid('copilot-banner'))
    check(
      'banner',
      banner ===
        'Student Helper created · Mistral mistral-small-latest · 3 guardrails · active · tools granted.',
      banner,
    )
    const ids = await cardIds(page)
    check('two cards', ids.length === 2, ids.join())
    const created = ids.find(id => id !== state().first)
    save({ created })
    check('card name', (await text(page, inCard(created, 'name'))) === 'Student Helper')
    check('card Active', (await text(page, inCard(created, 'status'))) === 'Active')
    check('card Invocable', (await text(page, inCard(created, 'invocable'))) === 'Invocable')
    check(
      'card meta',
      (await text(page, inCard(created, 'meta'))) === '3 guardrails · tools granted',
      await text(page, inCard(created, 'meta')),
    )
    await page.raw.waitForTimeout(400)
    await shot(page, '18-applied')

    // What the server holds.
    const agent = api('GET', `/system/agents/${created}`)
    const kbID = agent.behavior?.knowledgeBases?.[0]
    check(
      'the agent links one knowledge base',
      (agent.behavior?.knowledgeBases || []).length === 1,
      JSON.stringify(agent.behavior?.knowledgeBases),
    )
    const kb = kbID ? api('GET', `/system/knowledge-bases/${kbID}`) : {}
    check(
      'the knowledge base belongs to the project',
      kb.projectID === state().projectID,
      JSON.stringify(kb).slice(0, 300),
    )
    check(
      'the knowledge base holds the two modules',
      (kb.context?.namespaces?.[0]?.moduleIDs || []).length === 2,
      JSON.stringify(kb.context),
    )
    check(
      'kb handle and title',
      kb.handle?.startsWith('student-helper-topics') && kb.title === 'Student Helper topics',
      `${kb.handle} ${kb.title}`,
    )
    const listed = api('GET', `/system/knowledge-bases/?projectID=${state().projectID}`)
    check(
      'one knowledge base listed for the project',
      (listed.set || []).length === 1,
      String((listed.set || []).length),
    )
    check(
      'payload: scope',
      JSON.stringify(agent.access?.allow) ===
        JSON.stringify([{ namespaceID: agent.access.allow?.[0]?.namespaceID, moduleIDs: [] }]) &&
        !!agent.access.allow?.[0]?.namespaceID,
      JSON.stringify(agent.access?.allow),
    )
    check(
      'payload: read-only tools',
      JSON.stringify(agent.access?.tools?.map(g => [g.group, g.maxRisk, g.permission || ''])) ===
        JSON.stringify([['usage', 'read', '']]),
      JSON.stringify(agent.access?.tools),
    )
    check(
      'payload: TAQ always',
      agent.access?.taqs?.[0]?.id === state().taq && agent.access.taqs[0].permission === 'always',
      JSON.stringify(agent.access?.taqs),
    )
    check(
      'payload: limits',
      agent.execution?.limits?.maxIterations === 10 &&
        agent.execution.limits.outputTokens === 1000 &&
        agent.execution.limits.contextWindow === 1000000 &&
        agent.execution.limits.timeout === '2m' &&
        agent.execution.limits.softLimitRatio === 0.8,
      JSON.stringify(agent.execution?.limits),
    )
    check(
      'payload: guardrails are rule lines',
      (agent.behavior?.guardrails || []).length === 3 &&
        agent.behavior.guardrails[2] ===
          'Say that you are an AI agent the first time you reply in a conversation.',
      JSON.stringify(agent.behavior?.guardrails),
    )
    check(
      'payload: edited prompt kept',
      (agent.behavior?.systemPrompt || '').endsWith('Always name the record you used.'),
    )
    check(
      'payload: labels',
      JSON.stringify(agent.labels) === '{"support":""}',
      JSON.stringify(agent.labels),
    )
    check(
      'payload: description follows the redrafted brief',
      agent.meta?.description ===
        'Answer questions about the students and their counselors Keep every answer to one paragraph.',
      agent.meta?.description,
    )
  },
)

drive('a name already taken gets 2, and a handle that follows it moves with it', async page => {
  await page.raw.setViewportSize({ width: 1440, height: 900 })
  await page.open(url(), { until: tid('ag-grid') })
  await openCopilot(page)
  check('no banner on a fresh page', (await count(page, tid('copilot-banner'))) === 0)
  await step(page, 2)
  await page.raw.locator(input('name')).fill('Student Helper')
  await page.raw.waitForTimeout(200)
  check(
    'the derived handle skips the taken one',
    (await page.raw.locator(input('handle')).inputValue()) === 'student-helper-2',
  )
  await step(page, 3)
  await page.click(tid('copilot-field-model-select'), { until: '.p-select-option' })
  await page.raw
    .locator('.p-select-option', { hasText: /^mistral-small-latest$/ })
    .first()
    .click()
  await page.raw.waitForTimeout(250)
  await step(page, 7)
  check(
    'name gets 2',
    (await reviewValue(page, 'identity')).startsWith('Student Helper 2 · student-helper-2 ·'),
    await reviewValue(page, 'identity'),
  )
  check('no topics', (await reviewValue(page, 'knowledge')) === 'No topics attached')
  await page.click(tid('copilot-apply'))
  await page.raw.locator(tid('copilot-title')).waitFor({ state: 'detached', timeout: 20000 })
  await page.raw.waitForTimeout(1200)
  const banner = await text(page, tid('copilot-banner'))
  check(
    'banner names Student Helper 2',
    banner ===
      'Student Helper 2 created · Mistral mistral-small-latest · 3 guardrails · active · no tools.',
    banner,
  )
  const listed = api('GET', `/system/knowledge-bases/?projectID=${state().projectID}`)
  check(
    'still one knowledge base for the project',
    (listed.set || []).length === 1,
    String((listed.set || []).length),
  )
})

drive('the list view', async page => {
  await page.raw.setViewportSize({ width: 1440, height: 900 })
  await page.open(url(), { until: tid('ag-grid') })
  await page.click(tid('view-list'), { until: tid('ag-table') })
  check('a row per agent', (await count(page, '[data-test-id^="ag-row-"]')) === 3)
  await page.raw.waitForTimeout(300)
  await shot(page, '19-list')
  await page.click(tid('view-cards'), { until: tid('ag-grid') })
})

drive('a read-only version offers no New agent and no Co-pilot', async page => {
  await page.open(`/projects/${ACTIVE}/build/agents`, {
    until: `${tid('ag-grid')}, ${tid('ag-empty')}, ${tid('ag-failed')}`,
  })
  check('read-only note', (await count(page, tid('read-only-note'))) === 1)
  check('no Co-pilot button', (await count(page, tid('copilot-open'))) === 0)
  check('no New agent', (await count(page, tid('ag-new'))) === 0)
  check('no toolbar', (await count(page, tid('ag-toolbar'))) === 0)
})
