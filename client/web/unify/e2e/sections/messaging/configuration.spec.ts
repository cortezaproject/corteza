import { BASE_URL, appReady, contextAs, expect, test } from '../../fixtures'

// Messaging for the whole instance: the admin page switches @room off and on,
// and names Messaging's permissions and where they are set. Someone whose
// role is denied creating rooms is offered private conversations only; denied
// sending, they read with a line in place of the message box; denied reading,
// Messaging is closed to them.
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
        { resource: 'corteza::system/', operation: 'messaging-room.create', access: 'deny' },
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

  test('the admin page switches @room and names the permissions', async ({ page, api }) => {
    await page.goto('/admin/system/messaging')
    const view = page.locator('[data-testid="admin-messaging"]')
    await expect(view).toBeVisible({ timeout: 30000 })
    await expect(view).toContainText('Read messages')
    await expect(view).toContainText('Create rooms')
    await expect(view).toContainText('Start private conversations')
    await expect(
      page.locator('[data-testid="admin-messaging-open-messaging-room-create"]'),
    ).toHaveAttribute('href', /\/admin\/permissions\/system$/)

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

  test('someone who may not send reads with a line in place of the message box', async ({
    browser,
    api,
  }) => {
    await api.system('permissionsUpdate', {
      roleID,
      rules: [
        { resource: 'corteza::system/', operation: 'messaging-message.create', access: 'deny' },
      ],
    })
    const room = await api.system('chatRoomCreate', { kind: 'direct', userID: [boID] })
    const boContext = await contextAs(browser, BO.email, PASSWORD)
    const boPage = await boContext.newPage()
    await boPage.goto(`${BASE_URL}/messaging/${room.roomID}`)
    await appReady(boPage)
    await expect(boPage.locator('[data-testid="messaging-read-only"]')).toContainText(
      'Your access lets you read this conversation, but not send messages in it.',
      { timeout: 30000 },
    )
    await expect(boPage.locator('[data-testid="messaging"] textarea')).toHaveCount(0)
    await boContext.close()
  })

  test('someone who may not read messages finds Messaging closed', async ({ browser, api }) => {
    await api.system('permissionsUpdate', {
      roleID,
      rules: [
        { resource: 'corteza::system/', operation: 'messaging-messages.read', access: 'deny' },
      ],
    })
    const boContext = await contextAs(browser, BO.email, PASSWORD)
    const boPage = await boContext.newPage()
    await boPage.goto(`${BASE_URL}/messaging`)
    await expect(boPage).toHaveURL(/\/\?denied=messaging$/, { timeout: 30000 })
    await appReady(boPage)
    await expect(boPage.locator('[data-testid="messaging-button"]')).toHaveCount(0)
    await boContext.close()
  })
})
