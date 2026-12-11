import type { Locator, Page } from '@playwright/test'
import { appReady, closeToastsInTheWay, expect, test } from '../../fixtures'

// Writing assistants (Grammarly) attach only to a field at least 35px tall
// and 250px wide, so the chat composer's text field is that size from its
// first line: in a room (`inline`) and in the Assistant (contract:
// lib/vue/src/components/agent/agent.intent.md).
const ROOM = `e2e-writing-${Date.now().toString(36)}`

// A room's box is the mention box, the Assistant's a textarea.
const box = (page: Page) =>
  page.locator(
    '[data-testid="chat-composer-box"] [data-testid="mention-box-input"], [data-testid="chat-composer-box"] textarea',
  )
const size = (field: Locator) =>
  field.evaluate(el => ({ height: el.clientHeight, width: el.clientWidth }))

test.describe('writing assistants reach the chat composer', () => {
  let roomID = ''

  test.beforeEach(({ page }) => closeToastsInTheWay(page))

  test.beforeAll(async ({ api }) => {
    roomID = (await api.system('chatRoomCreate', { kind: 'room', name: ROOM })).roomID
  })

  test.afterAll(async ({ api }) => {
    const room = await api.system('chatRoomRead', { roomID }).catch(() => null)
    const owner = room?.members?.find((m: any) => m.role === 'owner')
    if (owner)
      await api.system('chatMemberRemove', { roomID, userID: owner.userID }).catch(() => {})
  })

  test("a room's message box is big enough", async ({ page }) => {
    await page.goto(`/messaging/${roomID}`)
    await appReady(page)
    await expect(box(page)).toBeEnabled()
    const { height, width } = await size(box(page))
    expect(height).toBeGreaterThanOrEqual(35)
    expect(width).toBeGreaterThanOrEqual(250)
  })

  test("the Assistant's message box is big enough", async ({ page }) => {
    await page.goto('/assistant')
    await appReady(page)
    await expect(box(page)).toBeVisible()
    const { height, width } = await size(box(page))
    expect(height).toBeGreaterThanOrEqual(35)
    expect(width).toBeGreaterThanOrEqual(250)
  })
})
