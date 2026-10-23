// The Companion opens only from its button: on a throwaway draft project, a
// first visit to the empty Data Layer, the empty Agents and the untouched
// Members opens no Companion, and the toolbar's Companion button opens it.
//
// Run: node dev/agent/drive.mjs dev/agent/checks/console/companion-click.mjs
import { check, drive } from '../../drive.mjs'
import { holds, openCompanion, still, throwawayProject, tid } from './_shared.mjs'

const S = {}

// Whether a Companion dialog shows up within a few seconds of the page loading.
const opensItself = page =>
  holds(page, () => !!document.querySelector('[data-test-id="companion"]'), null, 4000)

drive('a draft project with nothing in it', async () => {
  Object.assign(S, throwawayProject(`Companion click ${Date.now().toString(36)}`))
  check('made', !!S.projectID, JSON.stringify(S))
})

drive('the empty Data Layer opens no Companion until its button is clicked', async page => {
  await page.open(`/projects/${S.projectID}/build/dataLayer`, { until: tid('dl-empty') })
  await still(page)
  check('no Companion on load', !(await opensItself(page)))
  check(
    'New module and Companion are on the toolbar',
    (await page.raw.locator(`${tid('dl-toolbar')} ${tid('dl-new')}`).count()) === 1 &&
      (await page.raw.locator(`${tid('dl-toolbar')} ${tid('companion-open')}`).count()) === 1,
  )
  await openCompanion(page, tid('dl-toolbar'))
  check('the button opens it', (await page.text(tid('companion-stage'))).includes('3.1'))
})

drive('the empty Agents opens no Companion', async page => {
  await page.open(`/projects/${S.projectID}/build/agents`, { until: tid('ag-toolbar') })
  await still(page)
  check('no Companion on load', !(await opensItself(page)))
})

drive("the project's first Members visit opens no Companion", async page => {
  await page.open(`/projects/${S.projectID}/setup/members`, { until: tid('roles-card') })
  await still(page)
  check('no Companion on load', !(await opensItself(page)))
  check('and can be opened', (await page.raw.locator(tid('companion-open')).count()) === 1)
})
