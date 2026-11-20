import {
  BASE_URL,
  byTestId,
  clientsOn,
  expect as baseExpect,
  signIn,
  SIGNED_OUT,
  shot,
  STORAGE_STATE,
  test,
  type Api,
} from '../../fixtures'
import { addOwnerAndBuilder, removeProject } from './_members'

// The steps wait on a shared dev stack, often under a peer's build.
const expect = baseExpect.configure({ timeout: 20000 })

type Page = import('@playwright/test').Page

// The service desk's categories and its Approvals (sections/project/
// components/desk). A governance owner of a project, who is no administrator,
// raises a request under each category but Incidents (a feature request, a
// task, a privacy request, a review and a backlog item), each with its own
// type's category and a text field, then another task from My work by
// picking its type; the project is a draft, so each is a test numbered by
// its type (TEST-FR-0001) and counted on its own category. Manage has no
// Approvals: its link opens the Service Desk's Gate approvals on that project
// and version, where they see the approver role they hold and the gate
// requests of the version picked: the draft's on the draft, the live one's on
// it. An administrator raises an emergency change from Govern's Sign-off; it
// runs to the 4-hour target, shows its type and clock to the owner, and stays
// awaiting after the owner's signature while the gate's other role has not
// signed; the request's Open gate leads back to that Sign-off.
// A request waiting on them is marked as their decision and its role line
// awaits them; a signed one names the signer, and a sent-from day past every
// request leaves nothing. From a request's page
// they send one back with a reason and sign the next with a note. A builder
// holds no approver role and is told so, and cannot tick tasks to assign. The
// owner ticks both tasks in the list and assigns them to themselves at once.
// Major incidents opens its list, and the work views not built yet are
// listed and open their placeholder.
//
// The project and both members are made and removed here, through the API as
// the e2e administrator, who also raises the gate requests the owner signs.

const STAMP = Date.now()
const OWNER = `e2e-desk-owner-${STAMP}@local.dev`
const BUILDER = `e2e-desk-builder-${STAMP}@local.dev`
const PASSWORD = `Members-${STAMP}!A1`
const AWAITING_ME = /Awaiting · (.* or )?you\b/

