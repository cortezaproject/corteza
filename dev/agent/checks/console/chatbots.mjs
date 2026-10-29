import { check, drive } from '../../drive.mjs'
import { checkDir } from './_state.mjs'
import { mkdirSync, readFileSync, writeFileSync } from 'node:fs'
import {
  addRow,
  api,
  applied,
  companionAt,
  forceNext,
  gone,
  holds,
  liveProject,
  moves,
  newInTab,
  next,
  openCompanion as open,
  pick,
  step,
  still,
  throwawayProject,
  valueIs,
  suiteUser,
} from './_shared.mjs'

// Build › Chatbots and companion flow 3.5, end to end on a throwaway draft
// project made through the API; the read-only check runs on the active CRM
// project (never written).
const SP = checkDir()
mkdirSync(SP, { recursive: true })
const SHOTS = `${SP}/cb/shots`
const STATE = `${SP}/cb/chatbots.state.json`
const ACTIVE = liveProject(`Live ${Date.now().toString(36)}`).projectID
const NAME = `Chatbots drive ${Date.now().toString(36)}`
// Hue strokes, as lib/vue's utils/hues names them.
const STROKES = {
  violet: '#6d31d6',
  indigo: '#4f46e5',
  teal: '#0d9488',
  orange: '#e07b2f',
  red: '#e6413a',
  rose: '#c0301f',
  blue: '#1f6feb',
  purple: '#7c3aed',
  emerald: '#0f9d7a',
  green: '#0f7a4a',
  amber: '#b4530a',
  slate: '#16232e',
  gray: '#5e6772',
}
mkdirSync(SHOTS, { recursive: true })

const tid = id => `[data-test-id="${id}"]`
// JSON with object keys sorted, so key order the store chose does not count.
const canon = v =>
  JSON.stringify(v, (k, x) =>
    x && typeof x === 'object' && !Array.isArray(x)
      ? Object.fromEntries(Object.entries(x).sort(([a], [b]) => a.localeCompare(b)))
      : x,
  )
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
const url = section => `/projects/${state().projectID}/build/${section || 'chatbots'}`
const title = page => text(page, tid('companion-title'))
const shot = (page, name) => page.raw.screenshot({ path: `${SHOTS}/${name}.png` })

const cardIds = page =>
  page.raw.evaluate(() =>
    [...document.querySelectorAll('[data-test-id^="cb-card-"]')]
      .map(e => e.getAttribute('data-test-id'))
      .filter(id => /^cb-card-\d+$/.test(id))
      .map(id => id.replace('cb-card-', '')),
  )
const inCard = (id, part) => `${tid(`cb-card-${id}`)} ${tid(`cb-card-${part}`)}`

const openCompanion = page => open(page, tid('cb-companion'))
const field = key => tid(`companion-field-${key}`)
const input = key => `${field(key)} input, ${field(key)} textarea`
const on = id => `${tid(id)}[data-state="on"]`
// Until the field `key` shows an error holding `want`.
const errorHas = (page, key, want) =>
  holds(page, ([sel, w]) => !!document.querySelector(sel)?.textContent.includes(w), [
    `${field(key)} ${tid('companion-field-error')}`,
    want,
  ])
const cardsUp = (page, n) =>
  holds(
    page,
    k =>
      [...document.querySelectorAll('[data-test-id^="cb-card-"]')].filter(e =>
        /^cb-card-\d+$/.test(e.getAttribute('data-test-id')),
      ).length === k,
    n,
  )
const journeyRows = (page, n) =>
  holds(
    page,
    k =>
      [...document.querySelectorAll('[data-test-id]')].filter(e =>
        /^companion-journey-\d+$/.test(e.getAttribute('data-test-id')),
      ).length === k,
    n,
  )
const pickField = (page, key, label) =>
  pick(page, `${field(key)} ${tid('companion-field-select')}`, label)
const selectText = async (page, key) => text(page, `${field(key)} .p-select-label`)
const reviewValue = (page, key) =>
  text(page, `${tid(`companion-review-row-${key}`)} ${tid('companion-review-value')}`)
const hint = page => text(page, tid('companion-hint'))
const row = i => tid(`companion-journey-${i}`)
const rowNames = page =>
  page.raw.evaluate(() =>
    [...document.querySelectorAll('[data-test-id]')]
      .filter(e => /^companion-journey-\d+$/.test(e.getAttribute('data-test-id')))
      .map(e => [
        e.querySelector('[data-test-id="companion-journey-name"]').value,
        e
          .querySelector('[data-test-id="companion-journey-type"] .p-select-label')
          ?.textContent.trim(),
      ]),
  )
