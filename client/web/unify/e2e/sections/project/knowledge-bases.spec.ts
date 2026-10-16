import { expect, test, type Browser, type Page } from '@playwright/test'

// Govern › Knowledge Bases (sections/project/components/knowledgeBases): a
// governance owner of a project, who is no administrator, records a knowledge
// base the draft retrieves from, finds it again after a reload, in the
// register's search and status filter and on the AI system built on its
// module, and the register names that system; the old Data Governance address
// lands here, and Govern shows the Sensitive Data Registry too. A builder of
// the same project, whose role only reads Govern, sees the entry and cannot
// change it.
//
// The project, its module, knowledge base and AI system and both members are
// made and removed here, through the API as the e2e administrator; the
// members sign in through the login form.

const BASE_URL = process.env.E2E_BASE_URL || 'http://localhost:5173'
const STORAGE_STATE = 'e2e/.auth/state.json'
const SHOT_DIR = process.env.SHOT_DIR || ''
const STAMP = Date.now()
const OWNER = `e2e-kb-owner-${STAMP}@local.dev`
const BUILDER = `e2e-kb-builder-${STAMP}@local.dev`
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

test.describe.serial('a knowledge base recorded in Govern › Knowledge Bases', () => {
  test.use({ storageState: { cookies: [], origins: [] } })

  let projectID = ''
  let moduleID = ''
  let aiSystemID = ''
  const userIDs: string[] = []

  test.beforeAll(async ({ browser }) => {
    await asAdmin(browser, async page => {
      const project = await call(page, '$SystemAPI', 'projectCreate', {
        handle: `e2e_kb_${STAMP}`,
        meta: { name: `e2e Knowledge Bases ${STAMP}` },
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

  test('the old Data Governance address lands on Knowledge Bases', async ({ page }) => {
    await signIn(page, OWNER)
    await page.goto(`/projects/${projectID}/govern/dataGovernance`)
    await expect(page).toHaveURL(new RegExp(`/projects/${projectID}/govern/knowledgeBases`))
    await expect(byTestId(page, 'kr-register')).toBeVisible()
  })

  test('a governance owner records a knowledge base', async ({ page }) => {
    await signIn(page, OWNER)
    await page.goto(`/projects/${projectID}/govern/knowledgeBases`)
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
    await byTestId(page, 'kr-notes').fill('Refreshed every quarter')

    await byTestId(page, 'kr-new-review').click()
    await byTestId(page, 'kr-review-title').fill('Content accuracy, Q4')
    await byTestId(page, 'kr-review-save').click()
    await expect(byTestId(page, 'kr-review-0')).toContainText('Content accuracy, Q4')

    await byTestId(page, 'panel-save').click()
    await expect(page).toHaveURL(/[?&]panel=\d+/)
    await expect(byTestId(page, 'panel-save')).toBeDisabled()

    // The AI system built on the module is named, and leads to it.
    await expect(byTestId(page, `kr-used-by-${aiSystemID}`)).toContainText('Help assistant')
    await shot(page, 'kb-panel')

    await page.reload()
    await expect(byTestId(page, 'kr-name')).toHaveValue(NAME)
    await expect(byTestId(page, 'kr-modules')).toContainText('Article')
    await expect(byTestId(page, 'kr-category')).toContainText('Limited')
    await expect(byTestId(page, 'kr-notes')).toHaveValue('Refreshed every quarter')
    await expect(byTestId(page, 'kr-review-0')).toContainText('Content accuracy, Q4')
    const stored = await call(page, '$SystemAPI', 'projectKnowledgeRegisterRead', {
      projectID,
      projectKnowledgeRegisterID: new URL(page.url()).searchParams.get('panel'),
    })
    expect(stored.meta.moduleIDs).toEqual([moduleID])
    expect(stored.meta.thirdPartyCategory).toBe('limited')
    expect(stored.meta.reviews[0].type).toBe('content-accuracy')

    // The first entry answers the version's knowledge-base question.
    const project = await call(page, '$SystemAPI', 'projectRead', { projectID })
    expect(project.config.dataGovernance?.knowledgeBases).toBe('yes')

    await byTestId(page, `kr-used-by-${aiSystemID}`).click()
    await expect(page).toHaveURL(new RegExp(`/govern/aiSystems\\?panel=${aiSystemID}`))
    await expect(byTestId(page, 'ais-governance-knowledgeBases')).toContainText(NAME)
  })

  test('the register finds the entry by search and status', async ({ page }) => {
    await signIn(page, OWNER)
    await page.goto(`/projects/${projectID}/govern/knowledgeBases`)
    const card = page.locator('[data-test-id^="kr-card-"]').first()
    await expect(card).toContainText(NAME)
    await expect(card).toContainText('Article')
    await expect(card).toContainText('Holds FAQs, policies')
    await expect(card).toContainText('Used by 1 AI system')
    await expect(card).toContainText('1 review')
    await expect(card).toContainText('Third-party · Limited')
    await expect(byTestId(page, 'kr-shown')).toContainText('1')
    await shot(page, 'kb-list')

    await byTestId(page, 'kr-search').locator('input').fill('no such material')
    await expect(byTestId(page, 'kr-empty')).toBeVisible()
    await byTestId(page, 'kr-search').locator('input').fill('')
    await expect(card).toBeVisible()

    await byTestId(page, 'kr-filter').click()
    await byTestId(page, 'kr-filter-status').click()
    await page.locator('.p-select-option', { hasText: 'Approved' }).click()
    await expect(byTestId(page, 'kr-chip-status')).toBeVisible()
    await expect(byTestId(page, 'kr-empty')).toBeVisible()
  })

  test('Govern shows the Sensitive Data Registry', async ({ page }) => {
    await signIn(page, OWNER)
    await page.goto(`/projects/${projectID}/govern/sensitiveData`)
    await expect(byTestId(page, 'section-pane').locator('h2')).toHaveText('Sensitive Data Registry')
    await expect(byTestId(page, 'sdr-new')).toBeVisible()
  })

  test('a builder sees the entry and cannot change it', async ({ page }) => {
    await signIn(page, BUILDER)
    await page.goto(`/projects/${projectID}/govern/knowledgeBases`)
    await expect(byTestId(page, 'kr-new')).toHaveCount(0)
    const card = page.locator('[data-test-id^="kr-card-"]').first()
    await expect(card).toContainText(NAME)
    await card.click()
    await expect(byTestId(page, 'kr-panel')).toBeVisible()
    await expect(byTestId(page, 'kr-name')).toBeDisabled()
    await expect(byTestId(page, 'panel-save')).toHaveCount(0)
    await expect(byTestId(page, 'kr-new-review')).toHaveCount(0)
  })
})
