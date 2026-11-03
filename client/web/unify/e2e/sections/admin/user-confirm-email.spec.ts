import { expect, test } from '../../fixtures'

// Contract under test: sections/admin/views/system/User/Editor.intent.md
// (an unconfirmed email shows in the action row, and Confirm email stores it
// at once, outside the form's Save, leaving the editor clean).
//
// The target user is made through the API, marked unconfirmed, and deleted
// again in `afterAll`.

const STAMP = Date.now()

test.describe('confirming a user email', () => {
  let userID = ''

  test.beforeAll(async ({ api }) => {
    const created = await api.system('userCreate', {
      email: `e2e-confirm-${STAMP}@local.dev`,
      name: `e2e-confirm-${STAMP}`,
      userGroupID: '0',
    })
    userID = created.userID

    // A user made by an administrator starts confirmed; one from sign-up or an
    // upgraded Corteza may not.
    await api.page.evaluate(
      id =>
        (
          document.querySelector('#app') as any
        ).__vue_app__.config.globalProperties.$SystemAPI.userPartialUpdate(
          { userID: id },
          { data: [{ op: 'replace', path: '/emailConfirmed', value: false }] },
        ),
      userID,
    )
  })

  test.afterAll(async ({ api }) => {
    if (!userID) return
    try {
      await api.system('userDelete', { userID })
    } catch {
      // Teardown is best-effort: an e2e- user left behind is noise, not a failure.
    }
  })

  test('an unconfirmed email is shown and confirmed from the action row', async ({ page, api }) => {
    await page.goto(`/admin/system/users/${userID}`)
    await expect(page.locator('input[name="email"]')).toBeVisible({ timeout: 30000 })

    const pill = page.getByTestId('user-email-unconfirmed')
    const button = page.getByRole('button', { name: 'Confirm email address' })
    await expect(pill).toHaveText('Email not confirmed')
    await expect(button).toBeVisible()

    await button.click()
    await expect(page.getByText('Email address confirmed')).toBeVisible()
    await expect(pill).toHaveCount(0)
    await expect(button).toHaveCount(0)

    const stored = await api.system('userRead', { userID })
    expect(stored.emailConfirmed).toBe(true)

    // Stored at once: leaving raises no unsaved-changes prompt, and a Save
    // afterwards meets no conflict.
    await page.locator('input[name="name"]').fill(`e2e-confirm-${STAMP} renamed`)
    await page.getByRole('button', { name: 'Save' }).click()
    await expect(page.getByText('User updated')).toBeVisible()

    await page.getByRole('button', { name: 'Back' }).click()
    await expect(page).toHaveURL(/\/admin\/system\/users(\?|$)/)
    await expect(page.locator('[data-test-id="leave-keep"]')).toHaveCount(0)
  })
})
