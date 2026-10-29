import { check, drive } from '../../drive.mjs'
import { checkDir } from './_state.mjs'
import { mkdirSync, readFileSync, writeFileSync } from 'node:fs'
import {
  api,
  applied,
  companionAt,
  forceNext,
  gone,
  holds,
  liveProject,
  moves,
  newInTab,
  newThenBack,
  next,
  openCompanion as open,
  pick,
  step,
  still,
  throwawayProject,
  valueIs,
} from './_shared.mjs'

// Build › Agents and companion flow 3.4, end to end on a throwaway draft
// project made through the API; the read-only check runs on the active CRM
// project (never written).

// The instance's one active LLM provider, by the name the picker shows; the
// models below are Mistral's, so it must be a Mistral provider.
const ACTIVE_PROVIDER = (() => {
  const set = api('GET', '/system/llm-providers/').set || []
  const active = set.filter(p => p.status === 'active' && !p.deletedAt)
  if (active.length !== 1 || active[0].provider !== 'mistral') {
    throw new Error(
      `agents.mjs needs exactly one active Mistral LLM provider; found ${active.map(p => `${p.meta?.short} (${p.provider})`).join(', ') || 'none'}`,
    )
  }
  return active[0]
})()
const PROVIDER = ACTIVE_PROVIDER.meta?.short || ACTIVE_PROVIDER.provider

const SP = checkDir()
mkdirSync(SP, { recursive: true })
const SHOTS = `${SP}/ag/shots`
const STATE = `${SP}/ag/agents.state.json`
const ACTIVE = liveProject(`Live ${Date.now().toString(36)}`).projectID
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
const title = page => text(page, tid('companion-title'))
const shot = (page, name) => page.raw.screenshot({ path: `${SHOTS}/${name}.png` })

const cardIds = page =>
  page.raw.evaluate(() =>
    [...document.querySelectorAll('[data-test-id^="ag-card-"]')]
      .map(e => e.getAttribute('data-test-id'))
      .filter(id => /^ag-card-\d+$/.test(id))
      .map(id => id.replace('ag-card-', '')),
  )
const inCard = (id, part) => `${tid(`ag-card-${id}`)} ${tid(`ag-card-${part}`)}`

drive('a new draft project is made through the API', async () => {
  const { projectID } = throwawayProject(
    NAME,
    'Advise students and the counselors who look after them',
  )
  check('the project exists', !!projectID, projectID)
  // Agents run only on providers the project switches on in Setup.
  api('PUT', `/system/projects/${projectID}/ai-providers`, {
    providers: [String(ACTIVE_PROVIDER.llmProviderID)],
  })
  save({ projectID })
})

