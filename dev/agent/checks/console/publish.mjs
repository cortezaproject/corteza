// Publishing from the console, on a throwaway project. The first version goes
// live through the four steps: nothing to compare or carry over, one gate
// requested in step 3 and signed by a second person, then Publish. A second
// version drops the "phone" field that live records hold and adds
// "phoneNumber"; step 2 asks what happens to that data, the answer carries it
// across, and after going live the records hold their numbers in the new field.
//
// The browser runs as the dev agent, an organisation owner; the second person
// is a suite user holding Governance owner, acting through a token minted for
// them.
//
// Run: node dev/agent/drive.mjs dev/agent/checks/console/publish.mjs
import { execFileSync } from 'node:child_process'
import { fileURLToPath } from 'node:url'
import { check, drive } from '../../drive.mjs'
import { api, deleteAfter, pick, still, suiteUser, throwawayProject, tid } from './_shared.mjs'

const AGENT = fileURLToPath(new URL('../../', import.meta.url))
const S = {}

const asUser = (email, method, path, body) => {
  const script = `
    source "${AGENT}common.sh"
    tok=$(server_cli auth jwt "$1" --scope profile --scope api 2>&1 | grep -Eom1 'ey[A-Za-z0-9_-]+\\.[A-Za-z0-9_-]+\\.[A-Za-z0-9_-]+')
    curl -s -X "$2" -H "Authorization: Bearer $tok" -H 'Content-Type: application/json' "$HUMAN_API$3" -d "$4"`
  const raw = execFileSync(
    'bash',
    ['-c', script, '_', email, method, path, JSON.stringify(body || {})],
    { encoding: 'utf8' },
  )
  const out = JSON.parse(raw)
  if (out.error) throw new Error(`${method} ${path} as ${email}: ${JSON.stringify(out.error)}`)
  return out.response
}

const publishPage = id => `/projects/${id}/publish/publish`

// Opens step `key` unless it is open already, until `until` shows.
const openStep = async (page, key, until) => {
  const toggle = page.raw.locator(tid(`publish-step-${key}-toggle`))
  if ((await toggle.getAttribute('aria-expanded')) !== 'true') await toggle.click()
  await page.raw.locator(until).first().waitFor({ timeout: 10000 })
}

// The one gate's open request on version `id`, signed by the second person.
const signComply = id => {
  const r = api('GET', `/system/projects/${id}/gates`).gates.find(g => g.key === 'comply').request
  asUser(S.email, 'POST', `/system/projects/${id}/gates/requests/${r.id}/sign`, {
    note: 'Reviewed',
  })
}

// Requests every unsigned gate from step 3, as the browser's user.
const requestAll = async page => {
  await openStep(page, 'approval', tid('publish-request-all'))
  await page.click(tid('publish-request-all'), { until: tid('gate-note-dialog') })
  await page.raw.locator(tid('gate-note-input')).fill('Ready to go live')
  await page.click(tid('gate-note-confirm'), { settle: 0 })
  await page.raw.locator(tid('gate-note-dialog')).waitFor({ state: 'detached', timeout: 10000 })
}

const fields = list => list.map(([name, label]) => ({ name, label, kind: 'String', options: {} }))

drive('a draft project with a ticket module and a second person', async () => {
  Object.assign(S, throwawayProject(`Publish drive ${Date.now().toString(36)}`))
  S.person = suiteUser(0)
  S.email = api('GET', `/system/users/${S.person.id}`).email
  api('POST', `/system/projects/${S.projectID}/members`, {
    userID: S.person.id,
    role: 'governance-owner',
  })
  api('PUT', `/system/projects/${S.projectID}/gates`, { keys: ['comply'], quorum: 'one' })
  const mod = api('POST', `/compose/namespace/${S.namespaceID}/module/`, {
    name: 'Ticket',
    handle: 'ticket',
    meta: {},
    fields: fields([
      ['title', 'Title'],
      ['phone', 'Phone'],
    ]),
  })
  S.moduleID = String(mod.moduleID)
  check('made', !!S.projectID && !!S.moduleID, JSON.stringify(S))
})

