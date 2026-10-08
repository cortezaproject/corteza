// A section's first visit, on a throwaway draft project: the project's first
// visit opens the roles co-pilot by itself, once per project in this browser;
// an empty Data Layer opens its co-pilot by itself, once in this browser; closed and reopened, the
// section shows its empty state with New module and Co-pilot on the toolbar
// and no button inside the empty state. A section that already holds
// something (Agents, with one agent) opens no co-pilot.
//
// Run: node dev/agent/drive.mjs dev/agent/checks/console/copilot-intro.mjs
import { check, drive } from '../../drive.mjs'
import { api, still, throwawayProject, tid } from './_shared.mjs'

const S = {}
const INTRO = { copilotIntro: true }

drive('a draft project with an empty Data Layer and one agent', async () => {
  Object.assign(S, throwawayProject(`Co-pilot intro ${Date.now().toString(36)}`))
  S.agentID = String(
    api('POST', '/system/agents', {
      projectID: S.projectID,
      handle: `intro_${Date.now().toString(36)}`,
      status: 'inactive',
      meta: { short: 'Helper' },
    }).agentID,
  )
  check('made', !!S.projectID && !!S.agentID, JSON.stringify(S))
})

drive(
  'the empty Data Layer opens its co-pilot the first time only',
  async page => {
    await page.open(`/projects/${S.projectID}/build/dataLayer`, { until: tid('copilot') })
    check('the co-pilot opened by itself', await page.raw.locator(tid('copilot')).isVisible())
    await page.click(tid('copilot-close'))
    await still(page)

    check(
      'New module and Co-pilot are on the toolbar',
      (await page.raw.locator(`${tid('dl-toolbar')} ${tid('dl-new')}`).count()) === 1 &&
        (await page.raw.locator(`${tid('dl-toolbar')} ${tid('copilot-open')}`).count()) === 1,
    )
    check(
      'the empty state holds no button',
      (await page.raw.locator(`${tid('dl-empty')} button`).count()) === 0,
    )

    await page.open(`/projects/${S.projectID}/build/dataLayer`, { until: tid('dl-empty') })
    await still(page)
    check(
      'back again, the co-pilot stays closed',
      (await page.raw.locator(tid('copilot')).count()) === 0,
    )
  },
  INTRO,
)

drive(
  'a section that holds something opens no co-pilot',
  async page => {
    await page.open(`/projects/${S.projectID}/build/agents`, { until: tid('ag-toolbar') })
    await still(page)
    check('no co-pilot', (await page.raw.locator(tid('copilot')).count()) === 0)
    check(
      'New agent on the toolbar',
      (await page.raw.locator(`${tid('ag-toolbar')} ${tid('ag-new')}`).count()) === 1,
    )
  },
  INTRO,
)

drive(
  "the project's first visit opens the roles co-pilot, once",
  async page => {
    await page.open(`/projects/${S.projectID}/setup/members`, { until: tid('copilot') })
    check(
      'the roles co-pilot opened by itself',
      (await page.text(tid('copilot-stage'))).includes('1.1'),
    )
    await page.click(tid('copilot-close'))
    await still(page)
    await page.open(`/projects/${S.projectID}/setup/members`, { until: tid('roles-card') })
    await still(page)
    check('back again, it stays closed', (await page.raw.locator(tid('copilot')).count()) === 0)
  },
  INTRO,
)

drive(
  'a project whose members are already set does not open the roles co-pilot',
  async page => {
    const { projectID } = throwawayProject(`Co-pilot intro set ${Date.now().toString(36)}`)
    const { set = [] } = api('GET', '/system/users/?limit=50')
    const other = set.find(u => u.email && !u.email.startsWith('agent'))
    check('a second person to add', !!other, set.map(u => u.email).join())
    api('POST', `/system/projects/${projectID}/members`, { userID: other.userID, role: 'builder' })
    await page.open(`/projects/${projectID}/setup/members`, { until: tid('roles-card') })
    await still(page)
    check('the co-pilot stays closed', (await page.raw.locator(tid('copilot')).count()) === 0)
    check('and can still be opened', (await page.raw.locator(tid('copilot-open')).count()) === 1)
  },
  INTRO,
)
