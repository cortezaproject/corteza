// Setup › Approval Gates on a throwaway draft project. The page lists the
// default gate set, unsigned, with publishing blocked. Flow 1.2 switches to
// the Publication gate only regime, switches the Build gate on, lets any
// one named role sign, and saves; the page follows. A request raised in the
// browser waits for a signature its raiser cannot give; a second person signs
// it through the API. A request raised by somebody else is signed in the
// browser, which leaves the version ready to publish; a policy written
// afterwards lapses both. A request is sent back with a note, and a section
// raises its stage gate from the gate line above its pane.
//
// The browser runs as the dev agent, an organisation owner, who holds every
// role on a project; the second person is a suite user holding Governance
// owner, acting through a token minted for them.
//
// Run: node dev/agent/drive.mjs dev/agent/checks/console/gates.mjs
import { execFileSync } from 'node:child_process'
import { fileURLToPath } from 'node:url'
import { check, drive } from '../../drive.mjs'
import {
  api,
  applied,
  next,
  openCompanion,
  pick,
  still,
  suiteUser,
  throwawayProject,
  tid,
} from './_shared.mjs'

const AGENT = fileURLToPath(new URL('../../', import.meta.url))
const S = {}

const url = () => `/projects/${S.projectID}/setup/gates`
const card = key => tid(`gate-card-${key}`)
const stateOf = (page, key) => page.raw.locator(card(key)).getAttribute('data-state')

// One API call as `email`, with a token minted for them by the server CLI.
const asUser = (email, method, path, body) => {
  const script = `
    source "${AGENT}common.sh"
    tok=$(server_cli auth jwt "$1" --scope profile --scope api 2>&1 | grep -Eom1 'ey[A-Za-z0-9_-]+\\.[A-Za-z0-9_-]+\\.[A-Za-z0-9_-]+')
    curl -s -X "$2" -H "Authorization: Bearer $tok" -H 'Content-Type: application/json' "$HUMAN_API$3" -d "$4"`
  const raw = execFileSync(
    'bash',
    ['-c', script, '_', email, method, path, JSON.stringify(body || {})],
    {
      encoding: 'utf8',
    },
  )
  const out = JSON.parse(raw)
  if (out.error) throw new Error(`${method} ${path} as ${email}: ${JSON.stringify(out.error)}`)
  return out.response
}

const reload = page => page.open(url(), { until: '[data-test-id^="gate-card-"]' })

// A gate's panel, opened by its card; actions live in its header.
const openGate = (page, key) => page.click(card(key), { until: tid(`gate-panel-${key}`) })
const panelRequests = page => page.text(tid('gate-panel-requests'))

drive('a draft project with a second person holding Governance owner', async () => {
  Object.assign(S, throwawayProject(`Gates drive ${Date.now().toString(36)}`))
  S.person = suiteUser(0)
  S.email = api('GET', `/system/users/${S.person.id}`).email
  api('POST', `/system/projects/${S.projectID}/members`, {
    userID: S.person.id,
    role: 'governance-owner',
  })
  check('made', !!S.projectID && !!S.email, JSON.stringify(S))
})

drive('the page lists the default gates, unsigned, publishing blocked', async page => {
  await reload(page)
  const keys = await page.raw
    .locator('[data-test-id^="gate-card-"]')
    .evaluateAll(els => els.map(e => e.getAttribute('data-test-id').replace('gate-card-', '')))
  check(
    'six default gates in stage order',
    keys.join() === 'setup,context,build,govern,manage,comply',
    keys.join(),
  )
  check('publishing blocked', (await page.text(tid('gates-ready'))).includes('blocked'))
  check(
    'six stage steps, none signed',
    (await page.raw
      .locator('[data-test-id^="gates-coverage-"][data-state="not-requested"]')
      .count()) === 6,
  )
  check(
    'no step in the header reads signed',
    (await page.raw.locator('[data-test-id^="stage-"][data-state="done"]').count()) === 0,
  )
  check(
    'the Context gate names the DPO, held by nobody',
    (await page.text(tid('gate-signatory-context-data-protection-officer'))).includes(
      'nobody holds',
    ),
  )
})

