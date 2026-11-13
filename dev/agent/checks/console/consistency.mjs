// The console's registers, held to one shape on a throwaway draft project
// holding one item of each: the toolbar (create actions left; filter, tools
// and search right; the counts in the section lead), cards (a tinted tile
// that fills on hover, no count in the corner, no edit, delete, remove or
// expand control, no version chip but on policies), and list rows (an icon
// tile first, no unlabelled column).
// Risk's New framework tab adds a framework, not a register item.
// Not walked: Setup's six fixed roles (no search), Pages (a tree), Permissions
// (a matrix), and Custom apps, whose Unlink stays on the card since the
// app has no record in the console.
//
// Run: node dev/agent/drive.mjs dev/agent/checks/console/consistency.mjs
import { check, drive } from '../../drive.mjs'
import { api, mcp, throwawayProject, tid, suiteUser } from './_shared.mjs'

const P = throwawayProject(`Consistency ${Date.now().toString(36)}`)
const ID = P.projectID

mcp('system_project_policy_create', {
  projectID: ID,
  title: 'Acceptable use',
  category: 'use-conduct',
})
mcp('system_project_sensitive_data_create', {
  projectID: ID,
  name: 'Contact details',
  category: 'personal',
  level: 'internal',
})
mcp('system_project_risk_scenario_create', {
  projectID: ID,
  title: 'Wrong denial',
  severity: 'high',
})
mcp('system_project_module_create', { projectID: ID, name: 'Applications', handle: 'applications' })
mcp('system_project_agent_create', { projectID: ID, meta: { short: 'Checker' } })
mcp('system_project_chatbot_create', { projectID: ID, name: 'Helpdesk' })

// Someone holding the default End user role, so End-users lists a person.
const HOLDER = suiteUser().id
const endUser = (api('GET', `/system/roles/?projectID=${ID}`).set || []).find(r =>
  String(r.handle).endsWith('_end_user'),
)
if (endUser) api('POST', `/system/roles/${endUser.roleID}/member/${HOLDER}`)

// Section, its test-id prefix, whether it lists cards here, whether it has
// a list view.
const REGISTERS = [
  ['context/policies', 'policy', true, true],
  ['context/sensitiveData', 'sdr', true, true],
  ['context/riskScenarios', 'risk', true, true],
  ['build/dataLayer', 'dl', true, true],
  ['build/automations', 'au', false, true],
  ['build/agents', 'ag', true, true],
  ['build/chatbots', 'cb', true, true],
  ['build/roles', 'eur', true, true],
  ['build/users', 'eu', true, true],
]

const count = (page, sel) => page.raw.locator(sel).count()

// Every card of a grid, as what the rules look at.
const cards = page =>
  page.raw.evaluate(() =>
    [...document.querySelectorAll('[data-test-id$="-grid"] > *')].map(card => {
      const head = card.firstElementChild
      const tile = head?.querySelector('[data-icon-tile]')
      const corner = head?.lastElementChild
      const ids = [...card.querySelectorAll('[data-test-id]')].map(e =>
        e.getAttribute('data-test-id'),
      )
      return {
        id: card.getAttribute('data-test-id'),
        lifts: !!tile && tile.className.includes('group-hover:text-white'),
        corner: corner && corner !== head.children[1] ? corner.textContent.trim() : '',
        ids,
      }
    }),
  )

for (const [section, p, hasCards, hasList] of REGISTERS) {
  drive(`${section} has the register toolbar`, async page => {
    await page.open(`/projects/${ID}/${section}`, { until: tid(`${p}-toolbar`) })
    check('create on the left', (await count(page, `${tid(`${p}-toolbar-actions`)} button`)) >= 1)
    check(
      'search on the right',
      (await count(page, `${tid(`${p}-toolbar-tools`)} ${tid(`${p}-search`)}`)) === 1,
    )
    const counts = (await page.text(tid(`${p}-counts`))).trim()
    check('the counts in the section lead', /\d/.test(counts), counts)
    const strayPlus = await page.raw.evaluate(
      ([register, toolbar, framework]) =>
        [...(document.querySelector(register)?.querySelectorAll('.pi-plus') || [])].filter(
          e => !e.closest(toolbar) && !e.closest(framework),
        ).length,
      [tid(`${p}-register`), tid(`${p}-toolbar`), tid('framework-new')],
    )
    check('no create control outside the toolbar', strayPlus === 0, strayPlus)
  })

  if (hasCards)
    drive(`${section} cards follow the card rules`, async page => {
      await page.open(`/projects/${ID}/${section}`, { until: tid(`${p}-grid`) })
      const got = await cards(page)
      check('at least one card', got.length >= 1, got.length)
      for (const c of got) {
        check(`${c.id}: a tinted tile that fills on hover`, c.lifts)
        check(`${c.id}: no count in the corner`, !/^(no|\d+) [a-z]+$/i.test(c.corner), c.corner)
        const controls = c.ids.filter(id => /-(edit|delete|remove|toggle)$/.test(id))
        check(`${c.id}: no edit, delete, remove or expand`, !controls.length, controls.join())
        const version = c.ids.filter(id => /-card-version$/.test(id))
        check(`${c.id}: no version chip`, p === 'policy' || !version.length, version.join())
      }
    })

  if (hasCards && hasList)
    drive(`${section} list rows lead with a tile and label every column`, async page => {
      await page.open(`/projects/${ID}/${section}`, { until: tid(`${p}-grid`) })
      await page.click(tid('view-list'), { until: tid(`${p}-table`) })
      const rows = await page.raw.evaluate(
        t =>
          [...document.querySelectorAll(`[data-test-id="${t}"] tbody tr`)].map(
            tr => !!tr.querySelector('td:first-child [class*="text-white"]'),
          ),
        `${p}-table`,
      )
      check('rows listed', rows.length >= 1, rows.length)
      check('every row leads with a tile', rows.every(Boolean), rows.join())
      const blank = await page.raw.evaluate(
        t =>
          [...document.querySelectorAll(`[data-test-id="${t}"] thead th`)].filter(
            th => !th.textContent.trim(),
          ).length,
        `${p}-table`,
      )
      check('no unlabelled column', blank === 0, blank)
      await page.click(tid('view-cards'), { until: tid(`${p}-grid`) })
    })
}

// The entry's status as the server holds it.
const sdrStatus = () =>
  (mcp('system_project_sensitive_data_lookup', { projectID: ID }).sensitiveData || [])[0]?.status

drive(
  'a sensitive data entry changes status by its header actions, never a dropdown',
  async page => {
    await page.open(`/projects/${ID}/context/sensitiveData`, { until: tid('sdr-grid') })
    await page.click(`${tid('sdr-grid')} > *`, { nth: 0, until: tid('sdr-status') })
    check('no status dropdown', (await count(page, '#sdr-status')) === 0)
    check('reads Draft', (await page.text(tid('sdr-status'))).trim() === 'Draft')
    check('offers only Send for review', (await count(page, '[data-test-id^="sdr-status-"]')) === 1)
    await page.click(tid('sdr-status-under-review'), { until: tid('sdr-status-active') })
    check('reads Under review', (await page.text(tid('sdr-status'))).trim() === 'Under review')
    check(
      'then offers Mark active and Back to draft',
      (await count(page, tid('sdr-status-draft'))) === 1,
    )
    let saved = ''
    for (let i = 0; i < 20 && saved !== 'under-review'; i++) {
      saved = sdrStatus()
      if (saved !== 'under-review') await page.raw.waitForTimeout(250)
    }
    check('saved on the server', saved === 'under-review', saved)
  },
)