drive('an empty Agents page; New agent makes an inactive, not invocable Agent 1', async page => {
  await page.raw.setViewportSize({ width: 1440, height: 900 })
  await page.open(url(), { until: tid('ag-empty') })
  check('empty text', (await text(page, tid('ag-empty'))).startsWith('No agents yet.'))
  check(
    'Companion offered in the toolbar',
    (await count(page, `${tid('ag-toolbar')} ${tid('companion-open')}`)) === 1,
  )
  check(
    'New agent in the toolbar while empty, none in the empty state',
    (await count(page, `${tid('ag-toolbar')} ${tid('ag-new')}`)) === 1 &&
      (await count(page, `${tid('ag-empty')} button`)) === 0,
  )
  await shot(page, '00-empty')
  const made = await newInTab(
    page,
    `${tid('ag-toolbar')} ${tid('ag-new')}`,
    'ag-new-dialog',
    {},
    /\/agentic\/\d+\/edit/,
  )
  check('the dialog offers Agent 1', made.defaultName === 'Agent 1', made.defaultName)
  check('Create opens its editor in a new tab', /\/agentic\/\d+\/edit/.test(made.url), made.url)
  await page.raw.locator(tid('ag-grid')).waitFor({ timeout: 10000 })
  const ids = await cardIds(page)
  check('one card', ids.length === 1, ids.join())
  const id = ids[0]
  save({ first: id })
  check('named Agent 1', (await text(page, inCard(id, 'name'))) === 'Agent 1')
  check('Inactive', (await text(page, inCard(id, 'status'))) === 'Inactive')
  check('Not invocable', (await text(page, inCard(id, 'invocable'))) === 'Not invocable')
  check(
    'no version chip: the topbar names the version',
    (await count(page, inCard(id, 'version'))) === 0,
  )
  check(
    'meta',
    (await text(page, inCard(id, 'meta'))) === 'No rules set · no tool grants',
    await text(page, inCard(id, 'meta')),
  )
  check('no description', (await text(page, inCard(id, 'description'))) === 'No description yet.')
  check(
    'toolbar now holds New agent then Companion',
    (await page.raw.locator(`${tid('ag-toolbar-actions')} > div > *`).count()) === 2,
  )
  await page.raw.locator(inCard(id, 'invocable')).hover()
  await page.raw
    .locator('.p-tooltip')
    .first()
    .waitFor({ timeout: 5000 })
    .catch(() => {})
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
  await gone(page, '.p-tooltip')
  await still(page)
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

const openCompanion = page => open(page, tid('ag-companion'))
const field = key => tid(`companion-field-${key}`)
const input = key => `${field(key)} input, ${field(key)} textarea`
const on = (id, state = 'on') => `${tid(id)}[data-state="${state}"]`
// Until the field `key` shows an error holding `want`.
const errorHas = (page, key, want) =>
  holds(page, ([sel, w]) => !!document.querySelector(sel)?.textContent.includes(w), [
    `${field(key)} ${tid('companion-field-error')}`,
    want,
  ])
// Until the companion's input `key` reads `value`.
const inputIs = (page, key, value) => valueIs(page, `${field(key)} input`, value)
const cardsUp = (page, n) =>
  holds(
    page,
    k =>
      [...document.querySelectorAll('[data-test-id^="ag-card-"]')].filter(e =>
        /^ag-card-\d+$/.test(e.getAttribute('data-test-id')),
      ).length === k,
    n,
  )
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
  await gone(page, '.p-select-overlay')
  return out
}
const reviewValue = (page, key) =>
  text(page, `${tid(`companion-review-row-${key}`)} ${tid('companion-review-value')}`)
const hint = page => text(page, tid('companion-hint'))

drive('two modules and a TAQ to offer', async page => {
  await page.raw.setViewportSize({ width: 1440, height: 900 })
  await page.open(url('dataLayer'), { until: tid('dl-empty') })
  await newThenBack(page, `${tid('dl-toolbar')} ${tid('dl-new')}`, 'dl-back', tid('dl-grid'))
  await newThenBack(page, tid('dl-new'), 'dl-back', tid('dl-grid'))
  await holds(page, () => document.querySelectorAll('[data-test-id="dl-card-name"]').length === 2)
  const modules = await page.raw.evaluate(() =>
    [...document.querySelectorAll('[data-test-id="dl-card-name"]')].map(e => e.textContent.trim()),
  )
  check('two modules', modules.join() === 'Module 1,Module 2', modules.join())
  const taq = api('POST', '/automation/ng-automation/', {
    projectID: state().projectID,
    handle: `sweep_${Date.now().toString(36)}`,
    meta: { short: 'Nightly sweep' },
    enabled: false,
  })
  check('a TAQ of the project', !!taq?.automationID)
  save({ taq: taq.automationID })
})

drive(
  'the Companion end to end: preset, identity, model, prompt, topics, access, review',
  async page => {
    await page.raw.setViewportSize({ width: 1440, height: 900 })
    await page.open(url(), { until: tid('ag-grid') })
    await openCompanion(page)
    check(
      'stage line',
      (await companionAt(page)) === 'STAGE 3.4 · AGENTS',
      await text(page, tid('companion-stage')),
    )
    check(
      'seven steps on the rail',
      (await count(page, '[data-test-id^="companion-step-"][data-state]')) === 7,
    )
    check('no Invocation step', !(await text(page, tid('companion'))).includes('Invocation'))
    check('step 1 title', (await title(page)) === 'What is this agent for?')
    check(
      'four presets, the first picked',
      (await count(page, '[data-test-id^="companion-preset-"]')) === 4 &&
        (await page.raw.locator(tid('companion-preset-answer')).getAttribute('data-state')) ===
          'on',
    )
    check(
      'iteration tag',
      (await text(page, tid('companion-preset-answer'))).includes('1 iteration'),
    )
    check('no idea chips', (await count(page, tid('companion-prompt-chip'))) === 0)
    check('no Suggest more anywhere', (await page.raw.getByText(/Suggest more/).count()) === 0)
    await shot(page, '10-purpose')

    // A preset seeds the later steps.
    await page.click(tid('companion-preset-lookup'), { until: on('companion-preset-lookup') })
    check(
      'Look things up picked',
      (await page.raw.locator(tid('companion-preset-lookup')).getAttribute('data-state')) === 'on',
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
    check(
      'with no model yet, the rail will not jump past step 3',
      (await page.raw.locator(tid('companion-step-6')).getAttribute('aria-disabled')) === 'true',
    )
    await step(page, 1)
    await page.click(tid('companion-preset-act'), { until: on('companion-preset-act') })
    await step(page, 3)
    check(
      'Act seeded 10 iterations and 2m',
      (await selectText(page, 'iterations')) === '10' &&
        (await selectText(page, 'timeout')) === '2m',
    )
    await step(page, 1)
    await page.raw
      .locator(tid('companion-prompt'))
      .fill('Answer questions about the students and their counselors')

    // Identity.
    await next(page)
    check('step 2 title', (await title(page)) === 'Name it')
    check('default name', (await page.raw.locator(input('name')).inputValue()) === 'Case Agent')
    check(
      'handle follows the name',
      (await page.raw.locator(input('handle')).inputValue()) === 'case_agent',
    )
    check(
      'description defaults to the brief',
      (await page.raw.locator(input('description')).inputValue()) ===
        'Answer questions about the students and their counselors',
    )
    check('status Active', (await selectText(page, 'status')) === 'Active')
    await page.raw.locator(input('name')).fill('Student Helper')
    await inputIs(page, 'handle', 'student_helper')
    check(
      'handle follows a new name',
      (await page.raw.locator(input('handle')).inputValue()) === 'student_helper',
    )
    await page.raw.locator(input('handle')).fill('1bad')
    await errorHas(page, 'handle', 'A handle starts with a letter')
    check(
      'an invalid handle errors',
      (await text(page, `${field('handle')} ${tid('companion-field-error')}`)).startsWith(
        'A handle starts with a letter',
      ),
    )
    await forceNext(page)
    check(
      'gate on the handle',
      (await hint(page)).startsWith('A handle starts with a letter') &&
        (await title(page)) === 'Name it',
    )
    await page.raw.locator(input('handle')).fill('Agent_1')
    await errorHas(page, 'handle', 'Another agent')
    check(
      'a taken handle errors',
      (await text(page, `${field('handle')} ${tid('companion-field-error')}`)) ===
        'Another agent of this project already has this handle.',
    )
    await page.raw.locator(input('handle')).fill('student_helper')
    await page.raw.locator(input('name')).fill('')
    await forceNext(page)
    check('gate on the name', (await hint(page)) === 'Give the agent a name.')
    await page.raw.locator(input('name')).fill('Student Helper')
    await page.raw.locator(`${tid('companion-field-labels-tags-input')}`).fill('support')
    await page.raw.keyboard.press('Enter')
    await valueIs(page, tid('companion-field-labels-tags-input'), '')
    await still(page)
    await shot(page, '11-identity')

    // Execution.
    await next(page)
    check('step 3 title', (await title(page)) === 'Provider, model and ceilings')
    check(
      'blurb no longer names Foundation',
      !(await text(page, tid('companion-blurb'))).includes('Foundation'),
    )
    const provider = await selectText(page, 'providerID')
    check('the sole active provider is picked', provider === PROVIDER, provider)
    await forceNext(page)
    check(
      'gate until a model is chosen',
      (await hint(page)) === 'Choose the model this agent runs.',
    )
    check(
      'the rail locks the steps past it',
      (await page.raw.locator(tid('companion-step-5')).getAttribute('aria-disabled')) === 'true',
    )
    await page.raw.locator(tid('companion-step-5')).click({ force: true })
    check(
      'a locked rail step stays on step 3',
      (await title(page)) === 'Provider, model and ceilings',
      await title(page),
    )
    await page.click(tid('companion-field-model-select'), { until: '.p-select-option' })
    const models = await page.raw.locator('.p-select-option').count()
    check('models come from the provider', models > 3, String(models))
    await page.raw
      .locator('.p-select-option', { hasText: /^mistral-small-latest$/ })
      .first()
      .click()
    await gone(page, '.p-select-overlay')
    check(
      'model picked',
      (await text(page, `${tid('companion-field-model-select')} .p-select-label`)) ===
        'mistral-small-latest',
    )
    await pick(page, `${field('outputTokens')} ${tid('companion-field-select')}`, '1,000')
    await shot(page, '12-execution')

    // Behaviour.
    await next(page)
    check('step 4 title', (await title(page)) === 'The system prompt')
    const prompt = await page.raw.locator(tid('companion-draft-text')).inputValue()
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
      (await text(page, tid('companion-draft-meta'))).endsWith('· 3 rules'),
      await text(page, tid('companion-draft-meta')),
    )
    check(
      'Act preset guardrails on',
      (await page.raw
        .locator(tid('companion-suggestion-irreversible'))
        .getAttribute('data-state')) === 'on',
    )
    await page.click(
      `${tid('companion-suggestion-irreversible')} ${tid('companion-suggestion-toggle')}`,
      { until: on('companion-suggestion-irreversible', 'off') },
    )
    await page.click(
      `${tid('companion-suggestion-identify')} ${tid('companion-suggestion-toggle')}`,
      {
        until: on('companion-suggestion-identify'),
      },
    )
    check(
      'one removed, one added',
      (await page.raw
        .locator(tid('companion-suggestion-irreversible'))
        .getAttribute('data-state')) === 'off' &&
        (await page.raw
          .locator(tid('companion-suggestion-identify'))
          .getAttribute('data-state')) === 'on',
    )
    check(
      'still 3 guardrails',
      (await text(page, tid('companion-draft-meta'))).endsWith('· 3 rules'),
    )
    await page.raw.locator(tid('companion-revise')).fill('Keep every answer to one paragraph.')
    await page.click(tid('companion-redraft'), { settle: 0 })
    await valueIs(page, tid('companion-revise'), '')
    const redrafted = await page.raw.locator(tid('companion-draft-text')).inputValue()
    check(
      'redraft folds the revision into the brief',
      redrafted.includes(
        '- Answer questions about the students and their counselors Keep every answer to one paragraph.',
      ),
      redrafted,
    )
    check(
      'revise box cleared',
      (await page.raw.locator(tid('companion-revise')).inputValue()) === '',
    )
    await page.raw
      .locator(tid('companion-draft-text'))
      .fill(`${redrafted}\nAlways name the record you used.`)
    await page.raw.locator(tid('companion-title')).scrollIntoViewIfNeeded()
    await still(page)
    await shot(page, '13-behaviour')

    // Knowledge.
    await next(page)
    check('step 5 title', (await title(page)) === 'What it knows')
    check('one card per module', (await count(page, '[data-test-id^="companion-card-"]')) === 2)
    check('count 0 of 2', (await text(page, tid('companion-cards-count'))) === '0 of 2')
    check(
      'no System context card',
      !(await text(page, tid('companion'))).includes('System context'),
    )
    check(
      'platform context note',
      (await text(page, tid('companion-cards-note'))).includes(
        'is added by @Human itself whenever the agent is granted tools',
      ),
    )
    await page.raw.locator('[data-test-id^="companion-card-"]').nth(0).click()
    await page.raw.locator('[data-test-id^="companion-card-"]').nth(1).click()
    await holds(
      page,
      sel => document.querySelector(sel)?.textContent.trim() === '2 of 2',
      tid('companion-cards-count'),
    )
    check('count 2 of 2', (await text(page, tid('companion-cards-count'))) === '2 of 2')
    await shot(page, '14-knowledge')

    // Access.
    await next(page)
    check('step 6 title', (await title(page)) === 'What it may reach')
    check('a workflow can be granted beside the TAQ', (await count(page, field('workflow'))) === 1)
    check(
      'confirmation note under tools',
      (await text(page, field('tools'))).includes('a write that needs confirmation is refused'),
    )
    await pick(
      page,
      `${field('tools')} ${tid('companion-field-select')}`,
      'Read and write, no confirmation',
    )
    await pick(
      page,
      `${field('worksIn')} ${tid('companion-field-select')}`,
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
    const states = await optionStates(page, `${field('tools')} ${tid('companion-field-select')}`)
    check(
      'write levels disabled',
      states
        .filter(s => s[1])
        .map(s => s[0])
        .join('|') === 'Read and write, with confirmation|Read and write, no confirmation',
      JSON.stringify(states),
    )
    await pick(page, `${field('taq')} ${tid('companion-field-select')}`, 'Nightly sweep')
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
        'Student Helper · student_helper · active · support',
      await reviewValue(page, 'identity'),
    )
    check(
      'execution',
      (await reviewValue(page, 'execution')) ===
        `${PROVIDER} · mistral-small-latest · temperature 0.2`,
      await reviewValue(page, 'execution'),
    )
    check(
      'ceilings',
      (await reviewValue(page, 'ceilings')) ===
        '10 iterations · 50,000 tokens · 1,000 per reply · 2m',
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
        'Read-only — may look records up · this project, read-only · TAQ: Nightly sweep · Workflow: None',
      await reviewValue(page, 'access'),
    )
    check('apply button', (await text(page, tid('companion-apply'))) === 'Create the agent')
    await shot(page, '16-review')
    await moves(page, tid('companion-review-edit-3'), { nth: 0 })
    check(
      'Edit on execution goes to step 3',
      (await title(page)) === 'Provider, model and ceilings',
    )
    await step(page, 7)
    await moves(page, tid('companion-review-edit-5'), { nth: 0 })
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
    await page.click(tid('companion-apply'), { until: tid('companion-hint') })
    check('Companion stays open', (await count(page, tid('companion-title'))) === 1)
    const h = await hint(page)
    check(
      'hint names what went through',
      h ===
        "Applied: Create the knowledge base of Student Helper's topics. Stopped at: Create the agent Student Helper — Refused by the drive suite. Nothing after it was tried, and your choices are kept.",
      h,
    )
    check('one knowledge base made', kbPosts === 1, String(kbPosts))
    await still(page)
    await shot(page, '17-apply-failed')
    await applied(page)
    await cardsUp(page, 2)
    await page.raw.unroute(/\/system\/agents\/?(\?.*)?$/)
    check('the retry made no second knowledge base', kbPosts === 1, String(kbPosts))
    check('two agent creates in all', agentPosts === 2, String(agentPosts))
    const banner = await text(page, tid('companion-banner'))
    check(
      'banner',
      banner ===
        `Student Helper created · ${PROVIDER} mistral-small-latest · 3 rules · active · tools granted.`,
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
      (await text(page, inCard(created, 'meta'))) === '3 rules · tools granted',
      await text(page, inCard(created, 'meta')),
    )
    await still(page)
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
      kb.handle?.startsWith('student_helper_topics') && kb.title === 'Student Helper topics',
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
      JSON.stringify(
        agent.access?.tools
          ?.filter(g => g.group)
          .map(g => [g.group, g.maxRisk, g.permission || '']),
      ) === JSON.stringify([['usage', 'read', '']]),
      JSON.stringify(agent.access?.tools),
    )
    check(
      'payload: the TAQ granted as its tool, always',
      agent.access?.tools?.some(g => g.name === `taq_${state().taq}` && g.permission === 'always'),
      JSON.stringify(agent.access?.tools),
    )
    check(
      'payload: limits',
      agent.execution?.limits?.maxIterations === 10 &&
        agent.execution.limits.outputTokens === 1000 &&
        agent.execution.limits.budget === 50000 &&
        agent.execution.limits.timeout === '2m' &&
        agent.execution.limits.softLimitRatio === 0.8,
      JSON.stringify(agent.execution?.limits),
    )
    check(
      'payload: rules are rule lines',
      (agent.behavior?.rules || []).length === 3 &&
        agent.behavior.rules[2] ===
          'Say that you are an AI agent the first time you reply in a conversation.',
      JSON.stringify(agent.behavior?.rules),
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
  await openCompanion(page)
  check('no banner on a fresh page', (await count(page, tid('companion-banner'))) === 0)
  await step(page, 2)
  await page.raw.locator(input('name')).fill('Student Helper')
  await inputIs(page, 'handle', 'student_helper_2')
  check(
    'the derived handle skips the taken one',
    (await page.raw.locator(input('handle')).inputValue()) === 'student_helper_2',
  )
  await step(page, 3)
  await page.click(tid('companion-field-model-select'), { until: '.p-select-option' })
  await page.raw
    .locator('.p-select-option', { hasText: /^mistral-small-latest$/ })
    .first()
    .click()
  await gone(page, '.p-select-overlay')
  await step(page, 7)
  check(
    'name gets 2',
    (await reviewValue(page, 'identity')).startsWith('Student Helper 2 · student_helper_2 ·'),
    await reviewValue(page, 'identity'),
  )
  check('no topics', (await reviewValue(page, 'knowledge')) === 'No topics attached')
  await applied(page)
  const banner = await text(page, tid('companion-banner'))
  check(
    'banner names Student Helper 2',
    banner ===
      `Student Helper 2 created · ${PROVIDER} mistral-small-latest · 3 rules · active · no tools.`,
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
  await still(page)
  await shot(page, '19-list')
  await page.click(tid('view-cards'), { until: tid('ag-grid') })
})

drive('a read-only version offers no New agent and no Companion', async page => {
  await page.open(`/projects/${ACTIVE}/build/agents`, {
    until: `${tid('ag-grid')}, ${tid('ag-empty')}, ${tid('ag-failed')}`,
  })
  check('read-only note', (await count(page, tid('read-only-note'))) === 1)
  check('no Companion button', (await count(page, tid('companion-open'))) === 0)
  check('no New agent', (await count(page, tid('ag-new'))) === 0)
  check(
    'the toolbar keeps only the search',
    (await count(page, `${tid('ag-toolbar-actions')} button`)) === 0,
  )
})
