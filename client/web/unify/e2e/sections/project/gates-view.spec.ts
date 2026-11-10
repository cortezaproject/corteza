import {
  appReady,
  BASE_URL,
  byTestId,
  expect,
  fillsOnHover,
  signIn,
  shot,
  SIGNED_OUT,
  STORAGE_STATE,
  test,
  watchForCrashes,
} from '../../fixtures'
import { addOwnerAndBuilder, removeProject } from './_members'

// Setup › Approval Gates (components/gates) shows its gates as cards or as a
// list from the header's toggle; the choice holds across a reload, and a row
// opens its gate where a card does: its stage's Sign-off. A link naming a gate
// in Setup's `panel` query lands there too. A stage's Sign-off holds its own
// gate and a row per gate on one of its sections, which opens that section,
// and the stage's menu lists it under its own heading with the gates' state.
// A section's own gate is raised by one person and signed by another in a
// band under the section's title, and its nav row and the Sign-off follow.
// The companion's High-risk regime gates the suggested sections too, and a
// stage opens onto its sections to gate one more.
// The projects and members are made and removed here, through the API.

const STAMP = Date.now()

test.describe('Setup › Approval Gates as a list', () => {
  let projectID = ''

  test.beforeAll(async ({ api }) => {
    const project = await api.system('projectCreate', {
      handle: `e2e_gates_${STAMP}`,
      meta: { name: `e2e gates ${STAMP}` },
    })
    projectID = project.projectID
  })

  test.afterAll(async ({ api }) => {
    // Best-effort: an e2e leftover is noise, not a failure.
    if (projectID) await api.system('projectDelete', { projectID }).catch(() => {})
  })

  test('the gates switch to rows, stay rows after a reload and open from a row', async ({
    page,
  }) => {
    const crashes = watchForCrashes(page)
    await page.goto(`/projects/${projectID}/setup/gates`)
    await appReady(page)

    const cards = page.locator('[data-test-id^="gate-card-"]')
    await expect(cards.first()).toBeVisible()
    const gates = await cards.count()

    await byTestId(page, 'view-list').click()
    const rows = byTestId(page, 'gates-table').locator('tbody tr')
    await expect(rows).toHaveCount(gates)
    await expect(cards).toHaveCount(0)

    await page.reload()
    await appReady(page)
    await expect(rows).toHaveCount(gates)

    // The section menu's other rows rest soft and fill on hover, as the list's do.
    const navRow = byTestId(page, 'section-history')
    await fillsOnHover(navRow, navRow.locator('[data-entity-part="tile"]'))

    await rows.first().click()
    await expect(page).toHaveURL(new RegExp(`/projects/${projectID}/setup/signoff$`))
    await expect(byTestId(page, 'gate-head-setup')).toBeVisible()
    expect(crashes).toEqual([])
  })

  test("a stage's Sign-off holds its gate and opens its sections' gates", async ({ page, api }) => {
    const crashes = watchForCrashes(page)
    await api.system('projectUpdateGates', {
      projectID,
      keys: ['build', 'build.dataLayer'],
      quorum: 'all',
    })

    await page.goto(`/projects/${projectID}/setup/gates?panel=build`)
    await appReady(page)
    await expect(page).toHaveURL(new RegExp(`/projects/${projectID}/build/signoff$`))
    await expect(byTestId(page, 'gate-head-build')).toBeVisible()
    await expect(byTestId(page, 'gate-raise-build')).toBeVisible()

    await expect(byTestId(page, 'nav-group-signoff')).toBeVisible()
    await expect(byTestId(page, 'section-mark-signoff')).toHaveAttribute(
      'data-state',
      'not-requested',
    )

    const row = byTestId(page, 'signoff-section-build.dataLayer')
    await expect(row).toHaveAttribute('data-state', 'not-requested')
    await row.click()
    await expect(page).toHaveURL(new RegExp(`/projects/${projectID}/build/dataLayer$`))

    await page.goto(`/projects/${projectID}/govern/signoff`)
    await appReady(page)
    await expect(byTestId(page, 'signoff-none')).toBeVisible()
    await expect(byTestId(page, 'section-signoff')).toHaveCount(0)
    expect(crashes).toEqual([])
  })

  test('the companion gates single sections inside a stage', async ({ page, api }) => {
    const crashes = watchForCrashes(page)
    await api.system('projectUpdateGates', { projectID, keys: ['comply'], quorum: 'all' })
    await page.goto(`/projects/${projectID}/setup/gates`)
    await appReady(page)
    await byTestId(page, 'companion-open').click()
    await byTestId(page, 'companion-card-segregated').click()
    await byTestId(page, 'companion-continue').click()

    const build = byTestId(page, 'companion-switch-build')
    await expect(byTestId(page, 'companion-switch-build.dataLayer')).toHaveCount(0)
    await byTestId(page, 'companion-switch-open-build').click()
    await expect(byTestId(page, 'companion-switch-build.dataLayer')).toHaveAttribute(
      'data-state',
      'on',
    )
    await expect(byTestId(page, 'companion-switch-build.dataLayer')).toContainText('Suggested')
    const pages = byTestId(page, 'companion-switch-build.pages')
    await expect(pages).toHaveAttribute('data-state', 'off')
    await pages.getByRole('switch').click()
    await expect(pages).toHaveAttribute('data-state', 'on')
    await expect(build).toContainText('3 sections gated')
    await shot(page, 'gates-companion-sections')

    await byTestId(page, 'companion-continue').click()
    await byTestId(page, 'companion-continue').click()
    await byTestId(page, 'companion-apply').click()
    await expect
      .poll(async () => (await api.system('projectGates', { projectID })).settings.keys)
      .toEqual([
        'setup',
        'context',
        'context.policies',
        'build',
        'build.dataLayer',
        'build.agents',
        'build.pages',
        'govern',
        'manage',
        'comply',
      ])
    await expect(byTestId(page, 'gate-card-build.pages')).toContainText(
      'Section gate · inside Build',
    )
    expect(crashes).toEqual([])
  })
})