drive('flow 1.2 saves a narrower gate set', async page => {
  await reload(page)
  await openCompanion(page, tid('gates-toolbar'))

  await page.click(tid('companion-card-publication'))
  check(
    'the regime card is picked',
    (await page.raw.locator(tid('companion-card-publication')).getAttribute('data-state')) === 'on',
  )
  await next(page)

  check(
    'Comply is on and cannot be switched off',
    (await page.raw.locator(tid('companion-switch-comply')).getAttribute('data-state')) === 'on' &&
      (await page.raw
        .locator(`${tid('companion-switch-comply')} input[type="checkbox"]`)
        .first()
        .isDisabled()),
  )
  check(
    'Build is off under this regime',
    (await page.raw.locator(tid('companion-switch-build')).getAttribute('data-state')) === 'off',
  )
  await page.click(`${tid('companion-switch-build')} ${tid('companion-switch-toggle')}`)
  check(
    'the Build gate is on',
    (await page.raw.locator(tid('companion-switch-build')).getAttribute('data-state')) === 'on',
  )
  await next(page)

  await pick(page, `${tid('companion-field-quorum')} .p-select`, 'Any one named role signs')
  await next(page)

  check(
    'the checks name the DPO nobody holds',
    (await page.text(`${tid('companion-check-held')} ${tid('companion-check-value')}`)).length > 0,
  )
  await applied(page)
  await page.raw.waitForFunction(
    () => document.querySelectorAll('[data-test-id^="gate-card-"]').length === 2,
    null,
    { timeout: 10000 },
  )

  const keys = await page.raw
    .locator('[data-test-id^="gate-card-"]')
    .evaluateAll(els => els.map(e => e.getAttribute('data-test-id').replace('gate-card-', '')))
  check('the page shows the saved set', keys.join() === 'build,comply', keys.join())
  const saved = api('GET', `/system/projects/${S.projectID}/gates`).settings
  check(
    'the server holds it',
    saved.keys.join() === 'build,comply' && saved.quorum === 'one',
    JSON.stringify(saved),
  )
})

drive('a request raised in the browser waits for somebody else', async page => {
  await reload(page)
  await openGate(page, 'comply')
  check(
    'the panel shows nobody has asked yet',
    await page.raw.locator(tid('gate-panel-no-requests')).isVisible(),
  )
  await page.click(tid('gate-raise-comply'), { until: tid('gate-note-dialog') })
  await page.raw.locator(tid('gate-note-input')).fill('Conformity record drafted')
  await page.click(tid('gate-note-confirm'), {
    until: `${tid('gate-panel-requests')} [data-status="open"]`,
  })

  check(
    'its raiser is offered no Sign off',
    (await page.raw.locator(tid('gate-sign-comply')).count()) === 0,
  )
  check(
    'the request is listed in the panel with its note',
    (await panelRequests(page)).includes('Conformity record drafted'),
  )
  await page.click(tid('gate-panel-back'), { until: '[data-test-id^="gate-card-"]' })
  check('Comply awaits sign-off', (await stateOf(page, 'comply')) === 'awaiting')

  const request = api('GET', `/system/projects/${S.projectID}/gates`).gates.find(
    g => g.key === 'comply',
  ).request
  S.complyRequest = request.id
  asUser(S.email, 'POST', `/system/projects/${S.projectID}/gates/requests/${request.id}/sign`, {
    note: 'Read the declaration',
  })

  await reload(page)
  check('signed by the second person', (await stateOf(page, 'comply')) === 'signed')
  await openGate(page, 'comply')
  check(
    'the signature and its note are in the panel',
    (await panelRequests(page)).includes('Read the declaration'),
  )
  check(
    'still blocked on Build',
    (await reload(page), await page.text(tid('gates-ready'))).includes('blocked'),
  )
})

drive('signing a request somebody else raised readies the version', async page => {
  asUser(S.email, 'POST', `/system/projects/${S.projectID}/gates/requests`, {
    gate: 'build',
    note: 'Two personal-data fields added',
  })
  await reload(page)
  await openGate(page, 'build')
  check(
    'the organisation owner may sign it',
    (await page.raw.locator(tid('gate-sign-build')).count()) === 1,
  )
  await page.click(tid('gate-sign-build'), { until: tid('gate-note-dialog') })
  check(
    'a note is required by default',
    await page.raw.locator(tid('gate-note-confirm')).isDisabled(),
  )
  await page.raw.locator(tid('gate-note-input')).fill('Purposes recorded for both fields')
  await page.click(tid('gate-note-confirm'), {
    until: `${tid('gate-panel-requests')} [data-status="signed"]`,
  })
  await page.click(tid('gate-panel-back'), { until: '[data-test-id^="gate-card-"]' })
  check('the Build gate is signed', (await stateOf(page, 'build')) === 'signed')
  check('ready to publish', (await page.text(tid('gates-ready'))).includes('Ready'))
  check(
    'the header marks Build and Comply signed',
    (await page.raw.locator(`${tid('stage-build')}[data-state="done"]`).count()) === 1 &&
      (await page.raw.locator(`${tid('stage-comply')}[data-state="done"]`).count()) === 1,
  )
})

drive('a policy written after sign-off lapses every gate', async page => {
  api('POST', `/system/projects/${S.projectID}/policies/`, {
    title: 'Written after sign-off',
    category: 'data',
    status: 'draft',
    kind: 'text',
  })
  await reload(page)
  check(
    'both gates read as changed',
    (await stateOf(page, 'comply')) === 'lapsed' && (await stateOf(page, 'build')) === 'lapsed',
  )
  check('publishing blocked again', (await page.text(tid('gates-ready'))).includes('blocked'))
  let refused = ''
  try {
    api('POST', `/system/projects/${S.projectID}/publish`, { confirm: true, discardRecords: true })
  } catch (err) {
    refused = String(err.message)
  }
  check('the server refuses to publish', /every approval gate/i.test(refused), refused)
})

