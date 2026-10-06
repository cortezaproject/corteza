import { check, drive } from '../../drive.mjs'
import { fileURLToPath } from 'node:url'
import { mkdirSync, readFileSync, writeFileSync } from 'node:fs'
import {
  api,
  applied,
  closeBy,
  gone,
  liveProject,
  moves,
  next,
  openCopilot,
  step,
  still,
  throwawayProject,
} from './_shared.mjs'

// The co-pilot shell and flow 1.1 (Project roles and members), end to end on
// a throwaway draft project made through the API; the read-only check runs on
// the active CRM project (never written).
const SP = fileURLToPath(new URL('../../.state/console-checks', import.meta.url))
mkdirSync(SP, { recursive: true })
const SHOTS = `${SP}/cp`
const STATE = `${SP}/copilot.state.json`
const ACTIVE = liveProject(`Live ${Date.now().toString(36)}`).projectID
const USER = '508572337109860353' // test_user
const NAME = `Co-pilot drive ${Date.now().toString(36)}`

const tid = id => `[data-test-id="${id}"]`
const count = (page, sel) => page.raw.locator(sel).count()
const text = async (page, sel) => (await page.text(sel)).replace(/\s+/g, ' ').trim()
const state = () => JSON.parse(readFileSync(STATE, 'utf8'))
const path = () => `/projects/${state().projectID}/setup/members`
const title = page => text(page, tid('copilot-title'))
const cell = (page, area, cap) =>
  page.raw.locator(tid(`copilot-cell-${area}-${cap}`)).getAttribute('data-state')
const card = (page, key) => page.raw.locator(tid(`copilot-card-${key}`)).getAttribute('data-state')
const chip = async (page, role, stage) => text(page, tid(`role-chip-${role}-${stage}`))
const shot = (page, name) => page.raw.screenshot({ path: `${SHOTS}/${name}.png` })

// A selector for `id` once its `attr` reads `value`.
const at = (id, value, attr = 'data-state') => `${tid(id)}[${attr}="${value}"]`
const selected = id => at(id, 'true', 'aria-selected')

drive('a new draft project is made through the API', async () => {
  const { projectID } = throwawayProject(NAME)
  check('the project exists', !!projectID, projectID)
  writeFileSync(STATE, JSON.stringify({ projectID }))
})

drive(
  'Setup roles is read-only with a Co-pilot button, and the co-pilot opens on step 1',
  async page => {
    await page.raw.setViewportSize({ width: 1440, height: 900 })
    await page.open(path(), { until: tid('roles-card') })
    check('no Edit on any role', (await count(page, '[data-test-id^="role-edit-"]')) === 0)
    check('one Co-pilot button', (await count(page, tid('copilot-open'))) === 1)
    const lead = await page.raw.locator(tid('section-lead')).boundingBox()
    const btn = await page.raw.locator(tid('copilot-open')).boundingBox()
    check(
      'Co-pilot sits at the right of the lead row',
      !!lead &&
        !!btn &&
        btn.x + btn.width > lead.x + lead.width - 4 &&
        btn.y < lead.y + lead.height,
    )
    check('no banner before any apply', (await count(page, tid('copilot-banner'))) === 0)
    await still(page)
    await shot(page, 'page-before')

    await openCopilot(page)
    check('the modal is open', (await count(page, tid('copilot'))) === 1)
    check(
      'reads Co-pilot',
      (await page.raw.locator(tid('copilot')).innerText()).includes('Co-pilot'),
    )
    check(
      'stage line',
      (await text(page, tid('copilot-stage'))) === 'STAGE 1.1 · PROJECT ROLES AND MEMBERS',
      await text(page, tid('copilot-stage')),
    )
    check(
      'Plain is the default depth',
      (await page.raw.locator(tid('copilot-depth-plain')).getAttribute('aria-selected')) === 'true',
    )
    check(
      'no Setup neighbours while no other Setup flow exists',
      (await count(page, tid('copilot-neighbours'))) === 0,
    )
    check(
      'step 1 is current',
      (await page.raw.locator(tid('copilot-step-1')).getAttribute('data-state')) === 'current',
    )
    check('step 1 title', (await title(page)) === 'What actually happens on this project?')
    check(
      'rail note',
      (await text(page, tid('copilot-rail-note'))) ===
        'Everything here is available on the Project roles and members page. The co-pilot only orders the decisions and explains them.',
    )
    check('Step 1 of 5', (await text(page, tid('copilot-step-count'))) === 'Step 1 of 5')
    check('no Back on step 1', (await count(page, tid('copilot-back'))) === 0)
    check('Continue on step 1', (await count(page, tid('copilot-continue'))) === 1)
    check('five duty cards', (await count(page, '[data-test-id^="copilot-card-"]')) === 5)
    check('no "Some other duty" row', (await page.raw.getByText('Some other duty').count()) === 0)
    await shot(page, 'cp-1-duties')
  },
)

