import { check, drive } from '../../drive.mjs'
import { api, holds, throwawayProject, tid } from './_shared.mjs'

// An item open in a section pane, in every section that opens one: the
// item's own header band stands in for the section's, names the item with
// the section under it, keeps its back arrow in the one place, survives a
// reload, and goes back to the overview. Runs on a throwaway draft project.

const S = {}
const P = id => `/projects/${id}`

const roleIn = (projectID, suffix) =>
  (api('GET', `/system/roles/?projectID=${projectID}`).set || []).find(
    r => r.handle === `proj_${projectID}_${suffix}`,
  )

// The back arrow, wherever its section names it.
const BACK = `${tid('record-header')} > div:first-child > button`

drive('a project with one item for each pane', async () => {
  const { projectID, namespaceID } = throwawayProject('Pane header')
  S.projectID = projectID
  const module = api('POST', `/compose/namespace/${namespaceID}/module/`, {
    name: 'Ledger',
    handle: 'Ledger',
    fields: [{ name: 'Title', label: 'Title', kind: 'String' }],
  })
  const page = api('POST', `/compose/namespace/${namespaceID}/page/`, {
    title: 'Pane check page',
    handle: 'pane_check_page',
  })
  const endUser = roleIn(projectID, 'end_user')
  // Any named person but the agent itself, made an end-user of the project.
  const person = (api('GET', '/system/users/?limit=50').set || []).find(
    u => u.name && !u.email.endsWith('@local.dev'),
  )
  api('POST', `/system/roles/${endUser.roleID}/member/${person.userID}`)
  S.panes = [
    ['data layer module', `build/dataLayer?record=${module.moduleID}`, 'Ledger', 'Data Layer'],
    ['policy', 'context/policies?record=new', 'Untitled policy', 'Policies'],
    [
      'sensitive data',
      'context/sensitiveData?record=new',
      'Unnamed data',
      'Sensitive Data Register',
    ],
    [
      'risk scenario',
      'context/riskScenarios?record=new&kind=harm',
      'Untitled scenario',
      'Risk Scenarios',
    ],
    [
      'risk framework',
      'context/riskScenarios?frameworkRecord=new',
      'New scenario framework',
      'Risk Scenarios',
    ],
    ['project role', 'setup/members?record=builder', 'Builder', 'Project roles and members'],
    ['end-user role', `build/roles?record=${endUser.roleID}`, endUser.name, 'End-user roles'],
    ['end-user', `build/users?record=${person.userID}`, person.name, 'End-users'],
    ['page', `build/pages?page=${page.pageID}`, 'Pane check page', 'Pages'],
  ]
  check('nine panes to visit', S.panes.length === 9 && !!module.moduleID && !!page.pageID)
})

// Where the back arrow sits in the section pane, rounded to the pixel.
const backAt = page =>
  page.raw.evaluate(sel => {
    const pane = document.querySelector('[data-test-id="section-pane"]').getBoundingClientRect()
    const b = document.querySelector(sel).getBoundingClientRect()
    return `${Math.round(b.left - pane.left)},${Math.round(b.top - pane.top)}`
  }, BACK)

const text = async (page, sel) => (await page.text(sel)).replace(/\s+/g, ' ').trim()

// Until the header names `title`; a pane fetching its item names it once loaded.
const titled = (page, title) =>
  holds(
    page,
    want => document.querySelector('[data-test-id="record-title"]')?.textContent.trim() === want,
    title,
  )

drive(
  'every pane: one band naming the item, back in one place, reload and back to a header with the section description and count',
  async page => {
    const spots = new Set()
    for (const [what, path, title, section] of S.panes) {
      const url = `${P(S.projectID)}/${path}`
      await page.open(url, { until: tid('record-header') })
      check(
        `${what}: titled by the item`,
        await titled(page, title),
        await text(page, tid('record-title')),
      )
      const sub = (await page.raw.locator(tid('record-subtitle')).count())
        ? await text(page, tid('record-subtitle'))
        : ''
      check(`${what}: the section is not repeated under it`, !sub.startsWith(section), sub)
      check(
        `${what}: one header band`,
        (await page.raw.locator(tid('pane-header')).count()) === 0 &&
          (await page.raw.locator(tid('record-header')).count()) === 1,
      )
      spots.add(await backAt(page))

      await page.open(url, { until: tid('record-header') })
      check(`${what}: a reload keeps it open`, await titled(page, title))

      await page.click(BACK, { until: tid('pane-header') })
      check(
        `${what}: back to the overview`,
        (await page.raw.locator(tid('record-header')).count()) === 0,
      )
      await page.raw
        .locator(`${tid('pane-header')} ${tid('section-lead')}`)
        .waitFor({ timeout: 10000 })
        .catch(() => {})
      check(
        `${what}: the overview header carries the section's description`,
        (await text(page, `${tid('pane-header')} ${tid('section-lead')}`)).length > 20,
      )
      check(
        `${what}: and its count on the right`,
        (await text(page, tid('pane-count'))).length > 0,
        await text(page, tid('pane-count')),
      )
      check(
        `${what}: nothing of it left in the body`,
        (await page.raw
          .locator(`${tid('section-pane')} > div:last-child ${tid('section-lead')}`)
          .count()) === 0,
      )
    }
    check(
      'the back arrow sits in the same place in all nine',
      spots.size === 1,
      [...spots].join(' | '),
    )
  },
)
