import type { Page } from '@playwright/test'
import { byTestId, expect, shot, signIn, SIGNED_OUT, test } from '../../fixtures'
import { addOwnerAndBuilder, removeProject } from './_members'

// Setup › Authentication and Passwords (components/auth/AuthPolicy): the
// organisation's sign-in policy, read-only. A builder of the project, who is
// no administrator, reads the same policy the current settings carry — the
// sign-in methods and second factors, the password policy, what accounts may
// do, when an idle session ends — and has no way to change it. The e2e administrator, who may
// manage settings, is linked to Admin › Security.
//
// The project and its members are made and removed here, through the API.
const STAMP = Date.now()
const OWNER = `e2e-auth-owner-${STAMP}@local.dev`
const BUILDER = `e2e-auth-builder-${STAMP}@local.dev`
const PASSWORD = `Members-${STAMP}!A1`

test.describe.serial('Setup › Authentication and Passwords', () => {
  let projectID = ''
  const userIDs: string[] = []

  // A first load can end on the home page; go again until the policy shows.
  const open = async (page: Page) => {
    const path = `/projects/${projectID}/setup/auth`
    await expect(async () => {
      if (!page.url().includes(path)) await page.goto(path)
      await expect(byTestId(page, 'auth-signIn')).toBeVisible({ timeout: 10000 })
    }).toPass({ timeout: 60000 })
  }

  test.beforeAll(async ({ api }) => {
    const project = await api.system('projectCreate', {
      handle: `e2e_auth_${STAMP}`,
      meta: { name: `e2e Auth ${STAMP}` },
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

  test.describe('as the builder', () => {
    test.use({ storageState: SIGNED_OUT })

    test('reads the policy the settings carry, and cannot change it', async ({ page, api }) => {
      const current = (await api.system('settingsCurrent')).auth
      await signIn(page.context(), BUILDER, PASSWORD)
      await open(page)

      await expect(byTestId(page, 'section-placeholder')).toHaveCount(0)
      const state = (on: unknown) => (on ? 'On' : 'Off')
      await expect(byTestId(page, 'auth-signIn-password-state')).toHaveText(
        state(current.internal.enabled),
      )
      await expect(byTestId(page, 'auth-signIn-totp-state')).toHaveText(
        state(current.multiFactor?.totp?.enabled),
      )
      const minLength = current.internal.passwordConstraints?.minLength || 0
      await expect(byTestId(page, 'auth-passwords-minLength')).toContainText(
        minLength ? `${minLength} characters` : 'None',
      )
      await expect(byTestId(page, 'auth-passwords-minLength-state')).toHaveText(state(minLength))
      await expect(byTestId(page, 'auth-passwords-minNumCount-state')).toHaveText(
        state(current.internal.passwordConstraints?.minNumCount),
      )
      await expect(byTestId(page, 'auth-passwords-baseline')).toBeVisible()
      await expect(byTestId(page, 'auth-accounts-signup-state')).toHaveText(
        state(current.internal.signup?.enabled),
      )
      await expect(byTestId(page, 'auth-accounts-passwordReset-state')).toHaveText(
        state(current.internal.passwordReset?.enabled),
      )
      await expect(byTestId(page, 'auth-session-idle')).toBeVisible()
      await expect(byTestId(page, 'auth-admin-link')).toHaveCount(0)
      await shot(page, 'setup-auth-builder')
    })
  })

  test('the administrator is linked to Admin › Security in a new tab', async ({ page }) => {
    await open(page)
    const [tab] = await Promise.all([
      page.context().waitForEvent('page'),
      byTestId(page, 'auth-admin-link').click(),
    ])
    await expect(tab).toHaveURL(/\/system\/settings/)
    await expect(page).toHaveURL(/\/setup\/auth/)
  })
})
