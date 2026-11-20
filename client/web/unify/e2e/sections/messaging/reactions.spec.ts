import type { Page } from '@playwright/test'
import {
  BASE_URL,
  appReady,
  clientsOn,
  closeToastsInTheWay,
  contextAs,
  expect,
  test,
} from '../../fixtures'

// Two people in a room: one reacts from a message's hover bar, the other sees
// the emoji arrive without reloading, adds theirs by clicking the pill, and
// takes it back. A reaction counts as nothing unread.
const STAMP = Date.now().toString(36)
const PASSWORD = 'E2e-Strong-Passw0rd!'
const BO = { name: `Bo ${STAMP}`, email: `e2e-reactions-${STAMP}@local.dev` }
const ROOM = `e2e-reactions-${STAMP}`
const TEXT = `Launch checklist ${STAMP}`

const message = (page: Page) => page.locator('[data-testid="messaging-message"]', { hasText: TEXT })
const pill = (page: Page, emoji: string) =>
  message(page).locator(`[data-testid="messaging-reaction"][data-emoji="${emoji}"]`)

test.describe.serial('messaging reactions', () => {
  let roomID: string
  let boID: string

  test.beforeAll(async ({ api }) => {
    const bo = await api.system('userCreate', { ...BO, userGroupID: '0' })
    boID = bo.userID
    await api.system('userSetPassword', { userID: boID, password: PASSWORD })
    const { set: roles } = await api.system('roleList', { query: 'super-admin' })
    await api.system('roleMemberAdd', { roleID: roles[0].roleID, userID: boID })

    const room = await api.system('chatRoomCreate', { kind: 'room', name: ROOM })
    roomID = room.roomID
    await api.system('chatMemberAdd', { roomID, userID: boID })
    await api.system('chatMessageCreate', { roomID, body: `<p>${TEXT}</p>` })
  })

  test.afterAll(async ({ api }) => {
    if (roomID) {
      const room = await api.system('chatRoomRead', { roomID }).catch(() => null)
      // the last person out takes the room with them
      for (const m of room?.members || []) {
        if (m.userID !== boID) continue
        await api.system('chatMemberRemove', { roomID, userID: boID }).catch(() => {})
      }
      const owner = room?.members?.find((m: any) => m.role === 'owner')
      if (owner)
        await api.system('chatMemberRemove', { roomID, userID: owner.userID }).catch(() => {})
    }
    if (boID) await api.system('userDelete', { userID: boID }).catch(() => {})
  })

  test("a reaction shows live for the room, and moves nobody's unread", async ({
    page,
    browser,
    api,
  }) => {
    await closeToastsInTheWay(page)
    await page.goto(`/messaging/${roomID}`)
    await expect(message(page)).toBeVisible()

    const boContext = await contextAs(browser, BO.email, PASSWORD)
    const boPage = await boContext.newPage()
    await boPage.goto(`${BASE_URL}/messaging/${roomID}`)
    await appReady(boPage)
    await expect(message(boPage)).toBeVisible()
    const boApi = clientsOn(boPage)

    const unread = async () => [
      (await api.system('chatRoomRead', { roomID })).unread,
      (await boApi.system('chatRoomRead', { roomID })).unread,
    ]
    const before = await unread()

    // The admin reacts 🎉 from the hover bar's picker.
    await message(page).hover()
    await message(page).locator('[data-testid="messaging-message-react"]').click()
    const picker = page.locator('[data-testid="messaging-react-picker"]')
    await expect(picker).toBeVisible()
    await picker.locator('.c-emoji-picker-quick .epi[title="tada"]').click()
    await expect(picker).toBeHidden()

    await expect(pill(page, '🎉')).toHaveAttribute('aria-pressed', 'true')
    await expect(pill(page, '🎉').locator('.reaction-count')).toHaveText('1')

    // Bo sees it arrive, not pressed for them.
    await expect(pill(boPage, '🎉').locator('.reaction-count')).toHaveText('1', { timeout: 10000 })
    await expect(pill(boPage, '🎉')).toHaveAttribute('aria-pressed', 'false')

    // Bo adds theirs by clicking the pill; both screens count two.
    await pill(boPage, '🎉').click()
    await expect(pill(boPage, '🎉')).toHaveAttribute('aria-pressed', 'true')
    await expect(pill(boPage, '🎉').locator('.reaction-count')).toHaveText('2')
    await expect(pill(page, '🎉').locator('.reaction-count')).toHaveText('2', { timeout: 10000 })

    // Hovering the pill names who reacted.
    await pill(boPage, '🎉').hover()
    await expect(boPage.locator('.p-tooltip')).toContainText('You', { timeout: 5000 })
    await expect(boPage.locator('.p-tooltip')).toContainText('reacted with 🎉')

    expect(await unread()).toEqual(before)

    // Bo takes theirs back; both screens count one again.
    await pill(boPage, '🎉').click()
    await expect(pill(boPage, '🎉')).toHaveAttribute('aria-pressed', 'false')
    await expect(pill(page, '🎉').locator('.reaction-count')).toHaveText('1', { timeout: 10000 })

    // After a reload the server holds the same.
    await boPage.reload()
    await expect(pill(boPage, '🎉').locator('.reaction-count')).toHaveText('1')

    await boContext.close()
  })
})