drive('the rail moves both ways, Continue and Back step through', async page => {
  await page.open(path(), { until: tid('copilot-open') })
  await openCopilot(page)
  await step(page, 4)
  check('rail jumps forward to Permissions', (await title(page)) === 'What may each role do?')
  check(
    'steps before read done',
    (await page.raw.locator(tid('copilot-step-2')).getAttribute('data-state')) === 'done',
  )
  check('done step shows a tick', (await text(page, tid('copilot-step-1'))).startsWith('✓'))
  check(
    'step after reads upcoming',
    (await page.raw.locator(tid('copilot-step-5')).getAttribute('data-state')) === 'upcoming',
  )
  await step(page, 2)
  check('rail jumps back to Roles', (await title(page)) === 'The role set')
  await next(page)
  check('Continue goes to People', (await title(page)) === 'Who holds each role?')
  await moves(page, tid('copilot-back'))
  check('Back goes to Roles', (await title(page)) === 'The role set')
  await step(page, 5)
  check(
    'last step offers the flow label',
    (await text(page, tid('copilot-apply'))) === 'Apply to the project',
  )
  check('no Continue on the last step', (await count(page, tid('copilot-continue'))) === 0)
})

drive('the Why panel opens, swaps Plain for Technical, and closes on a step change', async page => {
  await page.open(path(), { until: tid('copilot-open') })
  await openCopilot(page)
  check('collapsed at first', (await count(page, tid('copilot-why-body'))) === 0)
  check(
    'why title',
    (await text(page, tid('copilot-why'))) === 'Why some duties cannot be switched off',
  )
  await page.click(tid('copilot-why'), { until: tid('copilot-why-body') })
  const plain = await text(page, tid('copilot-why-text'))
  check('plain text', plain.startsWith('The EU AI Act, ISO/IEC 42001 and the NIST AI RMF'), plain)
  check('plain carries the extra line', (await count(page, tid('copilot-why-extra'))) === 1)
  await page.click(tid('copilot-depth-technical'), { until: selected('copilot-depth-technical') })
  const technical = await text(page, tid('copilot-why-text'))
  check(
    'technical text differs',
    technical !== plain && technical.startsWith('The four required duties are fixed'),
    technical,
  )
  check(
    'Technical is selected',
    (await page.raw.locator(tid('copilot-depth-technical')).getAttribute('aria-selected')) ===
      'true',
  )
  await next(page)
  check('panel closed on the next step', (await count(page, tid('copilot-why-body'))) === 0)
  await page.click(tid('copilot-why'), { until: tid('copilot-why-body') })
  check(
    'depth kept on the next step',
    (await text(page, tid('copilot-why-text'))).startsWith('The project has six fixed roles'),
  )
  await page.click(tid('copilot-depth-plain'), { until: selected('copilot-depth-plain') })
  await shot(page, 'cp-2-roles-why')
})