drive('a request is sent back with what has to change', async page => {
  asUser(S.email, 'POST', `/system/projects/${S.projectID}/gates/requests`, {
    gate: 'comply',
    note: 'Again, with the new policy',
  })
  await reload(page)
  await openGate(page, 'comply')
  await page.click(tid('gate-back-comply'), { until: tid('gate-note-dialog') })
  check('sending back needs a note', await page.raw.locator(tid('gate-note-confirm')).isDisabled())
  await page.raw.locator(tid('gate-note-input')).fill('The policy has no owner')
  await page.click(tid('gate-note-confirm'), {
    until: `${tid('gate-panel-requests')} [data-status="sent-back"]`,
  })
  check(
    'the note is on the request',
    (await panelRequests(page)).includes('The policy has no owner'),
  )
  await page.click(tid('gate-panel-back'), { until: '[data-test-id^="gate-card-"]' })
  check('Comply reads sent back', (await stateOf(page, 'comply')) === 'sent-back')
})

drive('a built section raises its gate from the gate line', async page => {
  await page.open(`/projects/${S.projectID}/comply/euAiAct`, { until: tid('section-pane') })
  check(
    'a section not built yet carries no gate line',
    (await page.raw.locator(tid('gate-line-comply')).count()) === 0,
  )
  await page.open(`/projects/${S.projectID}/build/dataLayer`, { until: tid('gate-line-build') })
  check(
    'the Build line reads changed since requested',
    (await page.raw.locator(tid('gate-line-build')).getAttribute('data-state')) === 'lapsed',
  )
  await page.click(tid('gate-line-raise-build'), { until: tid('gate-note-dialog') })
  await page.raw.locator(tid('gate-note-input')).fill('Modules settled')
  await page.click(tid('gate-note-confirm'), {
    until: `${tid('gate-line-build')}[data-state="awaiting"]`,
  })
  check(
    'the line now awaits sign-off',
    (await page.raw.locator(tid('gate-line-build')).getAttribute('data-state')) === 'awaiting',
  )
  check(
    'the header marks Build waiting',
    (await page.raw.locator(`${tid('stage-build')} .pi-clock`).count()) === 1,
  )
})

drive('Manage › Approvals lists what waits on you and signs it', async page => {
  asUser(S.email, 'POST', `/system/projects/${S.projectID}/gates/requests`, {
    gate: 'comply',
    note: 'Conformity record updated',
  })
  await page.open(`/projects/${S.projectID}/manage/approvals`, {
    until: '[data-test-id^="approval-card-"]',
  })
  check(
    'the menu badge counts one waiting',
    (await page.text(tid('section-count-approvals'))).trim() === '1',
  )
  check(
    'it opens on Waiting on me',
    (await page.raw.locator(tid('approvals-filter-scope-wait')).getAttribute('aria-checked')) ===
      'true',
  )
  const cards = page.raw.locator('[data-test-id^="approval-card-"]')
  check('one request waits on the organisation owner', (await cards.count()) === 1)

  await cards.first().click()
  await page.raw.locator(tid('approval-panel-back')).waitFor()
  await page.click(tid('approval-sign'), { until: tid('gate-note-dialog') })
  await page.raw.locator(tid('gate-note-input')).fill('Checked the record')
  await page.click(tid('gate-note-confirm'), { settle: 0 })
  await page.raw
    .locator('[data-test-id^="gate-request-"][data-status="signed"]')
    .waitFor({ timeout: 10000 })
  check(
    'the panel shows it signed',
    (await page.raw.locator('[data-test-id^="gate-request-"][data-status="signed"]').count()) === 1,
  )
  await page.click(tid('approval-panel-back'), { until: tid('approvals-inbox') })
  await page.raw.waitForFunction(
    () => !document.querySelector('[data-test-id="section-count-approvals"]'),
    null,
    { timeout: 10000 },
  )
  check(
    'nothing waits any more',
    (await page.raw.locator(tid('section-count-approvals')).count()) === 0,
  )
})

drive('Operations lists the requests of every version', async page => {
  await page.open(`/projects/${S.projectID}/operations/approvals`, {
    until: tid('approvals-inbox'),
  })
  await page.click(tid('approvals-filter-scope-all'), { until: '[data-test-id^="approval-card-"]' })
  check(
    'the lead names every version',
    (await page.text(tid('section-lead'))).includes('every version'),
  )
  check(
    'every request this person may see is listed',
    (await page.raw.locator('[data-test-id^="approval-card-"]').count()) ===
      api('GET', `/system/projects/${S.projectID}/approvals?allVersions=true`).set.length,
  )
})