const addStep = (page, name) => addRow(page, 'companion-journey-add', name)
// A super-admin (the dev agent) and a platform user holding no role at all.
const ADMIN = 'Dev Agent'
const PLAIN = suiteUser()
const ADMIN_WARNING =
  "Visitors to the website would see whatever Dev Agent (local tooling) can see — including other projects' data. Pick an account that only holds this project's end-user roles."
const ADMIN_NOTE = 'No such account yet? Create a low-access one in Build › End-users.'
const pickRunAs = async (page, name) => {
  await page.click(`${field('runAs')} .p-select`, { until: '.p-select-option' })
  await page.raw.locator('.p-select-filter').fill(name)
  await page.raw.locator('.p-select-option', { hasText: name }).first().click()
  await gone(page, '.p-select-overlay')
}
const warningShown = page => count(page, tid('companion-fields-warning'))
const addFormField = (page, i, label) => addRow(page, 'companion-journey-field-add', label, row(i))

drive('a new draft project is made through the API', async () => {
  const { projectID } = throwawayProject(NAME, 'Answer customers about their orders')
  check('the project exists', !!projectID, projectID)
  save({ projectID })
})

drive('an empty Chatbots page; New chatbot makes a disabled, unreachable Chatbot 1', async page => {
  await page.raw.setViewportSize({ width: 1440, height: 900 })
  await page.open(url(), { until: tid('cb-empty') })
  check('empty text', (await text(page, tid('cb-empty'))).startsWith('No chatbots yet.'))
  check(
    'Companion offered in the toolbar',
    (await count(page, `${tid('cb-toolbar')} ${tid('companion-open')}`)) === 1,
  )
  check(
    'New chatbot in the toolbar while empty, none in the empty state',
    (await count(page, `${tid('cb-toolbar')} ${tid('cb-new')}`)) === 1 &&
      (await count(page, `${tid('cb-empty')} button`)) === 0,
  )
  check('no dashed create card', (await count(page, '.border-dashed')) === 0)
  await shot(page, '00-empty')
  const made = await newInTab(
    page,
    `${tid('cb-toolbar')} ${tid('cb-new')}`,
    'cb-new-dialog',
    { description: 'Answers front-desk questions' },
    /\/chatbot\/\d+\/edit/,
  )
  check('the dialog offers Chatbot 1', made.defaultName === 'Chatbot 1', made.defaultName)
  check('Create opens its editor in a new tab', /\/chatbot\/\d+\/edit/.test(made.url), made.url)
  await page.raw.locator(tid('cb-grid')).waitFor({ timeout: 10000 })
  const ids = await cardIds(page)
  check('one card', ids.length === 1, ids.join())
  const id = ids[0]
  save({ first: id })
  check('named Chatbot 1', (await text(page, inCard(id, 'name'))) === 'Chatbot 1')
  check(
    'the card shows its description',
    (await text(page, inCard(id, 'description'))) === 'Answers front-desk questions',
  )
  check(
    'stored with it',
    api('GET', `/system/chatbots/${id}`).description === 'Answers front-desk questions',
  )
  check(
    'kind',
    (await text(page, inCard(id, 'kind'))) === 'Chatbot · no journey yet',
    await text(page, inCard(id, 'kind')),
  )
  check('Disabled', (await text(page, inCard(id, 'status'))) === 'Disabled')
  check(
    'excerpt',
    (await text(page, inCard(id, 'excerpt'))) ===
      'No journey configured yet — it answers nothing until one is set.',
  )
  check('No handoff', (await text(page, inCard(id, 'handoff'))) === 'No handoff')
  check(
    'no version chip: the topbar names the version',
    (await count(page, inCard(id, 'version'))) === 0,
  )
  check(
    'meta',
    (await text(page, inCard(id, 'meta'))) === 'No agent bound · not reachable',
    await text(page, inCard(id, 'meta')),
  )
  check(
    'counts',
    (await text(page, tid('cb-counts'))) === '1 chatbot · 0 enabled',
    await text(page, tid('cb-counts')),
  )
  check(
    'toolbar now holds New chatbot then Companion',
    (await page.raw.locator(`${tid('cb-toolbar-actions')} button`).count()) === 2,
  )
  await page.raw.locator(inCard(id, 'meta')).hover()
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
    'tooltip names what is missing',
    (tip || '').trim() ===
      'Not reachable: It is disabled. No site is allowed to load it. Its journey has no steps.',
    tip,
  )
  await page.raw.mouse.move(0, 0)
  await gone(page, '.p-tooltip')
  await still(page)
  await shot(page, '01-page')
  const stored = api('GET', `/system/chatbots/${id}`)
  check(
    'stored disabled, with a handle and the launcher icon shown',
    stored.enabled === false &&
      stored.handle === 'chatbot_1' &&
      stored.styling?.launcher?.iconVisible === true,
    JSON.stringify({
      enabled: stored.enabled,
      handle: stored.handle,
      launcher: stored.styling?.launcher,
    }),
  )
  const seen = []
  const popup = page.raw.context().waitForEvent('page', { timeout: 8000 })
  await page.raw.locator(tid(`cb-card-${id}`)).click()
  const editor = await popup
  editor.on('framenavigated', f => seen.push(f.url()))
  await editor.waitForURL(/\/chatbot\/\d+\/edit/, { timeout: 20000 }).catch(() => {})
  seen.push(editor.url())
  check(
    'the card opens the chatbot editor in a new tab',
    seen.some(u => u.includes(`/chatbot/${id}/edit`)),
    seen.join(' '),
  )
  await editor.close()
})