drive(
  'required duties stay ticked; leaving the DPO out drops it from people and permissions',
  async page => {
    await page.open(path(), { until: tid('copilot-open') })
    await openCopilot(page)
    for (const key of ['executive', 'governance', 'ownership', 'building']) {
      await page.raw.locator(tid(`copilot-card-${key}`)).dispatchEvent('click')
      check(
        `${key} is marked locked`,
        (await page.raw.locator(tid(`copilot-card-${key}`)).getAttribute('aria-disabled')) ===
          'true',
      )
      check(`${key} stays ticked`, (await card(page, key)) === 'on')
    }
    check('Personal data ticked by default', (await card(page, 'personalData')) === 'on')
    await page.click(tid('copilot-card-personalData'), {
      until: at('copilot-card-personalData', 'off'),
    })
    check('Personal data unticks', (await card(page, 'personalData')) === 'off')
    await step(page, 2)
    check(
      'role set has no DPO',
      (await count(page, tid('copilot-card-data-protection-officer'))) === 0,
    )
    await step(page, 3)
    check(
      'people has no DPO card',
      (await count(page, tid('copilot-role-data-protection-officer'))) === 0,
    )
    await step(page, 4)
    check(
      'permissions has no DPO tab',
      (await count(page, tid('copilot-perm-tab-data-protection-officer'))) === 0,
    )

    await step(page, 1)
    await page.click(tid('copilot-card-personalData'), {
      until: at('copilot-card-personalData', 'on'),
    })
    await step(page, 2)
    check('DPO back in the set', (await card(page, 'data-protection-officer')) === 'on')
    await page.raw.locator(tid('copilot-card-builder')).dispatchEvent('click')
    check('Builder is locked in the set', (await card(page, 'builder')) === 'on')
    await page.click(tid('copilot-card-data-protection-officer'), {
      until: at('copilot-card-data-protection-officer', 'off'),
    })
    check('DPO unticks on the role step', (await card(page, 'data-protection-officer')) === 'off')
    await step(page, 3)
    check(
      'people has no DPO after the role step untick',
      (await count(page, tid('copilot-role-data-protection-officer'))) === 0,
    )
    await step(page, 4)
    check(
      'no DPO tab after the role step untick',
      (await count(page, tid('copilot-perm-tab-data-protection-officer'))) === 0,
    )
    check('four role tabs', (await count(page, '[data-test-id^="copilot-perm-tab-"]')) === 4)
  },
)

