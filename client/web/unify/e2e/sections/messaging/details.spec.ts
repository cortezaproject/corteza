import { closeToastsInTheWay, expect, test } from '../../fixtures'

// A room's details as a panel. On the Messaging page ⓘ opens it beside the
// conversation, its rows open pages inside it, and ✕ or ⓘ closes it. In the
// topbar drawer it takes the conversation's place and ← leads back; ↗ opens
// the conversation on the Messaging page and closes the drawer.
const STAMP = Date.now().toString(36)
const ROOM = `e2e-details-${STAMP}`
const RENAMED = `${ROOM} renamed`
const TEXT = `Launch notes are up ${STAMP}`

test.describe.serial('messaging room details', () => {
  let roomID: string

  test.beforeEach(({ page }) => closeToastsInTheWay(page))

  test.beforeAll(async ({ api }) => {
    const room = await api.system('chatRoomCreate', { kind: 'room', name: ROOM })
    roomID = room.roomID
    await api.system('chatMessageCreate', { roomID, body: `<p>${TEXT}</p>` })
  })

  test.afterAll(async ({ api }) => {
    if (!roomID) return
    const room = await api.system('chatRoomRead', { roomID }).catch(() => null)
    const owner = room?.members?.find((m: any) => m.role === 'owner')
    if (owner)
      await api.system('chatMemberRemove', { roomID, userID: owner.userID }).catch(() => {})
  })

  test('on the Messaging page the details open beside the conversation', async ({ page, api }) => {
    await page.goto(`/messaging/${roomID}`)
    const message = page.locator('[data-testid="messaging-message"]', { hasText: TEXT })
    await expect(message).toBeVisible()

    const info = page.getByRole('button', { name: 'Room details' })
    await expect(info).toHaveAttribute('aria-pressed', 'false')
    await info.click()
    const panel = page.locator('[data-testid="messaging-room-panel"]')
    await expect(panel).toBeVisible()
    await expect(info).toHaveAttribute('aria-pressed', 'true')

    // Beside it: the conversation stays in view, the panel at its end.
    await expect(message).toBeVisible()
    const messages = await page.locator('[data-testid="messaging-messages"]').boundingBox()
    const box = await panel.boundingBox()
    expect(box!.x).toBeGreaterThanOrEqual(messages!.x + messages!.width - 1)

    // A row opens its page in the panel; the arrow leads back.
    await panel.locator('[data-testid="messaging-room-row-people"]').click()
    await expect(panel).toHaveAttribute('data-page', 'people')
    await expect(panel.locator('[data-testid="messaging-room-member"]')).toHaveCount(1)
    await panel.locator('[data-testid="messaging-room-back"]').click()
    await expect(panel).toHaveAttribute('data-page', 'summary')

    // Name and icon saves from the panel's header.
    await panel.locator('[data-testid="messaging-room-row-room"]').click()
    await panel.locator('[data-testid="messaging-room-name"]').fill(RENAMED)
    await panel.locator('[data-testid="messaging-room-save"]').click()
    await expect(panel.locator('[data-testid="messaging-room-save"]')).toBeDisabled()
    await expect.poll(async () => (await api.system('chatRoomRead', { roomID })).name).toBe(RENAMED)

    // ✕ closes it, and ⓘ is no longer pressed.
    await panel.locator('[data-testid="messaging-room-close"]').click()
    await expect(panel).toHaveCount(0)
    await expect(info).toHaveAttribute('aria-pressed', 'false')
  })

  test("in the drawer the details take the conversation's place, and ↗ opens the page", async ({
    page,
  }) => {
    await page.goto('/')
    await page.locator('[data-testid="messaging-button"]').click()
    const drawer = page.locator('[data-testid="messaging-sidebar"]')
    await expect(drawer).toBeVisible()
    await page.locator('[data-testid="messaging-list-panel"]').getByText(RENAMED).click()
    const messages = drawer.locator('[data-testid="messaging-messages"]')
    await expect(messages).toBeVisible()

    await drawer.getByRole('button', { name: 'Room details' }).click()
    const panel = drawer.locator('[data-testid="messaging-room-panel"]')
    await expect(panel).toBeVisible()
    await expect(messages).toBeHidden()
    await expect(panel.locator('[data-testid="messaging-room-close"]')).toHaveCount(0)

    await panel.locator('[data-testid="messaging-room-back"]').click()
    await expect(panel).toHaveCount(0)
    await expect(messages).toBeVisible()

    await drawer.locator('[data-testid="messaging-open-page"]').click()
    await expect(page).toHaveURL(new RegExp(`/messaging/${roomID}$`))
    await expect(page.locator('[data-testid="messaging-sidebar"]')).toHaveCount(0)
    await expect(page.locator('[data-test-id="messaging"]')).toBeVisible()
  })

  // A conversation shorter than the screen sits next to the message box, on
  // the page and in the drawer, not at the top with a gap above the box.
  test('a short conversation sits next to the message box', async ({ page }) => {
    const gap = async (scope: ReturnType<typeof page.locator>) => {
      const last = await scope.locator('[data-testid="messaging-message"]').last().boundingBox()
      const box = await scope.locator('[data-testid="chat-composer-box"]').boundingBox()
      return box!.y - (last!.y + last!.height)
    }

    await page.goto(`/messaging/${roomID}`)
    const body = page.locator('[data-testid="messaging-body"]')
    await expect(body.locator('[data-testid="messaging-message"]', { hasText: TEXT })).toBeVisible()
    expect(await gap(body)).toBeLessThan(40)

    await page.goto('/')
    await page.locator('[data-testid="messaging-button"]').click()
    const drawer = page.locator('[data-testid="messaging-sidebar"]')
    await page.locator('[data-testid="messaging-list-panel"]').getByText(RENAMED).click()
    await expect(
      drawer.locator('[data-testid="messaging-message"]', { hasText: TEXT }),
    ).toBeVisible()
    expect(await gap(drawer)).toBeLessThan(40)
  })
})