drive('with no agent in the project, a Conversation step cannot go on', async page => {
  await page.raw.setViewportSize({ width: 1440, height: 900 })
  await page.open(url(), { until: tid('cb-grid') })
  await openCompanion(page)
  await step(page, 4)
  check('step 4 title', (await title(page)) === 'The conversation')
  check(
    'no-agents note',
    (await text(page, tid('companion-fields-note'))).startsWith('This project has no agents yet'),
  )
  await forceNext(page)
  check(
    'gated',
    (await hint(page)) ===
      "Create an agent in Build › Agents first, or change the Conversation step's type." &&
      (await title(page)) === 'The conversation',
    await hint(page),
  )
  await shot(page, '02-no-agents')
})

drive('an agent and a TAQ to offer', async page => {
  const agent = api('POST', '/system/agents', {
    projectID: state().projectID,
    handle: `orders_${Date.now().toString(36)}`,
    status: 'active',
    meta: { short: 'Order Agent' },
  })
  check('an agent of the project', !!agent?.agentID, JSON.stringify(agent).slice(0, 200))
  // A handoff hook runs as its TAQ's user.
  const me = (api('GET', '/system/users/?handle=agent_dev').set || [])[0]
  const taq = api('POST', '/automation/ng-automation/', {
    projectID: state().projectID,
    handle: `open_case_${Date.now().toString(36)}`,
    meta: { short: 'Open a case' },
    enabled: false,
    runAs: String(me?.userID || ''),
  })
  check('a TAQ of the project', !!taq?.automationID)
  save({ agent: agent.agentID, taq: taq.automationID })
})