drive(
  'a holder, a matrix cell and a section rule are applied, shown and kept after a reload',
  async page => {
    await page.raw.setViewportSize({ width: 1440, height: 900 })
    await page.open(path(), { until: tid('copilot-open') })
    const before = await text(page, tid('role-count-builder'))
    await openCopilot(page)
    await step(page, 3)
    check(
      'Builder starts with nobody',
      (await text(page, tid('copilot-count-builder'))) === '0 members',
    )
    check(
      'required empty note',
      (await page.raw.locator(tid('copilot-role-builder')).innerText()).includes(
        'Nobody in this role yet — a regulator asks for this one by name.',
      ),
    )
    check(
      'summary note names the gaps',
      (await text(page, tid('copilot-people-note'))).startsWith(
        'Required roles with nobody in them:',
      ),
    )
    await page.fill(tid('copilot-search-builder'), 'test_user', {
      until: tid(`copilot-search-builder-add-${USER}`),
    })
    check(
      'at most five results',
      (await count(page, '[data-test-id^="copilot-search-builder-add-"]')) <= 5,
    )
    await page.click(tid(`copilot-search-builder-add-${USER}`), {
      until: tid(`copilot-holder-remove-builder-${USER}`),
    })
    check(
      'holder chip shows',
      (await count(page, tid(`copilot-holder-remove-builder-${USER}`))) === 1,
    )
    check('count reads 1 member', (await text(page, tid('copilot-count-builder'))) === '1 member')
    check(
      'search cleared after adding',
      (await page.raw.locator(tid('copilot-search-builder')).inputValue()) === '',
    )
    await page.fill(tid('copilot-search-builder'), 'zzzz-nobody-here', {
      until: tid('copilot-search-builder-none'),
    })
    check(
      'no-match copy',
      (await text(page, tid('copilot-search-builder-none'))) ===
        'Nobody in the organisation matches that search.',
    )
    await page.fill(tid('copilot-search-builder'), '')
    await shot(page, 'cp-3-people')

    await step(page, 4)
    await page.click(tid('copilot-perm-tab-builder'), {
      until: selected('copilot-perm-tab-builder'),
    })
    check(
      'Builder tab reads 6 areas',
      (await text(page, tid('copilot-perm-badge-builder'))) === '6 areas',
    )
    check('build grant off at first', (await cell(page, 'build', 'grant')) === 'off')
    await page.click(tid('copilot-cell-build-grant'), {
      until: at('copilot-cell-build-grant', 'own'),
    })
    check('build grant on, own rule', (await cell(page, 'build', 'grant')) === 'own')
    await page.click(tid('copilot-expand-build'), {
      until: tid('copilot-cell-build.dataLayer-edit'),
    })
    check(
      'Data Layer inherits first',
      (await cell(page, 'build.dataLayer', 'edit')) === 'inherited',
    )
    await page.click(tid('copilot-cell-build.dataLayer-edit'), {
      until: at('copilot-cell-build.dataLayer-edit', 'off'),
    })
    check('toggled cell is off', (await cell(page, 'build.dataLayer', 'edit')) === 'off')
    check(
      'the rest of the section became its own rule',
      (await cell(page, 'build.dataLayer', 'read')) === 'own',
    )
    check(
      'stage note counts one own rule',
      (await text(page, tid('copilot-stage-note-build'))) === '11 sections · 1 with its own rule',
    )
    check(
      'Reset offered on the section',
      (await count(page, tid('copilot-section-reset-build.dataLayer'))) === 1,
    )
    const note = await text(page, tid('copilot-perm-note'))
    check(
      'note says what Builder may do',
      note.startsWith('Builder may — ') &&
        note.includes('Build: Read, Edit, Request approval, Grant approval') &&
        note.includes('Data Layer: Read, Request approval, Grant approval'),
      note,
    )
    await shot(page, 'cp-4-permissions')

    await step(page, 5)
    check('review title', (await title(page)) === 'Ready to apply')
    check(
      'required duties row',
      (await text(page, tid('copilot-review-row-0'))).includes(
        'Executive accountability, AI governance and oversight, Project ownership and release, Building and testing',
      ),
    )
    check(
      'other duties row',
      (await text(page, tid('copilot-review-row-1'))).includes('Personal data'),
    )
    check(
      'role set row',
      (await text(page, tid('copilot-review-row-2'))).includes(
        'Executive authority, Governance owner, Project Owner, Builder, Data Protection Officer',
      ),
    )
    const holders = await text(page, tid('copilot-review-row-holders-builder'))
    check(
      'Builder holders row',
      holders.startsWith('BUILDER') && holders.length > 'BUILDER Edit'.length,
      holders,
    )
    const may = await text(page, tid('copilot-review-row-may-builder'))
    check(
      'Builder · may row',
      may.startsWith('BUILDER · MAY') &&
        may.includes('Data Layer: Read, Request approval, Grant approval'),
      may,
    )
    check(
      'one may row per role in the set',
      (await count(page, '[data-test-id^="copilot-review-row-may-"]')) === 5,
    )
    await shot(page, 'cp-5-review')
    await moves(page, tid('copilot-review-edit-3'), { nth: 0 })
    check('Edit jumps to People', (await title(page)) === 'Who holds each role?')
    await step(page, 5)

    await applied(page)
    check('modal closed', (await count(page, tid('copilot'))) === 0)
    check(
      'banner shows the result',
      (await text(page, tid('copilot-banner'))) === 'Applied to this project.',
    )
    check('row count moved', (await text(page, tid('role-count-builder'))) !== before, before)
    check('Builder holds the person', (await count(page, `${tid('role-holders-builder')}`)) === 1)
    check(
      'Build chip reads Full +1',
      (await chip(page, 'builder', 'build')) === 'Build Full +1',
      await chip(page, 'builder', 'build'),
    )
    check('Customised shows', (await count(page, tid('role-customised-builder'))) === 1)
    await still(page)
    await shot(page, 'page-banner')

    await page.click(tid('copilot-banner-dismiss'), { settle: 0 })
    await gone(page, tid('copilot-banner'))
    check('banner dismissed', (await count(page, tid('copilot-banner'))) === 0)

    await page.open(path(), { until: tid('role-chip-builder-build') })
    check('holder kept after reload', (await count(page, tid('role-holders-builder'))) === 1)
    check(
      'Build Full +1 kept after reload',
      (await chip(page, 'builder', 'build')) === 'Build Full +1',
    )
    check('Customised kept after reload', (await count(page, tid('role-customised-builder'))) === 1)
  },
)

