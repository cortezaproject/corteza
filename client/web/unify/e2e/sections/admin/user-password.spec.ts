import type { Page } from '@playwright/test'
import { appReady, clientsOn, contextAs, expect, test } from '../../fixtures'

// Contract under test: sections/admin/views/system/User/Editor.intent.md
// (a password is set from its own dialog in the editor's action row, write-only,
// and only once both entries match; removing it from the sign-in methods asks
// first and signs the user out), and the user list it returns to
// (sections/admin/views/system/User/List.intent.md: rows that open the editor).
//
// The target user is made through the API and deleted again in `afterAll`.

const STAMP = Date.now()
const PASSWORD = 'E2e-Strong-Passw0rd!'

function watchPasswordRequests(page: Page) {
  const bodies: string[] = []
  page.on('request', r => {
    if (r.method() === 'POST' && /\/system\/users\/\d+\/password$/.test(r.url())) {
      bodies.push(r.postData() || '')
    }
  })
  return bodies
}

async function openEditor(page: Page, userID: string) {
  await page.goto(`/admin/system/users/${userID}`)
  await expect(page.locator('input[name="email"]')).toBeVisible({ timeout: 30000 })
}

async function openDialog(page: Page) {
  await page.getByRole('button', { name: 'Set password' }).click()
  const dialog = page.getByRole('dialog', { name: 'Set a new password' })
  await expect(dialog).toBeVisible()
  return dialog
}

