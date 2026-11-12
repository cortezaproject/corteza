// Every card of a register with a status shows exactly one status pill top
// right, in the card's header beside its title: Setup › Roles (Default or
// Customised), Build › End-users (Active or Suspended) and Build › Connections
// (Available or Removed).
//
// Run: node dev/agent/drive.mjs dev/agent/checks/console/card-status.mjs
//
// One throwaway draft project and two throwaway users made through the API and
// deleted after the run; Build › Connections is served a stubbed connector list.
import { check, drive } from '../../drive.mjs'
import { api, mcp, suiteUser, throwawayProject, tid } from './_shared.mjs'

let project = null
const projectID = () =>
  (project ||= throwawayProject(`Card status ${Date.now().toString(36)}`)).projectID

// The pills in a card's header outside its title block: what sits top right.
const asidePills = (page, pattern) =>
  page.raw.$$eval(
    '[data-test-id]',
    (all, source) =>
      all
        .filter(e => new RegExp(source).test(e.dataset.testId))
        .map(card => {
          const header = card.firstElementChild
          const label = header.firstElementChild
          const pills = [...header.querySelectorAll('[data-tone]')].filter(
            p => !label.contains(p) && !p.closest('[data-card-part="menu"]'),
          )
          const right = header.getBoundingClientRect().right
          const menu = header.querySelector('[data-card-part="menu"]')
          const edge = menu ? menu.getBoundingClientRect().left : right
          return {
            id: card.dataset.testId,
            pills: pills.map(p => ({
              text: p.textContent.replace(/\s+/g, ' ').trim(),
              tone: p.dataset.tone,
              flush: edge - p.getBoundingClientRect().right < 24,
            })),
          }
        }),
    pattern,
  )

function expectOne(cards, want) {
  for (const { id, pills } of cards) {
    const ok = pills.length === 1 && pills[0].text === want(id) && pills[0].flush
    check(`${id} shows ${want(id)} top right`, ok, JSON.stringify(pills))
  }
}

drive('Setup › Roles: each role card reads Default or Customised top right', async page => {
  mcp('system_project_member_role_update', {
    projectID: projectID(),
    role: 'builder',
    capabilities: JSON.stringify({
      setup: ['read'],
      context: ['read'],
      build: ['read'],
      govern: ['read'],
      manage: ['read'],
      comply: ['read'],
    }),
  })
  await page.open(`/projects/${projectID()}/setup/members`, { until: tid('roles-card') })
  const cards = await asidePills(page, '^role-row-[a-z-]+$')
  check('six role cards', cards.length === 6, `${cards.length}`)
  expectOne(cards, id => (id === 'role-row-builder' ? 'Customised' : 'Default'))
})

drive('Build › End-users: each card reads Active or Suspended top right', async page => {
  const active = suiteUser(0)
  const suspended = suiteUser(1)
  const role = (api('GET', `/system/roles/?projectID=${projectID()}`).set || []).find(
    r => r.handle === `proj_${projectID()}_end_user`,
  )
  for (const u of [active, suspended]) api('POST', `/system/roles/${role.roleID}/member/${u.id}`)
  api('POST', `/system/users/${suspended.id}/suspend`)
  await page.open(`/projects/${projectID()}/build/users`, { until: tid(`eu-card-${active.id}`) })
  const cards = await asidePills(page, '^eu-card-\\d+$')
  check('two end-user cards', cards.length === 2, `${cards.length}`)
  expectOne(cards, id => (id === `eu-card-${suspended.id}` ? 'Suspended' : 'Active'))
})

const connector = (id, short, extra) => ({
  connection: {
    connectionID: id,
    handle: `card_status_${id}`,
    meta: { short, description: `${short} API`, tags: ['api'] },
    service: {},
    derivedParams: [],
  },
  permitted: true,
  configured: 0,
  ...extra,
})

drive('Build › Connections: each card reads Available or Removed top right', async page => {
  await page.raw.route(/\/system\/projects\/\d+\/connections(\?|$)/, route =>
    route.request().method() === 'GET'
      ? route.fulfill({
          status: 200,
          contentType: 'application/json',
          body: JSON.stringify({
            response: {
              set: [
                connector('901', 'Ledger'),
                connector('902', 'Archive', { missing: true, configured: 1 }),
              ],
            },
          }),
        })
      : route.continue(),
  )
  await page.open(`/projects/${projectID()}/build/connections`, { until: tid('cc-grid') })
  const cards = await asidePills(page, '^cc-card-\\d+$')
  check('two connector cards', cards.length === 2, `${cards.length}`)
  expectOne(cards, id => (id === 'cc-card-902' ? 'Removed' : 'Available'))
})