drive(
  'Do it manually keeps the draft; reopening re-seeds people and capabilities from live data',
  async page => {
    await page.open(path(), { until: tid('copilot-open') })
    await openCopilot(page)
    await page.click(tid('copilot-card-personalData'), {
      until: at('copilot-card-personalData', 'off'),
    })
    await step(page, 3)
    check(
      'live holder seeded',
      (await count(page, tid(`copilot-holder-remove-builder-${USER}`))) === 1,
    )
    await page.click(tid(`copilot-holder-remove-builder-${USER}`), { settle: 0 })
    await gone(page, tid(`copilot-holder-remove-builder-${USER}`))
    check(
      'holder removed in the draft',
      (await count(page, tid(`copilot-holder-remove-builder-${USER}`))) === 0,
    )
    await step(page, 4)
    await page.click(tid('copilot-perm-tab-builder'), {
      until: selected('copilot-perm-tab-builder'),
    })
    await page.click(tid('copilot-cell-setup-edit'), {
      until: at('copilot-cell-setup-edit', 'own'),
    })
    check('setup edit on in the draft', (await cell(page, 'setup', 'edit')) === 'own')
    await closeBy(page, 'copilot-manual')
    check('modal closed by Do it manually', (await count(page, tid('copilot'))) === 0)
    check(
      'nothing applied: holder still on the page',
      (await count(page, tid('role-holders-builder'))) === 1,
    )
    check('no banner from a manual close', (await count(page, tid('copilot-banner'))) === 0)

    await openCopilot(page)
    check('reopens on step 1', (await title(page)) === 'What actually happens on this project?')
    check('duty choice kept from the draft', (await card(page, 'personalData')) === 'off')
    await step(page, 3)
    check(
      'people re-seeded from live',
      (await count(page, tid(`copilot-holder-remove-builder-${USER}`))) === 1,
    )
    await step(page, 4)
    check(
      'focused role kept from the draft',
      (await page.raw.locator(tid('copilot-perm-tab-builder')).getAttribute('aria-selected')) ===
        'true',
    )
    check('matrix re-seeded from live', (await cell(page, 'setup', 'edit')) === 'off')
    await closeBy(page, 'copilot-close')
    check('X closes', (await count(page, tid('copilot'))) === 0)
  },
)

drive('removing the holder and restoring the defaults resets the role', async page => {
  await page.open(path(), { until: tid('copilot-open') })
  await openCopilot(page)
  await step(page, 3)
  await page.click(tid(`copilot-holder-remove-builder-${USER}`), { settle: 0 })
  await gone(page, tid(`copilot-holder-remove-builder-${USER}`))
  await step(page, 4)
  await page.click(tid('copilot-perm-tab-builder'), { until: selected('copilot-perm-tab-builder') })
  await page.click(tid('copilot-expand-build'), {
    until: tid('copilot-section-reset-build.dataLayer'),
  })
  await page.click(tid('copilot-section-reset-build.dataLayer'), {
    until: at('copilot-cell-build.dataLayer-read', 'inherited'),
  })
  check('section inherits again', (await cell(page, 'build.dataLayer', 'read')) === 'inherited')
  await page.click(tid('copilot-cell-build-grant'), {
    until: at('copilot-cell-build-grant', 'off'),
  })
  check('build grant off', (await cell(page, 'build', 'grant')) === 'off')
  await step(page, 5)
  check(
    'the review flags Builder, a required role, as held by nobody',
    (await text(
      page,
      `${tid('copilot-review-row-holders-builder')} ${tid('copilot-review-value')}`,
    )) === 'Nobody holds this role yet — it is required',
    await text(page, tid('copilot-review-row-holders-builder')),
  )
  await applied(page)
  check('banner after the second apply', (await count(page, tid('copilot-banner'))) === 1)
  await page.open(path(), { until: tid('role-chip-builder-build') })
  check('Builder empty again', (await text(page, tid('role-count-builder'))) === '0 members')
  check('Build back to R E RA', (await chip(page, 'builder', 'build')) === 'Build R E RA')
  check('Customised gone', (await count(page, tid('role-customised-builder'))) === 0)
})

drive('opening a co-pilot clears the last banner', async page => {
  await page.open(path(), { until: tid('copilot-open') })
  await openCopilot(page)
  await step(page, 5)
  await applied(page)
  check('banner after an apply with no changes', (await count(page, tid('copilot-banner'))) === 1)
  await openCopilot(page)
  await closeBy(page, 'copilot-close')
  check('banner gone once a co-pilot opened', (await count(page, tid('copilot-banner'))) === 0)
})

