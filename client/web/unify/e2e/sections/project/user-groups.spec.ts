import { appReady, byTestId, expect, test, watchForCrashes } from '../../fixtures'

// Build › User groups: a project's own groups of end-users. A new group is
// given an end-user role and an end-user before it is created; once open, its
// members change in place. The role's card then names the group among its
// holders and the end-user's card shows the group. A group with members is not
// deleted until it is emptied.

const STAMP = Date.now()
const ROLE = `Recruiter ${STAMP}`
const PERSON = `Nina ${STAMP}`
const OTHER = `Marko ${STAMP}`
const GROUP = `Hiring team ${STAMP}`

test.describe.serial('Build › User groups', () => {
  let projectID = ''
  let roleID = ''
  let userID = ''
  let otherID = ''

  test.beforeAll(async ({ api }) => {
    const project = await api.system('projectCreate', {
      handle: `e2e_groups_${STAMP}`,
      meta: { name: `e2e groups ${STAMP}` },
    })
    projectID = project.projectID
    const role = await api.system('roleCreate', { projectID, name: ROLE, meta: {} })
    roleID = role.roleID
    const user = await api.system('projectCreateEndUser', {
      projectID,
      name: PERSON,
      email: `e2e-groups-${STAMP}@local.dev`,
      roleIDs: [roleID],
    })
    userID = user.userID
    const reviewer = await api.system('roleCreate', {
      projectID,
      name: `Reviewer ${STAMP}`,
      meta: {},
    })
    const other = await api.system('projectCreateEndUser', {
      projectID,
      name: OTHER,
      email: `e2e-groups-other-${STAMP}@local.dev`,
      roleIDs: [reviewer.roleID],
    })
    otherID = other.userID
  })

  test.afterAll(async ({ api }) => {
    // Best-effort: an e2e leftover is noise, not a failure.
    if (projectID) await api.system('projectDelete', { projectID }).catch(() => {})
    for (const id of [userID, otherID].filter(Boolean))
      await api.system('userDelete', { userID: id }).catch(() => {})
  })

  test('a new group is created with a role and an end-user', async ({ page }) => {
    const crashes = watchForCrashes(page)
    await page.goto(`/projects/${projectID}/build/userGroups`)
    await appReady(page)
    await expect(byTestId(page, 'ug-empty')).toBeVisible()

    await byTestId(page, 'ug-new').click()
    await byTestId(page, 'ug-panel-name').fill(GROUP)
    await byTestId(page, 'ug-panel-role-add').click()
    await page.locator('.p-select-option', { hasText: ROLE }).click()
    await expect(byTestId(page, `ug-role-${roleID}`)).toBeVisible()
    await byTestId(page, 'ug-panel-member-add').click()
    await byTestId(page, `ug-member-option-${userID}`).click()
    await expect(byTestId(page, `ug-member-${userID}`)).toBeVisible()

    await byTestId(page, 'ug-panel-submit').click()
    await expect(byTestId(page, 'panel-title')).toHaveText(GROUP)
    await expect(byTestId(page, `ug-role-${roleID}`)).toBeVisible()
    await expect(byTestId(page, `ug-member-${userID}`)).toBeVisible()

    await byTestId(page, 'ug-panel-member-add').click()
    await byTestId(page, `ug-member-option-${otherID}`).click()
    await expect(byTestId(page, `ug-member-${otherID}`)).toBeVisible()
    await byTestId(page, `ug-member-remove-${otherID}`).click()
    await expect(byTestId(page, `ug-member-${otherID}`)).toBeHidden()

    await byTestId(page, 'ug-back').click()
    const card = byTestId(page, 'ug-grid').locator('[data-test-id^="ug-card-"]', {
      hasText: GROUP,
    })
    await expect(card.locator('[data-test-id="ug-card-count"]')).toHaveText('1 member')
    await expect(card.locator(`[data-test-id="ug-card-role-${roleID}"]`)).toHaveText(ROLE)
    await expect(card.locator('[data-test-id="ug-card-meta"]')).toHaveText(PERSON)
    expect(crashes).toEqual([])
  })

  test('the role and the end-user show the group', async ({ page }) => {
    const crashes = watchForCrashes(page)
    await page.goto(`/projects/${projectID}/build/roles`)
    await appReady(page)
    await expect(
      byTestId(page, `eur-card-${roleID}`).locator('[data-test-id="eur-card-meta"]'),
    ).toHaveText(`Held by ${GROUP} and ${PERSON}`)

    await page.goto(`/projects/${projectID}/build/users`)
    await appReady(page)
    const person = byTestId(page, `eu-card-${userID}`)
    await expect(person.locator('[data-test-id^="eu-group-"]')).toHaveText(GROUP)
    expect(crashes).toEqual([])
  })

  test('a group with members is kept until it is emptied', async ({ page }) => {
    const crashes = watchForCrashes(page)
    await page.goto(`/projects/${projectID}/build/userGroups`)
    await appReady(page)
    await byTestId(page, 'ug-grid').getByText(GROUP, { exact: true }).click()

    await byTestId(page, 'panel-delete').click()
    await expect(
      page.getByText(`The group “${GROUP}” still has members.`, { exact: false }),
    ).toBeVisible()
    await expect(byTestId(page, 'panel-title')).toHaveText(GROUP)

    await byTestId(page, `ug-member-remove-${userID}`).click()
    await expect(byTestId(page, 'ug-panel-nobody')).toBeVisible()

    await byTestId(page, 'panel-delete').click()
    await byTestId(page, 'ug-delete-confirm').click()
    await expect(byTestId(page, 'ug-empty')).toBeVisible()
    expect(crashes).toEqual([])
  })
})
