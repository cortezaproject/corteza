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
// owner reads that in Desk settings and on the queue's page. The builder
// watches the first incident and finds it under Watching; the owner, who had
// it open, joins as a collaborator and saves, which tells nobody, then takes
// it, which tells the builder. In its team discussion the builder mentions the
// owner, whose bell opens the ticket on that message; the owner makes it a
// backlog item and answers, which tells the builder. The triage advisor's
// recommendation, put into what the API answers so no model is asked, is
// accepted on a ticket, which then asks why its priority differs, set aside
// on another, asked for again where there was none, and accepted from the
// list; an administrator switches the advisor on in Desk settings › Intake,
// and the change log says so. The owner logs a phone call on New request,
// with who asked and how to reach them, and its first response is met on
// save; an administrator adds an intake channel, and the phone, which a
// request came in by, cannot be removed.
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
  // Made last, so it heads the store's newest-first order and sorts last A–Z
  let zulu = ''
  // Long enough to be cut off in the top bar's picker
  const ZULU = `e2e Desk Zulu ${STAMP} Regional Customer Onboarding and Contract Renewals Assistant`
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
    zulu = (
      await api.system('projectCreate', {
        handle: `e2e_sd_zulu_${STAMP}`,
        meta: { short: ZULU },
      })
    ).projectID
    await api.system('projectAddMember', {
      projectID: zulu,
      userID: userIDs[0],
      role: 'governance-owner',
    })
  })

  test.afterAll(async ({ api }) => {
    if (process.env.E2E_KEEP) return
    await removeProject(api, zulu, [])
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
    await expect(byTestId(page, 'desk-project').locator('.p-select-clear-icon')).toHaveCount(0)
    await byTestId(page, 'desk-project').click()
    const names = await page.getByRole('option').allInnerTexts()
    expect(names[0].trim()).toBe('All projects')
    const projectNames = names.slice(1).map(n => n.trim())
    expect(projectNames).toEqual(
      [...projectNames].sort((a, b) =>
        a.localeCompare(b, 'en', { sensitivity: 'base', numeric: true }),
      ),
    )
    // Typing goes straight into the search box
    await page.keyboard.type(`Desk Alpha ${STAMP}`)
    await expect(page.getByRole('option')).toHaveCount(1)
    await page.getByRole('option', { name: `e2e Desk Alpha ${STAMP}` }).click()
    await expect(page).toHaveURL(new RegExp(`[?&]project=${projects[0]}`))
    await expect(byTestId(page, 'desk-project')).toContainText(`e2e Desk Alpha ${STAMP}`)
    await byTestId(page, 'desk-project').locator('.p-select-clear-icon').click()
    await expect(page).not.toHaveURL(/[?&]project=/)
    await expect(byTestId(page, 'desk-project')).toContainText('All projects')
    const oneLine = (await byTestId(page, 'desk-project').boundingBox())!.height
    // The search starts empty each time the picker opens
    await byTestId(page, 'desk-project').click()
    await page.keyboard.type('Desk Beta')
    await page.keyboard.press('Escape')
    await expect(page.locator('.p-select-overlay')).toHaveCount(0)
    await byTestId(page, 'desk-project').click()
    await expect(page.locator('.p-select-overlay .p-select-filter')).toHaveValue('')
    await page.keyboard.type('Desk Zulu')
    await page.getByRole('option', { name: ZULU }).click()
    await expect(byTestId(page, 'desk-project')).toContainText(`e2e Desk Zulu ${STAMP}`)
    await expect
      .poll(async () => (await byTestId(page, 'desk-project').boundingBox())!.height)
      .toBeLessThanOrEqual(oneLine + 1)
    await expect(byTestId(page, 'desk-project-label')).toHaveAttribute('data-clipped', 'true')
    await byTestId(page, 'desk-project-label').hover()
    await expect(page.locator('.p-tooltip')).toContainText(ZULU)
    await byTestId(page, 'desk-project').click()
    await page.getByRole('option', { name: `e2e Desk Alpha ${STAMP}` }).click()
    await expect(page).toHaveURL(new RegExp(`[?&]project=${projects[0]}`))
    await expect(byTestId(page, 'desk-project-label')).not.toHaveAttribute('data-clipped')
    await expect(byTestId(page, `requests-row-${live[0]}`)).toBeVisible()
    await expect(byTestId(page, `requests-row-${live[1]}`)).toHaveCount(0)
    // The ticket leads, then its priority, then its status.
    const heads = (await byTestId(page, 'requests-table').locator('thead th').allTextContents())
      .map(h => h.trim())
      .filter(Boolean)
    expect(heads.slice(0, 3)).toEqual(['Ticket', 'Priority', 'Status'])
    await expect(byTestId(page, 'requests-new')).toBeVisible()
    // The project and version are the top bar's alone: no chip, not in the popover
    await expect(byTestId(page, 'requests-chips')).toHaveCount(0)
    await byTestId(page, 'requests-filter').click()
    await expect(byTestId(page, 'requests-filter-panel')).toBeVisible()
    await expect(byTestId(page, 'requests-filter-project')).toHaveCount(0)
    await expect(byTestId(page, 'requests-filter-version')).toHaveCount(0)
    await page.keyboard.press('Escape')
    await byTestId(page, 'desk-project').click()
    await page.keyboard.type(`Desk Beta ${STAMP}`)
    await page.getByRole('option', { name: `e2e Desk Beta ${STAMP}` }).click()
    await expect(page).toHaveURL(new RegExp(`[?&]project=${projects[1]}`))
    await expect(byTestId(page, `requests-row-${live[1]}`)).toBeVisible()
    await expect(byTestId(page, `requests-row-${live[0]}`)).toHaveCount(0)
    await byTestId(page, 'desk-project').locator('.p-select-clear-icon').click()
    await expect(page).not.toHaveURL(/[?&]project=/)
    await expect(byTestId(page, 'desk-open-project')).toHaveCount(0)
    await byTestId(page, 'desk-project').click()
    await page.getByRole('option', { name: `e2e Desk Alpha ${STAMP}` }).click()
    const deskURL = page.url()
    const [tab] = await Promise.all([
      page.context().waitForEvent('page'),
      byTestId(page, 'desk-open-project').click(),
    ])
    await expect(tab).toHaveURL(new RegExp(`/projects/${projects[0]}/setup`))
    expect(page.url()).toBe(deskURL)
    await tab.close()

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

  test('on a phone the project and version sit in a row under the top bar', async ({ page }) => {
    await page.setViewportSize({ width: 390, height: 844 })
    await signIn(page.context(), OWNER, PASSWORD)
    await open(page, `/desk/incidents?project=${projects[0]}`, 'desk-scope')
    await expect(page.locator('#topbar-title [data-test-id="desk-scope"]')).toHaveCount(0)
    await expect(byTestId(page, 'desk-shell').locator('[data-test-id="desk-scope"]')).toBeVisible()
    await expect(byTestId(page, 'desk-project')).toContainText(`e2e Desk Alpha ${STAMP}`)
    await byTestId(page, 'desk-version').click()
    await byTestId(page, 'desk-version-menu')
      .getByRole('option', { name: 'Live and archived versions' })
      .click()
    await expect(page).toHaveURL(/[?&]version=all/)
    await byTestId(page, 'desk-project').locator('.p-select-clear-icon').click()
    await expect(page).not.toHaveURL(/[?&]project=/)
  })

  test('Major incidents lists the critical one, and the board moves work', async ({ page }) => {
    await signIn(page.context(), OWNER, PASSWORD)
    await open(page, '/desk/major', `requests-card-${critical}`)
    await expect(byTestId(page, `requests-priority-${critical}`)).toHaveText('P1 · Critical')
    // Status top right; priority, the request's own, among the chips.
    const chips = byTestId(page, `requests-card-${critical}`).locator('[data-card-part="chips"]')
    await expect(chips.locator(`[data-test-id="requests-priority-${critical}"]`)).toHaveCount(1)
    await expect(byTestId(page, `requests-status-${critical}`)).toBeVisible()
    await expect(chips.locator(`[data-test-id="requests-status-${critical}"]`)).toHaveCount(0)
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
    // Dragged onto a column, the card moves there; dropped back, it returns.
    // SortableJS runs its own pointer drag here, so the mouse moves in steps,
    // over a viewport wide enough to show every column without scrolling.
    await page.setViewportSize({ width: 2600, height: 1000 })
    // A drop that moves the card is saved by a request; a reload before its
    // answer would show the card where it was.
    const drag = async (column: string, saves = true) => {
      const saved = saves
        ? page.waitForResponse(
            r =>
              r.request().method() !== 'GET' &&
              /\/projects\/\d+\/requests\//.test(new URL(r.url()).pathname),
          )
        : null
      // A card can be carried once its members are known, and once the
      // loading screen a reload puts over it has gone.
      await expect(byTestId(page, `board-card-${live[0]}`)).toHaveAttribute('data-drag-item', '')
      await byTestId(page, `board-open-${live[0]}`).click({ trial: true })
      const from = await byTestId(page, `board-open-${live[0]}`).boundingBox()
      // The column's list is what takes a drop; its header's height differs
      // by grouping.
      const to = await byTestId(page, `board-column-${column}`)
        .locator('[data-drag-key]')
        .boundingBox()
      if (!from || !to) throw new Error('board card or column not laid out')
      await page.mouse.move(from.x + from.width / 2, from.y + from.height / 2)
      await page.mouse.down()
      await page.mouse.move(from.x + from.width / 2 + 10, from.y + from.height / 2 + 10, {
        steps: 5,
      })
      await page.mouse.move(to.x + to.width / 2, to.y + to.height / 2, { steps: 20 })
      await page.mouse.up()
      await saved
    }
    await drag(userIDs[0])
    await expect(card(userIDs[0])).toBeVisible()
    await expect(card('unassigned')).toHaveCount(0)
    await expect(byTestId(page, 'request-panel')).toHaveCount(0)
    await shot(page, 'service-desk-board')
    await page.reload()
    await expect(card(userIDs[0])).toBeVisible()
    await drag('unassigned')
    await expect(card('unassigned')).toBeVisible()
    await expect(card(userIDs[0])).toHaveCount(0)
    await page.reload()
    await expect(card('unassigned')).toBeVisible()

    // A card names its type, and no project while the board shows one.
    await expect(byTestId(page, `board-type-${live[0]}`)).toHaveText('Incident')
    await expect(byTestId(page, `board-project-${live[0]}`)).toHaveCount(0)

    // Grouped by status, a drop sets it; grouped by priority, a drop is put
    // back with a note, since impact and urgency give the priority. The
    // grouping stays in the link.
    await byTestId(page, 'board-group-status').click()
    await expect(page).toHaveURL(/[?&]group=status/)
    await expect(card('new')).toBeVisible()
    await expect(byTestId(page, `board-status-${live[0]}`)).toHaveCount(0)
    await drag('in_progress')
    await expect(card('in_progress')).toBeVisible()
    await page.reload()
    await expect(card('in_progress')).toBeVisible()
    await drag('new')
    await expect(card('new')).toBeVisible()
    await byTestId(page, 'board-group-priority').click()
    await expect(page).toHaveURL(/[?&]group=priority/)
    await expect(card('medium')).toBeVisible()
    await drag('high', false)
    await expect(
      page.locator('[data-toast-title]', { hasText: 'Priority comes from impact and urgency' }),
    ).toBeVisible()
    await expect(card('medium')).toBeVisible()
    await expect(card('high')).toHaveCount(0)
    await shot(page, 'service-desk-board-priority')
    await page.reload()
    await expect(card('medium')).toBeVisible()
    await expect(byTestId(page, `board-status-${live[0]}`)).toHaveText('New')
    await expect(
      byTestId(page, `board-top-${live[0]}`).locator(`[data-test-id="board-status-${live[0]}"]`),
    ).toHaveCount(1)

    // A click opens the ticket.
    await byTestId(page, `board-open-${live[0]}`).click()
    await expect(page).toHaveURL(new RegExp(`${live[0]}`))
  })

  test('Triage lists what was filed outside the desk until a person confirms or reclassifies it', async ({
    browser,
    page,
  }) => {
    const context = await contextAs(browser, OWNER, PASSWORD)
    const owner = await openApi(context)
    const raise = async (title: string, triaged = false) =>
      String(
        (
          await owner.system('projectRequestCreate', {
            projectID: projects[0],
            type: 'incident',
            title: `${title} ${STAMP}`,
            ...(triaged ? { triaged: true } : {}),
          })
        ).requestID,
      )
    const [filed, reclassified, bulk] = [
      await raise('Filed Alpha'),
      await raise('Reclassified Alpha'),
      await raise('Bulk Alpha'),
    ]
    const byHand = await raise('By hand Alpha', true)
    const waiting = async () =>
      (
        (
          await owner.system('projectRequestList', {
            projectID: projects[0],
            untriaged: true,
            limit: 100,
          })
        ).set || []
      ).map((r: any) => String(r.requestID))
    expect(await waiting()).toEqual(expect.arrayContaining([filed, reclassified, bulk]))
    expect(await waiting()).not.toContain(byHand)

    await signIn(page.context(), OWNER, PASSWORD)
    const triage = `/desk/triage?project=${projects[0]}`
    await open(page, triage, `requests-card-${filed}`)
    await expect(byTestId(page, `requests-card-untriaged-${filed}`)).toHaveText('Awaiting triage')
    await expect(byTestId(page, `requests-card-${byHand}`)).toHaveCount(0)
    await expect(byTestId(page, 'section-count-triage')).toHaveAttribute('data-tone', 'purple')
    await shot(page, 'service-desk-triage')

    // Confirmed as filed on the ticket, it leaves Triage and says so.
    await byTestId(page, `requests-card-${filed}`).click()
    await expect(byTestId(page, 'request-triage')).toBeVisible()
    await expect(byTestId(page, 'request-triage-facts')).toContainText('First line')
    await shot(page, 'service-desk-triage-ticket')
    await byTestId(page, 'request-triage-confirm').click()
    await expect(byTestId(page, 'request-triage')).toHaveCount(0)
    await expect(byTestId(page, 'request-timeline')).toContainText('Confirmed at triage')

    // A person's new urgency takes another out with the save.
    await page.goto(`${triage}&panel=${reclassified}`)
    await expect(byTestId(page, 'request-triage')).toBeVisible()
    await byTestId(page, 'request-urgency').click()
    await page.locator('.p-select-option', { hasText: 'High' }).click()
    await byTestId(page, 'panel-save').click()
    await expect(byTestId(page, 'panel-save')).toBeDisabled()
    await expect(byTestId(page, 'request-triage')).toHaveCount(0)
    await expect(byTestId(page, 'request-timeline')).toContainText('Confirmed at triage')

    // The rest are confirmed together from the list.
    await page.goto(triage)
    await byTestId(page, 'view-list').click()
    await expect(byTestId(page, `requests-untriaged-${bulk}`)).toBeVisible()
    await byTestId(page, `requests-select-${bulk}`).click()
    await byTestId(page, 'requests-bulk-triage').click()
    await expect(byTestId(page, `requests-row-${bulk}`)).toHaveCount(0)
    for (const id of [filed, reclassified])
      await expect(byTestId(page, `requests-row-${id}`)).toHaveCount(0)
    await byTestId(page, 'view-cards').click()

    const after = await waiting()
    for (const id of [filed, reclassified, bulk]) expect(after).not.toContain(id)
    await context.close()
  })

  test("the triage advisor's recommendation is accepted, asked again or set aside for a manual classification", async ({
    api,
    browser,
    page,
  }) => {
    const context = await contextAs(browser, OWNER, PASSWORD)
    const owner = await openApi(context)
    const raise = async (title: string) =>
      String(
        (
          await owner.system('projectRequestCreate', {
            projectID: projects[0],
            type: 'incident',
            title: `${title} ${STAMP}`,
          })
        ).requestID,
      )
    // Raised while the advisor is off, so no model is asked; the advice each
    // carries is put into what the API answers.
    const [accepted, manual, failed, unasked] = [
      await raise('Advised Alpha'),
      await raise('Manual Alpha'),
      await raise('Unadvised Alpha'),
      await raise('Unasked Alpha'),
    ]
    const recommended = {
      queue: 'problems',
      impact: 'high',
      urgency: 'high',
      priority: 'critical',
      assigneeID: userIDs[0],
      why: 'Every upload fails, so onboarding has stopped.',
      model: 'stand-in',
      at: new Date().toISOString(),
    }
    const advice: Record<string, any> = {
      [accepted]: recommended,
      [manual]: recommended,
      [failed]: { error: 'not_permitted', at: new Date().toISOString() },
    }
    const withAdvice = (r: any) =>
      r && advice[String(r.requestID)]
        ? { ...r, meta: { ...(r.meta || {}), advice: advice[String(r.requestID)] } }
        : r
    const sent: Record<string, any>[] = []
    await page.route(
      url => /\/system\/(projects\/\d+\/requests|project-requests)\b/.test(url.pathname),
      async route => {
        const req = route.request()
        if (req.method() === 'POST' && req.url().endsWith('/requests/triage'))
          sent.push(req.postDataJSON())
        const asked = req.method() === 'POST' && req.url().match(/\/(\d+)\/advise$/)
        if (asked) {
          // Asked, it recommends.
          advice[asked[1]] = recommended
          const read = await route.fetch({
            url: req.url().replace(/\/advise$/, ''),
            method: 'GET',
          })
          const body = await read.json()
          return route.fulfill({
            response: read,
            json: { ...body, response: withAdvice(body.response) },
          })
        }
        const res = await route.fetch()
        const body = await res.json().catch(() => null)
        if (!body?.response) return route.fulfill({ response: res })
        const out = body.response
        const response = Array.isArray(out.set)
          ? { ...out, set: out.set.map(withAdvice) }
          : withAdvice(out)
        return route.fulfill({ response: res, json: { ...body, response } })
      },
    )

    await signIn(page.context(), OWNER, PASSWORD)
    const triage = `/desk/triage?project=${projects[0]}`
    await open(page, triage, `requests-card-${accepted}`)
    await expect(byTestId(page, `requests-card-suggests-${accepted}`)).toHaveText(
      'Suggests P1 · Critical → Problems',
    )
    await expect(byTestId(page, `requests-card-suggests-${failed}`)).toHaveCount(0)
    await shot(page, 'service-desk-triage-advised')

    // Accepted on the ticket: the server is asked to apply it.
    await byTestId(page, `requests-card-${accepted}`).click()
    await expect(byTestId(page, 'request-triage')).toContainText(
      'Recommended by the triage advisor',
    )
    await expect(byTestId(page, 'request-triage-facts')).toContainText('Problems')
    await expect(byTestId(page, 'request-triage-facts')).toContainText('P1 · Critical')
    await expect(byTestId(page, 'request-triage-why')).toHaveText(recommended.why)
    await shot(page, 'service-desk-triage-recommendation')
    await byTestId(page, 'request-triage-accept').click()
    await expect(byTestId(page, 'request-triage')).toHaveCount(0)
    expect(sent.at(-1)).toMatchObject({ requestID: [accepted], accept: true })

    // Worked at another priority than recommended, the ticket asks why.
    await expect(byTestId(page, 'request-triage-why-prompt')).toContainText(
      'This request was triaged at P3 · Medium; the triage advisor recommended P1 · Critical.',
    )
    await byTestId(page, 'request-triage-why-input').fill('Only the test tenant is affected.')
    await byTestId(page, 'request-triage-why-save').click()
    await expect(byTestId(page, 'request-triage-why-prompt')).toHaveCount(0)
    await expect(byTestId(page, 'request-timeline')).toContainText(
      'Triaged at another priority than recommended: Only the test tenant is affected.',
    )
    expect(
      (await api.system('projectRequestRead', { projectID: projects[0], requestID: accepted })).meta
        ?.triageReason,
    ).toBe('Only the test tenant is affected.')

    // Set aside, it leaves Triage as filed.
    await page.goto(`${triage}&panel=${manual}`)
    await byTestId(page, 'request-triage-confirm').click()
    await expect(byTestId(page, 'request-triage')).toHaveCount(0)
    await expect(byTestId(page, 'request-timeline')).toContainText('Confirmed at triage')

    // With none, it says why, and asked again it recommends.
    await page.goto(`${triage}&panel=${failed}`)
    await expect(byTestId(page, 'request-triage-error')).toContainText(
      'this project does not permit its LLM provider',
    )
    await expect(byTestId(page, 'request-triage-accept')).toHaveCount(0)
    await shot(page, 'service-desk-triage-no-advice')
    await byTestId(page, 'request-triage-ask-again').click()
    await expect(byTestId(page, 'request-triage-accept')).toBeVisible()

    // One filed before the advisor was on has none; while it is on, it is
    // asked for one.
    await page.goto(`${triage}&panel=${unasked}`)
    await expect(byTestId(page, 'request-triage-confirm')).toBeVisible()
    await expect(byTestId(page, 'request-triage-ask')).toHaveCount(0)
    await page.route(
      url => url.pathname.endsWith('/system/settings/current'),
      async route => {
        const res = await route.fetch()
        const body = await res.json()
        const desk = { ...(body.response?.desk || {}), advisor: { on: true } }
        return route.fulfill({
          response: res,
          json: { ...body, response: { ...body.response, desk } },
        })
      },
    )
    await page.reload()
    await byTestId(page, 'request-triage-ask').click()
    await expect(byTestId(page, 'request-triage-accept')).toBeVisible()

    // Accepted together from the list.
    await page.goto(triage)
    await byTestId(page, 'view-list').click()
    await expect(byTestId(page, `requests-suggests-${failed}`)).toBeVisible()
    await byTestId(page, `requests-select-${failed}`).click()
    await byTestId(page, 'requests-bulk-accept').click()
    await expect(byTestId(page, `requests-row-${failed}`)).toHaveCount(0)
    expect(sent.at(-1)).toMatchObject({ requestID: [failed], accept: true })
    await byTestId(page, 'view-cards').click()
    await context.close()
  })

  test('an administrator switches the triage advisor on, and the switch is logged', async ({
    api,
    browser,
  }) => {
    const desk = (await api.system('settingsCurrent')).desk || {}
    const [original, originalLog] = [desk.advisor || { on: false }, desk.changeLog || []]
    try {
      const admin = await browser.newContext({ baseURL: BASE_URL, storageState: STORAGE_STATE })
      const adminPage = await admin.newPage()
      await open(adminPage, '/desk/deskSettings', 'desk-settings-tab-intake')
      await byTestId(adminPage, 'desk-settings-tab-intake').click()
      await expect(byTestId(adminPage, 'desk-advisor-off')).toContainText('The advisor is off.')
      await expect(byTestId(adminPage, 'desk-advisor-provider')).toContainText('Default provider')
      await shot(adminPage, 'service-desk-intake')
      await byTestId(adminPage, 'desk-advisor-on').click()
      await expect(byTestId(adminPage, 'desk-advisor-off')).toHaveCount(0)
      await byTestId(adminPage, 'desk-settings-save').click()
      await expect(byTestId(adminPage, 'desk-settings-changes')).toHaveText(
        'Triage advisor: off → on',
      )
      await byTestId(adminPage, 'desk-settings-reason').fill('Recommend how to triage')
      await byTestId(adminPage, 'desk-settings-confirm').click()
      await expect
        .poll(async () => (await api.system('settingsCurrent')).desk?.advisor?.on)
        .toBe(true)
      await expect(byTestId(adminPage, 'desk-log')).toContainText('Triage advisor: off → on')
      await admin.close()
    } finally {
      await api.system('settingsUpdate', {
        values: [
          { name: 'desk.advisor', value: original },
          { name: 'desk.change-log', value: originalLog },
        ],
      })
    }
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
    await expect(byTestId(page, 'desk-version-menu').getByRole('option')).toHaveText([
      'All versions',
      /^v2\s*Draft$/,
      /^v1\s*Live$/,
    ])
    await page.keyboard.press('Escape')
    await expect(byTestId(page, 'desk-version-menu')).toHaveCount(0)
    await byTestId(page, 'approvals-filter').click()
    await expect(byTestId(page, 'approvals-filter-panel')).toBeVisible()
    await expect(byTestId(page, 'approvals-filter-version')).toHaveCount(0)
    await expect(byTestId(page, 'approvals-filter-project')).toHaveCount(0)
    await page.keyboard.press('Escape')

    await page.goto(`/desk/approvals?project=${projects[0]}`)
    await expect(card(draftGate)).toBeVisible()
    await expect(card(liveGate)).toBeVisible()
    await expect(card(betaGate)).toHaveCount(0)
    await expect(byTestId(page, 'desk-version')).toContainText('All versions')

    await byTestId(page, 'desk-version').click()
    const options = byTestId(page, 'desk-version-menu').getByRole('option')
    await expect(options).toHaveText(['All versions', /^v2\s*Draft$/, /^v1\s*Live$/])
    await byTestId(page, `desk-version-option-${draftID}`).click()
    await expect(byTestId(page, 'desk-version')).toContainText('v2 · Draft')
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
    const originalLog = (await api.system('settingsCurrent')).desk?.changeLog || []
    try {
      const admin = await browser.newContext({ baseURL: BASE_URL, storageState: STORAGE_STATE })
      const adminPage = await admin.newPage()
      await open(adminPage, '/desk/deskSettings', 'desk-settings-tab-queues')
      await expect(byTestId(adminPage, 'desk-settings-read-only')).toHaveCount(0)
      await byTestId(adminPage, 'desk-settings-tab-queues').click()
      await byTestId(adminPage, 'desk-queue-ai_behaviour-owner').click()
      await adminPage.locator('.p-select-filter').fill(name)
      await adminPage.getByRole('option', { name }).click()
      await byTestId(adminPage, 'desk-queue-ai_behaviour-review').click()
      await adminPage.getByRole('option', { name: month }).click()
      // Nothing is saved until it says why.
      await byTestId(adminPage, 'desk-settings-save').click()
      await expect(byTestId(adminPage, 'desk-settings-changes')).toContainText(
        `AI behaviour owner: none → ${name}`,
      )
      await expect(byTestId(adminPage, 'desk-settings-confirm')).toBeDisabled()
      await byTestId(adminPage, 'desk-settings-reason').fill('Takes over AI behaviour')
      await byTestId(adminPage, 'desk-settings-confirm').click()
      await expect
        .poll(async () => (await api.system('settingsCurrent')).desk?.queues?.ai_behaviour)
        .toMatchObject({ ownerID: userIDs[0] })
      await admin.close()

      await signIn(page.context(), OWNER, PASSWORD)
      await open(page, '/desk/deskSettings', 'desk-settings-read-only')
      await byTestId(page, 'desk-settings-tab-queues').click()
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
      await api.system('settingsUpdate', {
        values: [
          { name: 'desk.queues', value },
          { name: 'desk.change-log', value: originalLog },
        ],
      })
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
    await expect(byTestId(page, `board-card-${live[0]}`)).not.toHaveAttribute('data-drag-item')
    await expect(byTestId(page, `board-project-${live[0]}`)).toHaveText(`e2e Desk Alpha ${STAMP}`)
  })

  test('a reader watches a ticket, an editor joins it, and a move tells who is on it', async ({
    browser,
    page,
  }) => {
    const [ownerID, builderID] = userIDs
    const ownerName = OWNER.split('@')[0]
    const ticket = async (p: Page) => {
      await open(p, '/desk/incidents', `requests-card-${live[0]}`)
      await byTestId(p, `requests-card-${live[0]}`).click()
      await expect(byTestId(p, 'request-people')).toBeVisible()
    }
    const told = async (api: Api) =>
      ((await api.system('notificationList', { limit: 50 })).set || []).filter((n: any) =>
        String(n.config?.simple?.link || '').includes(live[0]),
      )

    // The owner has the ticket open while the builder starts watching it.
    const owner = await contextAs(browser, OWNER, PASSWORD)
    const ownerPage = await owner.newPage()
    await ticket(ownerPage)

    // The builder reads incidents and changes none: Watch, and no pickers.
    await signIn(page.context(), BUILDER, PASSWORD)
    await ticket(page)
    await expect(byTestId(page, 'request-add-collaborator')).toHaveCount(0)
    await expect(byTestId(page, 'request-add-watcher')).toHaveCount(0)
    await byTestId(page, 'request-watch').click()
    await expect(byTestId(page, `request-person-${builderID}`)).toBeVisible()
    await expect(byTestId(page, 'request-watch')).toHaveText('Stop watching')
    await expect(byTestId(page, 'request-timeline')).toContainText('Started watching')
    await page.goto('/desk/watching')
    await expect(byTestId(page, `requests-card-${live[0]}`)).toBeVisible()
    await expect(byTestId(page, 'section-count-watching')).toHaveText('1')

    // The owner joins as a collaborator and saves an edit on the panel opened
    // before the builder watched; that edit tells nobody.
    await byTestId(ownerPage, 'request-add-collaborator').click()
    await ownerPage.getByRole('option', { name: ownerName }).click()
    await expect(byTestId(ownerPage, `request-person-${ownerID}`)).toBeVisible()
    await byTestId(ownerPage, 'request-impact').click()
    await ownerPage.locator('.p-select-option', { hasText: 'High' }).click()
    await byTestId(ownerPage, 'panel-save').click()
    await expect(byTestId(ownerPage, 'panel-save')).toBeDisabled()
    await shot(ownerPage, 'service-desk-people')
    const builderApi = await openApi(page.context())
    expect(await told(builderApi)).toHaveLength(0)
    await ownerPage.goto('/desk/my')
    await expect(byTestId(ownerPage, `requests-card-${live[0]}`)).toBeVisible()

    // Taking it tells the watcher, not the owner, who stops being a collaborator.
    await ticket(ownerPage)
    await byTestId(ownerPage, 'request-take').click()
    await byTestId(ownerPage, 'panel-save').click()
    await expect(byTestId(ownerPage, 'panel-save')).toBeDisabled()
    await expect(byTestId(ownerPage, `request-person-${ownerID}`)).toHaveCount(0)
    await expect.poll(async () => (await told(builderApi)).length).toBe(1)
    const [notice] = await told(builderApi)
    expect(notice.config.simple.description).toBe(`Assigned to ${ownerName}, by ${ownerName}`)
    expect(await told(await openApi(owner))).toHaveLength(0)

    await page.goto('/desk/watching')
    await page.getByTestId('notification-bell').click()
    await page.getByText(notice.config.simple.title).first().click()
    await expect(byTestId(page, 'request-panel')).toBeVisible()
    await expect(byTestId(page, 'request-timeline')).toContainText('Started watching')
    await owner.close()
  })

  test('the team discusses a ticket: a mention reaches the bell, a message becomes a backlog item', async ({
    browser,
    page,
  }) => {
    const ownerName = OWNER.split('@')[0]
    const ticket = async (p: Page) => {
      await open(p, '/desk/incidents', `requests-card-${live[0]}`)
      await byTestId(p, `requests-card-${live[0]}`).click()
      await expect(byTestId(p, 'request-discussion')).toBeVisible()
    }
    const told = async (api: Api) =>
      ((await api.system('notificationList', { limit: 50 })).set || []).filter((n: any) =>
        String(n.config?.simple?.link || '').includes('message='),
      )
    const write = async (p: Page, text: string) => {
      const editor = byTestId(p, 'request-discussion-input').locator('.ProseMirror')
      await editor.click()
      await editor.pressSequentially(text)
    }

    // The builder, who only reads incidents, mentions the owner.
    await signIn(page.context(), BUILDER, PASSWORD)
    await ticket(page)
    await expect(byTestId(page, 'request-discussion-staff-only')).toBeVisible()
    await write(page, `@${ownerName.slice(0, 12)}`)
    await page.getByRole('option', { name: new RegExp(ownerName) }).click()
    // The caret stays after the chosen mention.
    await page.keyboard.type(' the export fails nightly, retry it with a backoff')
    await byTestId(page, 'request-discussion-post').click()
    await expect(byTestId(page, 'request-messages')).toContainText('retry it with a backoff')
    await expect(byTestId(page, 'request-messages').locator('.mention')).toContainText(ownerName)

    // The owner is told once, as mentioned, and the bell opens that message.
    const owner = await contextAs(browser, OWNER, PASSWORD)
    const ownerPage = await owner.newPage()
    const ownerApi = await openApi(owner)
    await expect.poll(async () => (await told(ownerApi)).length).toBe(1)
    const [mention] = await told(ownerApi)
    expect(mention.config.simple.title).toMatch(/mentioned you on INC-/)
    await ownerPage.goto('/desk/my')
    await ownerPage.getByTestId('notification-bell').click()
    await ownerPage.getByText(mention.config.simple.title).first().click()
    await expect(ownerPage.locator('[data-test-id^="request-message-picked-"]')).toHaveText(
      'You were mentioned here',
    )
    // Opening the notification closed the drawer, leaving the discussion clear.
    await expect(ownerPage.locator('.right-sidebar')).toBeHidden()

    // The owner makes the message a backlog item and answers it.
    const bubble = ownerPage.locator('[data-test-id^="request-message-bubble-"]').first()
    const backlog = byTestId(ownerPage, 'request-backlog')
    // The popup menu closes when the list scrolls to the linked message, and a
    // second context's page can stall its fade-in: reopen it until the item
    // is made, the backlog card being the proof that it was.
    await expect(async () => {
      if (await backlog.count()) return
      await bubble.hover()
      await bubble.locator('[data-test-id^="request-message-tools-"]').click()
      await ownerPage
        .getByRole('menuitem', { name: 'Make backlog item' })
        .locator('.p-menu-item-content')
        .dispatchEvent('click', undefined, { timeout: 3000 })
      await expect(backlog).toBeVisible({ timeout: 5000 })
    }).toPass({ timeout: 30000 })
    await expect(backlog).toContainText('the export fails nightly')
    await write(ownerPage, 'On it')
    await byTestId(ownerPage, 'request-discussion-post').click()
    await expect(byTestId(ownerPage, 'request-messages')).toContainText('On it')
    await shot(ownerPage, 'service-desk-discussion')

    const builderApi = await openApi(page.context())
    await expect.poll(async () => (await told(builderApi)).length).toBe(1)
    expect((await told(builderApi))[0].config.simple.title).toMatch(/ wrote on INC-/)
    await owner.close()
  })

  test('a ticket runs its service level: first response, then a resolution that pauses while waiting', async ({
    browser,
  }) => {
    const context = await contextAs(browser, OWNER, PASSWORD)
    const id = await incident(await openApi(context), projects[0], `Clock Alpha ${STAMP}`, 'high')
    const page = await context.newPage()
    await open(page, '/desk/incidents', `requests-card-${id}`)
    await byTestId(page, `requests-card-${id}`).click()

    // A P2 raised just now: 30 minutes to respond, 8 hours to resolve.
    await expect(byTestId(page, 'request-sla-policy')).toContainText('Standard')
    await expect(byTestId(page, 'request-sla-respond-target')).toHaveText('target 30m')
    await expect(byTestId(page, 'request-sla-resolve-target')).toHaveText('target 8h')
    await expect(byTestId(page, 'request-sla-respond-state')).toHaveText(/^(29|30)m left$/)

    // Starting it is the first response; waiting on the customer stops the
    // resolution clock and resuming starts it again.
    await byTestId(page, 'request-action-start').click()
    await expect(byTestId(page, 'request-sla-respond-state')).toHaveText('Met')
    await byTestId(page, 'request-action-waitCustomer').click()
    await expect(byTestId(page, 'request-sla-resolve-state')).toHaveText(
      /^Paused · (8h|7h 5\dm) left$/,
    )
    await shot(page, 'service-desk-service-level')
    await byTestId(page, 'request-action-resume').click()
    await expect(byTestId(page, 'request-sla-resolve-state')).toHaveText(/^(8h|7h 5\dm) left$/)
    await expect(byTestId(page, 'request-timeline')).not.toContainText(
      /respondBy|resolveBy|pausedAt|respondedAt/,
    )
    await context.close()
  })

  test('a phone call is logged at the desk with who asked: its first response is met on save, and the ticket says where it came from', async ({
    browser,
  }) => {
    const context = await contextAs(browser, OWNER, PASSWORD)
    const page = await context.newPage()
    await open(page, `/desk/incidents?project=${projects[0]}`, 'requests-new')
    await byTestId(page, 'requests-new').click()

    // Received by starts empty, for the agent to pick; a phone call is live
    // contact, so the form says the first response is met.
    await expect(byTestId(page, 'request-channel-phone')).toHaveAttribute('aria-checked', 'false')
    await expect(byTestId(page, 'request-channel-live')).toHaveCount(0)
    await byTestId(page, 'request-channel-phone').click()
    await expect(byTestId(page, 'request-channel-live')).toContainText('first response')
    await byTestId(page, 'request-channel-email').click()
    await expect(byTestId(page, 'request-channel-live')).toHaveCount(0)
    await byTestId(page, 'request-channel-phone').click()

    await byTestId(page, 'request-title').fill(`Phone Alpha ${STAMP}`)
    await expect(byTestId(page, 'panel-save')).toBeDisabled()
    await byTestId(page, 'request-requester-name').fill('Ana Novak')
    await byTestId(page, 'request-requester-contact').fill('+386 1 234 5678')
    await shot(page, 'service-desk-new-request-phone')
    await byTestId(page, 'panel-save').click()
    await expect(page).toHaveURL(/[?&]panel=\d+/)

    await expect(byTestId(page, 'request-sla-respond-state')).toHaveText('Met')
    await expect(byTestId(page, 'request-description')).toContainText(
      /Phone call · from Ana Novak \(\+386 1 234 5678\) · logged by .+ · /,
    )
    await expect(byTestId(page, 'request-intake')).toHaveCount(0)
    await context.close()
  })

  test('an administrator adds an intake channel; one a request came in by cannot be removed, and the change is logged', async ({
    api,
    browser,
  }) => {
    const desk = (await api.system('settingsCurrent')).desk || {}
    const [original, originalLog] = [desk.intake || { channels: [] }, desk.changeLog || []]
    try {
      const admin = await browser.newContext({ baseURL: BASE_URL, storageState: STORAGE_STATE })
      const page = await admin.newPage()
      await open(page, '/desk/deskSettings', 'desk-settings-tab-intake')
      await byTestId(page, 'desk-settings-tab-intake').click()
      const phone = byTestId(page, 'desk-channel-phone')
      await expect(phone.locator('[data-test-id="desk-channel-used"]')).toHaveText(
        /^[1-9]\d* requests?$/,
      )
      await expect(phone.locator('[data-test-id="desk-channel-remove"]')).toBeDisabled()

      await byTestId(page, 'desk-channel-add').click()
      await byTestId(page, 'desk-channel-new-4')
        .locator('[data-test-id="desk-channel-name"]')
        .fill('Letter')
      await shot(page, 'service-desk-intake-channels')
      await byTestId(page, 'desk-settings-save').click()
      await expect(byTestId(page, 'desk-settings-changes')).toHaveText(
        'Intake channel added: Letter',
      )
      await byTestId(page, 'desk-settings-reason').fill('Post reaches the desk too')
      await byTestId(page, 'desk-settings-confirm').click()
      await expect
        .poll(async () =>
          ((await api.system('settingsCurrent')).desk?.intake?.channels || []).map(c => c.id),
        )
        .toContain('letter')
      await expect(byTestId(page, 'desk-log')).toContainText('Intake channel added: Letter')

      // The server holds the line the screen draws.
      await expect(
        api.system('projectRequestDeskSettings', {
          intake: { channels: [{ id: 'letter', name: 'Letter', enabled: true }] },
          reason: 'drop the phone',
        }),
      ).rejects.toThrow(/can be disabled but not removed/)
      await admin.close()
    } finally {
      await api.system('settingsUpdate', {
        values: [
          { name: 'desk.intake', value: original },
          { name: 'desk.change-log', value: originalLog },
        ],
      })
    }
  })

  test('About to breach lists an overdue work item, the list shows its clock, and the filter narrows it', async ({
    browser,
  }) => {
    const context = await contextAs(browser, OWNER, PASSWORD)
    const owner = await openApi(context)
    const yesterday = new Date(Date.now() - 24 * 3600 * 1000).toISOString()
    const id = String(
      (
        await owner.system('projectRequestCreate', {
          projectID: projects[0],
          type: 'issue_backlog',
          title: `Overdue Alpha ${STAMP}`,
          dueAt: yesterday,
        })
      ).requestID,
    )
    const page = await context.newPage()
    await open(page, '/desk/nearBreach', `requests-card-${id}`)
    await expect(byTestId(page, 'section-count-nearBreach')).not.toHaveText('0')
    await expect(byTestId(page, `requests-card-sla-${id}-state`)).toHaveText(/^Overdue by 1d/)
    // A card tells its clock in its footer, in words only; a list row
    // names the clock and draws its bar.
    const card = byTestId(page, `requests-card-${id}`)
    await expect(
      card.locator(`[data-card-part=footer] [data-test-id=requests-card-sla-${id}]`),
    ).toBeVisible()
    await expect(byTestId(page, `requests-card-sla-${id}`)).not.toContainText('Due')
    await expect(byTestId(page, `requests-card-sla-${id}`).locator('.h-1')).toHaveCount(0)
    await byTestId(page, 'view-list').click()
    await expect(byTestId(page, `requests-sla-${id}`)).toContainText('Due')
    await expect(byTestId(page, `requests-sla-${id}`).locator('.h-1')).toHaveCount(1)
    await byTestId(page, 'view-cards').click()

    // A request whose clock has a long way to go is not listed.
    const fresh = await incident(owner, projects[0], `Fresh Alpha ${STAMP}`, 'low')
    await page.reload()
    await expect(byTestId(page, `requests-card-${id}`)).toBeVisible()
    await expect(byTestId(page, `requests-card-${fresh}`)).toHaveCount(0)

    await byTestId(page, 'requests-filter').click()
    await byTestId(page, 'requests-filter-sla').click()
    await page.locator('.p-select-option', { hasText: 'Breached' }).click()
    await expect(byTestId(page, `requests-card-${id}`)).toBeVisible()
    await byTestId(page, 'requests-filter-sla').click()
    await page.locator('.p-select-option', { hasText: 'Paused' }).click()
    await expect(byTestId(page, 'requests-empty')).toBeVisible()
    await shot(page, 'service-desk-near-breach')

    // A category's list shows each request's running clock too.
    await page.goto('/desk/incidents')
    await expect(byTestId(page, `requests-card-sla-${fresh}-state`)).toHaveText(/left$/)
    await context.close()
  })

  test('an administrator shortens a target with a reason: new tickets run to it, open ones keep theirs', async ({
    api,
    browser,
  }) => {
    const { sla = {}, changeLog = [] } = (await api.system('settingsCurrent')).desk || {}
    const context = await contextAs(browser, OWNER, PASSWORD)
    const owner = await openApi(context)
    try {
      const before = await incident(owner, projects[0], `Before Alpha ${STAMP}`, 'high')
      const admin = await browser.newContext({ baseURL: BASE_URL, storageState: STORAGE_STATE })
      const adminPage = await admin.newPage()
      await open(adminPage, '/desk/deskSettings', 'desk-sla-high-resolve')
      await byTestId(adminPage, 'desk-sla-high-resolve-choice').click()
      await adminPage.getByRole('option', { name: '4 hours' }).click()
      await byTestId(adminPage, 'desk-settings-save').click()
      await expect(byTestId(adminPage, 'desk-settings-changes')).toHaveText(
        'P2 · High Resolution: 8h → 4h',
      )
      await byTestId(adminPage, 'desk-settings-reason').fill('Aligned with the supplier contract')
      await byTestId(adminPage, 'desk-settings-confirm').click()
      await expect(byTestId(adminPage, 'desk-log-0')).toContainText('P2 · High Resolution: 8h → 4h')
      await expect(byTestId(adminPage, 'desk-log-0-reason')).toHaveText(
        'Why: Aligned with the supplier contract',
      )
      await expect(byTestId(adminPage, 'desk-settings-confirm-dialog')).toHaveCount(0)
      await expect(byTestId(adminPage, 'desk-settings-save')).toBeDisabled()
      await shot(adminPage, 'service-desk-sla-settings')
      await admin.close()

      const after = await incident(owner, projects[0], `After Alpha ${STAMP}`, 'high')
      const page = await context.newPage()
      for (const [id, target] of [
        [after, 'target 4h'],
        [before, 'target 8h'],
      ]) {
        await page.goto('/desk/my')
        await open(page, '/desk/incidents', `requests-card-${id}`)
        await byTestId(page, `requests-card-${id}`).click()
        await expect(byTestId(page, 'request-sla-resolve-target')).toHaveText(target)
      }
    } finally {
      await api.system('settingsUpdate', {
        values: [
          { name: 'desk.sla', value: sla },
          { name: 'desk.change-log', value: changeLog },
        ],
      })
      await context.close()
    }
  })
  test('an administrator gives emergency changes 2 hours with a reason, and it is logged', async ({
    api,
    browser,
  }) => {
    const { approvals = {}, changeLog = [] } = (await api.system('settingsCurrent')).desk || {}
    try {
      const admin = await browser.newContext({ baseURL: BASE_URL, storageState: STORAGE_STATE })
      const adminPage = await admin.newPage()
      await open(adminPage, '/desk/deskSettings', 'desk-approval-targets')
      await expect(byTestId(adminPage, 'desk-approval-type-emergency')).toContainText(
        'The same approvers decide it',
      )
      await byTestId(adminPage, 'desk-approval-emergencyHours').click()
      await adminPage.getByRole('option', { name: '2 hours' }).click()
      await byTestId(adminPage, 'desk-settings-save').click()
      await expect(byTestId(adminPage, 'desk-settings-changes')).toHaveText(
        'Emergency change decision target: 4 hours → 2 hours',
      )
      await byTestId(adminPage, 'desk-settings-reason').fill('Releases go out the same morning')
      await byTestId(adminPage, 'desk-settings-confirm').click()
      await expect(byTestId(adminPage, 'desk-log-0')).toContainText(
        'Emergency change decision target: 4 hours → 2 hours',
      )
      await expect
        .poll(async () => (await api.system('settingsCurrent')).desk?.approvals?.emergencyHours)
        .toBe(2)
      await admin.close()
    } finally {
      await api.system('settingsUpdate', {
        values: [
          { name: 'desk.approvals', value: approvals },
          { name: 'desk.change-log', value: changeLog },
        ],
      })
    }
  })

  test('an administrator changes a cell of the impact × urgency table: new tickets take its priority, open ones keep theirs', async ({
    api,
    browser,
  }) => {
    const { sla = {}, changeLog = [] } = (await api.system('settingsCurrent')).desk || {}
    const context = await contextAs(browser, OWNER, PASSWORD)
    const owner = await openApi(context)
    const priority = async (requestID: string) =>
      (await owner.system('projectRequestRead', { projectID: projects[0], requestID })).priority
    try {
      const before = await incident(owner, projects[0], `Table before Alpha ${STAMP}`)
      expect(await priority(before)).toBe('medium')
      const admin = await browser.newContext({ baseURL: BASE_URL, storageState: STORAGE_STATE })
      const adminPage = await admin.newPage()
      await open(adminPage, '/desk/deskSettings', 'desk-sla-matrix-medium-medium')
      await byTestId(adminPage, 'desk-sla-matrix-medium-medium').click()
      await adminPage.getByRole('option', { name: 'P2 · High' }).click()
      await byTestId(adminPage, 'desk-settings-save').click()
      await expect(byTestId(adminPage, 'desk-settings-changes')).toHaveText(
        'Impact Medium × urgency Medium: P3 · Medium → P2 · High',
      )
      await byTestId(adminPage, 'desk-settings-reason').fill('Medium work waits too long')
      await byTestId(adminPage, 'desk-settings-confirm').click()
      await expect(byTestId(adminPage, 'desk-log-0')).toContainText(
        'Impact Medium × urgency Medium: P3 · Medium → P2 · High',
      )
      await shot(adminPage, 'service-desk-priority-table')
      await admin.close()

      const after = String(
        (
          await owner.system('projectRequestCreate', {
            projectID: projects[0],
            type: 'incident',
            title: `Table after Alpha ${STAMP}`,
            impact: 'medium',
            urgency: 'medium',
          })
        ).requestID,
      )
      expect(await priority(after)).toBe('high')
      expect(await priority(before)).toBe('medium')

      const page = await context.newPage()
      for (const [id, shown] of [
        [after, 'P2 · High'],
        [before, 'P3 · Medium'],
      ]) {
        await page.goto('/desk/my')
        await open(page, '/desk/incidents', `requests-card-${id}`)
        await byTestId(page, `requests-card-${id}`).click()
        await expect(byTestId(page, 'request-priority')).toHaveText(shown)
      }
    } finally {
      await api.system('settingsUpdate', {
        values: [
          { name: 'desk.sla', value: sla },
          { name: 'desk.change-log', value: changeLog },
        ],
      })
      await context.close()
    }
  })
  test('an administrator names who breaches escalate to, and the Service overview counts and lists them', async ({
    api,
    browser,
    page,
  }) => {
    const name = OWNER.split('@')[0]
    const { sla = {}, changeLog = [] } = (await api.system('settingsCurrent')).desk || {}
    const admin = await browser.newContext({ baseURL: BASE_URL, storageState: STORAGE_STATE })
    try {
      const adminPage = await admin.newPage()
      await open(adminPage, '/desk/deskSettings', 'desk-sla-escalate')
      await byTestId(adminPage, 'desk-sla-escalate').click()
      await adminPage.locator('.p-select-filter').fill(name)
      await adminPage.getByRole('option', { name }).click()
      await byTestId(adminPage, 'desk-settings-save').click()
      await expect(byTestId(adminPage, 'desk-settings-changes')).toHaveText(
        `Escalate breaches to: none → ${name}`,
      )
      await byTestId(adminPage, 'desk-settings-reason').fill('On call this week')
      await byTestId(adminPage, 'desk-settings-confirm').click()
      await expect(byTestId(adminPage, 'desk-log-0')).toContainText(
        `Escalate breaches to: none → ${name}`,
      )

      const breached = byTestId(adminPage, 'desk-overview-work_items-breached')
      await open(adminPage, '/desk/overview', 'desk-overview-work_items')
      const before = Number(await breached.innerText())

      const context = await contextAs(browser, OWNER, PASSWORD)
      const owner = await openApi(context)
      const yesterday = new Date(Date.now() - 24 * 3600 * 1000).toISOString()
      const id = String(
        (
          await owner.system('projectRequestCreate', {
            projectID: projects[0],
            type: 'issue_backlog',
            title: `Escalated Alpha ${STAMP}`,
            dueAt: yesterday,
          })
        ).requestID,
      )
      await context.close()

      await adminPage.reload()
      await expect(breached).toHaveText(String(before + 1))
      await expect(byTestId(adminPage, `desk-overview-escalation-${id}-told`)).toHaveText(
        `Escalated to ${name}`,
      )
      await expect(byTestId(adminPage, `desk-overview-escalation-${id}-sla-state`)).toHaveText(
        /^Overdue by 1d/,
      )
      await shot(adminPage, 'service-desk-overview')
      await byTestId(adminPage, `desk-overview-escalation-${id}`).click()
      await expect(adminPage).toHaveURL(new RegExp(`/desk/backlog\\?sub=workItems&panel=${id}`))
      await open(adminPage, `/desk/backlog?sub=workItems&panel=${id}`, 'request-sla-policy')

      // Only those who may change the desk settings see it.
      await signIn(page.context(), OWNER, PASSWORD)
      await open(page, '/desk/my', 'section-my')
      await expect(byTestId(page, 'section-overview')).toHaveCount(0)
    } finally {
      await admin.close()
      // A key left out lingers in the server's settings; clear it instead.
      await api.system('settingsUpdate', {
        values: [
          { name: 'desk.sla', value: { ...sla, escalateTo: sla.escalateTo || '' } },
          { name: 'desk.change-log', value: changeLog },
        ],
      })
    }
  })
})