drive(
  'a refused call stops the apply, puts back what went through, and a retry applies it all',
  async page => {
    await page.open(path(), { until: tid('copilot-open') })
    const before = await text(page, tid('role-count-builder'))
    await openCopilot(page)
    await step(page, 3)
    await page.fill(tid('copilot-search-builder'), 'test_user', {
      until: tid(`copilot-search-builder-add-${USER}`),
    })
    await page.click(tid(`copilot-search-builder-add-${USER}`), {
      until: tid(`copilot-holder-remove-builder-${USER}`),
    })
    await step(page, 4)
    await page.click(tid('copilot-perm-tab-builder'), {
      until: selected('copilot-perm-tab-builder'),
    })
    await page.click(tid('copilot-cell-build-grant'), {
      until: at('copilot-cell-build-grant', 'own'),
    })
    await step(page, 5)

    // The role save is refused once; the member add before it is undone.
    let refused = 0
    await page.raw.route(/\/projects\/\d+\/roles\/builder$/, route => {
      if (route.request().method() !== 'PUT' || refused) return route.continue()
      refused++
      return route.fulfill({
        status: 400,
        contentType: 'application/json',
        body: JSON.stringify({ error: { message: 'Refused by the drive suite' } }),
      })
    })
    await page.click(tid('copilot-apply'), { until: tid('copilot-hint') })
    check('the save was refused once', refused === 1, String(refused))
    check('co-pilot stays open', (await count(page, tid('copilot-title'))) === 1)
    check('still on the review step', (await title(page)) === 'Ready to apply')
    const hint = await text(page, tid('copilot-hint'))
    check(
      'hint says nothing changed, what was refused and why',
      /^Nothing was changed\. Save what Builder may do was refused — Refused by the drive suite\. What had gone through before it was put back/.test(
        hint,
      ),
      hint,
    )
    check('no toast covers the buttons', (await page.raw.locator('.p-toast-message').count()) === 0)
    check('no banner on a failure', (await count(page, tid('copilot-banner'))) === 0)
    const members = api('GET', `/system/projects/${state().projectID}/members`).set || []
    check(
      'the member added before the refusal was taken off again',
      !members.some(m => String(m.userID) === USER && m.role === 'builder'),
      JSON.stringify(members),
    )
    await still(page)
    await shot(page, 'cp-apply-failed')

    let adds = 0
    page.raw.on('request', r => {
      if (r.method() === 'POST' && /\/projects\/\d+\/members/.test(r.url())) adds++
    })
    await applied(page)
    check('the retry adds the member once', adds === 1, `${adds} member calls`)
    check(
      'banner after the retry',
      (await text(page, tid('copilot-banner'))) === 'Applied to this project.',
    )
    check('Builder holds the person', (await text(page, tid('role-count-builder'))) !== before)
    check('Build reads Full', (await chip(page, 'builder', 'build')) === 'Build Full')
    await page.raw.unroute(/\/projects\/\d+\/roles\/builder$/)

    await openCopilot(page)
    await step(page, 3)
    await page.click(tid(`copilot-holder-remove-builder-${USER}`), { settle: 0 })
    await gone(page, tid(`copilot-holder-remove-builder-${USER}`))
    await step(page, 4)
    await page.click(tid('copilot-perm-tab-builder'), {
      until: selected('copilot-perm-tab-builder'),
    })
    await page.click(tid('copilot-cell-build-grant'), {
      until: at('copilot-cell-build-grant', 'off'),
    })
    await step(page, 5)
    await applied(page)
    check('back to nobody', (await text(page, tid('role-count-builder'))) === before)
    check('Build back to R E RA', (await chip(page, 'builder', 'build')) === 'Build R E RA')
  },
)

drive('a read-only version offers no Co-pilot', async page => {
  await page.open(`/projects/${ACTIVE}/setup/members`, { until: tid('roles-card') })
  check('read-only note', (await count(page, tid('read-only-note'))) === 1)
  check('no Co-pilot button', (await count(page, tid('copilot-open'))) === 0)
  check('no Edit on any role', (await count(page, '[data-test-id^="role-edit-"]')) === 0)
})
