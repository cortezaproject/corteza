import { closeToastsInTheWay, contextAs, expect, test } from '../../fixtures'

// A room's roles. Its owner makes someone a moderator from the person's menu
// on the People page; the moderator then adds people and may remove members,
// but gives no roles and cannot remove the owner. On an instance that keeps
// the assistant its own, no room offers @Human in this room.
const STAMP = Date.now().toString(36)
const PASSWORD = 'E2e-Strong-Passw0rd!'
const BO = { name: `Bo ${STAMP}`, email: `e2e-msgroles-bo-${STAMP}@local.dev` }
const CY = { name: `Cy ${STAMP}`, email: `e2e-msgroles-cy-${STAMP}@local.dev` }
const ROOM = `e2e-roles-${STAMP}`
const SETTINGS = ['messaging.room-assistant', 'messaging.room-people-fixed']

test.describe.serial('messaging room roles', () => {
  let roomID: string
  let boID: string
  let cyID: string
  let roleID: string
  const were: Record<string, unknown> = {}

  test.beforeEach(({ page }) => closeToastsInTheWay(page))

  test.beforeAll(async ({ api }) => {
    const settings = await api.system('settingsList', {})
    for (const name of SETTINGS)
      were[name] = (settings || []).find((s: any) => s.name === name)?.value ?? false
    await api.system('settingsUpdate', {
      values: SETTINGS.map(name => ({ name, value: false })),
    })

    const bo = await api.system('userCreate', { ...BO, userGroupID: '0' })
    boID = bo.userID
    await api.system('userSetPassword', { userID: boID, password: PASSWORD })
    const cy = await api.system('userCreate', { ...CY, userGroupID: '0' })
    cyID = cy.userID

    // Bo may open Messaging
    const role = await api.system('roleCreate', {
      name: `E2E messaging roles ${STAMP}`,
      handle: `e2e_msgroles_${STAMP}`,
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
      ],
    })

    const room = await api.system('chatRoomCreate', {
      kind: 'room',
      name: ROOM,
      userID: [boID, cyID],
    })
    roomID = room.roomID
  })

  test.afterAll(async ({ api }) => {
    await api
      .system('settingsUpdate', { values: SETTINGS.map(name => ({ name, value: were[name] })) })
      .catch(() => {})
    if (roomID) {
      const room = await api.system('chatRoomRead', { roomID }).catch(() => null)
      const me = room?.members?.find((m: any) => m.role === 'owner')
      for (const id of [boID, cyID])
        if (id) await api.system('chatMemberRemove', { roomID, userID: id }).catch(() => {})
      if (me) await api.system('chatMemberRemove', { roomID, userID: me.userID }).catch(() => {})
    }
    if (roleID) await api.system('roleDelete', { roleID }).catch(() => {})
    for (const id of [boID, cyID])
      if (id) await api.system('userDelete', { userID: id }).catch(() => {})
  })

  const member = (page: any, name: string) =>
    page.locator('[data-testid="messaging-room-member"]', { hasText: name })

  test('the owner makes Bo a moderator, and offers no @Human of its own', async ({ page }) => {
    await page.goto(`/messaging/${roomID}`)
    await page.getByRole('button', { name: 'Room details' }).click()
    const panel = page.locator('[data-testid="messaging-room-panel"]')
    await expect(panel.locator('[data-testid="messaging-room-row-people"]')).toBeVisible()
    await expect(panel.locator('[data-testid="messaging-room-row-assistant"]')).toHaveCount(0)

    await panel.locator('[data-testid="messaging-room-row-people"]').click()
    const bo = member(page, BO.name)
    await expect(bo.locator('[data-testid="messaging-room-member-role"]')).toHaveText('Member')
    await bo.locator('[data-testid="messaging-room-member-menu"]').click()
    await page.getByRole('menuitem', { name: 'Make moderator' }).click()
    await expect(bo.locator('[data-testid="messaging-room-member-role"]')).toHaveText('Moderator')
  })

  test('Bo, a moderator, adds people and removes members, but not the owner', async ({
    browser,
  }) => {
    const context = await contextAs(browser, BO.email, PASSWORD)
    const page = await context.newPage()
    await closeToastsInTheWay(page)
    try {
      await page.goto(`/messaging/${roomID}`)
      await page.getByRole('button', { name: 'Room details' }).click()
      await page.locator('[data-testid="messaging-room-row-people"]').click()

      await expect(page.locator('[data-testid="messaging-room-add"]')).toBeVisible()
      const owner = page.locator('[data-testid="messaging-room-member"]').filter({
        has: page.locator('[data-testid="messaging-room-member-role"]', { hasText: 'Owner' }),
      })
      await expect(owner).toHaveCount(1)
      await expect(owner.locator('[data-testid="messaging-room-member-menu"]')).toHaveCount(0)

      // Cy, the one member; Bo may not read Cy's name
      const cy = page.locator('[data-testid="messaging-room-member"]').filter({
        has: page.locator('[data-testid="messaging-room-member-role"]', { hasText: 'Member' }),
      })
      await expect(cy).toHaveCount(1)
      await cy.locator('[data-testid="messaging-room-member-menu"]').click()
      await expect(page.getByRole('menuitem', { name: 'Remove from the room' })).toBeVisible()
      await expect(page.getByRole('menuitem', { name: /^Make / })).toHaveCount(0)
    } finally {
      await context.close()
    }
  })
})