test.describe.serial("a section's own gate", () => {
  test.use({ storageState: SIGNED_OUT })

  const OWNER = `e2e-gate-owner-${STAMP}@local.dev`
  const BUILDER = `e2e-gate-builder-${STAMP}@local.dev`
  const PASSWORD = `Members-${STAMP}!A1`
  const KEY = 'build.agents'
  let projectID = ''
  const userIDs: string[] = []

  test.beforeAll(async ({ api }) => {
    const project = await api.system('projectCreate', {
      handle: `e2e_section_gate_${STAMP}`,
      meta: { name: `e2e section gate ${STAMP}` },
    })
    projectID = project.projectID
    await addOwnerAndBuilder(
      api,
      projectID,
      { owner: OWNER, builder: BUILDER, password: PASSWORD },
      userIDs,
    )
    await api.system('projectUpdateGates', { projectID, keys: [KEY], quorum: 'all' })
  })

  test.afterAll(async ({ api }) => {
    await removeProject(api, projectID, userIDs)
  })

  test('is raised and signed in the band under its title', async ({ page, browser }) => {
    const admin = await browser.newContext({ baseURL: BASE_URL, storageState: STORAGE_STATE })
    const adminPage = await admin.newPage()
    await adminPage.goto(`/projects/${projectID}/build/agents`)
    await appReady(adminPage)
    const band = byTestId(adminPage, `section-gate-${KEY}`)
    await expect(band).toHaveAttribute('data-state', 'not-requested')
    await expect(byTestId(adminPage, 'section-gate-line')).toContainText('Governance owner')
    await byTestId(adminPage, `gate-raise-${KEY}`).click()
    await byTestId(adminPage, 'gate-note-input').fill(`Two agents may now write ${STAMP}`)
    await byTestId(adminPage, 'gate-note-confirm').click()
    await expect(band).toHaveAttribute('data-state', 'awaiting')
    await admin.close()

    await signIn(page.context(), OWNER, PASSWORD)
    await page.goto(`/projects/${projectID}/build/agents`)
    await appReady(page)
    const owned = byTestId(page, `section-gate-${KEY}`)
    await expect(owned).toHaveAttribute('data-state', 'awaiting')
    await expect(byTestId(page, 'section-mark-agents')).toHaveAttribute('data-state', 'awaiting')
    await byTestId(page, `gate-sign-${KEY}`).click()
    await byTestId(page, 'gate-note-input').fill('Reviewed the write access')
    await byTestId(page, 'gate-note-confirm').click()
    await expect(owned).toHaveAttribute('data-state', 'signed')
    await expect(byTestId(page, 'section-mark-agents')).toHaveAttribute('data-state', 'signed')

    await byTestId(page, 'section-gate-state').click()
    await expect(page).toHaveURL(
      new RegExp(`/projects/${projectID}/build/signoff\\?gate=build\\.agents$`),
    )
    await expect(byTestId(page, `gate-head-${KEY}`)).toBeVisible()
    await expect(byTestId(page, 'gate-panel-requests')).toContainText('Reviewed the write access')
  })
})