test.describe.serial('setting a user password', () => {
  let userID = ''

  test.beforeAll(async ({ api }) => {
    const created = await api.system('userCreate', {
      email: `e2e-password-${STAMP}@local.dev`,
      name: `e2e-password-${STAMP}`,
      userGroupID: '0',
    })
    userID = created.userID
  })

  test.afterAll(async ({ api }) => {
    if (!userID) return
    try {
      await api.system('userDelete', { userID })
    } catch {
      // Teardown is best-effort: an e2e- user left behind is noise, not a failure.
    }
  })

  test('the password dialog refuses a mismatch, discards on cancel and sets a match', async ({
    page,
  }) => {
    // Four dialog round trips and the list behind the editor, on one load.
    test.setTimeout(90_000)
    const sent = watchPasswordRequests(page)
    await openEditor(page, userID)

    await test.step('the editor offers a button, not password fields in a panel', async () => {
      await expect(page.getByRole('button', { name: 'Set password' })).toBeVisible()
      await expect(page.locator('input[type="password"]')).toHaveCount(0)
      await expect(page.getByLabel('New password')).toHaveCount(0)
    })

    await test.step('mismatched entries are refused without reaching the server', async () => {
      const dialog = await openDialog(page)
      await dialog.locator('#user-password-new').fill(PASSWORD)
      await dialog.locator('#user-password-confirm').fill('something-else')
      await dialog.getByRole('button', { name: 'Set password' }).click()

      await expect(dialog.getByText('The two passwords do not match')).toBeVisible()
      await expect(dialog).toBeVisible()
      expect(sent).toHaveLength(0)
    })

    await test.step('cancelling discards what was typed', async () => {
      let dialog = page.getByRole('dialog', { name: 'Set a new password' })
      await dialog.getByRole('button', { name: 'Cancel' }).click()
      await expect(dialog).toBeHidden()

      dialog = await openDialog(page)
      await expect(dialog.locator('#user-password-new')).toHaveValue('')
      await expect(dialog.locator('#user-password-confirm')).toHaveValue('')
    })

    await test.step('matching entries set the password at once and leave the editor clean', async () => {
      const dialog = page.getByRole('dialog', { name: 'Set a new password' })
      await dialog.locator('#user-password-new').fill(PASSWORD)
      await dialog.locator('#user-password-confirm').fill(PASSWORD)
      await dialog.getByRole('button', { name: 'Set password' }).click()

      await expect(dialog).toBeHidden()
      await expect(page.getByText('Password changed')).toBeVisible()
      expect(sent).toHaveLength(1)
      expect(JSON.parse(sent[0])).toEqual({ password: PASSWORD })

      // The password is listed among the user's sign-in methods straight away.
      await expect(
        page
          .getByRole('region', { name: 'Sign-in methods' })
          .getByText('Password', { exact: true }),
      ).toBeVisible()

      // Nothing waits on Save: leaving through the editor raises no unsaved-changes prompt.
      const prompts: string[] = []
      page.on('dialog', d => {
        prompts.push(d.message())
        d.dismiss()
      })
      await page.getByRole('button', { name: 'Back' }).click()
      await expect(page).toHaveURL(/\/admin\/system\/users(\?|$)/)
      expect(prompts).toEqual([])
      await expect(page.locator('[data-test-id="leave-keep"]')).toHaveCount(0)
    })

    await test.step('the user list renders rows that open the editor', async () => {
      const rows = page.locator('tbody tr')
      await expect(rows.first()).toBeVisible({ timeout: 30000 })
      // The list fetches again on return and redraws its rows; a click on a row
      // being replaced goes nowhere.
      await expect(async () => {
        await rows.first().click()
        await page.waitForURL(/\/admin\/system\/users\/\d+/, { timeout: 5000 })
      }).toPass({ timeout: 30000 })
      // The editor's required identity field (Editor.intent.md: email is required)
      await expect(page.locator('input[name="email"]')).toBeVisible()
    })
  })

  test('removing the password asks first and signs the user out', async ({ page, browser }) => {
    test.setTimeout(90_000)

    // The user, signed in with the password the first test set.
    const userContext = await contextAs(browser, `e2e-password-${STAMP}@local.dev`, PASSWORD)
    try {
      const userPage = await userContext.newPage()
      await userPage.goto('/')
      await appReady(userPage)
      const asUser = clientsOn(userPage)
      await expect(asUser.system('userRead', { userID })).resolves.toBeTruthy()

      await openEditor(page, userID)
      const methods = page.getByRole('region', { name: 'Sign-in methods' })
      await expect(methods.getByText('Password', { exact: true })).toBeVisible()

      await test.step('cancelling keeps the password', async () => {
        await methods.getByRole('button', { name: 'Remove' }).click()
        const dialog = page.getByRole('alertdialog')
        await expect(dialog).toContainText(`Remove the password of e2e-password-${STAMP}?`)
        await expect(dialog).toContainText('signed out everywhere')
        await dialog.getByRole('button', { name: 'Cancel' }).click()
        await expect(dialog).toBeHidden()
        await expect(methods.getByText('Password', { exact: true })).toBeVisible()
      })

      await test.step("confirming removes it and ends the user's sessions", async () => {
        await methods.getByRole('button', { name: 'Remove' }).click()
        const dialog = page.getByRole('alertdialog')
        await dialog.getByRole('button', { name: 'Remove' }).click()
        await expect(page.getByText('Credentials removed')).toBeVisible()
        await expect(methods.getByText('Password', { exact: true })).toHaveCount(0)

        await expect(asUser.system('userRead', { userID })).rejects.toThrow()
      })
    } finally {
      await userContext.close()
    }
  })

  test('a suspended user carries a tag and is offered Unsuspend', async ({ page, api }) => {
    await api.system('userSuspend', { userID })

    await openEditor(page, userID)
    await expect(page.getByTestId('user-state')).toHaveText('Suspended')
    await expect(page.getByRole('button', { name: 'Unsuspend' })).toBeVisible()
    await expect(page.getByRole('button', { name: 'Suspend', exact: true })).toHaveCount(0)
  })
})

test('revoking your own sessions is disabled and says why', async ({ page, api }) => {
  // The page signs in as the same e2e administrator the API runs as.
  const selfID = await api.page.evaluate(
    () =>
      (document.querySelector('#app') as any).__vue_app__.config.globalProperties.$Auth.user.userID,
  )

  await openEditor(page, selfID)
  await expect(page.getByTestId('user-state')).toHaveCount(0)

  const revoke = page.getByRole('button', { name: 'Revoke all active sessions' })
  await expect(revoke).toBeDisabled()
  await revoke.locator('..').hover()
  await expect(page.getByText('This would end your own session as well')).toBeVisible()
})

test('a system user is not offered a password', async ({ page, api }) => {
  const { set } = await api.system('userList', { kind: 'sys', limit: 1 })
  const systemID = set?.[0]?.userID || ''
  test.skip(!systemID, 'no system user on this stack')

  await openEditor(page, systemID)
  await page.waitForLoadState('networkidle')
  await expect(page.getByRole('button', { name: 'Revoke all active sessions' })).toBeVisible()
  await expect(page.getByRole('button', { name: 'Set password' })).toHaveCount(0)
})