drive('the first version goes live through the four steps', async page => {
  await page.open(publishPage(S.projectID), { until: tid('publish-steps') })
  check(
    'step 1 says everything goes live',
    (await page.text(tid('publish-step-changes'))).includes('everything in it goes live'),
  )
  check(
    'step 2 has nothing to decide',
    (await page.raw.locator(tid('publish-step-data')).getAttribute('data-state')) === 'done',
  )
  check(
    'Publish is locked until the gate is signed',
    await (async () => {
      await openStep(page, 'live', tid('publish-go-live'))
      return page.raw.locator(tid('publish-go-live')).isDisabled()
    })(),
  )

  await requestAll(page)
  signComply(S.projectID)
  await page.open(publishPage(S.projectID), { until: tid('publish-steps') })
  check(
    'step 3 reads signed',
    (await page.raw.locator(tid('publish-step-approval')).getAttribute('data-state')) === 'done',
  )
  await openStep(page, 'live', tid('publish-go-live'))
  await page.click(tid('publish-go-live'), { until: tid('publish-receipt') })
  check(
    'the receipt says v1 is live',
    (await page.text(tid('publish-receipt'))).includes('v1 is live'),
  )
  check('the server has it live', api('GET', `/system/projects/${S.projectID}`).status === 'active')
})

drive('a second version carries a dropped field into its new one', async page => {
  for (const [title, phone] of [
    ['Leak', '555-0101'],
    ['Heating', '555-0102'],
  ]) {
    api('POST', `/compose/namespace/${S.namespaceID}/module/${S.moduleID}/record/`, {
      values: [
        { name: 'title', value: title },
        { name: 'phone', value: phone },
      ],
    })
  }

  const { projectID: draftID } = api('POST', `/system/projects/${S.projectID}/revision`)
  S.draftID = String(draftID)
  deleteAfter(S.draftID)
  const draft = api('GET', `/system/projects/${S.draftID}`)
  S.draftNs = String(draft.config.namespaceID)
  const mod = api('GET', `/compose/namespace/${S.draftNs}/module/?handle=ticket`).set[0]
  api('POST', `/compose/namespace/${S.draftNs}/module/${mod.moduleID}`, {
    ...mod,
    fields: [
      ...mod.fields.filter(f => f.name !== 'phone'),
      { name: 'phoneNumber', label: 'Phone number', kind: 'String', options: {} },
    ],
  })

  await page.open(publishPage(S.draftID), { until: tid('publish-steps') })
  await openStep(page, 'changes', tid('publish-change-field-phone'))
  check(
    'step 1 lists the dropped field as needing care',
    (await page.text(tid('publish-change-field-phone'))).includes('Needs care'),
  )
  check(
    'step 2 waits for a decision',
    (await page.raw.locator(tid('publish-step-data')).getAttribute('data-state')) === 'open',
  )
  await openStep(page, 'data', tid('publish-decision-ticket.phone'))
  await pick(
    page,
    `${tid('publish-decision-ticket.phone')} .p-select`,
    'Carry it into "phoneNumber"',
  )
  check(
    'step 2 is decided',
    (await page.raw.locator(tid('publish-step-data')).getAttribute('data-state')) === 'done',
  )

  await requestAll(page)
  signComply(S.draftID)
  // A reload keeps nothing decided, so the decision is made again.
  await page.open(publishPage(S.draftID), { until: tid('publish-steps') })
  await openStep(page, 'data', tid('publish-decision-ticket.phone'))
  await pick(
    page,
    `${tid('publish-decision-ticket.phone')} .p-select`,
    'Carry it into "phoneNumber"',
  )
  await openStep(page, 'live', tid('publish-go-live'))
  await page.click(tid('publish-go-live'), { until: tid('publish-receipt') })
  check(
    'the receipt says v2 is live',
    (await page.text(tid('publish-receipt'))).includes('v2 is live'),
  )

  const live = api('GET', `/system/projects/${S.draftID}`)
  const liveMod = api('GET', `/compose/namespace/${live.config.namespaceID}/module/?handle=ticket`)
    .set[0]
  const records = api(
    'GET',
    `/compose/namespace/${live.config.namespaceID}/module/${liveMod.moduleID}/record/?limit=10`,
  ).set
  const numbers = records
    .map(r => r.values.find(v => v.name === 'phoneNumber')?.value)
    .filter(Boolean)
    .sort()
  check(
    'the live records hold their numbers in phoneNumber',
    numbers.join() === '555-0101,555-0102',
    JSON.stringify(numbers),
  )
  await still(page)
})
