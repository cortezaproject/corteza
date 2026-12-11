import type { Page } from '@playwright/test'
import { BASE_URL, appReady, contextAs, expect, test } from '../../fixtures'

// Two people in a room: one types "@" and the other's name, picks them from
// the list and sends. The other, looking at another room, sees an @ on that
// room in the list and a bell with "… mentioned you in …"; opening the room
// shows the message tinted with their own chip, and clears both the @ and the
// bell.
const STAMP = Date.now().toString(36)
const PASSWORD = 'E2e-Strong-Passw0rd!'
const BO = { name: `Bo ${STAMP}`, email: `e2e-mentions-${STAMP}@local.dev` }
const ROOM = `e2e-mentions-${STAMP}`
// Where Bo waits, so the room the mention lands in is not on Bo's screen.
const ELSEWHERE = `e2e-mentions-elsewhere-${STAMP}`
const TEXT = `can you check the banner ${STAMP}?`

const message = (page: Page) => page.locator('[data-testid="messaging-message"]', { hasText: TEXT })
const roomRow = (page: Page) => page.locator('[data-testid="messaging-room"]', { hasText: ROOM })
const bellBadge = (page: Page) =>
  page.locator('[data-testid="notification-bell"]').locator('..').locator('.p-badge')

test.describe.serial('messaging mentions', () => {
  let roomID: string
  let elsewhereID: string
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

    const elsewhere = await api.system('chatRoomCreate', { kind: 'room', name: ELSEWHERE })
    elsewhereID = elsewhere.roomID
    await api.system('chatMemberAdd', { roomID: elsewhereID, userID: boID })
  })

  test.afterAll(async ({ api }) => {
    for (const id of [roomID, elsewhereID]) {
      if (!id) continue
      const room = await api.system('chatRoomRead', { roomID: id }).catch(() => null)
      if (room?.members?.some((m: any) => m.userID === boID))
        await api.system('chatMemberRemove', { roomID: id, userID: boID }).catch(() => {})
      const owner = room?.members?.find((m: any) => m.role === 'owner')
      if (owner)
        await api.system('chatMemberRemove', { roomID: id, userID: owner.userID }).catch(() => {})
    }
    if (boID) await api.system('userDelete', { userID: boID }).catch(() => {})
  })

  test('a mention rings the bell and marks the room until it is read', async ({
    page,
    browser,
  }) => {
    // Bo waits in another room, the list beside it.
    const boContext = await contextAs(browser, BO.email, PASSWORD)
    const boPage = await boContext.newPage()
    await boPage.goto(`${BASE_URL}/messaging/${elsewhereID}`)
    await appReady(boPage)
    await expect(roomRow(boPage)).toBeVisible()
    await expect(roomRow(boPage).locator('[data-testid="messaging-room-mentioned"]')).toHaveCount(0)

    // The admin types "@" and a word of Bo's name, picks Bo and finishes.
    await page.goto(`/messaging/${roomID}`)
    const box = page.locator('[data-testid="chat-composer-box"] [data-testid="mention-box-input"]')
    await expect(box).toBeEnabled()
    await box.pressSequentially('@' + STAMP.slice(0, 4))
    const option = page.locator(`[data-testid="chat-mention-option"][data-user-id="${boID}"]`)
    await expect(option).toBeVisible()
    await box.press('Enter')
    await expect(box.locator(`.mention[data-id="${boID}"]`)).toContainText(BO.name)
    await box.pressSequentially(TEXT)
    await box.press('Enter')

    // The admin's message holds Bo's chip, drawn as Bo's face and name; it
    // does not call on the admin.
    const chip = `span.mention[data-id="${boID}"]`
    await expect(message(page).locator(chip)).toHaveText(new RegExp(`^[A-Z]{1,2}${BO.name}$`))
    await expect(message(page).locator(`${chip} .mention-avatar`)).toBeVisible()
    await expect(message(page)).not.toHaveAttribute('data-mentions-me')

    // Bo's list marks the room, and the bell says who mentioned them where.
    await expect(roomRow(boPage).locator('[data-testid="messaging-room-mentioned"]')).toBeVisible({
      timeout: 15000,
    })
    await expect(bellBadge(boPage)).toBeVisible()
    await boPage.locator('[data-testid="notification-bell"]').click()
    await expect(
      boPage.locator('.right-sidebar [data-unread] [data-notification-title]', {
        hasText: `mentioned you in ${ROOM}`,
      }),
    ).toBeVisible()
    await boPage.locator('[data-testid="notification-bell"]').click()

    // Opening the room shows the message tinted with Bo's own chip, and
    // reading it clears the @ and the bell.
    await roomRow(boPage).click()
    await expect(message(boPage)).toHaveAttribute('data-mentions-me', 'true')
    await expect(message(boPage).locator(`${chip}.mention-me`)).toBeVisible()
    await expect(roomRow(boPage).locator('[data-testid="messaging-room-mentioned"]')).toHaveCount(
      0,
      {
        timeout: 10000,
      },
    )
    await expect(bellBadge(boPage)).toHaveCount(0)

    await boContext.close()
  })

  // A mention far back in a busy room: the bell opens the room at it, read
  // back past the newest page, lit up, and the address forgets it.
  test('the bell opens the room at the mentioning message', async ({ api, browser }) => {
    test.setTimeout(90000)
    const FAR = `far back ${STAMP}`
    const chip = `<span data-type="mention" class="mention" data-id="${boID}" data-label="${BO.name}">@${BO.name}</span>`
    await api.system('chatMessageCreate', { roomID, body: `<p>${chip} ${FAR}</p>` })
    for (let i = 0; i < 55; i++)
      await api.system('chatMessageCreate', { roomID, body: `<p>later ${i} ${STAMP}</p>` })

    const boContext = await contextAs(browser, BO.email, PASSWORD)
    const boPage = await boContext.newPage()
    await boPage.goto(`${BASE_URL}/messaging/${elsewhereID}`)
    await appReady(boPage)
    await expect(roomRow(boPage)).toBeVisible()
    await expect(bellBadge(boPage)).toBeVisible({ timeout: 15000 })
    await boPage.locator('[data-testid="notification-bell"]').click()
    await boPage
      .locator('.right-sidebar [data-unread] [data-notification-title]', {
        hasText: `mentioned you in ${ROOM}`,
      })
      .click()

    const far = boPage.locator('[data-testid="messaging-message"]', { hasText: FAR })
    await expect(far).toBeInViewport()
    await expect(far).toHaveClass(/is-flashed/)
    await expect(
      boPage.locator('[data-testid="messaging-message"]', { hasText: `later 54 ${STAMP}` }),
    ).not.toBeInViewport()
    await expect(boPage).toHaveURL(new RegExp(`/messaging/${roomID}$`))

    await boContext.close()
  })
})
