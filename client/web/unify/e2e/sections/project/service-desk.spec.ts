import {
  BASE_URL,
  byTestId,
  contextAs,
  expect as baseExpect,
  openApi,
  shot,
  signIn,
  SIGNED_OUT,
  STORAGE_STATE,
  test,
  type Api,
} from '../../fixtures'
import { addOwnerAndBuilder, removeProject } from './_members'

// The steps wait on a shared dev stack, often under a peer's build.
const expect = baseExpect.configure({ timeout: 20000 })

type Page = import('@playwright/test').Page

// The Service Desk (sections/desk) lists the live requests of every project
// its member can see. Two projects are published, each with a live incident;
// the first also has a draft holding a test incident. Their governance owner,
// who is no administrator, sees both live incidents and never the test, narrows
// the list to one project and to all of its versions, and opens a queue. The
// project picked opens on its live version. Requests a person raised are in
// First line and none in AI behaviour; the critical one, moved to Problems, is
// listed there. Major incidents lists the first project's critical incident
// alone, and on the Team board the owner moves the first incident from
// Unassigned to themselves and back. A builder of the first project only sees
// that project's incident, only that project to pick, and moves nothing. Gate
// approvals lists the gate requests of both projects, each naming its project;
// with the first picked, its requests on every version, and its version
// filter narrows them to the draft, which the open button then opens. An
// administrator sets who owns AI behaviour and when it is next reviewed; the
// owner reads that in Desk settings and on the queue's page.
//
// The projects and both members are made and removed here, through the API as
// the e2e administrator; E2E_KEEP=1 keeps them for a demo.

const STAMP = Date.now()
const OWNER = `e2e-sd-owner-${STAMP}@local.dev`
const BUILDER = `e2e-sd-builder-${STAMP}@local.dev`
const PASSWORD = `Members-${STAMP}!A1`

