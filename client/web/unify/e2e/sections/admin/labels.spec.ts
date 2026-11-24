import type { Page } from '@playwright/test'
import { byTestId, expect, test } from '../../fixtures'

// Contract under test: a label made in Admin › Labels, with a name, a colour
// and an icon, is added to an agent and to a role in their editors, shows as
// that pill after the name in the agents and roles lists, and filters each
// list to what carries it. The agent, the role and the label are removed again
// in `afterAll`.

const STAMP = Date.now()
const LABEL = `E2E label ${STAMP}`
const KEY = `e2e-label-${STAMP}`
const AGENT = `E2E labelled agent ${STAMP}`
const ROLE = `E2E labelled role ${STAMP}`

// Adds the label through the editor's picker: typed into its search and taken
// with Enter. A scroll closes an open popover, and Playwright's scroll-and-click
// can land while a smooth-scrolling editor is still moving, so the picker is
// reopened and the step retried until the pill is there; a label already
// added is never toggled off again.
async function pickLabel(page: Page) {
  await page.waitForLoadState('networkidle')
  const add = page.locator('[data-input-label-add]')
  const search = page.locator('[data-input-label-search]')
  const pills = page.locator('[data-input-label] > [data-label]')
  await add.scrollIntoViewIfNeeded()

  await expect(async () => {
    if ((await pills.allTextContents()).includes(LABEL)) return
    if (!(await search.isVisible())) await add.click()
    await search.fill(LABEL, { timeout: 2000 })
    await expect(page.locator(`[data-input-label-option="${KEY}"]`)).toHaveCount(1, {
      timeout: 2000,
    })
    await search.press('Enter', { timeout: 2000 })
    await expect(pills).toHaveText([LABEL], { timeout: 2000 })
  }).toPass({ timeout: 20000 })

  if (await search.isVisible()) await page.keyboard.press('Escape')
  await expect(pills).toHaveText([LABEL])
}

test.describe.serial('labels', () => {
  let agentID = ''
  let roleID = ''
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
    if (roleID) await api.system('roleDelete', { roleID }).catch(() => {})
    if (labelDefinitionID) {
      await api.system('labelDefinitionDelete', { labelDefinitionID }).catch(() => {})
    }
  })

  test('a label is made in Admin › Labels with its colour and icon', async ({ page, api }) => {
    await page.goto('/admin/system/labels')
    await byTestId(page, 'label-create').click()

    await page.locator('[data-label-form-name]').fill(LABEL)
    await expect(page.locator('[data-icon-option="none"]')).toHaveAttribute('aria-pressed', 'true')
    await expect(page.locator('[data-icon-option="pi pi-tag"]')).toHaveAttribute(
      'aria-pressed',
      'false',
    )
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
    await pickLabel(page)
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

  test('the role editor adds it, and the roles list shows and filters by it', async ({
    page,
    api,
  }) => {
    roleID = (await api.system('roleCreate', { name: ROLE, handle: `e2e_label_role_${STAMP}` }))
      .roleID

    await page.goto(`/admin/system/roles/${roleID}`)
    await pickLabel(page)
    await page.getByRole('button', { name: 'Save', exact: true }).click()
    await expect
      .poll(async () => Object.keys((await api.system('roleRead', { roleID })).labels || {}))
      .toContain(KEY)

    await page.goto(`/admin/system/roles?labels=${KEY}`)
    await expect(page.locator('tbody tr', { hasText: ROLE })).toBeVisible()
    await expect(page.locator('tbody tr')).toHaveCount(1)
    await expect(page.locator('tbody tr [data-label]')).toHaveText(LABEL)
    await expect(byTestId(page, 'active-filters').locator('[data-label]')).toHaveText(LABEL)
  })
})
