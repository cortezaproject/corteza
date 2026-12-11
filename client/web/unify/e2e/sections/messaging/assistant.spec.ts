import { createServer, type Server } from 'node:http'
import type { AddressInfo } from 'node:net'
import type { Page } from '@playwright/test'
import { BASE_URL, appReady, closeToastsInTheWay, contextAs, expect, test } from '../../fixtures'

// Two people in a room whose own assistant runs on a stub model. One picks
// @Human from the @ list and asks; the other, watching the room, sees the
// tinted card appear at once as working, a step tick, then the answer in its
// place with the steps folded behind how long it took. Nobody reloads.
const STAMP = Date.now().toString(36)
const PASSWORD = 'E2e-Strong-Passw0rd!'
const BO = { name: `Bo ${STAMP}`, email: `e2e-assistant-${STAMP}@local.dev` }
const ROOM = `e2e-assistant-${STAMP}`
const AGENT = `E2E room assistant ${STAMP}`
const ASK = `what is open ${STAMP}?`
const FOLLOW_UP = `and which is first ${STAMP}?`
const ANSWER = `Two things are **open** ${STAMP}:\n\n- the banner\n- the release notes`
const VIEW_ASK = `show the open things as a table ${STAMP}`
const UNDER_VIEW = `Both are due Friday ${STAMP}.`

// An OpenAI-compatible model that calls one tool, waits, then answers; held
// answers let the page be seen while the run is still working.
function stubModel(): Promise<{ server: Server; url: string; asked: string[] }> {
  const asked: string[] = []
  const chunk = (delta: object, finish: string | null = null) =>
    `data: ${JSON.stringify({
      id: 'e2e',
      object: 'chat.completion.chunk',
      model: 'e2e-stub',
      choices: [{ index: 0, delta, finish_reason: finish }],
    })}\n\n`
  const server = createServer((req, res) => {
    if (req.method === 'GET') {
      res.writeHead(200, { 'content-type': 'application/json' })
      res.end(JSON.stringify({ object: 'list', data: [{ id: 'e2e-stub', object: 'model' }] }))
      return
    }
    let raw = ''
    req.on('data', d => (raw += d))
    req.on('end', () => {
      const body = JSON.parse(raw || '{}')
      const messages: any[] = body.messages || []
      const called = messages.some(m => m.role === 'tool')
      const names = (body.tools || []).map((t: any) => t.function?.name)
      // the person's latest question: the runtime's own notes reach the model
      // as user messages too
      const lastAsk = String(
        [...messages]
          .reverse()
          .find(
            m =>
              m.role === 'user' &&
              [ASK, FOLLOW_UP, VIEW_ASK].some(q => String(m.content || '').includes(q)),
          )?.content || '',
      )
      // asked for a table, it draws one with the view tool
      const table = lastAsk.includes(VIEW_ASK) && names.includes('system_view_show')
      const tool = table
        ? 'system_view_show'
        : names.find((n: string) => n === 'system_user_lookup')
      const args = table
        ? JSON.stringify({
            kind: 'table',
            title: `Open things ${STAMP}`,
            columns: [
              { key: 'thing', label: 'Thing' },
              { key: 'due', label: 'Due' },
            ],
            rows: [
              { thing: 'the banner', due: 'Friday' },
              { thing: 'the release notes', due: 'Friday' },
            ],
          })
        : '{"limit":1}'
      asked.push(JSON.stringify(messages))
      res.writeHead(200, { 'content-type': 'text/event-stream' })
      res.write(chunk({ role: 'assistant', content: '' }))
      const usage = `data: ${JSON.stringify({
        id: 'e2e',
        object: 'chat.completion.chunk',
        model: 'e2e-stub',
        choices: [],
        usage: { prompt_tokens: 10, completion_tokens: 5, total_tokens: 15 },
      })}\n\ndata: [DONE]\n\n`
      if (tool && !called) {
        res.write(
          chunk(
            {
              tool_calls: [
                {
                  index: 0,
                  id: 'call1e2e0',
                  type: 'function',
                  function: { name: tool, arguments: args },
                },
              ],
            },
            'tool_calls',
          ),
        )
        res.end(usage)
        return
      }
      // long enough for the watcher to see the card working
      setTimeout(() => {
        res.write(chunk({ content: table ? UNDER_VIEW : ANSWER }, 'stop'))
        res.end(usage)
      }, 2500)
    })
  })
  return new Promise(resolve =>
    server.listen(0, '127.0.0.1', () =>
      resolve({
        server,
        url: `http://127.0.0.1:${(server.address() as AddressInfo).port}/v1`,
        asked,
      }),
    ),
  )
}

const card = (page: Page) => page.locator('[data-testid="messaging-assistant-card"]').last()