test.describe.serial('the Service Desk', () => {
  test.use({ storageState: SIGNED_OUT })
  test.describe.configure({ timeout: 180000 })

  const projects: string[] = []
  const live: string[] = []
  let critical = ''
  const gates: string[] = []
  let draftID = ''
  let testID = ''
  const userIDs: string[] = []

  // The owner asks for the conformity gate and the administrator signs it:
  // nobody signs their own request.
  const publish = async (api: Api, owner: Api, projectID: string) => {
    await api.system('projectUpdateGates', { projectID, keys: ['comply'], quorum: 'one' })
    const raised = await owner.system('projectRaiseGateRequest', {
      projectID,
      gate: 'comply',
      note: 'Ready to go live',
    })
    const gate = raised.gates.find((g: any) => g.key === 'comply').request
    gates.push(String(gate.id))
    await api.system('projectSignGateRequest', { projectID, requestID: gate.id, note: 'Reviewed' })
    await api.system('projectPublish', { projectID, confirm: true })
  }

  const incident = async (owner: Api, projectID: string, title: string, priority = 'medium') =>
    String(
      (await owner.system('projectRequestCreate', { projectID, type: 'incident', title, priority }))
        .requestID,
    )

  // A first load can end on the home page; go again until `marker` shows.
  const open = async (page: Page, path: string, marker: string) => {
    await expect(async () => {
      if (!page.url().includes(path)) await page.goto(path)
      await expect(byTestId(page, marker)).toBeVisible({ timeout: 10000 })
    }).toPass({ timeout: 60000 })
  }

  test.beforeAll(async ({ api, browser }) => {
    for (const name of ['Alpha', 'Beta']) {
      const project = await api.system('projectCreate', {
        handle: `e2e_sd_${name.toLowerCase()}_${STAMP}`,
        meta: { short: `e2e Desk ${name} ${STAMP}` },
      })
      projects.push(project.projectID)
    }
    await addOwnerAndBuilder(
      api,
      projects[0],
      { owner: OWNER, builder: BUILDER, password: PASSWORD },
      userIDs,
    )
    await api.system('projectAddMember', {
      projectID: projects[1],
      userID: userIDs[0],
      role: 'governance-owner',
    })

    const context = await contextAs(browser, OWNER, PASSWORD)
    const owner = await openApi(context)
    for (const [i, projectID] of projects.entries()) {
      await publish(api, owner, projectID)
      live.push(await incident(owner, projectID, `Live ${['Alpha', 'Beta'][i]} ${STAMP}`))
    }
    critical = await incident(owner, projects[0], `Critical Alpha ${STAMP}`, 'critical')
    const draft = (await api.system('projectCreateRevision', { projectID: projects[0] })).projectID
    draftID = String(draft)
    testID = await incident(owner, draft, `Draft test ${STAMP}`)
    const raised = await owner.system('projectRaiseGateRequest', {
      projectID: draft,
      gate: 'comply',
      note: 'Draft ready',
    })
    gates.push(String(raised.gates.find((g: any) => g.key === 'comply').request.id))
    await context.close()
  })

  test.afterAll(async ({ api }) => {
    if (process.env.E2E_KEEP) return
    await removeProject(api, projects[1], [])
    await removeProject(api, projects[0], userIDs)
  })

  test('the owner sees the live incidents of both projects and filters them', async ({ page }) => {
    await signIn(page.context(), OWNER, PASSWORD)
    await open(page, '/desk/incidents', `requests-card-${live[0]}`)
    await expect(byTestId(page, `requests-card-${live[0]}`)).toContainText(`Live Alpha ${STAMP}`)
    await expect(byTestId(page, `requests-card-${live[1]}`)).toContainText(`Live Beta ${STAMP}`)
    await expect(byTestId(page, `requests-card-${testID}`)).toHaveCount(0)
    await expect(byTestId(page, 'requests-new')).toHaveCount(0)

    await byTestId(page, 'view-list').click()
    await expect(byTestId(page, `requests-origin-${live[1]}`)).toContainText(`e2e Desk Beta`)
    await shot(page, 'service-desk-both')

    await expect(byTestId(page, 'desk-open-project')).toHaveCount(0)
    await byTestId(page, 'desk-project').click()
    await page.getByRole('option', { name: `e2e Desk Alpha ${STAMP}` }).click()
    await expect(page).toHaveURL(new RegExp(`[?&]project=${projects[0]}`))
    await expect(byTestId(page, 'desk-project')).toContainText(`e2e Desk Alpha ${STAMP}`)
    await expect(byTestId(page, 'requests-chip-project')).toContainText(`e2e Desk Alpha ${STAMP}`)
    await expect(byTestId(page, `requests-row-${live[0]}`)).toBeVisible()
    await expect(byTestId(page, `requests-row-${live[1]}`)).toHaveCount(0)
    await expect(byTestId(page, 'requests-new')).toBeVisible()
    await byTestId(page, 'requests-filter').click()
    await byTestId(page, 'requests-filter-project').click()
    // The top bar's dropdown fades out while this one opens
    await expect(page.locator('.p-select-overlay')).toHaveCount(1)
    await page.getByRole('option', { name: `e2e Desk Beta ${STAMP}` }).click()
    await expect(page).toHaveURL(new RegExp(`[?&]project=${projects[1]}`))
    await expect(byTestId(page, 'desk-project')).toContainText(`e2e Desk Beta ${STAMP}`)
    await page.keyboard.press('Escape')
    await byTestId(page, 'requests-chip-project').locator('.p-chip-remove-icon').click()
    await expect(page).not.toHaveURL(/[?&]project=/)
    await expect(byTestId(page, 'desk-open-project')).toHaveCount(0)
    await byTestId(page, 'desk-project').click()
    await page.getByRole('option', { name: `e2e Desk Alpha ${STAMP}` }).click()
    await byTestId(page, 'desk-open-project').click()
    await expect(page).toHaveURL(new RegExp(`/projects/${projects[0]}/setup`))

    await page.goto(`/desk/incidents?project=${projects[0]}&version=all`)
    await expect(byTestId(page, `requests-row-${live[0]}`)).toBeVisible()
    await expect(byTestId(page, `requests-row-${testID}`)).toHaveCount(0)

    await expect(byTestId(page, `requests-row-${critical}`)).toBeVisible()
    await byTestId(page, 'queue-aiBehaviour').click()
    await expect(page).toHaveURL(/[?&]sub=aiBehaviour/)
    await expect(byTestId(page, 'queue-aiBehaviour')).toHaveAttribute('aria-current', 'page')
    await expect(byTestId(page, `requests-row-${live[0]}`)).toHaveCount(0)

    await byTestId(page, 'queue-firstLine').click()
    await byTestId(page, `requests-row-${critical}`).click()
    await byTestId(page, 'request-queue').click()
    await page.getByRole('option', { name: 'Problems' }).click()
    await byTestId(page, 'panel-save').click()
    await expect(byTestId(page, 'panel-save')).toBeDisabled()
    await page.goto(`/desk/incidents?project=${projects[0]}&version=all&sub=problems`)
    await expect(byTestId(page, `requests-row-${critical}`)).toBeVisible()
    await expect(byTestId(page, `requests-row-${live[0]}`)).toHaveCount(0)

    await byTestId(page, 'section-deskSettings').click()
    await expect(byTestId(page, 'desk-settings-read-only')).toBeVisible()
    await expect(byTestId(page, 'desk-project')).toHaveCount(0)
  })

  test('Major incidents lists the critical one, and the board moves work', async ({ page }) => {
    await signIn(page.context(), OWNER, PASSWORD)
    await open(page, '/desk/major', `requests-card-${critical}`)
    await expect(byTestId(page, `requests-priority-${critical}`)).toHaveText('Critical')
    await expect(byTestId(page, `requests-card-${live[0]}`)).toHaveCount(0)
    await expect(byTestId(page, `requests-card-${live[1]}`)).toHaveCount(0)
    await shot(page, 'service-desk-major')

    const card = (column: string) =>
      page.locator(`[data-test-id="board-column-${column}"] [data-test-id="board-card-${live[0]}"]`)
    await page.goto(`/desk/board?project=${projects[0]}`)
    await expect(card('unassigned')).toBeVisible()
    await expect(byTestId(page, `board-column-${userIDs[0]}`)).toBeVisible()
    await expect(byTestId(page, 'requests-new')).toHaveCount(0)
    await expect(byTestId(page, `board-card-${live[1]}`)).toHaveCount(0)
    await byTestId(page, `board-move-${live[0]}`).click()
    await page.getByRole('option', { name: OWNER.split('@')[0] }).click()
    await expect(card(userIDs[0])).toBeVisible()
    await expect(card('unassigned')).toHaveCount(0)
    await shot(page, 'service-desk-board')

    await page.reload()
    await expect(card(userIDs[0])).toBeVisible()
    await byTestId(page, `board-move-${live[0]}`).click()
    await page.getByRole('option', { name: 'Unassigned' }).click()
    await expect(card('unassigned')).toBeVisible()
    await expect(card(userIDs[0])).toHaveCount(0)

    // Dragged onto a column, the card moves there; dropped back, it returns.
    // SortableJS runs its own pointer drag here, so the mouse moves in steps,
    // over a viewport wide enough to show every column without scrolling.
    await page.setViewportSize({ width: 1800, height: 1000 })
    const drag = async (column: string) => {
      // A card can be carried once its members are known, as Move to shows,
      // and once the loading screen a reload puts over it has gone.
      await expect(byTestId(page, `board-move-${live[0]}`)).toBeVisible()
      await byTestId(page, `board-open-${live[0]}`).click({ trial: true })
      const from = await byTestId(page, `board-open-${live[0]}`).boundingBox()
      const to = await byTestId(page, `board-column-${column}`).boundingBox()
      if (!from || !to) throw new Error('board card or column not laid out')
      await page.mouse.move(from.x + from.width / 2, from.y + from.height / 2)
      await page.mouse.down()
      await page.mouse.move(from.x + from.width / 2 + 10, from.y + from.height / 2 + 10, {
        steps: 5,
      })
      await page.mouse.move(to.x + to.width / 2, to.y + 90, { steps: 20 })
      await page.mouse.up()
    }
    await drag(userIDs[0])
    await expect(card(userIDs[0])).toBeVisible()
    await expect(card('unassigned')).toHaveCount(0)
    await expect(byTestId(page, 'request-panel')).toHaveCount(0)
    await page.reload()
    await expect(card(userIDs[0])).toBeVisible()
    await shot(page, 'service-desk-board-dragged')
    await drag('unassigned')
    await expect(card('unassigned')).toBeVisible()
    await expect(card(userIDs[0])).toHaveCount(0)

    // A click opens the ticket; so does Enter.
    await byTestId(page, `board-open-${live[0]}`).click()
    await expect(page).toHaveURL(new RegExp(`${live[0]}`))
  })

  test('Gate approvals spans the projects and offers the draft among every version', async ({
    page,
  }) => {
    const card = (id: string) => byTestId(page, `approval-card-${id}`)
    const [liveGate, betaGate, draftGate] = gates
    await signIn(page.context(), OWNER, PASSWORD)
    await open(page, '/desk/approvals', `approval-card-${betaGate}`)
    await expect(card(betaGate)).toContainText(`e2e Desk Beta ${STAMP}`)
    await expect(card(liveGate)).toContainText(`e2e Desk Alpha ${STAMP}`)
    await expect(card(draftGate)).toBeVisible()
    await shot(page, 'service-desk-approvals-every')

    // Picked after load, the project's versions arrive late
    await byTestId(page, 'desk-project').click()
    await page.getByRole('option', { name: `e2e Desk Alpha ${STAMP}` }).click()
    await expect(page).toHaveURL(new RegExp(`[?&]project=${projects[0]}`))
    await expect(page.locator('.p-select-overlay')).toHaveCount(0)
    await byTestId(page, 'desk-version').click()
    await expect(page.getByRole('option')).toHaveText(['All versions', 'v2 · Draft', 'v1 · Live'])
    await page.keyboard.press('Escape')
    await expect(page.locator('.p-select-overlay')).toHaveCount(0)
    await byTestId(page, 'approvals-filter').click()
    await byTestId(page, 'approvals-filter-version').click()
    await expect(page.getByRole('option')).toHaveText(['v2 · Draft', 'v1 · Live'])
    await page.keyboard.press('Escape')
    await page.keyboard.press('Escape')

    await page.goto(`/desk/approvals?project=${projects[0]}`)
    await expect(card(draftGate)).toBeVisible()
    await expect(card(liveGate)).toBeVisible()
    await expect(card(betaGate)).toHaveCount(0)
    await expect(byTestId(page, 'desk-version')).toContainText('All versions')
    await byTestId(page, 'approvals-filter').click()
    await expect(byTestId(page, 'approvals-filter-version')).toHaveCount(1)
    await page.keyboard.press('Escape')

    await byTestId(page, 'desk-version').click()
    const options = page.getByRole('option')
    await expect(options).toHaveText(['All versions', 'v2 · Draft', 'v1 · Live'])
    await page.getByRole('option', { name: 'v2 · Draft' }).click()
    await expect(card(draftGate)).toBeVisible()
    await expect(card(liveGate)).toHaveCount(0)
    await expect(byTestId(page, 'desk-open-project')).toHaveAttribute(
      'href',
      `/projects/${draftID}/setup`,
    )
    await shot(page, 'service-desk-approvals-draft')

    await byTestId(page, 'queue-firstLine').click()
    await expect(page).not.toHaveURL(/[?&]version=/)
    await expect(byTestId(page, 'desk-version')).toContainText('Live versions')
  })

  test('an administrator sets who owns a queue, and its page says so', async ({
    api,
    browser,
    page,
  }) => {
    const name = OWNER.split('@')[0]
    const now = new Date()
    const month = new Date(now.getFullYear(), now.getMonth() + 2, 1).toLocaleDateString('en', {
      month: 'short',
      year: 'numeric',
    })
    const original = (await api.system('settingsCurrent')).desk?.queues || {}
    try {
      const admin = await browser.newContext({ baseURL: BASE_URL, storageState: STORAGE_STATE })
      const adminPage = await admin.newPage()
      await open(adminPage, '/desk/deskSettings', 'desk-queue-ai_behaviour-owner')
      await expect(byTestId(adminPage, 'desk-settings-read-only')).toHaveCount(0)
      await byTestId(adminPage, 'desk-queue-ai_behaviour-owner').click()
      await adminPage.locator('.p-select-filter').fill(name)
      await adminPage.getByRole('option', { name }).click()
      await byTestId(adminPage, 'desk-queue-ai_behaviour-review').click()
      await adminPage.getByRole('option', { name: month }).click()
      await expect
        .poll(async () => (await api.system('settingsCurrent')).desk?.queues?.ai_behaviour)
        .toMatchObject({ ownerID: userIDs[0] })
      await admin.close()

      await signIn(page.context(), OWNER, PASSWORD)
      await open(page, '/desk/deskSettings', 'desk-settings-read-only')
      await expect(byTestId(page, 'desk-queue-ai_behaviour')).toContainText(name)
      await expect(byTestId(page, 'desk-queue-ai_behaviour')).toContainText(month)
      await expect(byTestId(page, 'desk-queue-ai_behaviour-owner')).toHaveCount(0)
      await shot(page, 'service-desk-settings')
      await page.goto('/desk/incidents?sub=aiBehaviour')
      await expect(byTestId(page, 'pane-header')).toContainText(
        `Owned by ${name}; next reviewed ${month}.`,
      )
    } finally {
      // A key left out lingers in the server's settings; clear it instead.
      const value = {
        ...original,
        ai_behaviour: original.ai_behaviour || { ownerID: '', reviewOn: '' },
      }
      await api.system('settingsUpdate', { values: [{ name: 'desk.queues', value }] })
    }
  })

  test('a builder of one project sees only its incident', async ({ page }) => {
    await signIn(page.context(), BUILDER, PASSWORD)
    await open(page, '/desk/incidents', `requests-card-${live[0]}`)
    await expect(byTestId(page, `requests-card-${live[0]}`)).toBeVisible()
    await expect(byTestId(page, `requests-card-${live[1]}`)).toHaveCount(0)
    await expect(byTestId(page, `requests-card-${testID}`)).toHaveCount(0)
    await byTestId(page, 'desk-project').click()
    await expect(page.getByRole('option', { name: `e2e Desk Alpha ${STAMP}` })).toBeVisible()
    await expect(page.getByRole('option', { name: `e2e Desk Beta ${STAMP}` })).toHaveCount(0)
    await page.keyboard.press('Escape')

    await page.goto('/desk/board')
    await expect(byTestId(page, `board-card-${live[0]}`)).toBeVisible()
    await expect(byTestId(page, `board-move-${live[0]}`)).toHaveCount(0)
  })
})
