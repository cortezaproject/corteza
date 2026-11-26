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

// A private conversation keeps its people. Started with nobody picked it is
// the person's own, named after them with "(you)"; Add people on a private
// conversation's People page starts a new one with its people and whoever is
// added, and the first stays as it was.
test.describe.serial('messaging private conversations', () => {
  const PASSWORD = 'E2e-Strong-Passw0rd!'
  const BO = { name: `Bo ${STAMP}`, email: `e2e-msgsolo-bo-${STAMP}@local.dev` }
  const CENE = { name: `Cene ${STAMP}`, email: `e2e-msgsolo-cene-${STAMP}@local.dev` }
  const userIDs: string[] = []

  test.beforeEach(({ page }) => closeToastsInTheWay(page))

  test.beforeAll(async ({ api }) => {
    for (const person of [BO, CENE]) {
      const user = await api.system('userCreate', { ...person, userGroupID: '0' })
      await api.system('userSetPassword', { userID: user.userID, password: PASSWORD })
      userIDs.push(user.userID)
    }
  })

  test.afterAll(async ({ api }) => {
    for (const userID of userIDs) await api.system('userDelete', { userID }).catch(() => {})
  })

  test('starts with nobody picked as your own conversation', async ({ page }) => {
    await page.goto('/messaging')
    await page.getByRole('button', { name: 'New conversation' }).first().click()
    const dialog = page.locator('[data-testid="messaging-new-dialog"]')
    await expect(dialog).toBeVisible()
    await dialog.locator('[data-test-id="messaging-new-kind-direct"]').click()
    await page.locator('[data-testid="messaging-new-create"]').click()
    await expect(dialog).toHaveCount(0)

    await expect(page).toHaveURL(/\/messaging\/\d+/)
    await expect(page.locator('[data-testid="messaging-thread-title"]')).toHaveText(/\(you\)$/)
    await expect(page.locator('[aria-current="true"]', { hasText: '(you)' })).toBeVisible()
  })

  test('Add people starts a new private conversation and keeps the first', async ({
    page,
    api,
  }) => {
    const first = await api.system('chatRoomCreate', { kind: 'direct', userID: [userIDs[0]] })
    await page.goto(`/messaging/${first.roomID}`)
    await page.getByRole('button', { name: 'Conversation details' }).click()
    const panel = page.locator('[data-testid="messaging-room-panel"]')
    await panel.locator('[data-testid="messaging-room-row-people"]').click()
    await panel.locator('[data-testid="messaging-direct-add"]').click()

    const dialog = page.locator('[data-testid="messaging-new-dialog"]')
    await expect(dialog).toContainText(BO.name)
    await expect(dialog).toContainText(`The one with ${BO.name} stays as it is.`)
    await expect(page.locator('[data-test-id^="messaging-new-kind"]')).toHaveCount(0)

    await dialog.locator('[data-testid="messaging-new-people"]').click()
    await page.locator('.p-multiselect-filter').fill(CENE.name)
    await page.getByRole('option', { name: CENE.name }).click()
    await page.getByRole('dialog').getByText('New conversation').click()
    await expect(page.locator('.p-multiselect-overlay')).toHaveCount(0)
    await page.locator('[data-testid="messaging-new-create"]').click()
    await expect(dialog).toHaveCount(0)

    await expect(page).not.toHaveURL(new RegExp(`/messaging/${first.roomID}$`))
    const second = page.url().split('/').pop()!
    const room = await api.system('chatRoomRead', { roomID: second })
    expect(room.kind).toBe('direct')
    expect(room.members.map((m: any) => m.userID).sort()).toEqual(
      [...userIDs, room.createdBy].sort(),
    )
    const kept = await api.system('chatRoomRead', { roomID: first.roomID })
    expect(kept.members).toHaveLength(2)
  })
})
