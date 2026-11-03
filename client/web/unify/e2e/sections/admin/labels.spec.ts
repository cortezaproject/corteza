import { byTestId, expect, test } from '../../fixtures'

// Contract under test: a label made in Admin › Labels, with a name, a colour
// and an icon, is added to an agent in the agent editor, shows as that pill
// after the agent's name in the agents list, and filters the list to what
// carries it. The agent and the label are removed again in `afterAll`.

const STAMP = Date.now()
const LABEL = `E2E label ${STAMP}`
const KEY = `e2e-label-${STAMP}`
const AGENT = `E2E labelled agent ${STAMP}`

test.describe.serial('labels', () => {
  let agentID = ''
  let labelDefinitionID = ''

  test.beforeAll(async ({ api }) => {
    // The editor's Save validates a provider and a model.
    const { set: providers } = await api.system('llmProviderList', {})
    const provider = providers.find((p: any) => p.status === 'active') ?? providers[0]
    expect(
      provider,
      'the dev stack needs an LLM provider for the agent editor to save',
    ).toBeTruthy()

    const agent = await api.system('agentCreate', {
      meta: { short: AGENT, description: '' },
      behavior: { systemPrompt: 'Answer briefly.' },
      execution: {
        model: { llmProviderID: provider.llmProviderID, model: 'mistral-small-latest' },
      },
    })
    agentID = agent.agentID
  })

  test.afterAll(async ({ api }) => {
    if (agentID) await api.system('agentDelete', { agentID }).catch(() => {})
    if (labelDefinitionID) {
      await api.system('labelDefinitionDelete', { labelDefinitionID }).catch(() => {})
    }
  })

  test('a label is made in Admin › Labels with its colour and icon', async ({ page, api }) => {
    await page.goto('/admin/system/labels')
    await byTestId(page, 'label-create').click()

    await page.locator('[data-label-form-name]').fill(LABEL)
    await page.locator('[data-hue-swatch="violet"]').click()
    await page.locator('[data-icon-option="pi pi-shield"]').click()
    await byTestId(page, 'label-save').click()

    const row = page.locator('tr', { hasText: KEY })
    await expect(row.locator('[data-label]')).toHaveText(LABEL)
    await expect(row.locator('[data-label]')).toHaveAttribute('data-hue', 'violet')
    await expect(row.locator('[data-label] i.pi-shield')).toHaveCount(1)

    const found = await api.system('labelDefinitionList', { key: [KEY] })
    expect(found.set).toHaveLength(1)
    labelDefinitionID = found.set[0].labelDefinitionID
  })

  test('the agent editor adds it, and the list shows and filters by it', async ({ page, api }) => {
    await page.goto(`/agentic/${agentID}/edit`)
    // "Add label" sits below the fold. A scroll closes an open popover, and the
    // scroll event lands a frame after Playwright's scroll-and-click, so the
    // button is scrolled to first and the scroll is let settle.
    await page.waitForLoadState('networkidle')
    const add = page.locator('[data-input-label-add]')
    await add.scrollIntoViewIfNeeded()
    await page.evaluate(
      () => new Promise(r => requestAnimationFrame(() => requestAnimationFrame(r))),
    )
    await add.click()
    await page.locator('[data-input-label-search]').fill(LABEL)
    await page.locator(`[data-input-label-option="${KEY}"]`).click()
    await page.keyboard.press('Escape')

    await expect(page.locator('[data-input-label] > [data-label]')).toHaveText([LABEL])
    await page.getByRole('button', { name: 'Save', exact: true }).click()
    await expect
      .poll(async () => Object.keys((await api.system('agentRead', { agentID })).labels || {}))
      .toContain(KEY)

    await page.goto('/agentic')
    const row = page.locator('tr', { hasText: AGENT })
    await expect(row.locator('[data-label]')).toHaveText(LABEL)

    await page.goto(`/agentic?labels=${KEY}`)
    await expect(page.locator('tbody tr', { hasText: AGENT })).toBeVisible()
    await expect(page.locator('tbody tr')).toHaveCount(1)
    await expect(byTestId(page, 'active-filters').locator('[data-label]')).toHaveText(LABEL)
  })
})
