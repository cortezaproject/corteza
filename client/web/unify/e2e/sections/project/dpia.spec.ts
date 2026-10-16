import { expect, test, type Browser, type Page } from '@playwright/test'

// Govern › DPIA (sections/project/components/dpia): a governance owner of a
// project, who is no administrator, records a processing operation in the
// draft, picks the resources that carry it out, classifies it under GDPR
// Art. 35 and finds it all again after a reload and on its card; a builder of
// the same project, whose role only reads Govern, sees the process and cannot
// change it.
//
// The project, its module and agent and both members are made and removed
// here, through the API as the e2e administrator; the members sign in through
// the login form.

const BASE_URL = process.env.E2E_BASE_URL || 'http://localhost:5173'
const STORAGE_STATE = 'e2e/.auth/state.json'
const SHOT_DIR = process.env.SHOT_DIR || ''
const STAMP = Date.now()
const OWNER = `e2e-dpia-owner-${STAMP}@local.dev`
const BUILDER = `e2e-dpia-builder-${STAMP}@local.dev`
const PASSWORD = `Members-${STAMP}!a1`
const NAME = `Student interest matching ${STAMP}`
const PURPOSE = 'Matches each student to courses from the interests they record.'
const SUBJECTS = 'Students, including under-18s'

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

test.describe.serial('a processing operation classified in Govern › DPIA', () => {
  test.use({ storageState: { cookies: [], origins: [] } })

  let projectID = ''
  let moduleID = ''
  let agentID = ''
  const userIDs: string[] = []

  const stored = (page: Page) =>
    call(page, '$SystemAPI', 'projectDpiaRead', {
      projectID,
      projectDpiaID: new URL(page.url()).searchParams.get('panel'),
    })

  test.beforeAll(async ({ browser }) => {
    await asAdmin(browser, async page => {
      const project = await call(page, '$SystemAPI', 'projectCreate', {
        handle: `e2e_dpia_${STAMP}`,
        meta: { name: `e2e DPIA ${STAMP}` },
      })
      projectID = project.projectID

      const module = await call(page, '$ComposeAPI', 'moduleCreate', {
        namespaceID: project.config.namespaceID,
        name: 'Student',
        handle: 'student',
        fields: [{ name: 'interests', kind: 'String' }],
        meta: {},
      })
      moduleID = module.moduleID

      const agent = await call(page, '$SystemAPI', 'agentCreate', {
        projectID,
        handle: `matcher_${STAMP}`,
        meta: { short: 'Course matcher' },
      })
      agentID = agent.agentID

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

  test('a governance owner records a process and classifies it', async ({ page }) => {
    await signIn(page, OWNER)
    await page.goto(`/projects/${projectID}/govern/dpia`)
    await expect(byTestId(page, 'dpia-empty')).toContainText(
      'Create a process for each operation that handles personal data',
    )

    await byTestId(page, 'dpia-new').click()
    await expect(byTestId(page, 'dpia-panel')).toBeVisible()
    await byTestId(page, 'dpia-name').fill(NAME)
    await byTestId(page, 'dpia-purpose').fill(PURPOSE)
    await byTestId(page, 'dpia-subjects').fill(SUBJECTS)
    await byTestId(page, 'dpia-basis').click()
    await page.locator('.p-select-option', { hasText: 'Art. 6(1)(e) · Public task' }).click()

    // The AI card follows the agents picked.
    await expect(byTestId(page, 'dpia-agent-pill')).toHaveText('No AI agent')
    await byTestId(page, `dpia-picker-item-module-${moduleID}`).click()
    await byTestId(page, `dpia-picker-item-agent-${agentID}`).click()
    await expect(byTestId(page, 'dpia-agent-pill')).toHaveText('1 AI agent included')
    await expect(byTestId(page, 'dpia-agent-note')).toContainText('counts as innovative technology')
    await expect(byTestId(page, 'dpia-picker-count')).toContainText('2 of 2')

    await byTestId(page, 'panel-save').click()
    await expect(page).toHaveURL(/[?&]panel=\d+/)
    await expect(byTestId(page, 'panel-save')).toBeDisabled()
    await shot(page, 'dpia-panel')

    // Two criteria require a DPIA; the agent adds the AI Act FRIA reuse.
    await byTestId(page, 'dpia-tab-classification').click()
    await expect(byTestId(page, 'dpia-tab-classification-count')).toHaveText('0/4')
    await expect(byTestId(page, 'dpia-cls-hint-crit')).toContainText(
      'This process includes an AI agent, which counts as innovative technology.',
    )
    await byTestId(page, 'dpia-cls-pdCats-identity').click()
    await byTestId(page, 'dpia-cls-mand-none').click()
    await byTestId(page, 'dpia-cls-list-no').click()
    await byTestId(page, 'dpia-cls-crit-3').click()
    await byTestId(page, 'dpia-cls-crit-8').click()
    await expect(byTestId(page, 'dpia-cls-result-label')).toHaveText('DPIA required')
    await expect(byTestId(page, 'dpia-cls-result-basis')).toHaveText('Art. 35(1) · 2 criteria')
    await expect(byTestId(page, 'dpia-tab-classification-count')).toHaveText('Required')
    await expect(byTestId(page, 'dpia-cls-duty-describe')).toBeVisible()
    await expect(byTestId(page, 'dpia-cls-duty-friaReuse')).toContainText(
      'Reuse it for the AI Act fundamental rights impact assessment',
    )
    await byTestId(page, 'panel-save').click()
    await expect(byTestId(page, 'panel-save')).toBeDisabled()
    await shot(page, 'dpia-classification')

    await page.reload()
    await expect(byTestId(page, 'dpia-name')).toHaveValue(NAME)
    await expect(byTestId(page, 'dpia-purpose')).toHaveValue(PURPOSE)
    await expect(byTestId(page, 'dpia-subjects')).toHaveValue(SUBJECTS)
    await expect(byTestId(page, 'dpia-basis')).toContainText('Public task')
    await expect(byTestId(page, `dpia-picker-item-agent-${agentID}`)).toHaveAttribute(
      'aria-checked',
      'true',
    )
    await expect(byTestId(page, 'panel-save')).toBeDisabled()
    await byTestId(page, 'dpia-tab-classification').click()
    await expect(byTestId(page, 'dpia-cls-crit-8')).toHaveAttribute('aria-pressed', 'true')
    await expect(byTestId(page, 'dpia-cls-result-label')).toHaveText('DPIA required')
    const required = await stored(page)
    expect(required.result).toBe('required')
    expect(required.basis).toBe('e')
    expect(required.meta.classification.crit).toEqual(['3', '8'])
    expect(required.meta.resources).toEqual(
      expect.arrayContaining([
        `corteza::compose:module/${moduleID}`,
        `corteza::system:agent/${agentID}`,
      ]),
    )

    await byTestId(page, 'panel-back').click()
    const card = page.locator('[data-test-id^="dpia-card-"]').first()
    await expect(card).toContainText(NAME)
    await expect(card).toContainText('2 components included')
    await expect(card).toContainText('DPIA required')
    await expect(card).toContainText('Includes AI agent')
    await expect(card).toContainText(`Data subjects: ${SUBJECTS}`)
    await expect(byTestId(page, 'dpia-define')).toBeVisible()
    await shot(page, 'dpia-list')

    // No personal data takes the process out of scope and skips the rest.
    await card.click()
    await byTestId(page, 'dpia-tab-classification').click()
    await byTestId(page, 'dpia-cls-pdCats-none').click()
    await expect(byTestId(page, 'dpia-cls-result-label')).toHaveText('Out of scope')
    await expect(byTestId(page, 'dpia-tab-classification-count')).toHaveText('Out of scope')
    for (const step of ['mand', 'list', 'crit', 'exempt'])
      await expect(byTestId(page, `dpia-cls-skip-${step}`)).toHaveText(
        'Not needed — no personal data.',
      )
    await expect(byTestId(page, 'dpia-cls-duties')).toHaveCount(0)
    await byTestId(page, 'panel-save').click()
    await expect(byTestId(page, 'panel-save')).toBeDisabled()
    expect((await stored(page)).result).toBe('out-of-scope')
  })

  test('a builder sees the process and cannot change it', async ({ page }) => {
    await signIn(page, BUILDER)
    await page.goto(`/projects/${projectID}/govern/dpia`)
    const card = page.locator('[data-test-id^="dpia-card-"]').first()
    await expect(card).toContainText(NAME)
    await expect(card).toContainText('Out of scope')
    await expect(byTestId(page, 'dpia-new')).toHaveCount(0)
    await expect(byTestId(page, 'dpia-define')).toHaveCount(0)

    await card.click()
    await expect(byTestId(page, 'dpia-panel')).toBeVisible()
    await expect(byTestId(page, 'dpia-name')).toBeDisabled()
    await expect(byTestId(page, 'dpia-purpose')).toBeDisabled()
    await expect(byTestId(page, 'panel-save')).toHaveCount(0)
    await expect(page.locator('[data-test-id^="dpia-picker-item-"]').first()).toBeDisabled()
    await byTestId(page, 'dpia-tab-classification').click()
    await expect(byTestId(page, 'dpia-cls-pdCats-none')).toBeDisabled()
  })
})
