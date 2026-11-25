import type { Page } from '@playwright/test'
import { byTestId, contextAs, expect, openApi, test } from '../../fixtures'
import { removeProject } from './_members'

// Setup › Project Summary (components/summary/ProjectSummary): a version's
// own name, description, domain and tile, its GDPR role and Data Protection
// Officer, and its quality management system. Each version keeps its own, only
// the draft edits them, and the landing shows a chain's live version. Edit is
// gone from the landing: Summary is where a project's details change.
//
// One chain (live v1, draft v2) with a member holding the DPO role is made
// through the API; a second project is made through the landing's dialog.
// Both and the member are removed at the end.
const STAMP = Date.now()
const V1 = `e2e Summary ${STAMP}`
const DPO = `e2e-summary-dpo-${STAMP}@local.dev`
const PASSWORD = `Summary-${STAMP}!A1`
const CREATED = `e2e Summary created ${STAMP}`

test.describe.serial('Setup › Project Summary', () => {
  let liveID = ''
  let draftID = ''
  let dpoID = ''
  const userIDs: string[] = []
  const projectIDs: string[] = []

  // A first load can end on the home page; go again until the summary shows.
  const open = async (page: Page, id: string) => {
    const path = `/projects/${id}/setup/summary`
    await expect(async () => {
      if (!page.url().includes(path)) await page.goto(path)
      await expect(byTestId(page, 'summary-details')).toBeVisible({ timeout: 10000 })
    }).toPass({ timeout: 60000 })
  }

  const save = async (page: Page) => {
    await byTestId(page, 'summary-save').click()
    await expect(byTestId(page, 'panel-status')).toHaveAttribute('data-status', 'saved')
    await expect(byTestId(page, 'summary-save')).toBeDisabled()
  }

  const card = (page: Page) => byTestId(page, `project-card-${liveID}`)

  test.beforeAll(async ({ api, browser }) => {
    const project = await api.system('projectCreate', {
      handle: `e2e_summary_${STAMP}`,
      meta: { short: V1 },
    })
    liveID = project.projectID
    projectIDs.push(liveID)

    const groups = await api.system('userGroupList', { limit: 1 })
    const user = await api.system('userCreate', {
      email: DPO,
      name: 'Dana Protect',
      userGroupID: groups.set[0].userGroupID,
    })
    dpoID = user.userID
    userIDs.push(dpoID)
    await api.system('projectAddMember', {
      projectID: liveID,
      userID: dpoID,
      role: 'data-protection-officer',
    })

    // Published past one gate: the DPO raises it, the administrator signs.
    await api.system('userSetPassword', { userID: dpoID, password: PASSWORD })
    await api.system('projectUpdateGates', { projectID: liveID, keys: ['comply'], quorum: 'one' })
    const context = await contextAs(browser, DPO, PASSWORD)
    try {
      const raised = await (
        await openApi(context)
      ).system('projectRaiseGateRequest', { projectID: liveID, gate: 'comply', note: 'Ready' })
      const gate = raised.gates.find((g: any) => g.key === 'comply').request
      await api.system('projectSignGateRequest', {
        projectID: liveID,
        requestID: gate.id,
        note: 'Reviewed',
      })
    } finally {
      await context.close()
    }
    await api.system('projectPublish', { projectID: liveID, confirm: true })
    draftID = (await api.system('projectCreateRevision', { projectID: liveID })).projectID
  })

  test.afterAll(async ({ api }) => {
    for (const id of [draftID, ...projectIDs.slice(1)])
      if (id) await api.system('projectDelete', { projectID: id }).catch(() => {})
    await removeProject(api, liveID, userIDs)
  })

  test('the landing shows the live version, its draft on the List view and no Edit', async ({
    page,
  }) => {
    await page.goto('/projects')
    await expect(card(page)).toBeVisible({ timeout: 30000 })
    await expect(card(page)).toContainText(V1)
    await expect(card(page)).toContainText('Live v1')
    await expect(card(page)).not.toContainText('in draft')
    await expect(page.locator('[data-test-id^="project-edit-"]')).toHaveCount(0)
    await byTestId(page, 'landing-view-list').click()
    await expect(byTestId(page, `project-draft-${liveID}`)).toHaveText('v2 in draft')
  })

  test('a version edits only itself', async ({ page }) => {
    await open(page, draftID)
    await byTestId(page, 'summary-name').fill(`${V1} v2`)
    await byTestId(page, 'summary-domain').fill('Procurement · ERP')
    await save(page)

    await page.reload()
    await open(page, draftID)
    await expect(byTestId(page, 'summary-name')).toHaveValue(`${V1} v2`)
    await expect(byTestId(page, 'summary-domain')).toHaveValue('Procurement · ERP')

    // The live version keeps its name, and the landing shows it.
    await open(page, liveID)
    await expect(byTestId(page, 'summary-name')).toHaveValue(V1)
    await page.goto('/projects')
    await expect(card(page)).toContainText(V1)
    await expect(card(page)).not.toContainText(`${V1} v2`)
    await expect(card(page)).not.toContainText('Procurement · ERP')

    // The live version reads only: the version's lock, no Save, no rights notice.
    await open(page, liveID)
    await expect(byTestId(page, 'read-only-note')).toBeVisible()
    await expect(byTestId(page, 'summary-name')).toBeDisabled()
    await expect(byTestId(page, 'summary-save')).toHaveCount(0)
    await expect(byTestId(page, 'summary-read-only')).toHaveCount(0)

    // The lock band opens the draft on the same section, where it is gone.
    await byTestId(page, 'read-only-open-draft').click()
    await expect(page).toHaveURL(new RegExp(`/projects/${draftID}/setup/summary`))
    await expect(byTestId(page, 'summary-details')).toBeVisible()
    await expect(byTestId(page, 'read-only-note')).toHaveCount(0)
  })

  test('the API refuses to change a live version', async ({ api }) => {
    const live = await api.system('projectRead', { projectID: liveID })
    await expect(
      api.system('projectUpdate', {
        projectID: liveID,
        handle: live.handle,
        config: live.config,
        meta: { ...live.meta, short: `${V1} live` },
        updatedAt: live.updatedAt,
      }),
    ).rejects.toThrow(/read-only|draft/i)
    expect((await api.system('projectRead', { projectID: liveID })).meta.short).toBe(V1)
  })

  test('privacy and the quality management system are kept', async ({ page }) => {
    await open(page, draftID)

    await byTestId(page, 'summary-tab-privacy').click()
    await byTestId(page, 'summary-gdpr-role').click()
    await page.getByRole('option', { name: 'Processor', exact: true }).click()
    await expect(byTestId(page, 'summary-privacy')).toContainText('Art. 30(2)')

    await byTestId(page, 'summary-dpo').click()
    await byTestId(page, `summary-dpo-${dpoID}`).click()
    await expect(byTestId(page, 'summary-dpo-card')).toContainText('Dana Protect')
    await byTestId(page, 'summary-dpo-phone').fill('+31 20 555 0142')

    await byTestId(page, 'summary-tab-qms').click()
    await expect(byTestId(page, 'summary-qms-saved')).toContainText('not saved yet')
    const qms = byTestId(page, 'summary-qms-text')
    await expect(qms.locator('h2')).toHaveText(
      'Quality Management System for EU AI Act compliant AI system(s)',
    )
    await expect(qms.locator('h3').first()).toHaveText('Document control')
    await qms.evaluate(el => (el as any).editor.commands.focus('end'))
    await expect(qms).toBeFocused()
    await page.keyboard.press('Enter')
    await page.keyboard.type('Owner: Dana Protect')
    await expect(qms.locator('p').last()).toHaveText('Owner: Dana Protect')
    await save(page)

    await page.reload()
    await open(page, draftID)
    await byTestId(page, 'summary-tab-privacy').click()
    await expect(byTestId(page, 'summary-gdpr-role')).toContainText('Processor')
    await expect(byTestId(page, 'summary-dpo-card')).toContainText('Dana Protect')
    await expect(byTestId(page, 'summary-dpo-phone')).toHaveValue('+31 20 555 0142')
    await byTestId(page, 'summary-tab-qms').click()
    await expect(byTestId(page, 'summary-qms-text').locator('p').last()).toHaveText(
      'Owner: Dana Protect',
    )
    await expect(byTestId(page, 'summary-qms-text').locator('h2')).toHaveCount(1)
    await expect(byTestId(page, 'summary-qms-saved')).toContainText('saved')
    await expect(byTestId(page, 'summary-qms-saved')).not.toContainText('not saved yet')
  })

  test('a new project opens on its summary', async ({ page, api }) => {
    await page.goto('/projects')
    await expect(page.locator('[data-test-id^="project-card-"]').first()).toBeVisible({
      timeout: 30000,
    })
    await byTestId(page, 'landing-add').click()

    // It opens unnamed, its name field focused, and takes its slug from the
    // name it is first given.
    await expect(page).toHaveURL(/\/setup\/summary/, { timeout: 30000 })
    const id = page.url().match(/\/projects\/(\d+)\//)?.[1] || ''
    projectIDs.push(id)
    await expect(byTestId(page, 'summary-name')).toHaveValue('')
    await expect(byTestId(page, 'summary-name')).toBeFocused()

    // Unnamed, it is Untitled in the top bar and the pane's lead, not its address name.
    await expect(byTestId(page, 'topbar-project-name')).toHaveText('Untitled project')
    await expect(byTestId(page, 'pane-header')).toContainText('Untitled project')

    // The top bar follows the name as it is typed, and drops it when the
    // summary is left unsaved.
    await byTestId(page, 'summary-name').fill(CREATED)
    await expect(byTestId(page, 'topbar-project-name')).toHaveText(CREATED)
    await byTestId(page, 'section-gates').click()
    await page.getByRole('button', { name: 'Discard changes' }).click()
    await expect(byTestId(page, 'topbar-project-name')).toHaveText('Untitled project')
    await byTestId(page, 'section-summary').click()
    await byTestId(page, 'summary-name').fill(CREATED)
    await byTestId(page, 'summary-domain').fill('Logistics')
    await save(page)

    const created = await api.system('projectRead', { projectID: id })
    expect(created.meta.short).toBe(CREATED)
    expect(created.handle).toMatch(/^e2e_summary_created_/)
    const ns = await api.compose('namespaceRead', { namespaceID: created.config.namespaceID })
    expect(ns.slug).toBe(created.handle)

    // Nobody holds the DPO role on it yet.
    await byTestId(page, 'summary-tab-privacy').click()
    await expect(byTestId(page, 'summary-dpo-none')).toBeVisible()
    expect((await api.system('projectRead', { projectID: id })).meta.domain).toBe('Logistics')
  })
})
