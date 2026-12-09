import type { Page } from '@playwright/test'
import { BASE_URL, appReady, closeToastsInTheWay, contextAs, expect, test } from '../../fixtures'

// Online dots: the other person's avatar on a one-to-one conversation in the
// list, and each person in a conversation's People panel, shows whether they
// are online or away, as it changes. A conversation of several people and a
// room carry none, and nobody's own avatar does.
const STAMP = Date.now().toString(36)
const PASSWORD = 'E2e-Strong-Passw0rd!'
const BO = { name: `Bo ${STAMP}`, email: `e2e-online-bo-${STAMP}@local.dev` }
const CY = { name: `Cy ${STAMP}`, email: `e2e-online-cy-${STAMP}@local.dev` }
const ROOM = `e2e-online-${STAMP}`

const row = (page: Page, roomID: string) =>
  page.locator(`[data-testid="messaging-room"][data-room-id="${roomID}"]`)
const dot = (page: Page, roomID: string) => row(page, roomID).locator('[data-avatar-part="status"]')

// Shortens how long Bo's tab waits without input before he counts as away.
const awayAfter = (page: Page, ms: number) =>
  page.evaluate(ms => {
    const app = (document.querySelector('#app') as any).__vue_app__
    app.config.globalProperties.$pinia._s.get('status').awayAfter = ms
  }, ms)

test.describe.serial('messaging online dots', () => {
  const rooms: { roomID: string; userIDs: string[] }[] = []
  const userIDs: string[] = []
  let meID = ''
  let direct = ''
  let group = ''
  let room = ''

  test.beforeEach(({ page }) => closeToastsInTheWay(page))

  test.beforeAll(async ({ api }) => {
    const { set: roles } = await api.system('roleList', { query: 'super-admin' })
    for (const u of [BO, CY]) {
      const user = await api.system('userCreate', { ...u, userGroupID: '0' })
      await api.system('userSetPassword', { userID: user.userID, password: PASSWORD })
      await api.system('roleMemberAdd', { roleID: roles[0].roleID, userID: user.userID })
      userIDs.push(user.userID)
    }
    const [boID, cyID] = userIDs

    const one = await api.system('chatRoomCreate', { kind: 'direct', userID: [boID] })
    const several = await api.system('chatRoomCreate', { kind: 'direct', userID: [boID, cyID] })
    const named = await api.system('chatRoomCreate', { kind: 'room', name: ROOM })
    await api.system('chatMemberAdd', { roomID: named.roomID, userID: boID })
    meID = String(named.members?.find((m: any) => m.role === 'owner')?.userID || '')
    direct = one.roomID
    group = several.roomID
    room = named.roomID
    rooms.push(
      { roomID: direct, userIDs: [boID, meID] },
      { roomID: group, userIDs: [boID, cyID, meID] },
      { roomID: room, userIDs: [boID, meID] },
    )
  })

  test.afterAll(async ({ api }) => {
    // the last person out takes the conversation with them
    for (const r of rooms) {
      for (const userID of r.userIDs) {
        await api.system('chatMemberRemove', { roomID: r.roomID, userID }).catch(() => {})
      }
    }
    for (const userID of userIDs) await api.system('userDelete', { userID }).catch(() => {})
  })

  test('Bo online, away, back and gone, as it happens', async ({ page, browser }) => {
    await page.goto(`/messaging/${direct}`)
    await expect(row(page, direct)).toBeVisible()
    await expect(dot(page, direct)).toHaveCount(0)

    const boContext = await contextAs(browser, BO.email, PASSWORD)
    const boPage = await boContext.newPage()
    await boPage.goto(`${BASE_URL}/messaging/${direct}`)
    await appReady(boPage)

    await expect(dot(page, direct)).toHaveAttribute('data-status', 'online', { timeout: 15000 })
    await expect(row(page, direct).locator('[data-user-avatar]')).toHaveAttribute(
      'aria-label',
      `${BO.name} · Online`,
    )
    // a conversation of several people and a room carry none
    await expect(dot(page, group)).toHaveCount(0)
    await expect(dot(page, room)).toHaveCount(0)

    // the People panel: Bo's dot, never the reader's own
    await page.getByRole('button', { name: 'Conversation details' }).click()
    const panel = page.locator('[data-testid="messaging-room-panel"]')
    await panel.locator('[data-testid="messaging-room-row-people"]').click()
    const member = (name: string) =>
      panel.locator('[data-testid="messaging-room-member"]', { hasText: name })
    await expect(member(BO.name).locator('[data-avatar-part="status"]')).toHaveAttribute(
      'data-status',
      'online',
    )
    await expect(panel.locator('[data-testid="messaging-room-member"]')).toHaveCount(2)
    await expect(panel.locator('[data-avatar-part="status"]')).toHaveCount(1)

    // no input for a while: away; input again: online
    await awayAfter(boPage, 1000)
    await expect(dot(page, direct)).toHaveAttribute('data-status', 'away', { timeout: 15000 })
    await expect(member(BO.name).locator('[data-avatar-part="status"]')).toHaveAttribute(
      'data-status',
      'away',
    )
    await awayAfter(boPage, 60 * 60 * 1000)
    await boPage.mouse.move(200, 200)
    await boPage.keyboard.press('Shift')
    await expect(dot(page, direct)).toHaveAttribute('data-status', 'online', { timeout: 15000 })

    // his last tab closed: gone once the grace period ends
    await boContext.close()
    await expect(dot(page, direct)).toHaveCount(0, { timeout: 30000 })
    await expect(panel.locator('[data-avatar-part="status"]')).toHaveCount(0)
  })
})
