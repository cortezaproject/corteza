import { expect, test, type Browser, type Page } from '@playwright/test'

// Govern › AI Systems (sections/project/components/aiSystems): a governance
// owner of a project, who is no administrator, defines an AI system in the
// draft, picks the resources it is built from, classifies it and records its
// human oversight and transparency, and finds it all again after a reload; a
// builder of the same project, whose role only reads Govern, sees the system
// and cannot change it.
//
// The project, its module and agent and both members are made and removed
// here, through the API as the e2e administrator; the members sign in through
// the login form.

const BASE_URL = process.env.E2E_BASE_URL || 'http://localhost:5173'
const STORAGE_STATE = 'e2e/.auth/state.json'
const SHOT_DIR = process.env.SHOT_DIR || ''
const STAMP = Date.now()
const OWNER = `e2e-ais-owner-${STAMP}@local.dev`
const BUILDER = `e2e-ais-builder-${STAMP}@local.dev`
const PASSWORD = `Members-${STAMP}!a1`
const NAME = `Ticket reply assistant ${STAMP}`
const PURPOSE = 'Drafts a reply to each new ticket for a support agent to review.'

const call = (page: Page, api: string, fn: string, args: Record<string, unknown> = {}) =>
  page.evaluate(
    ({ api, fn, args }) =>
      (document.querySelector('#app') as any).__vue_app__.config.globalProperties[api][fn](args),
    { api, fn, args },
  )

async function asAdmin<T>(browser: Browser, fn: (_page: Page) => Promise<T>): Promise<T> {
  const context = await browser.newContext({ baseURL: BASE_URL, storageState: STORAGE_STATE })
  try {
    const page = await context.newPage()
    await page.goto('/')
    await page.waitForFunction(() => (document.querySelector('#app') as any)?.__vue_app__)
    return await fn(page)
  } finally {
    await context.close()
  }
}

const byTestId = (page: Page, id: string) => page.locator(`[data-test-id="${id}"]`)

const shot = async (page: Page, name: string) => {
  if (SHOT_DIR) await page.screenshot({ path: `${SHOT_DIR}/${name}.png`, fullPage: true })
}

