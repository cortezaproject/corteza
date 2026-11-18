import { BASE_URL, appReady, contextAs, expect, test } from '../../fixtures'

// Messaging for the whole instance: the admin page switches @room off and on,
// and names where who may start a room or a private conversation is set.
// Someone whose role is denied creating rooms is offered private
// conversations only.
const STAMP = Date.now().toString(36)
const PASSWORD = 'E2e-Strong-Passw0rd!'
const BO = { name: `Bo ${STAMP}`, email: `e2e-msgconfig-${STAMP}@local.dev` }
const ROOM_MENTIONS = 'messaging.room-mentions-disabled'

test.describe.serial('messaging configuration', () => {
  let boID: string
  let roleID: string
  let roomMentionsWere: unknown

  test.beforeAll(async ({ api }) => {
    const settings = await api.system('settingsList', {})
    roomMentionsWere = (settings || []).find((s: any) => s.name === ROOM_MENTIONS)?.value ?? false

    const bo = await api.system('userCreate', { ...BO, userGroupID: '0' })
    boID = bo.userID
    await api.system('userSetPassword', { userID: boID, password: PASSWORD })
    const role = await api.system('roleCreate', {
      name: `E2E messaging config ${STAMP}`,
      handle: `e2e_msgconfig_${STAMP}`,
    })
    roleID = role.roleID
    await api.system('roleMemberAdd', { roleID, userID: boID })
    const { set: apps } = await api.system('applicationList', { limit: 200 })
    const messaging = apps.find((a: any) => a.unify?.url === 'messaging/')
    const app = `corteza::system:application/${messaging.applicationID}`
    await api.system('permissionsUpdate', {
      roleID,
      rules: [
        { resource: app, operation: 'read', access: 'allow' },
        { resource: app, operation: 'access', access: 'allow' },
        { resource: 'corteza::system/', operation: 'chat-room.create', access: 'deny' },
      ],
    })
  })

  test.afterAll(async ({ api }) => {
    await api
      .system('settingsUpdate', { values: [{ name: ROOM_MENTIONS, value: roomMentionsWere }] })
      .catch(() => {})
    if (roleID) await api.system('roleDelete', { roleID }).catch(() => {})
    if (boID) await api.system('userDelete', { userID: boID }).catch(() => {})
  })

  test('the admin page switches @room and names the start permissions', async ({ page, api }) => {
    await page.goto('/admin/system/messaging')
    const view = page.locator('[data-testid="admin-messaging"]')
    await expect(view).toBeVisible({ timeout: 30000 })
    await expect(view).toContainText('Create rooms in Messaging')
    await expect(view).toContainText('Start private conversations in Messaging')
    await expect(page.locator('[data-testid="admin-messaging-open-chat-room"]')).toHaveAttribute(
      'href',
      /\/admin\/permissions\/system$/,
    )

    const roomSwitch = page.locator('[data-testid="admin-messaging-room-mentions"] input')
    await expect(roomSwitch).toBeChecked()
    await page.locator('[data-testid="admin-messaging-room-mentions"]').click()
    await expect(roomSwitch).not.toBeChecked()
    await page.locator('[data-testid="admin-messaging-save"]').click()

    await expect
      .poll(async () => {
        const settings = await api.system('settingsList', {})
        return (settings || []).find((s: any) => s.name === ROOM_MENTIONS)?.value
      })
      .toBe(true)
    await page.reload()
    await expect(
      page.locator('[data-testid="admin-messaging-room-mentions"] input'),
    ).not.toBeChecked({
      timeout: 30000,
    })
  })

  test('someone who may not create rooms is offered private conversations only', async ({
    browser,
  }) => {
    const boContext = await contextAs(browser, BO.email, PASSWORD)
    const boPage = await boContext.newPage()
    await boPage.goto(`${BASE_URL}/messaging`)
    await appReady(boPage)
    await boPage.locator('[data-testid="messaging-new"]').click()
    const dialog = boPage.locator('[data-testid="messaging-new-dialog"]')
    await expect(dialog).toBeVisible()
    await expect(dialog.locator('[data-testid="messaging-new-people"]')).toBeVisible()
    await expect(boPage.locator('[data-testid="messaging-new-kind"]')).toHaveCount(0)
    await boContext.close()
  })
})