test.describe.serial('the service desk', () => {
  test.use({ storageState: SIGNED_OUT })
  test.describe.configure({ timeout: 180000 })

  let projectID = ''
  let v2 = ''
  let v2Request = ''
  const userIDs: string[] = []

  const raise = async (api: Api, id: string, note: string) => {
    await api.system('projectUpdateGates', { projectID: id, keys: ['comply'], quorum: 'one' })
    const raised = await api.system('projectRaiseGateRequest', {
      projectID: id,
      gate: 'comply',
      note,
    })
    return String(raised.gates.find((g: any) => g.key === 'comply').request.id)
  }

  // The Service Desk's Gate approvals, on one version of the project.
  const desk = (version: string) => `/desk/approvals?project=${projectID}&version=${version}`

  // A first load can end on the home page; go again until `marker` shows.
  const open = async (page: Page, path: string, marker: string) => {
    await expect(async () => {
      if (!page.url().includes(path)) await page.goto(path)
      await expect(byTestId(page, marker)).toBeVisible({ timeout: 10000 })
    }).toPass({ timeout: 60000 })
  }

  test.beforeAll(async ({ api }) => {
    const project = await api.system('projectCreate', {
      handle: `e2e_desk_${STAMP}`,
      meta: { name: `e2e Service Desk ${STAMP}` },
    })
    projectID = project.projectID
    await addOwnerAndBuilder(
      api,
      projectID,
      { owner: OWNER, builder: BUILDER, password: PASSWORD },
      userIDs,
    )
  })

  test.afterAll(async ({ api }) => {
    await removeProject(api, projectID, userIDs)
  })

  test('Triage and Major incidents are lists, and no view is a placeholder', async ({ page }) => {
    await signIn(page.context(), OWNER, PASSWORD)
    await open(page, `/projects/${projectID}/manage/triage`, 'requests-register')
    await expect(byTestId(page, 'section-placeholder')).toHaveCount(0)

    for (const key of ['triage', 'nearBreach', 'major', 'board']) {
      await expect(byTestId(page, `section-${key}`)).toBeVisible()
      await expect(byTestId(page, `section-unbuilt-${key}`)).toHaveCount(0)
    }
    // Gate approvals and the Service overview are the Service Desk's alone.
    await expect(byTestId(page, 'section-approvals')).toHaveCount(0)
    await expect(byTestId(page, 'section-overview')).toHaveCount(0)
    await byTestId(page, 'section-major').click()
    await expect(byTestId(page, 'requests-register')).toBeVisible()
    await expect(byTestId(page, 'section-placeholder')).toHaveCount(0)
    await shot(page, 'manage-desk-views')
  })

  test('each category raises and counts its own type', async ({ page, api }) => {
    await signIn(page.context(), OWNER, PASSWORD)
    // A request raised on a category's page starts in the queue shown, its first
    const QUEUE = {
      features: 'featureRequests',
      tasks: 'operationalTasks',
      privacy: 'subjectAccess',
      reviews: 'oversightReviews',
      backlog: 'correctiveActions',
    }

    for (const [section, type, ref, hint, field, category, value, longField] of [
      [
        'features',
        'feature_request',
        'TEST-FR-0001',
        'What should the system do',
        'category',
        'Safeguard',
        'safeguard',
        'problem_statement',
      ],
      [
        'tasks',
        'task',
        'TEST-TSK-0001',
        'What has to be done',
        'task_type',
        'Remediation',
        'remediation',
        'instructions',
      ],
      [
        'privacy',
        'privacy_request',
        'TEST-PRV-0001',
        'Who is asking',
        'privacy_request_type',
        'Erasure',
        'erasure',
        'legal_basis',
      ],
      [
        'reviews',
        'review',
        'TEST-REV-0001',
        'What is to be reviewed',
        'review_type',
        'Post-incident review',
        'post_incident',
        'review_scope',
      ],
      [
        'backlog',
        'issue_backlog',
        'TEST-BLG-0001',
        'What the problem or idea is',
        'issue_type',
        'Technical debt',
        'technical_debt',
        'proposed_approach',
      ],
    ]) {
      await open(page, `/projects/${projectID}/manage/${section}`, 'requests-empty')
      await expect(byTestId(page, `queue-count-${QUEUE[section]}`)).toHaveText('0')

      await byTestId(page, 'requests-new').click()
      await expect(
        byTestId(page, 'request-description-input').locator('[data-placeholder]'),
      ).toHaveAttribute('data-placeholder', new RegExp(hint))
      await byTestId(page, 'request-title').fill(`${section} ${STAMP}`)
      // A request a person asks for says who asked.
      if (['incident', 'feature_request', 'privacy_request'].includes(type)) {
        await byTestId(page, 'request-channel-email').click()
        await byTestId(page, 'request-requester-name').fill('Ana Novak')
      }
      await byTestId(page, `request-field-${field}`).click()
      await page.locator('.p-select-option', { hasText: category }).click()
      await byTestId(page, `request-field-${longField}`).fill(`Why ${section} ${STAMP}`)
      await byTestId(page, 'panel-save').click()
      await expect(page).toHaveURL(/[?&]panel=\d+/)
      const requestID = new URL(page.url()).searchParams.get('panel') || ''
      await expect(byTestId(page, `queue-count-${QUEUE[section]}`)).toHaveText('1')
      await expect(byTestId(page, 'panel-subtitle')).toHaveText(`${category} · ${ref}`)
      expect(await api.system('projectRequestRead', { projectID, requestID })).toMatchObject({
        ref,
        type,
        status: 'new',
        meta: {
          fields: { [field]: value, [longField]: `Why ${section} ${STAMP}` },
        },
      })
    }
    await expect(byTestId(page, 'queue-count-firstLine')).toHaveText('0')
    await expect(byTestId(page, 'section-count-my')).toHaveText('0')

    await page.goto(`/projects/${projectID}/manage/my`)
    await byTestId(page, 'requests-new').click()
    await expect(byTestId(page, 'requests-new-incident')).toBeVisible()
    await expect(byTestId(page, 'requests-new-feature_request')).toBeVisible()
    await byTestId(page, 'requests-new-task').click()
    await expect(
      byTestId(page, 'request-description-input').locator('[data-placeholder]'),
    ).toHaveAttribute('data-placeholder', /What has to be done/)
    await byTestId(page, 'request-title').fill(`from my work ${STAMP}`)
    await byTestId(page, 'panel-save').click()
    await expect(page).toHaveURL(/[?&]panel=\d+/)
    const fromMyWork = new URL(page.url()).searchParams.get('panel') || ''
    await expect(byTestId(page, 'queue-count-operationalTasks')).toHaveText('2')
    expect(
      await api.system('projectRequestRead', { projectID, requestID: fromMyWork }),
    ).toMatchObject({ ref: 'TEST-TSK-0002', type: 'task' })
  })

  test('tasks ticked in the list are assigned to the owner at once', async ({ page, api }) => {
    await signIn(page.context(), OWNER, PASSWORD)
    const tasks = (
      await api.system('projectRequestList', { projectID, versionID: projectID, type: 'task' })
    ).set
    const ids: string[] = tasks.map((r: any) => String(r.requestID))
    expect(ids).toHaveLength(2)

    await open(page, `/projects/${projectID}/manage/tasks`, 'requests-register')
    await byTestId(page, 'view-list').click()
    await expect(byTestId(page, 'requests-bulk')).toHaveCount(0)

    await byTestId(page, `requests-select-${ids[0]}`).click()
    await expect(page).not.toHaveURL(/[?&]panel=/)
    await expect(byTestId(page, 'requests-bulk-count')).toHaveText('1 request selected')
    await byTestId(page, 'requests-bulk-clear').click()
    await expect(byTestId(page, 'requests-bulk')).toHaveCount(0)

    await byTestId(page, 'requests-select-all').click()
    await expect(byTestId(page, 'requests-bulk-count')).toHaveText('2 requests selected')
    await byTestId(page, 'requests-bulk-assign').click()
    await expect(byTestId(page, 'requests-bulk')).toHaveCount(0)
    for (const id of ids)
      await expect(byTestId(page, `requests-assignee-${id}`)).toHaveAttribute(
        'aria-label',
        OWNER.split('@')[0],
      )
    for (const id of ids)
      expect(await api.system('projectRequestRead', { projectID, requestID: id })).toMatchObject({
        status: 'assigned',
        assigneeID: userIDs[0],
      })

    await byTestId(page, 'requests-filter-tab-unassigned').click()
    await expect(byTestId(page, 'requests-empty')).toContainText(
      'Everything open here has somebody',
    )
    await shot(page, 'manage-desk-bulk-assigned')
  })

  test('a builder holds no approver role', async ({ page }) => {
    await signIn(page.context(), BUILDER, PASSWORD)
    await open(page, desk(projectID), 'approvals-roles')
    await expect(byTestId(page, 'approvals-roles')).toContainText('None')

    await open(page, `/projects/${projectID}/manage/tasks`, 'requests-register')
    await byTestId(page, 'view-list').click()
    await expect(byTestId(page, 'requests-table')).toBeVisible()
    await expect(byTestId(page, 'requests-select-all')).toHaveCount(0)
  })

  test('approvals follow the version picked in the Service Desk', async ({ page, api }) => {
    await signIn(page.context(), OWNER, PASSWORD)
    const v1Request = await raise(api, projectID, `v1 sign-off ${STAMP}`)

    await page.goto(`/projects/${projectID}/manage/approvals`)
    await expect(page).toHaveURL(
      new RegExp(`/desk/approvals\\?project=${projectID}&version=${projectID}$`),
    )
    await open(page, desk(projectID), 'approvals-role-governance-owner')
    await expect(byTestId(page, `approval-card-${v1Request}`)).toBeVisible()
    await expect(byTestId(page, `approval-decision-${v1Request}`)).toBeVisible()
    await expect(byTestId(page, `approval-card-${v1Request}-role-governance-owner`)).toContainText(
      AWAITING_ME,
    )

    await clientsOn(page).system('projectSignGateRequest', {
      projectID,
      requestID: v1Request,
      note: 'Reviewed',
    })
    await api.system('projectPublish', { projectID, confirm: true })
    v2 = (await api.system('projectCreateRevision', { projectID })).projectID
    v2Request = await raise(api, v2, `v2 sign-off ${STAMP}`)

    await page.goto(desk(v2))
    await expect(byTestId(page, `approval-card-${v2Request}`)).toBeVisible()
    await byTestId(page, 'approvals-filter-scope-all').click()
    await expect(byTestId(page, 'approvals-filter-scope-all')).toHaveAttribute(
      'aria-checked',
      'true',
    )
    await expect(byTestId(page, `approval-card-${v1Request}`)).toHaveCount(0)

    await byTestId(page, 'view-list').click()
    await expect(byTestId(page, `approval-row-${v2Request}`)).toBeVisible()
    await expect(byTestId(page, `approval-decision-${v2Request}`)).toBeVisible()
    await expect(byTestId(page, `approval-row-${v2Request}-role-governance-owner`)).toContainText(
      AWAITING_ME,
    )

    await page.goto(desk(projectID))
    await byTestId(page, 'approvals-filter-scope-all').click()
    await expect(byTestId(page, `approval-row-${v1Request}`)).toBeVisible()
    await expect(byTestId(page, `approval-row-${v2Request}`)).toHaveCount(0)
    await expect(byTestId(page, `approval-row-${v1Request}-role-governance-owner`)).toContainText(
      'Signed by',
    )
    await expect(byTestId(page, `approval-decision-${v1Request}`)).toHaveCount(0)

    await byTestId(page, 'approvals-filter-scope-wait').click()
    await expect(byTestId(page, 'approvals-empty')).toContainText('Nothing is waiting on you')
    await byTestId(page, 'approvals-filter-scope-all').click()

    await byTestId(page, 'approvals-filter').click()
    await byTestId(page, 'approvals-filter-from').locator('input').fill('12/31/2099')
    await page.keyboard.press('Escape')
    await expect(byTestId(page, 'approvals-chip-from')).toBeVisible()
    await page.keyboard.press('Escape')
    await expect(byTestId(page, 'approvals-filter-panel')).toBeHidden()
    await expect(byTestId(page, 'approvals-empty')).toContainText('No approval requests match')
    await byTestId(page, 'approvals-reset').click()
    await expect(byTestId(page, `approval-row-${v1Request}`)).toBeVisible()
    await shot(page, 'manage-desk-approvals')
  })

  test('an approver sends a request back and signs the next from its page', async ({
    page,
    api,
  }) => {
    await signIn(page.context(), OWNER, PASSWORD)
    const approvals = desk(v2)
    const openRequest = async (id: string) => {
      await open(page, approvals, 'approvals-inbox')
      await page
        .locator(`[data-test-id="approval-row-${id}"], [data-test-id="approval-card-${id}"]`)
        .click()
      await expect(byTestId(page, `approval-panel-${id}`)).toBeVisible()
    }
    await openRequest(v2Request)
    await expect(byTestId(page, 'approval-step-open')).toBeVisible()
    await expect(byTestId(page, 'approval-fact-gate')).toHaveText('Comply')
    await expect(byTestId(page, 'approval-request')).toContainText(`v2 sign-off ${STAMP}`)

    await byTestId(page, 'approval-back').click()
    await expect(byTestId(page, 'approval-confirm')).toBeDisabled()
    await byTestId(page, 'approval-note').fill(`Needs the DPIA ${STAMP}`)
    await byTestId(page, 'approval-confirm').click()
    await expect(byTestId(page, 'approval-role-governance-owner')).toContainText('Sent back by')
    await expect(byTestId(page, 'approval-role-governance-owner-note')).toContainText(
      `Needs the DPIA ${STAMP}`,
    )
    await expect(byTestId(page, 'approval-step-decided')).toHaveText('Sent back')
    await expect(byTestId(page, 'approval-decide')).toHaveCount(0)

    const next = await raise(api, v2, `v2 again ${STAMP}`)
    await page.goto(approvals)
    await openRequest(next)
    await expect(byTestId(page, 'approval-sign')).toContainText('Governance owner')
    await byTestId(page, 'approval-sign').click()
    await byTestId(page, 'approval-note').fill(`Reviewed ${STAMP}`)
    await byTestId(page, 'approval-confirm').click()
    await expect(byTestId(page, 'approval-role-governance-owner')).toContainText('Signed by')
    await expect(byTestId(page, 'approval-role-governance-owner-note')).toContainText(
      `Reviewed ${STAMP}`,
    )
    expect(
      (await api.system('projectGates', { projectID: v2 })).gates.find(
        (g: any) => g.key === 'comply',
      ).state,
    ).toBe('signed')
    await shot(page, 'manage-desk-approval-signed')
  })

  test('an emergency change runs to its shorter target and still needs every signer', async ({
    page,
    api,
    browser,
  }) => {
    await api.system('projectUpdateGates', {
      projectID: v2,
      keys: ['comply', 'govern'],
      quorum: 'all',
    })
    const admin = await browser.newContext({ baseURL: BASE_URL, storageState: STORAGE_STATE })
    const adminPage = await admin.newPage()
    await open(adminPage, `/projects/${v2}/govern/signoff`, 'gate-raise-govern')
    await byTestId(adminPage, 'gate-raise-govern').click()
    await expect(byTestId(adminPage, 'change-type-normal')).toHaveAttribute('aria-checked', 'true')
    await expect(byTestId(adminPage, 'change-type-emergency')).toContainText(
      'Decision target: 4 hours',
    )
    await byTestId(adminPage, 'change-type-emergency').click()
    await byTestId(adminPage, 'gate-note-confirm').click()
    await expect(byTestId(adminPage, 'gate-panel-requests')).toContainText('as an emergency change')
    await admin.close()

    const raised = (await api.system('projectGates', { projectID: v2 })).gates.find(
      (g: any) => g.key === 'govern',
    ).request
    expect(raised.changeType).toBe('emergency')
    expect(Date.parse(raised.decideBy) - Date.parse(raised.requestedAt)).toBe(4 * 36e5)

    await signIn(page.context(), OWNER, PASSWORD)
    await open(page, desk(v2), 'approvals-inbox')
    const row = page.locator(
      `[data-test-id="approval-row-${raised.id}"], [data-test-id="approval-card-${raised.id}"]`,
    )
    await expect(byTestId(page, `approval-emergency-${raised.id}`)).toHaveText('Emergency change')
    await expect(row).toContainText(/Decide in 3h 5\dm|Decide in 4h/)
    await row.click()
    await expect(byTestId(page, 'approval-emergency')).toBeVisible()
    await expect(byTestId(page, 'approval-fact-changeType')).toHaveText('Emergency')
    await expect(byTestId(page, 'approval-fact-target')).toContainText('4 hours')
    await expect(byTestId(page, 'approval-clock')).toHaveAttribute('data-state', 'ok')
    await expect(byTestId(page, 'approval-emergency-note')).toContainText(
      'instead of the normal 3 days',
    )
    await shot(page, 'manage-desk-emergency-change')

    await byTestId(page, 'approval-sign').click()
    await byTestId(page, 'approval-note').fill(`Reviewed in a hurry ${STAMP}`)
    await byTestId(page, 'approval-confirm').click()
    await expect(byTestId(page, 'approval-role-governance-owner')).toContainText('Signed by')
    expect(
      (await api.system('projectGates', { projectID: v2 })).gates.find(
        (g: any) => g.key === 'govern',
      ).state,
    ).toBe('awaiting')

    await byTestId(page, 'approval-open-gate').click()
    await expect(page).toHaveURL(new RegExp(`/projects/${v2}/govern/signoff$`))
    await expect(byTestId(page, 'gate-head-govern')).toBeVisible()
  })
})
