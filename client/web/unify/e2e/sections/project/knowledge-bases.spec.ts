import { appReady, byTestId, expect, shot, signIn, SIGNED_OUT, test } from '../../fixtures'
import { addOwnerAndBuilder, removeProject } from './_members'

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

const STAMP = Date.now()
const OWNER = `e2e-kb-owner-${STAMP}@local.dev`
const BUILDER = `e2e-kb-builder-${STAMP}@local.dev`
const PASSWORD = `Members-${STAMP}!A1`
const NAME = `Support help centre ${STAMP}`

test.describe.serial('a knowledge base recorded in Govern › Knowledge Bases', () => {
  test.use({ storageState: SIGNED_OUT })

  let projectID = ''
  let moduleID = ''
  let aiSystemID = ''
  const userIDs: string[] = []

  test.beforeAll(async ({ api }) => {
    const project = await api.system('projectCreate', {
      handle: `e2e_kb_${STAMP}`,
      meta: { name: `e2e Knowledge Bases ${STAMP}` },
    })
    projectID = project.projectID
    const module = await api.compose('moduleCreate', {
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
    await api.system('knowledgeBaseCreate', {
      projectID,
      handle: `help_${STAMP}`,
      title: 'Help centre index',
      context: {
        namespaces: [{ namespaceID: project.config.namespaceID, moduleIDs: [moduleID] }],
      },
    })
    const system = await api.system('projectAiSystemCreate', {
      projectID,
      name: 'Help assistant',
    })
    aiSystemID = system.projectAiSystemID
    await api.system('projectAiSystemEntryAdd', {
      projectID,
      projectAiSystemID: aiSystemID,
      resourceRef: `corteza::compose:module/${moduleID}`,
    })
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

  test('a governance owner records a knowledge base', async ({ page, api }) => {
    // One journey through the whole panel, with a sign-in and a reload.
    test.setTimeout(60000)
    await signIn(page.context(), OWNER, PASSWORD)
    // The old Data Governance address lands on Knowledge Bases.
    await page.goto(`/projects/${projectID}/govern/dataGovernance`)
    await appReady(page)
    await expect(page).toHaveURL(new RegExp(`/projects/${projectID}/govern/knowledgeBases`))
    await expect(byTestId(page, 'kr-register')).toBeVisible()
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
    await expect(byTestId(page, 'kr-notes')).toHaveText('Refreshed every quarter')
    await expect(byTestId(page, 'kr-review-0')).toContainText('Content accuracy, Q4')
    const stored = await api.system('projectKnowledgeRegisterRead', {
      projectID,
      projectKnowledgeRegisterID: new URL(page.url()).searchParams.get('panel'),
    })
    expect(stored.meta.moduleIDs).toEqual([moduleID])
    expect(stored.meta.thirdPartyCategory).toBe('limited')
    expect(stored.meta.reviews[0].type).toBe('content-accuracy')

    await byTestId(page, `kr-used-by-${aiSystemID}`).click()
    await expect(page).toHaveURL(new RegExp(`/govern/aiSystems\\?panel=${aiSystemID}`))
    await expect(byTestId(page, 'ais-governance-knowledgeBases')).toContainText(NAME)
  })

  test('the register finds the entry by search and status', async ({ page }) => {
    await signIn(page.context(), OWNER, PASSWORD)
    await page.goto(`/projects/${projectID}/govern/knowledgeBases`)
    await appReady(page)
    const card = page.locator('[data-test-id^="kr-card-"]').first()
    await expect(card).toContainText(NAME)
    await expect(card).toContainText('Article')
    await expect(card).toContainText('Holds FAQs, policies')
    await expect(card).toContainText('Used by 1 AI system')
    await expect(card).toContainText('1 review')
    await expect(card).toContainText('Third-party · Limited')
    await expect(byTestId(page, 'kr-counts')).toContainText('1')
    await shot(page, 'kb-list')

    await byTestId(page, 'kr-search').locator('input').fill('no such material')
    await expect(byTestId(page, 'kr-empty')).toBeVisible()
    await byTestId(page, 'kr-search').locator('input').fill('')
    await expect(card).toBeVisible()

    await expect(byTestId(page, 'kr-filter')).toHaveCount(0)
    await byTestId(page, 'kr-filter-status-approved').click()
    await expect(byTestId(page, 'kr-filter-status-approved')).toHaveAttribute(
      'aria-checked',
      'true',
    )
    await expect(byTestId(page, 'kr-chip-status')).toHaveCount(0)
    await expect(byTestId(page, 'kr-empty')).toBeVisible()

    // Govern shows the Sensitive Data Registry too.
    await byTestId(page, 'section-sensitiveData').click()
    await expect(page).toHaveURL(new RegExp(`/projects/${projectID}/govern/sensitiveData`))
    await expect(byTestId(page, 'section-pane').locator('h2')).toHaveText('Sensitive Data Registry')
    await expect(byTestId(page, 'sdr-new')).toBeVisible()
  })

  test('a builder sees the entry and cannot change it', async ({ page }) => {
    await signIn(page.context(), BUILDER, PASSWORD)
    await page.goto(`/projects/${projectID}/govern/knowledgeBases`)
    await appReady(page)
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
