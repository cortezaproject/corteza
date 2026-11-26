import type { Page } from '@playwright/test'
import { byTestId, expect, shot, signIn, SIGNED_OUT, test, type Api } from '../../fixtures'
import { menuItem } from './_menu'
import { addOwnerAndBuilder, removeProject } from './_members'

// Govern › Runtime Enforcement (sections/project/components/runtimeEnforcement):
// a governance owner of a project, who is no administrator, writes a blacklist
// for one agent of an AI system in the draft, activates it, finds it again
// after a reload and on its card, duplicates it and deletes the copy; a
// builder of the same project, whose role only reads Govern, sees it and
// cannot change it.
//
// The project, its agent, the AI system holding it and both members are made
// and removed here, through the API as the e2e administrator; the members
// sign in through the login form.

const STAMP = Date.now()
const OWNER = `e2e-rte-owner-${STAMP}@local.dev`
const BUILDER = `e2e-rte-builder-${STAMP}@local.dev`
const PASSWORD = `Members-${STAMP}!A1`
const TITLE = `Restricted advice ${STAMP}`

test.describe.serial('a blacklist written in Govern › Runtime Enforcement', () => {
  test.use({ storageState: SIGNED_OUT })

  let projectID = ''
  let agentID = ''
  const userIDs: string[] = []

  const stored = (api: Api, page: Page) =>
    api.system('projectRuntimeEnforcementRead', {
      projectID,
      projectRuntimeEnforcementID: new URL(page.url()).searchParams.get('panel'),
    })

  test.beforeAll(async ({ api }) => {
    const project = await api.system('projectCreate', {
      handle: `e2e_rte_${STAMP}`,
      meta: { name: `e2e Runtime Enforcement ${STAMP}` },
    })
    projectID = project.projectID

    const agent = await api.system('agentCreate', {
      projectID,
      handle: `advisor_${STAMP}`,
      meta: { short: 'Support advisor' },
    })
    agentID = agent.agentID

    const system = await api.system('projectAiSystemCreate', {
      projectID,
      name: 'Support assistant',
    })
    await api.system('projectAiSystemEntryAdd', {
      projectID,
      projectAiSystemID: system.projectAiSystemID,
      resourceRef: `corteza::system:agent/${agentID}`,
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

  test('a governance owner writes, activates and duplicates an enforcement', async ({
    page,
    api,
  }) => {
    await signIn(page.context(), OWNER, PASSWORD)
    await page.goto(`/projects/${projectID}/govern/runtimeEnforcement`)
    await expect(byTestId(page, 'rte-empty')).toContainText(
      'Add an enforcement for each thing an agent or chatbot must never take in',
    )

    await byTestId(page, 'rte-new').click()
    await expect(byTestId(page, 'rte-panel')).toBeVisible()
    await expect(byTestId(page, 'rte-target')).toContainText('Choose an agent or chatbot')
    await byTestId(page, 'rte-title').fill(TITLE)

    // Active names what it still lacks: the agent, then the terms.
    await byTestId(page, 'rte-state-active').click()
    await expect(byTestId(page, 'rte-active-needs')).toContainText('checks one agent or chatbot')
    await byTestId(page, 'rte-system').click()
    await page.locator('.p-select-option', { hasText: 'Support assistant' }).click()
    await byTestId(page, 'rte-target').click()
    await page.locator('.p-select-option', { hasText: 'Support advisor · Agent' }).click()
    await expect(byTestId(page, 'rte-active-needs')).toContainText('at least one term')
    await byTestId(page, 'rte-state-draft').click()
    await expect(byTestId(page, 'rte-active-needs')).toBeHidden()
    await byTestId(page, 'rte-action-rephrase').click()
    await byTestId(page, 'rte-matching-exact').click()
    await expect(byTestId(page, 'rte-message')).toContainText(
      'Shown once the agent has failed its second attempt',
    )

    // Typed terms split on lines, commas and semicolons; a repeat folds.
    await byTestId(page, 'rte-terms').fill('legal advice\nyou should sue; diagnosis, Legal Advice')
    await expect(byTestId(page, 'rte-term-count')).toHaveText('3 terms on this blacklist')
    await byTestId(page, 'rte-reveal-on').click()
    await expect(byTestId(page, 'rte-message-preview')).toContainText(
      'Restricted wording: “legal advice”.',
    )
    await byTestId(page, 'rte-state-active').click()

    await byTestId(page, 'panel-save').click()
    await expect(page).toHaveURL(/[?&]panel=\d+/)
    await expect(byTestId(page, 'panel-save')).toBeDisabled()
    await expect(byTestId(page, 'rte-logged')).toContainText('Runtime Enforcement Actions')
    await expect(byTestId(page, 'rte-logged')).not.toContainText('corteza::')
    await shot(page, 'runtime-enforcement-panel')

    const saved = await stored(api, page)
    expect(saved).toMatchObject({
      title: TITLE,
      status: 'active',
      action: 'rephrase',
      matching: 'exact',
      resourceRef: `corteza::system:agent/${agentID}`,
      meta: { terms: ['legal advice', 'you should sue', 'diagnosis'], revealTerm: true },
    })

    await page.reload()
    await expect(byTestId(page, 'rte-title')).toHaveValue(TITLE)
    await expect(byTestId(page, 'rte-target')).toContainText('Support advisor · Agent')
    await expect(byTestId(page, 'rte-action-rephrase')).toHaveAttribute('aria-checked', 'true')
    await expect(byTestId(page, 'rte-panel-status')).toHaveText('Active')
    await expect(byTestId(page, 'panel-save')).toBeDisabled()

    // Removing a chip takes the term out of the text too.
    await byTestId(page, 'rte-term-remove-2').click()
    await expect(byTestId(page, 'rte-terms')).toHaveValue('legal advice\nyou should sue')
    await byTestId(page, 'panel-save').click()
    await expect(byTestId(page, 'panel-save')).toBeDisabled()
    expect((await stored(api, page)).meta.terms).toEqual(['legal advice', 'you should sue'])

    await byTestId(page, 'panel-back').click()
    const card = page.locator('[data-test-id^="rte-card-"]').first()
    await expect(card).toContainText(TITLE)
    await expect(card).toContainText('Support assistant · Support advisor')
    await expect(card).toContainText('2 terms')
    await expect(card).toContainText('Ask to rephrase')
    await expect(card).toContainText('Not yet fired')
    await expect(card).toContainText('Active')
    await shot(page, 'runtime-enforcement-list')

    // A duplicate, from the card's ⋮, is a new draft with the same blacklist,
    // opened at once.
    await menuItem(page, card, 'duplicate')
    await expect(byTestId(page, 'rte-title')).toHaveValue(`${TITLE} (copy)`)
    await expect(byTestId(page, 'rte-panel-status')).toHaveText('Draft')
    await expect(byTestId(page, 'rte-term-count')).toHaveText('2 terms on this blacklist')
    await expect(byTestId(page, 'panel-save')).toBeDisabled()
    expect((await stored(api, page)).status).toBe('draft')

    await byTestId(page, 'panel-delete').click()
    await page.locator('.p-confirmdialog-accept-button').click()
    await expect(page.locator('[data-test-id^="rte-card-"]')).toHaveCount(1)
    await expect(byTestId(page, 'rte-counts')).toHaveText('1 enforcement')

    // A list row has the card's ⋮: it duplicates without opening the row, and
    // deletes once confirmed.
    await byTestId(page, 'view-list').click()
    const row = page.locator('[data-test-id="rte-table"] tbody tr', { hasText: TITLE }).first()
    await menuItem(page, row, 'duplicate')
    await expect(byTestId(page, 'rte-title')).toHaveValue(`${TITLE} (copy)`)
    await byTestId(page, 'panel-back').click()
    const copy = page.locator('[data-test-id="rte-table"] tbody tr', { hasText: `${TITLE} (copy)` })
    await menuItem(page, copy, 'delete')
    await page.locator('.p-confirmdialog-accept-button').click()
    await expect(copy).toHaveCount(0)
    await expect(byTestId(page, 'rte-counts')).toHaveText('1 enforcement')
    await byTestId(page, 'view-cards').click()
  })

  test('a builder sees the enforcement and cannot change it', async ({ page }) => {
    await signIn(page.context(), BUILDER, PASSWORD)
    await page.goto(`/projects/${projectID}/govern/runtimeEnforcement`)
    const card = page.locator('[data-test-id^="rte-card-"]').first()
    await expect(card).toContainText(TITLE)
    await expect(byTestId(page, 'rte-new')).toHaveCount(0)
    // Nothing in the ⋮ is theirs to use: no Duplicate or Delete, and no grant.
    await expect(page.locator('[data-test-id^="rte-menu-"]')).toHaveCount(0)

    await card.click()
    await expect(byTestId(page, 'rte-panel')).toBeVisible()
    await expect(byTestId(page, 'rte-title')).toBeDisabled()
    await expect(byTestId(page, 'rte-terms')).toBeDisabled()
    await expect(byTestId(page, 'rte-action-block')).toBeDisabled()
    await expect(byTestId(page, 'rte-attach')).toHaveCount(0)
    await expect(byTestId(page, 'panel-save')).toHaveCount(0)
  })

  test('the register lists enforcements as rows that open', async ({ page }) => {
    await signIn(page.context(), BUILDER, PASSWORD)
    await page.goto(`/projects/${projectID}/govern/runtimeEnforcement`)
    await byTestId(page, 'view-list').click()
    await expect(byTestId(page, 'rte-grid')).toHaveCount(0)
    const row = page.locator('[data-test-id^="rte-row-"]').first()
    await expect(row).toContainText(TITLE)
    const table = byTestId(page, 'rte-table')
    await expect(table).toContainText('legal advice')
    await expect(table).toContainText('Ask to rephrase')

    await row.click()
    await expect(byTestId(page, 'rte-panel')).toBeVisible()
  })
})
