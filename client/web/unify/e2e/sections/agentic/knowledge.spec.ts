import { BASE_URL, expect, shot, test } from '../../fixtures'

type Page = import('@playwright/test').Page
const testId = (page: Page, id: string) => page.locator(`[data-test-id="${id}"]`)

// An agent's topics: files added and searched in the topic dialog, and a reply
// that cites them shows its sources under the text.
const STAMP = Date.now().toString(36)
const RETURNS = `# Refunds

Refunds are paid within 14 days of the parcel arriving at the warehouse.

# Exchanges

Exchanges are free for 30 days.
`

test.describe.serial('agent knowledge', () => {
  let agentID: string
  let knowledgeBaseID: string

  test.beforeAll(async ({ api }) => {
    const { set: providers } = await api.system('llmProviderList', {})
    const provider = providers.find((p: any) => p.status === 'active') ?? providers[0]
    expect(provider, 'the dev stack needs an LLM provider').toBeTruthy()

    const kb = await api.system('knowledgeBaseCreate', {
      title: `Returns ${STAMP}`,
      description: 'Refunds and exchanges.',
    })
    knowledgeBaseID = kb.knowledgeBaseID

    const agent = await api.system('agentCreate', {
      handle: `e2e_knowledge_${STAMP}`,
      meta: { short: `E2E knowledge ${STAMP}`, description: '' },
      behavior: { systemPrompt: 'Answer briefly.', knowledgeBases: [knowledgeBaseID] },
      execution: {
        model: { llmProviderID: provider.llmProviderID, model: 'mistral-small-latest' },
      },
    })
    agentID = agent.agentID
  })

  test.afterAll(async ({ api }) => {
    if (agentID) await api.system('agentDelete', { agentID }).catch(() => {})
    if (knowledgeBaseID) {
      await api.system('knowledgeBaseDelete', { knowledgeBaseID }).catch(() => {})
    }
  })

  test('a file added to a topic is searched', async ({ page }) => {
    await page.goto(`${BASE_URL}/agentic/${agentID}/edit`)
    const view = page.locator('[data-editor-sections-item="knowledgeBase"]')
    await expect(view).toBeVisible({ timeout: 30000 })
    await view.click()
    const section = page.locator('[data-editor-section="knowledgeBase"]')
    await section.locator('button:has(.pi-pencil)').first().click()

    const sources = testId(page, 'knowledge-sources')
    await expect(sources).toBeVisible()
    await testId(page, 'knowledge-sources-file').setInputFiles({
      name: 'returns.md',
      mimeType: 'text/markdown',
      buffer: Buffer.from(RETURNS),
    })
    const row = testId(page, 'knowledge-source')
    await expect(row).toContainText('returns.md', { timeout: 20000 })
    await expect(row.locator('[data-test-id="knowledge-source-status"]')).toContainText('2')

    await testId(page, 'knowledge-search-query').fill('how long do refunds take')
    await testId(page, 'knowledge-search-run').click()
    const hit = testId(page, 'knowledge-search-hit').first()
    await expect(hit).toContainText('within 14 days')
    await expect(hit).toContainText('returns.md · Refunds')
    await shot(page, 'knowledge-topic-dialog')
  })

  // The run is answered here, not by a model: what is checked is how a reply
  // with sources is shown.
  test('a reply shows the sources it cites', async ({ page }) => {
    const reply = {
      output: 'Refunds are paid within 14 days [1].',
      conversationID: '0',
      toolCalls: [],
      decisions: [],
      usage: {},
      status: 'complete',
      sources: [
        {
          n: 1,
          kind: 'file',
          title: 'returns.md',
          ref: 'Refunds',
          text: 'Refunds are paid within 14 days of the parcel arriving at the warehouse.',
          cited: true,
        },
      ],
    }
    await page.route(/\/api\/system\/agents\/[^/]+\/exec-stream$/, route =>
      route.fulfill({
        status: 200,
        headers: { 'Content-Type': 'text/event-stream' },
        body: `event: done\ndata: ${JSON.stringify(reply)}\n\n`,
      }),
    )
    await page.route(/\/api\/system\/agents\/[^/]+\/exec$/, route =>
      route.fulfill({ status: 200, json: { response: reply } }),
    )

    await page.goto(`${BASE_URL}/agentic/${agentID}/edit`)
    const chat = page.locator('[data-testid="agent-chat"]')
    await expect(chat).toBeVisible({ timeout: 30000 })
    await chat.locator('textarea').fill('How long do refunds take?')
    await chat.locator('[data-testid="chat-composer-send"]').click()

    const marker = chat.locator('button.chat-cite')
    await expect(marker).toHaveText('1', { timeout: 20000 })
    await expect(chat.locator('[data-test-id="chat-source"]')).toContainText('returns.md · Refunds')
    await marker.click()
    await expect(page.locator('[data-test-id="chat-source-passage"]')).toContainText(
      'within 14 days of the parcel arriving',
    )
    await shot(page, 'knowledge-reply-sources')
  })
})