drive(
  'the Companion end to end: preset, identity, journey, conversation, handoff, styling, review',
  async page => {
    await page.raw.setViewportSize({ width: 1440, height: 900 })
    await page.open(url(), { until: tid('cb-grid') })
    await openCompanion(page)
    check(
      'stage line',
      (await companionAt(page)) === 'STAGE 3.5 · CHATBOTS',
      await text(page, tid('companion-stage')),
    )
    check(
      'seven steps on the rail',
      (await count(page, '[data-test-id^="companion-step-"][data-state]')) === 7,
    )
    check('step 1 title', (await title(page)) === 'What is this chatbot for?')
    check(
      'four presets, the first picked',
      (await count(page, '[data-test-id^="companion-preset-"]')) === 4 &&
        (await page.raw.locator(tid('companion-preset-answer')).getAttribute('data-state')) ===
          'on',
    )
    check('step tag', (await text(page, tid('companion-preset-qualify'))).includes('3 steps'))
    check('no idea chips', (await count(page, tid('companion-prompt-chip'))) === 0)
    check('no Suggest more anywhere', (await page.raw.getByText(/Suggest more/).count()) === 0)
    await shot(page, '10-purpose')

    // A preset seeds the journey, the TTL and the handoff.
    await page.click(tid('companion-preset-announce'), { until: on('companion-preset-announce') })
    await step(page, 2)
    check(
      'Announce seeds 24h',
      (await selectText(page, 'ttl')) === '24h',
      await selectText(page, 'ttl'),
    )
    check(
      'Announce names Notice bot',
      (await page.raw.locator(input('name')).inputValue()) === 'Notice bot',
    )
    await step(page, 3)
    check(
      'Announce seeds Message, Form',
      JSON.stringify(await rowNames(page)) ===
        JSON.stringify([
          ['Announcement', 'Message'],
          ['Confirm', 'Form'],
        ]),
      JSON.stringify(await rowNames(page)),
    )
    check(
      'the rail will not jump past a step whose gate is shut',
      (await page.raw.locator(tid('companion-step-4')).getAttribute('aria-disabled')) === 'true',
    )
    await step(page, 1)
    await page.click(tid('companion-preset-qualify'), { until: on('companion-preset-qualify') })
    await page.raw.locator(tid('companion-prompt')).fill('Answer customers about their orders')

    // Identity.
    await next(page)
    check('step 2 title', (await title(page)) === 'Name it and set the widget')
    check('default name', (await page.raw.locator(input('name')).inputValue()) === 'Front desk')
    check(
      'handle follows the name',
      (await page.raw.locator(input('handle')).inputValue()) === 'front_desk',
    )
    check('Qualify seeds 2h', (await selectText(page, 'ttl')) === '2h')
    check('enabled on save', (await selectText(page, 'enabled')) === 'Enabled on save')
    check(
      'origins default None yet',
      (await selectText(page, 'origins')) === 'None yet — add them later',
    )
    check(
      'origins hint says none refuses every site',
      (await text(page, field('origins'))).includes('With none, the widget refuses every site'),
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
        (await title(page)) === 'Name it and set the widget',
    )
    await page.raw.locator(input('handle')).fill('Chatbot_1')
    await errorHas(page, 'handle', 'Another chatbot')
    check(
      'a taken handle errors',
      (await text(page, `${field('handle')} ${tid('companion-field-error')}`)) ===
        'Another chatbot of this project already has this handle.',
    )
    await page.raw.locator(input('handle')).fill('front_desk')
    await page.raw.locator(input('name')).fill('')
    await forceNext(page)
    check('gate on the name', (await hint(page)) === 'Give the chatbot a name.')
    await page.raw.locator(input('name')).fill('Front desk')
    await pickField(page, 'ttl', '8h')
    await pickField(page, 'origins', 'These sites')
    check('a sites field appears', (await count(page, field('originList'))) === 1)
    await forceNext(page)
    check(
      'gate on no sites',
      (await hint(page)) === 'Add at least one site, or choose another option for allowed origins.',
      await hint(page),
    )
    await page.raw
      .locator(tid('companion-field-originList-tags-input'))
      .fill('shop.example.com/cart')
    await page.raw.keyboard.press('Enter')
    await errorHas(page, 'originList', 'Not an origin')
    check(
      'a site with a path errors',
      (await text(page, `${field('originList')} ${tid('companion-field-error')}`)) ===
        'Not an origin: shop.example.com/cart. Write each one as https://host, with no path.',
      await text(page, `${field('originList')} ${tid('companion-field-error')}`),
    )
    await forceNext(page)
    check(
      'gate on a bad site',
      (await hint(page)).startsWith('Not an origin: shop.example.com/cart'),
    )
    await page.raw
      .locator(`${tid('companion-field-originList-tags')} .p-chip-remove-icon`)
      .first()
      .click()
    await page.raw.locator(tid('companion-field-originList-tags-input')).fill('Shop.Example.com')
    await page.raw.keyboard.press('Enter')
    await holds(
      page,
      sel =>
        document.querySelector(sel)?.textContent.replace(/\s+/g, ' ').trim() ===
        'https://shop.example.com',
      tid('companion-field-originList-tags'),
    )
    check(
      'a bare domain is written as its https origin',
      (await text(page, tid('companion-field-originList-tags'))) === 'https://shop.example.com',
      await text(page, tid('companion-field-originList-tags')),
    )
    check(
      'no origin error left',
      (await count(page, `${field('originList')} ${tid('companion-field-error')}`)) === 0,
    )
    await shot(page, '11-identity')

    // Journey.
    await next(page)
    check('step 3 title', (await title(page)) === 'The journey')
    check(
      'Qualify seeds three steps',
      JSON.stringify(await rowNames(page)) ===
        JSON.stringify([
          ['Welcome', 'Message'],
          ['Your details', 'Form'],
          ['Conversation', 'Conversation'],
        ]),
      JSON.stringify(await rowNames(page)),
    )
    check(
      'a message box under the Message step',
      (await count(page, `${row(0)} ${tid('companion-journey-message')}`)) === 1,
    )
    check(
      'a field list under the Form step',
      (await count(page, `${row(1)} ${tid('companion-journey-field-add-input')}`)) === 1,
    )
    check(
      'the form button reads Continue',
      (await page.raw.locator(`${row(1)} ${tid('companion-journey-submit')}`).inputValue()) ===
        'Continue',
    )
    check('no Suggest more steps', (await page.raw.getByText(/Suggest more/).count()) === 0)
    await shot(page, '12-journey-empty')
    await forceNext(page)
    check(
      'gate on an empty message',
      (await hint(page)) === 'Step 1 is a Message with no text yet — write what it says.',
      await hint(page),
    )
    await page.raw
      .locator(`${row(0)} ${tid('companion-journey-message')}`)
      .fill('Hello! We answer within one working day.')
    await forceNext(page)
    check(
      'gate on a form without fields',
      (await hint(page)) === 'Step 2 is a Form with no fields yet — add what it asks.',
      await hint(page),
    )
    await addFormField(page, 1, 'Email address')
    await addFormField(page, 1, 'Order number')
    check(
      'two fields',
      (await count(page, `${row(1)} ${tid('companion-journey-field-label')}`)) === 2,
    )
    await pick(
      page,
      `${row(1)} ${tid('companion-journey-field-0')} ${tid('companion-journey-field-type')}`,
      'Email',
    )
    await page.raw
      .locator(
        `${row(1)} ${tid('companion-journey-field-0')} ${tid('companion-journey-field-required')}`,
      )
      .click()
    await holds(
      page,
      sel => !!document.querySelector(sel)?.classList.contains('p-toggleswitch-checked'),
      `${row(1)} ${tid('companion-journey-field-0')} ${tid('companion-journey-field-required')}`,
    )
    await addStep(page, 'Closing message')
    await addStep(page, 'Live chat')
    const added = await rowNames(page)
    check(
      'added steps get a guessed type',
      JSON.stringify(added.slice(3)) ===
        JSON.stringify([
          ['Closing message', 'Message'],
          ['Live chat', 'Conversation'],
        ]),
      JSON.stringify(added),
    )
    await page.raw.locator(`${row(4)} ${tid('companion-journey-delete')}`).click()
    await page.raw.locator(`${row(3)} ${tid('companion-journey-delete')}`).click()
    await journeyRows(page, 3)
    check('back to three steps', (await rowNames(page)).length === 3)
    await page.raw.locator(tid('companion-title')).scrollIntoViewIfNeeded()
    await shot(page, '13-journey')

    // Conversation.
    await next(page)
    check('step 4 title', (await title(page)) === 'The conversation')
    check(
      'blurb names runs-as, not a service account',
      !(await text(page, tid('companion-blurb'))).includes('service account') &&
        (await text(page, tid('companion-blurb'))).includes(
          'the permissions of the person it runs as',
        ),
    )
    check(
      'the project agent is picked',
      (await selectText(page, 'agentID')) === 'Order Agent',
      await selectText(page, 'agentID'),
    )
    const nobody = await text(page, `${field('runAs')} .p-select-label`)
    check('runs as nobody by default', !/Dev Agent/.test(nobody), nobody)
    check(
      'runs-as hint',
      (await text(page, field('runAs'))).includes(
        "The agent answers with this person's permissions. Nobody is chosen for you",
      ),
    )
    check(
      'no initial prompt, no typing indicator',
      !(await text(page, tid('companion'))).match(/Initial prompt|Typing indicator/i),
    )
    check('no warning while nobody is picked', (await warningShown(page)) === 0)
    await forceNext(page)
    check(
      'gate on no runs-as',
      (await hint(page)) === 'Choose the person the agent runs as.',
      await hint(page),
    )
    await pickRunAs(page, ADMIN)
    await page.raw.locator(tid('companion-fields-warning')).waitFor({ timeout: 5000 })
    check(
      'a super-admin runs-as is warned about',
      (await text(page, tid('companion-fields-warning-text'))) === ADMIN_WARNING &&
        (await text(page, tid('companion-fields-warning-note'))) === ADMIN_NOTE,
      await text(page, tid('companion-fields-warning')),
    )
    await page.raw.locator(input('placeholder')).fill('Ask about your order')
    await pickField(page, 'before', 'Open a case')
    check('before automation picked', (await selectText(page, 'before')) === 'Open a case')
    await shot(page, '14-conversation')

    // Handoff.
    await next(page)
    check('step 5 title', (await title(page)) === 'The route to a person')
    check(
      'Qualify seeds handoff on',
      (await selectText(page, 'handoff')) === 'Show the “Talk to human” button',
    )
    check(
      'inbox note',
      (await text(page, tid('companion-fields-note'))) ===
        "Requests land in this chatbot's sessions inbox, for the people allowed to manage its handoffs.",
    )
    await pickField(page, 'onRequested', 'Open a case')
    await shot(page, '15-handoff')

    // Styling.
    await next(page)
    check('step 6 title', (await title(page)) === 'The widget')
    check(
      'title follows the name',
      (await page.raw.locator(input('title')).inputValue()) === 'Front desk',
    )
    check(
      'palette Project ink on white',
      (await selectText(page, 'palette')) === 'Project ink on white',
    )
    await pickField(page, 'heading', '18 px')
    await pickField(page, 'position', 'Bottom left')
    await pickField(page, 'startOpen', 'Open')
    await shot(page, '16-styling')

    // Review.
    await next(page)
    check('step 7 title', (await title(page)) === 'Create the chatbot')
    check(
      'purpose',
      (await reviewValue(page, 'purpose')) ===
        'Qualify, then hand to a human · Answer customers about their orders',
      await reviewValue(page, 'purpose'),
    )
    check(
      'identity',
      (await reviewValue(page, 'identity')) === 'Front desk · front_desk · enabled',
      await reviewValue(page, 'identity'),
    )
    check(
      'widget',
      (await reviewValue(page, 'widget')) === 'Session 8h · origins: https://shop.example.com',
      await reviewValue(page, 'widget'),
    )
    check(
      'journey',
      (await reviewValue(page, 'journey')) ===
        '1. Welcome (Message: “Hello! We answer within one working day.”) → 2. Your details (Form: Email address, Order number · Continue) → 3. Conversation (Conversation)',
      await reviewValue(page, 'journey'),
    )
    check(
      'conversation',
      /^Order Agent · runs as .*Dev Agent.* · “Ask about your order” · before: Open a case · after: None$/.test(
        await reviewValue(page, 'conversation'),
      ),
      await reviewValue(page, 'conversation'),
    )
    check(
      'handoff',
      (await reviewValue(page, 'handoff')) ===
        'Talk to human, on every step · requested: Open a case · accepted: None',
      await reviewValue(page, 'handoff'),
    )
    check(
      'the review warns about the super-admin',
      (await reviewValue(page, 'runAsAdmin')) === `${ADMIN_WARNING} ${ADMIN_NOTE}` &&
        (await count(page, `${tid('companion-review-row-runAsAdmin')} [data-warn]`)) === 1,
      await reviewValue(page, 'runAsAdmin'),
    )
    await shot(page, '17-review-admin')
    await moves(page, tid('companion-review-edit-4'), { nth: 0 })
    check('Edit on the conversation goes to step 4', (await title(page)) === 'The conversation')
    await pickRunAs(page, PLAIN.name)
    await gone(page, tid('companion-fields-warning'))
    check('no warning for an account without roles', (await warningShown(page)) === 0)
    await step(page, 7)
    check(
      'no warning row in the review',
      (await count(page, tid('companion-review-row-runAsAdmin'))) === 0,
    )
    check(
      'styling',
      (await reviewValue(page, 'styling')) ===
        'Front desk · project ink on white · 18/14 px · circle launcher 56 px, bottom left · starts open',
      await reviewValue(page, 'styling'),
    )
    check('apply button', (await text(page, tid('companion-apply'))) === 'Create the chatbot')
    await shot(page, '17-review')
    await moves(page, tid('companion-review-edit-3'), { nth: 0 })
    check('Edit on the journey goes to step 3', (await title(page)) === 'The journey')
    await step(page, 7)

    // The first create reaches the server but its answer is lost; the retry
    // brings that chatbot up to date instead of making a second.
    let posts = 0
    let puts = 0
    await page.raw.route(/\/system\/chatbots\/?(\?.*)?$/, async route => {
      if (route.request().method() !== 'POST') return route.continue()
      posts++
      if (posts === 1) {
        await route.fetch()
        return route.fulfill({
          status: 400,
          contentType: 'application/json',
          body: JSON.stringify({ error: { message: 'Answer lost by the drive suite' } }),
        })
      }
      return route.continue()
    })
    page.raw.on('request', r => {
      if (r.method() === 'PUT' && /\/system\/chatbots\/\d+\/?$/.test(new URL(r.url()).pathname))
        puts++
    })
    await page.click(tid('companion-apply'), { until: tid('companion-hint') })
    check('Companion stays open', (await count(page, tid('companion-title'))) === 1)
    const h = await hint(page)
    check(
      'hint says nothing went through',
      h ===
        'Nothing was applied. Stopped at: Create the chatbot Front desk — Answer lost by the drive suite. Your choices are kept.',
      h,
    )
    await still(page)
    await shot(page, '18-apply-failed')
    await applied(page)
    await cardsUp(page, 2)
    await page.raw.unroute(/\/system\/chatbots\/?(\?.*)?$/)
    check('one create in all', posts === 1, String(posts))
    check('the retry updated what the first attempt made', puts === 1, String(puts))
    const listed = api('GET', `/system/chatbots/?projectID=${state().projectID}`)
    check(
      'two chatbots in the project, one Front desk',
      (listed.set || []).length === 2 &&
        (listed.set || []).filter(c => c.name === 'Front desk').length === 1,
      (listed.set || []).map(c => c.name).join(),
    )
    const banner = await text(page, tid('companion-banner'))
    check(
      'banner',
      banner === 'Front desk created · 3 journey steps · enabled · handoff on.',
      banner,
    )
    const ids = await cardIds(page)
    check('two cards', ids.length === 2, ids.join())
    const created = ids.find(id => id !== state().first)
    save({ created })
    check('card name', (await text(page, inCard(created, 'name'))) === 'Front desk')
    check('card kind', (await text(page, inCard(created, 'kind'))) === 'Chatbot · 3 steps')
    check('card Enabled', (await text(page, inCard(created, 'status'))) === 'Enabled')
    check(
      'card excerpt',
      (await text(page, inCard(created, 'excerpt'))) === 'Welcome → Your details → Conversation',
    )
    check('card handoff', (await text(page, inCard(created, 'handoff'))) === 'Handoff on')
    check(
      'card meta',
      (await text(page, inCard(created, 'meta'))) === 'Runs Order Agent · live in chat',
      await text(page, inCard(created, 'meta')),
    )
    check('counts', (await text(page, tid('cb-counts'))) === '2 chatbots · 1 enabled')
    await still(page)
    await shot(page, '19-applied')

    // What the server holds.
    const project = api('GET', `/system/projects/${state().projectID}`)
    const ink = STROKES[project.meta?.color] || '#09344E'
    const cb = api('GET', `/system/chatbots/${created}`)
    const sc = cb.scenarios || []
    check(
      'scenario ids and types',
      JSON.stringify(sc.map(s => [s.id, s.name, s.type])) ===
        JSON.stringify([
          ['step_1', 'Welcome', 'static_message'],
          ['step_2', 'Your details', 'form'],
          ['step_3', 'Conversation', 'conversation'],
        ]),
      JSON.stringify(sc.map(s => [s.id, s.type])),
    )
    check(
      'message text and auto-advance',
      sc[0]?.config?.message === '<p>Hello! We answer within one working day.</p>' &&
        sc[0]?.config?.autoAdvanceMs === 500,
      JSON.stringify(sc[0]?.config),
    )
    check(
      'form fields and button',
      canon(sc[1]?.config) ===
        canon({
          fields: [
            { name: 'email_address', label: 'Email address', type: 'email', required: true },
            { name: 'order_number', label: 'Order number', type: 'text', required: false },
          ],
          submitLabel: 'Continue',
        }),
      JSON.stringify(sc[1]?.config),
    )
    check(
      'conversation agent and runs-as',
      sc[2]?.agentID === state().agent && sc[2]?.runAs === PLAIN.id,
      JSON.stringify({ agentID: sc[2]?.agentID, runAs: sc[2]?.runAs }),
    )
    check(
      'conversation placeholder and before hook',
      sc[2]?.config?.placeholder === 'Ask about your order' &&
        sc[2]?.automation?.before?.automation ===
          `corteza::automation:ng-automation/${state().taq}` &&
        sc[2]?.automation?.after?.automation === '',
      JSON.stringify([sc[2]?.config, sc[2]?.automation]),
    )
    check(
      'origins and TTL',
      JSON.stringify(cb.allowedOrigins) === '["https://shop.example.com"]' &&
        cb.sessionTTL === '8h',
      JSON.stringify([cb.allowedOrigins, cb.sessionTTL]),
    )
    check(
      'handoff and its hook',
      cb.handoff?.enabled === true &&
        cb.handoff?.automation?.onRequested?.automation ===
          `corteza::automation:ng-automation/${state().taq}` &&
        cb.handoff?.automation?.onAccepted?.automation === '',
      JSON.stringify(cb.handoff),
    )
    check(
      'colours are the project ink on white',
      cb.styling?.colors?.header?.toLowerCase() === ink.toLowerCase() &&
        cb.styling.colors.background === '#ffffff' &&
        cb.styling.colors.userBubble?.toLowerCase() === ink.toLowerCase() &&
        cb.styling.colors.primary?.toLowerCase() === ink.toLowerCase(),
      `${project.meta?.color} ${ink} ${JSON.stringify(cb.styling?.colors)}`,
    )
    check(
      'type sizes',
      JSON.stringify(cb.styling?.fontSizes) ===
        JSON.stringify({ base: '14px', small: '12px', heading: '18px' }),
      JSON.stringify(cb.styling?.fontSizes),
    )
    check(
      'launcher: icon shown, title, position, open',
      cb.styling?.launcher?.iconVisible === true &&
        cb.styling.launcher.label === 'Front desk' &&
        cb.styling.launcher.position === 'bottom-left' &&
        cb.styling.launcher.startOpen === true &&
        cb.styling.launcher.size === '56px' &&
        cb.styling.launcher.shape === 'circle',
      JSON.stringify(cb.styling?.launcher),
    )
    check(
      'enabled, named, handled',
      cb.enabled === true &&
        cb.name === 'Front desk' &&
        cb.handle === 'front_desk' &&
        cb.projectID === state().projectID,
    )
  },
)