test.describe.serial('messaging @Human', () => {
  let stub: Awaited<ReturnType<typeof stubModel>>
  let roomID: string
  let boID: string
  let providerID: string
  let agentID: string
  let roomAssistantWas: unknown

  test.beforeAll(async ({ api }) => {
    stub = await stubModel()
    // rooms choose their own assistant only where the instance lets them
    const settings = await api.system('settingsList', {})
    roomAssistantWas =
      (settings || []).find((s: any) => s.name === 'messaging.room-assistant')?.value ?? false
    await api.system('settingsUpdate', {
      values: [{ name: 'messaging.room-assistant', value: true }],
    })

    const bo = await api.system('userCreate', { ...BO, userGroupID: '0' })
    boID = bo.userID
    await api.system('userSetPassword', { userID: boID, password: PASSWORD })
    const { set: roles } = await api.system('roleList', { query: 'super-admin' })
    await api.system('roleMemberAdd', { roleID: roles[0].roleID, userID: boID })

    const provider = await api.system('llmProviderCreate', {
      handle: `e2e_stub_${STAMP}`,
      provider: 'other',
      status: 'active',
      meta: { short: `E2E stub ${STAMP}`, description: '' },
      config: { promptURL: stub.url, model: 'e2e-stub' },
    })
    providerID = provider.llmProviderID
    const agent = await api.system('agentCreate', {
      handle: `e2e_room_assistant_${STAMP}`,
      meta: { short: AGENT, description: '' },
      behavior: { systemPrompt: 'Answer briefly.' },
      execution: { model: { llmProviderID: providerID, model: 'e2e-stub' } },
      access: { tools: [{ name: 'system_user_lookup' }, { name: 'system_view_show' }] },
    })
    agentID = agent.agentID

    const room = await api.system('chatRoomCreate', { kind: 'room', name: ROOM })
    roomID = room.roomID
    await api.system('chatMemberAdd', { roomID, userID: boID })
    await api.system('chatMessageCreate', {
      roomID,
      body: `<p>the banner is not done ${STAMP}</p>`,
    })
  })

  test.afterAll(async ({ api }) => {
    await api
      .system('settingsUpdate', {
        values: [{ name: 'messaging.room-assistant', value: roomAssistantWas }],
      })
      .catch(() => {})
    if (roomID) {
      const room = await api.system('chatRoomRead', { roomID }).catch(() => null)
      if (room?.members?.some((m: any) => m.userID === boID))
        await api.system('chatMemberRemove', { roomID, userID: boID }).catch(() => {})
      const owner = room?.members?.find((m: any) => m.role === 'owner')
      if (owner)
        await api.system('chatMemberRemove', { roomID, userID: owner.userID }).catch(() => {})
    }
    if (agentID) await api.system('agentDelete', { agentID }).catch(() => {})
    if (providerID)
      await api.system('llmProviderDelete', { llmProviderID: providerID }).catch(() => {})
    if (boID) await api.system('userDelete', { userID: boID }).catch(() => {})
    await new Promise(done => stub?.server.close(done))
  })

  test('an owner gives the room its own assistant in Room details', async ({ page }) => {
    await closeToastsInTheWay(page)
    await page.goto(`/messaging/${roomID}`)
    await page.getByRole('button', { name: 'Room details' }).click()
    // The picker ignores a click while it loads the agents.
    const agentsLoaded = page.waitForResponse(r => /\/api\/system\/agents\/\?/.test(r.url()))
    await page.locator('[data-testid="messaging-room-row-assistant"]').click()
    const section = page.locator('[data-testid="messaging-room-assistant"]')
    await expect(section).toBeVisible()
    await agentsLoaded

    await section.locator('[data-testid="messaging-room-agent"]').click()
    await page.getByRole('option', { name: AGENT }).click()
    await section.locator('[data-testid="messaging-room-own-context"]').getByRole('switch').click()
    await expect(section.locator('#messaging-room-context')).toHaveValue('20')
    await page.locator('[data-testid="messaging-room-save"]').click()

    await expect(page.locator('[data-testid="messaging-room-save"]')).toBeDisabled()
  })

  test('tagging @Human answers in the room, live for someone else', async ({
    page,
    browser,
    api,
  }) => {
    const room = await api.system('chatRoomRead', { roomID })
    expect(room.meta?.assistant).toMatchObject({ agentID, ownContext: true, contextMessages: 20 })

    // Bo watches the room.
    const boContext = await contextAs(browser, BO.email, PASSWORD)
    const boPage = await boContext.newPage()
    await boPage.goto(`${BASE_URL}/messaging/${roomID}`)
    await appReady(boPage)
    await expect(boPage.locator('[data-testid="messaging-message"]').first()).toBeVisible()
    await expect(boPage.locator('[data-testid="messaging-assistant-card"]')).toHaveCount(0)

    // The admin picks @Human from the @ list and asks.
    await page.goto(`/messaging/${roomID}`)
    const box = page.locator('[data-testid="chat-composer-box"] [data-testid="mention-box-input"]')
    await expect(box).toBeEnabled()
    await box.pressSequentially('@Hum')
    await expect(
      page.locator('[data-testid="chat-mention-option"][data-user-id="human"]'),
    ).toBeVisible()
    await box.press('Enter')
    await expect(box.locator('.mention[data-id="human"]')).toBeVisible()
    await box.pressSequentially(ASK)
    await box.press('Enter')
    // The chip is the answering agent's face and the name, without its "@".
    const asked = page.locator('span.mention[data-id="human"]').last()
    await expect(asked.locator('.mention-avatar')).toBeVisible()
    await expect(asked).toHaveText('@Human'.slice(1))

    // Bo sees the card at once, working, with the step it is on in one line.
    await expect(card(boPage)).toHaveAttribute('data-status', 'working')
    await expect(card(boPage)).toContainText(AGENT)
    await expect(card(boPage).locator('[data-testid="messaging-assistant-current"]')).toBeVisible()
    await expect(card(boPage).locator('[data-test-id="chat-trail-step"]')).toHaveCount(0)
    await expect(card(boPage).locator('[data-testid="messaging-assistant-answer"]')).toHaveCount(0)

    // Then the answer, in the same card, as formatted text; the steps fold.
    await expect(card(boPage)).toHaveAttribute('data-status', 'done', { timeout: 30000 })
    const answer = card(boPage).locator('[data-testid="messaging-assistant-answer"]')
    await expect(answer.locator('strong')).toHaveText('open')
    await expect(answer.locator('li')).toHaveCount(2)
    await expect(boPage.locator('[data-testid="messaging-assistant-card"]')).toHaveCount(1)
    const summary = card(boPage).locator('[data-testid="messaging-assistant-summary"]')
    await expect(summary).toContainText('1 step')
    await expect(card(boPage).locator('[data-test-id="chat-trail-step"]')).toHaveCount(0)
    await summary.click()
    await expect(card(boPage).locator('[data-test-id="chat-trail-step"]')).toHaveCount(1)

    // The asker's own screen ends the same way.
    await expect(card(page)).toHaveAttribute('data-status', 'done')
    await expect(card(page)).toContainText('asked by You')

    // The model was handed the earlier message and the question, and the
    // run left nothing in the asker's Assistant history.
    expect(stub.asked.join('\n')).toContain(`the banner is not done ${STAMP}`)
    expect(stub.asked.join('\n')).toContain(ASK)
    const { set: conversations } = await api.system('aiConversationList', { agentID })
    expect((conversations || []).filter((c: any) => c.agentID === agentID)).toHaveLength(0)

    await boContext.close()
  })

  test('a reply to an answer asks @Human again, with no tag', async ({ page }) => {
    await page.goto(`/messaging/${roomID}`)
    const cards = page.locator('[data-testid="messaging-assistant-card"]')
    await expect(cards).toHaveCount(1)
    const answered = page.locator('[data-testid="messaging-message"]', { has: cards.first() })
    await answered.hover()
    await answered.locator('[data-testid="messaging-message-reply"]').click()
    await expect(page.locator('[data-testid="messaging-replying-quote"]')).toContainText(AGENT)

    const box = page.locator('[data-testid="chat-composer-box"] [data-testid="mention-box-input"]')
    await box.fill(FOLLOW_UP)
    await box.press('Enter')

    await expect(cards).toHaveCount(2)
    await expect(card(page)).toHaveAttribute('data-status', 'done', { timeout: 30000 })
    expect(stub.asked.join('\n')).toContain(FOLLOW_UP)
    expect(stub.asked.join('\n')).toContain('replied to your earlier answer')
  })
  test('an answer draws its results as a view in the card, for everyone', async ({
    page,
    browser,
  }) => {
    const boContext = await contextAs(browser, BO.email, PASSWORD)
    const boPage = await boContext.newPage()
    await boPage.goto(`${BASE_URL}/messaging/${roomID}`)
    await appReady(boPage)
    // the two answers of the tests before
    const cards = boPage.locator('[data-testid="messaging-assistant-card"]')
    await expect(cards).toHaveCount(2)

    await page.goto(`/messaging/${roomID}`)
    const box = page.locator('[data-testid="chat-composer-box"] [data-testid="mention-box-input"]')
    await expect(box).toBeEnabled()
    await box.pressSequentially('@Hum')
    await box.press('Enter')
    await box.pressSequentially(VIEW_ASK)
    await box.press('Enter')

    // Bo sees the table inside the answer's card, the sentence under it.
    await expect(cards).toHaveCount(3)
    await expect(card(boPage)).toHaveAttribute('data-status', 'done', { timeout: 30000 })
    const views = card(boPage).locator(
      '[data-testid="messaging-assistant-box"] [data-test-id="chat-views"]',
    )
    await expect(views).toBeVisible()
    await expect(views).toContainText(`Open things ${STAMP}`)
    await expect(views).toContainText('the release notes')
    const answer = card(boPage).locator('[data-testid="messaging-assistant-answer"]')
    await expect(answer).toHaveText(UNDER_VIEW)
    const below = await views.evaluate(
      (v, a) => !!(v.compareDocumentPosition(a!) & 4),
      await answer.elementHandle(),
    )
    expect(below, 'the text sits under the view').toBe(true)

    // The model was told it is drawn, and asked for a sentence under it.
    const asked = stub.asked.find(a => a.includes(VIEW_ASK) && a.includes('"role":"tool"'))
    expect(asked).toContain('Results the person sees')
    expect(asked).toContain('never leave the reply empty')
    expect(asked).toContain('From the chat, not the person')

    await boContext.close()
  })
})