async function signIn(page: Page, email: string) {
  await page.goto('/')
  await page.waitForURL(/\/auth\//)
  await page.fill('input[name="email"]', email)
  await page.fill('input[name="password"]', PASSWORD)
  await page.click('button[type="submit"]')
  await page.waitForURL(url => !url.pathname.includes('/auth/'))
  await page.waitForFunction(() => (document.querySelector('#app') as any)?.__vue_app__)
}

test.describe.serial('an AI system defined in a project', () => {
  test.use({ storageState: { cookies: [], origins: [] } })

  let projectID = ''
  let moduleID = ''
  let agentID = ''
  const userIDs: string[] = []

  test.beforeAll(async ({ browser }) => {
    await asAdmin(browser, async page => {
      const project = await call(page, '$SystemAPI', 'projectCreate', {
        handle: `e2e_ais_${STAMP}`,
        meta: { name: `e2e AI systems ${STAMP}` },
      })
      projectID = project.projectID

      const module = await call(page, '$ComposeAPI', 'moduleCreate', {
        namespaceID: project.config.namespaceID,
        name: 'Ticket',
        handle: 'ticket',
        fields: [{ name: 'subject', kind: 'String' }],
        meta: {},
      })
      moduleID = module.moduleID
      // The knowledge register and the Sensitive Data Registry are what the
      // AI system's cards draw from.
      await call(page, '$SystemAPI', 'projectKnowledgeRegisterCreate', {
        projectID,
        name: 'Support help centre',
        status: 'approved',
        moduleIDs: [moduleID],
      })

      const agent = await call(page, '$SystemAPI', 'agentCreate', {
        projectID,
        handle: `triage_${STAMP}`,
        meta: { short: 'Support triage assistant' },
      })
      agentID = agent.agentID

      await call(page, '$SystemAPI', 'projectSensitiveDataCreate', {
        projectID,
        name: 'Ticket text',
        category: 'personal',
        level: 'confidential',
        purpose: 'Answering the customer',
        locations: [
          { id: 'l1', kind: 'database-field', place: 'Ticket', moduleID, field: 'subject' },
        ],
      })
      await call(page, '$SystemAPI', 'projectSensitiveDataCreate', {
        projectID,
        name: 'Triage prompts',
        category: 'personal',
        level: 'internal',
        locations: [{ id: 'l2', kind: 'prompt', place: 'Support triage assistant' }],
      })

      const groups = await call(page, '$SystemAPI', 'userGroupList', { limit: 1 })
      for (const [email, role] of [
        [OWNER, 'governance-owner'],
        [BUILDER, 'builder'],
      ]) {
        const user = await call(page, '$SystemAPI', 'userCreate', {
          email,
          name: email.split('@')[0],
          userGroupID: groups.set[0].userGroupID,
        })
        userIDs.push(user.userID)
        await call(page, '$SystemAPI', 'userSetPassword', {
          userID: user.userID,
          password: PASSWORD,
        })
        await call(page, '$SystemAPI', 'projectAddMember', { projectID, userID: user.userID, role })
      }
    })
  })

  test.afterAll(async ({ browser }) => {
    await asAdmin(browser, async page => {
      // Best-effort: an e2e- leftover is noise, not a failure.
      if (projectID) await call(page, '$SystemAPI', 'projectDelete', { projectID }).catch(() => {})
      for (const userID of userIDs)
        await call(page, '$SystemAPI', 'userDelete', { userID }).catch(() => {})
    }).catch(() => {})
  })

  test('a governance owner defines a system and picks what it is built from', async ({ page }) => {
    await signIn(page, OWNER)
    await page.goto(`/projects/${projectID}/govern/aiSystems`)
    await expect(byTestId(page, 'ais-empty')).toBeVisible()

    await byTestId(page, 'ais-new').click()
    await expect(byTestId(page, 'ais-panel')).toBeVisible()
    await byTestId(page, 'ais-name').fill(NAME)
    await byTestId(page, 'ais-purpose').fill(PURPOSE)
    await byTestId(page, 'ais-end-users').fill('Support agents')
    await expect(byTestId(page, 'ais-panel-no-agent')).toBeVisible()

    // The knowledge-base card follows the modules picked: the module the
    // register entry is built on brings it in, with that module named. The
    // sensitive data card brings in each Registry entry recorded as appearing
    // in a component picked: a field of the module, a prompt of the agent.
    await expect(byTestId(page, 'ais-governance-knowledgeBases-count')).toHaveText('0')
    await expect(byTestId(page, 'ais-governance-personalData-count')).toHaveText('0')
    await byTestId(page, `ais-picker-item-module-${moduleID}`).click()
    await expect(byTestId(page, 'ais-governance-knowledgeBases-count')).toHaveText('1')
    await expect(byTestId(page, 'ais-governance-knowledgeBases')).toContainText(
      'Support help centre',
    )
    await expect(byTestId(page, 'ais-governance-knowledgeBases')).toContainText('Ticket')
    await expect(byTestId(page, 'ais-governance-personalData-count')).toHaveText('1')
    await expect(byTestId(page, 'ais-governance-personalData')).toContainText('Ticket text')
    await expect(byTestId(page, 'ais-governance-personalData')).toContainText('Confidential')
    await byTestId(page, `ais-picker-item-agent-${agentID}`).click()
    await expect(byTestId(page, 'ais-governance-personalData-count')).toHaveText('2')
    await expect(byTestId(page, 'ais-governance-personalData')).toContainText('Triage prompts')
    await expect(byTestId(page, 'ais-panel-no-agent')).toHaveCount(0)
    await expect(byTestId(page, 'ais-picker-count')).toContainText('2 of 2')

    await byTestId(page, 'panel-save').click()
    await expect(page).toHaveURL(/[?&]panel=\d+/)
    await shot(page, 'ais-panel')

    await page.reload()
    await expect(byTestId(page, 'ais-name')).toHaveValue(NAME)
    await expect(byTestId(page, 'ais-purpose')).toHaveValue(PURPOSE)
    await expect(byTestId(page, 'ais-end-users')).toHaveValue('Support agents')
    await expect(byTestId(page, 'ais-panel-stage')).toHaveText('Defined')
    await expect(byTestId(page, `ais-picker-item-agent-${agentID}`)).toHaveAttribute(
      'aria-checked',
      'true',
    )

    // Answers saved on the Classification tab come back with the server's result.
    await byTestId(page, 'ais-tab-classification').click()
    await expect(byTestId(page, 'ais-tab-classification-count')).toHaveText('0/7')
    await byTestId(page, 'ais-cls-ai-yes').click()
    await byTestId(page, 'ais-cls-prohib-f').click()
    await expect(byTestId(page, 'ais-cls-result-label')).toHaveText('Prohibited')
    await expect(byTestId(page, 'ais-cls-skip-annex1')).toBeVisible()
    await byTestId(page, 'panel-save').click()
    await expect(byTestId(page, 'panel-save')).toBeDisabled()
    await page.reload()
    await byTestId(page, 'ais-tab-classification').click()
    await expect(byTestId(page, 'ais-tab-classification-count')).toHaveText('Prohibited')
    await expect(byTestId(page, 'ais-cls-duty-stopUse')).toBeVisible()
    const stored = await call(page, '$SystemAPI', 'projectAiSystemRead', {
      projectID,
      projectAiSystemID: new URL(page.url()).searchParams.get('panel'),
    })
    expect(stored.riskClass).toBe('prohibited')

    // What is recorded on the Human oversight and Transparency tabs comes back
    // after a reload, and the tab badges count the points that hold text.
    await byTestId(page, 'ais-tab-oversight').click()
    await expect(byTestId(page, 'ais-tab-oversight-count')).toHaveText('0/9')
    await expect(byTestId(page, 'ais-oversight-recorded')).toHaveText('0/9 recorded')
    await byTestId(page, 'ais-oversight-who').fill('The support supervisor on duty')
    await byTestId(page, 'ais-oversight-stop').fill('Pausing the agent stops every draft.')
    await expect(byTestId(page, 'ais-tab-oversight-count')).toHaveText('2/9')
    await byTestId(page, 'ais-tab-transparency').click()
    await expect(byTestId(page, 'ais-tab-transparency-count')).toHaveText('0/11')
    await byTestId(page, 'ais-transparency-disclosure').fill('Each draft is marked as AI-written.')
    await expect(byTestId(page, 'ais-transparency-recorded')).toHaveText('1/11 recorded')
    await byTestId(page, 'panel-save').click()
    await expect(byTestId(page, 'panel-save')).toBeDisabled()
    await page.reload()
    await expect(byTestId(page, 'ais-tab-oversight-count')).toHaveText('2/9')
    await expect(byTestId(page, 'ais-tab-transparency-count')).toHaveText('1/11')
    await byTestId(page, 'ais-tab-oversight').click()
    await expect(byTestId(page, 'ais-oversight-who')).toHaveValue('The support supervisor on duty')
    await shot(page, 'ais-oversight')
    const documented = await call(page, '$SystemAPI', 'projectAiSystemRead', {
      projectID,
      projectAiSystemID: new URL(page.url()).searchParams.get('panel'),
    })
    expect(documented.meta.oversight).toEqual({
      who: 'The support supervisor on duty',
      stop: 'Pausing the agent stops every draft.',
    })
    expect(documented.meta.transparency).toEqual({
      disclosure: 'Each draft is marked as AI-written.',
    })
    await byTestId(page, 'ais-tab-components').click()

    await byTestId(page, 'ais-picker-mode').getByText('Diagram').click()
    await expect(byTestId(page, 'ais-picker-graph-canvas')).toBeVisible()
    await shot(page, 'ais-diagram')

    await byTestId(page, 'panel-back').click()
    const card = page.locator('[data-test-id^="ais-card-"]').first()
    await expect(card).toContainText(NAME)
    await expect(card).toContainText('2 components included')
    await expect(card).toContainText('1 knowledge base')
    await expect(byTestId(page, 'ais-define')).toBeVisible()
    await shot(page, 'ais-list')
  })

  test('a builder sees the system and cannot change it', async ({ page }) => {
    await signIn(page, BUILDER)
    await page.goto(`/projects/${projectID}/govern/aiSystems`)
    const card = page.locator('[data-test-id^="ais-card-"]').first()
    await expect(card).toContainText(NAME)
    await expect(byTestId(page, 'ais-new')).toHaveCount(0)
    await expect(byTestId(page, 'ais-define')).toHaveCount(0)

    await card.click()
    await expect(byTestId(page, 'ais-panel')).toBeVisible()
    await expect(byTestId(page, 'ais-name')).toBeDisabled()
    await expect(byTestId(page, 'panel-save')).toHaveCount(0)
    await expect(page.locator('[data-test-id^="ais-picker-item-"]').first()).toBeDisabled()
    await byTestId(page, 'ais-tab-oversight').click()
    await expect(byTestId(page, 'ais-tab-oversight-count')).toHaveText('2/9')
    await expect(byTestId(page, 'ais-oversight-who')).toBeDisabled()
  })
})