drive('a name already taken gets 2; a chatbot no site may load is not reachable', async page => {
  await page.raw.setViewportSize({ width: 1440, height: 900 })
  await page.open(url(), { until: tid('cb-grid') })
  await openCompanion(page)
  check('no banner on a fresh page', (await count(page, tid('companion-banner'))) === 0)
  await page.click(tid('companion-preset-answer'), { until: on('companion-preset-answer') })
  await step(page, 2)
  await page.raw.locator(input('name')).fill('Front desk')
  await valueIs(page, `${field('handle')} input`, 'front_desk_2')
  check(
    'the derived handle skips the taken one',
    (await page.raw.locator(input('handle')).inputValue()) === 'front_desk_2',
  )
  await pickField(page, 'origins', 'None yet — add them later')
  await step(page, 4)
  await pickRunAs(page, PLAIN.name)
  await step(page, 6)
  await pickField(page, 'palette', 'White on project ink')
  await step(page, 7)
  check(
    'name gets 2',
    (await reviewValue(page, 'identity')).startsWith('Front desk 2 · front_desk_2 ·'),
    await reviewValue(page, 'identity'),
  )
  check(
    'no origins',
    (await reviewValue(page, 'widget')) === 'Session 2h · no allowed origins yet',
    await reviewValue(page, 'widget'),
  )
  await applied(page)
  await cardsUp(page, 3)
  const banner = await text(page, tid('companion-banner'))
  check(
    'banner names Front desk 2',
    banner === 'Front desk 2 created · 1 journey step · enabled · handoff on.',
    banner,
  )
  const ids = await cardIds(page)
  const created = ids.find(id => ![state().first, state().created].includes(id))
  check('a third card', ids.length === 3 && !!created, ids.join())
  check(
    'runs the agent, not reachable',
    (await text(page, inCard(created, 'meta'))) === 'Runs Order Agent · not reachable',
    await text(page, inCard(created, 'meta')),
  )
  await page.raw.locator(inCard(created, 'meta')).hover()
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
    'the tooltip names the missing origins',
    (tip || '').trim() === 'Not reachable: No site is allowed to load it.',
    tip,
  )
  const cb = api('GET', `/system/chatbots/${created}`)
  check(
    'stored with no origins',
    (cb.allowedOrigins || []).length === 0,
    JSON.stringify(cb.allowedOrigins),
  )
  check(
    'inverse palette: white text on the ink',
    cb.styling?.colors?.text === '#ffffff' &&
      cb.styling.colors.primary === '#ffffff' &&
      cb.styling.colors.background !== '#ffffff',
    JSON.stringify(cb.styling?.colors),
  )
})

drive('the list view', async page => {
  await page.raw.setViewportSize({ width: 1440, height: 900 })
  await page.open(url(), { until: tid('cb-grid') })
  await page.click(tid('view-list'), { until: tid('cb-table') })
  check('a row per chatbot', (await count(page, '[data-test-id^="cb-row-"]')) === 3)
  await still(page)
  await shot(page, '20-list')
  await page.click(tid('view-cards'), { until: tid('cb-grid') })
})

drive('a read-only version offers no New chatbot and no Companion', async page => {
  await page.open(`/projects/${ACTIVE}/build/chatbots`, {
    until: `${tid('cb-grid')}, ${tid('cb-empty')}, ${tid('cb-failed')}`,
  })
  check('read-only note', (await count(page, tid('read-only-note'))) === 1)
  check('no Companion button', (await count(page, tid('companion-open'))) === 0)
  check('no New chatbot', (await count(page, tid('cb-new'))) === 0)
  check(
    'the toolbar keeps only the search',
    (await count(page, `${tid('cb-toolbar-actions')} button`)) === 0,
  )
})
