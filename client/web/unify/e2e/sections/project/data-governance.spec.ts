import { expect, test, type Browser, type Page } from '@playwright/test'

// Govern › Data Governance (sections/project/components/dataGovernance): a
// governance owner of a project, who is no administrator, records the personal
// data the draft collects — the answers, a field group with a purpose — and
// the knowledge bases it retrieves from, finds both again after a reload and
// sees them on an AI system built on the module; a builder of the same
// project, whose role only reads Govern, sees it all and cannot change it.
//
// The project, its module, knowledge base and AI system and both members are
// made and removed here, through the API as the e2e administrator; the
// members sign in through the login form.

const BASE_URL = process.env.E2E_BASE_URL || 'http://localhost:5173'
const STORAGE_STATE = 'e2e/.auth/state.json'
const SHOT_DIR = process.env.SHOT_DIR || ''
const STAMP = Date.now()
const OWNER = `e2e-dg-owner-${STAMP}@local.dev`
const BUILDER = `e2e-dg-builder-${STAMP}@local.dev`
const PASSWORD = `Members-${STAMP}!a1`
const NAME = `Support help centre ${STAMP}`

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

test.describe.serial('a knowledge base recorded in Data Governance', () => {
  test.use({ storageState: { cookies: [], origins: [] } })

  let projectID = ''
  let moduleID = ''
  let aiSystemID = ''
  const userIDs: string[] = []

  test.beforeAll(async ({ browser }) => {
    await asAdmin(browser, async page => {
      const project = await call(page, '$SystemAPI', 'projectCreate', {
        handle: `e2e_dg_${STAMP}`,
        meta: { name: `e2e Data Governance ${STAMP}` },
      })
      projectID = project.projectID
      const module = await call(page, '$ComposeAPI', 'moduleCreate', {
        namespaceID: project.config.namespaceID,
        name: 'Article',
        handle: 'article',
        fields: [
          { name: 'body', kind: 'String' },
          { name: 'author_email', kind: 'Email' },
        ],
        meta: {},
      })
      moduleID = module.moduleID
      await call(page, '$SystemAPI', 'knowledgeBaseCreate', {
        projectID,
        handle: `help_${STAMP}`,
        title: 'Help centre index',
        context: {
          namespaces: [{ namespaceID: project.config.namespaceID, moduleIDs: [moduleID] }],
        },
      })
      const system = await call(page, '$SystemAPI', 'projectAiSystemCreate', {
        projectID,
        name: 'Help assistant',
      })
      aiSystemID = system.projectAiSystemID
      await call(page, '$SystemAPI', 'projectAiSystemEntryAdd', {
        projectID,
        projectAiSystemID: aiSystemID,
        resourceRef: `corteza::compose:module/${moduleID}`,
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

  test('a governance owner answers the question and records a knowledge base', async ({ page }) => {
    await signIn(page, OWNER)
    await page.goto(`/projects/${projectID}/govern/dataGovernance`)
    await expect(byTestId(page, 'kr-answer-yes')).toHaveAttribute('aria-selected', 'false')
    await expect(byTestId(page, 'kr-new')).toHaveCount(0)

    // The answer is saved as soon as it is given and survives a reload.
    await byTestId(page, 'kr-answer-yes').click()
    await expect(byTestId(page, 'kr-empty')).toBeVisible()
    await page.reload()
    await expect(byTestId(page, 'kr-answer-yes')).toHaveAttribute('aria-selected', 'true')
    await expect(byTestId(page, 'kr-empty')).toBeVisible()

    await byTestId(page, 'kr-new').click()
    await expect(byTestId(page, 'kr-panel')).toBeVisible()
    await byTestId(page, 'kr-name').fill(NAME)
    await byTestId(page, 'kr-knowledge-base').click()
    await page.locator('.p-select-option', { hasText: 'Help centre index' }).click()
    // Binding the Build knowledge base takes its modules as the entry's.
    await expect(byTestId(page, 'kr-modules')).toContainText('Article')
    await byTestId(page, 'kr-doc-types').fill('FAQs, policies')
    await byTestId(page, 'kr-third-party-yes').click()
    await byTestId(page, 'kr-category').click()
    await page.locator('.p-select-option', { hasText: 'Limited' }).click()

    await byTestId(page, 'kr-new-review').click()
    await byTestId(page, 'kr-review-title').fill('Content accuracy, Q4')
    await byTestId(page, 'kr-review-save').click()
    await expect(byTestId(page, 'kr-review-0')).toContainText('Content accuracy, Q4')

    await byTestId(page, 'panel-save').click()
    await expect(page).toHaveURL(/[?&]panel=kb-\d+/)
    await expect(byTestId(page, 'panel-save')).toBeDisabled()
    await shot(page, 'dg-knowledge-base')

    await page.reload()
    await expect(byTestId(page, 'kr-name')).toHaveValue(NAME)
    await expect(byTestId(page, 'kr-modules')).toContainText('Article')
    await expect(byTestId(page, 'kr-category')).toContainText('Limited')
    await expect(byTestId(page, 'kr-review-0')).toContainText('Content accuracy, Q4')
    const stored = await call(page, '$SystemAPI', 'projectKnowledgeRegisterRead', {
      projectID,
      projectKnowledgeRegisterID: new URL(page.url()).searchParams.get('panel')?.replace('kb-', ''),
    })
    expect(stored.meta.moduleIDs).toEqual([moduleID])
    expect(stored.meta.thirdPartyCategory).toBe('limited')
    expect(stored.meta.reviews[0].type).toBe('content-accuracy')

    await byTestId(page, 'panel-back').click()
    const card = page.locator('[data-test-id^="kr-card-"]').first()
    await expect(card).toContainText(NAME)
    await expect(card).toContainText('Article')
    await expect(card).toContainText('1 review')
    await shot(page, 'dg-list')
  })

  test('a governance owner records the personal data the draft collects', async ({ page }) => {
    await signIn(page, OWNER)
    await page.goto(`/projects/${projectID}/govern/dataGovernance`)
    await byTestId(page, 'pd-answer-yes').click()
    await byTestId(page, 'pd-controller').fill('Northwind Retail, Dublin')
    await byTestId(page, 'pd-controller').blur()

    await byTestId(page, 'pd-new').click()
    await expect(byTestId(page, 'pd-panel')).toBeVisible()
    await byTestId(page, `pd-field-${moduleID}-author_email`).click()
    await expect(byTestId(page, `pd-picked-${moduleID}`)).toContainText('author_email')
    await byTestId(page, 'pd-add-purpose').click()
    await byTestId(page, 'pd-purpose-0-text').fill('Answering the author')
    await expect(byTestId(page, 'pd-purpose-0-status')).toHaveText('4 to complete')
    await byTestId(page, 'pd-purpose-0-basis').click()
    await page.locator('.p-select-option', { hasText: 'Contract' }).click()
    await expect(byTestId(page, 'pd-purpose-0-status')).toHaveText('3 to complete')
    await byTestId(page, 'panel-save').click()
    await expect(page).toHaveURL(/[?&]panel=pd-\d+/)
    await expect(byTestId(page, 'panel-save')).toBeDisabled()
    await shot(page, 'dg-personal-data-group')

    const stored = await call(page, '$SystemAPI', 'projectPersonalDataGroupRead', {
      projectID,
      projectPersonalDataGroupID: new URL(page.url()).searchParams.get('panel')?.replace('pd-', ''),
    })
    expect(stored.meta.picks).toEqual([{ moduleID, fields: ['author_email'] }])
    expect(stored.meta.purposes[0]).toMatchObject({
      purpose: 'Answering the author',
      basis: 'contract',
    })

    // The answers and the group come back after a reload.
    await byTestId(page, 'panel-back').click()
    await page.reload()
    await expect(byTestId(page, 'pd-controller')).toHaveValue('Northwind Retail, Dublin')
    await expect(byTestId(page, 'pd-selected-count')).toHaveText('1 field across 1 module')
    await shot(page, 'dg-page')

    // An AI system built on the module shows the field and its purpose.
    await page.goto(`/projects/${projectID}/govern/aiSystems?panel=${aiSystemID}`)
    const pd = byTestId(page, 'ais-governance-personalData')
    await expect(byTestId(page, 'ais-governance-personalData-count')).toHaveText('1')
    await expect(pd).toContainText('author_email')
    await expect(pd).toContainText('Answering the author')
    await expect(byTestId(page, 'ais-governance-knowledgeBases')).toContainText(NAME)
  })

  test('a governance owner classifies a field and marks it personal data', async ({ page }) => {
    await signIn(page, OWNER)
    await page.goto(`/projects/${projectID}/govern/dataGovernance`)
    await expect(byTestId(page, `fc-row-${moduleID}-body`)).toBeVisible()
    await expect(byTestId(page, `fc-level-${moduleID}-body`)).toContainText('Unclassified')

    // A level is saved the moment it is picked and comes back after a reload.
    await byTestId(page, `fc-level-${moduleID}-body`).click()
    await page.locator('.p-select-option', { hasText: 'Confidential' }).click()
    await expect(byTestId(page, 'fc-group-confidential')).toContainText('body')
    await page.reload()
    await expect(byTestId(page, `fc-level-${moduleID}-body`)).toContainText('Confidential')
    const { set: stored } = await call(page, '$SystemAPI', 'projectFieldClassificationList', {
      projectID,
    })
    expect(stored.map((c: any) => [c.moduleID, c.fieldName, c.level])).toEqual([
      [moduleID, 'body', 'confidential'],
    ])

    // Personal data is the field groups': switching it on adds the field.
    await expect(byTestId(page, `fc-personal-${moduleID}-author_email`)).toHaveAttribute(
      'aria-pressed',
      'true',
    )
    await byTestId(page, `fc-personal-${moduleID}-body`).click()
    await expect(byTestId(page, `fc-personal-${moduleID}-body`)).toHaveAttribute(
      'aria-pressed',
      'true',
    )
    await expect(byTestId(page, 'pd-selected-count')).toHaveText('2 fields across 1 module')

    // Grouped by module, the module is the heading and the knowledge base tag
    // marks it.
    await byTestId(page, 'fc-group-module').click()
    await expect(byTestId(page, `fc-group-${moduleID}`)).toContainText('Knowledge base')
    await shot(page, 'dg-classification')

    // Unclassified again, the row is gone from the server.
    await byTestId(page, `fc-level-${moduleID}-body`).click()
    await page.locator('.p-select-option', { hasText: 'Unclassified' }).click()
    await expect(byTestId(page, `fc-level-${moduleID}-body`)).toContainText('Unclassified')
    const { set: cleared } = await call(page, '$SystemAPI', 'projectFieldClassificationList', {
      projectID,
    })
    expect(cleared).toEqual([])
  })

  test('a builder sees the answer and the entry and cannot change them', async ({ page }) => {
    await signIn(page, BUILDER)
    await page.goto(`/projects/${projectID}/govern/dataGovernance`)
    await expect(byTestId(page, 'kr-answer')).toHaveText('Yes')
    await expect(byTestId(page, 'kr-answer-yes')).toBeDisabled()
    await expect(byTestId(page, 'kr-new')).toHaveCount(0)
    const card = page.locator('[data-test-id^="kr-card-"]').first()
    await expect(card).toContainText(NAME)
    await card.click()
    await expect(byTestId(page, 'kr-panel')).toBeVisible()
    await expect(byTestId(page, 'kr-name')).toBeDisabled()
    await expect(byTestId(page, 'panel-save')).toHaveCount(0)
    await expect(byTestId(page, 'kr-new-review')).toHaveCount(0)

    await page.goto(`/projects/${projectID}/govern/dataGovernance`)
    await expect(byTestId(page, 'pd-answer')).toHaveText('Yes')
    await expect(byTestId(page, 'pd-new')).toHaveCount(0)
    await expect(byTestId(page, 'pd-controller')).toBeDisabled()
    await expect(byTestId(page, `fc-level-${moduleID}-body`)).toHaveClass(/p-disabled/)
  })
})
