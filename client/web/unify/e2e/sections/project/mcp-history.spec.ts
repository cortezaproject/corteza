import type { Page } from '@playwright/test'
import { appReady, byTestId, clientsOn, expect, signIn, SIGNED_OUT, test } from '../../fixtures'
import { addOwnerAndBuilder, removeProject } from './_members'
import { mcpEndpoint, mcpSession } from './_mcp'

// Setup › MCP History (components/mcpHistory): every session an MCP client
// held with the project's MCP server, newest first, opening to its tool
// calls; the Article 12 reference opens the event log filtered to the
// session's trace.
//
// The sessions are real ones: the test speaks streamable HTTP MCP to the
// server with the e2e administrator's token, one session that writes a label
// and one capped at reads whose write is refused. The project is made and
// removed here, through the API.
const STAMP = Date.now()
const LABEL = `MCP e2e ${STAMP}`
const OWNER = `e2e-mcp-owner-${STAMP}@local.dev`
const BUILDER = `e2e-mcp-builder-${STAMP}@local.dev`
const PASSWORD = `Members-${STAMP}!A1`

test.describe.serial('Setup › MCP History', () => {
  let projectID = ''
  const userIDs: string[] = []

  const open = async (page: Page) => {
    const path = `/projects/${projectID}/setup/history`
    await expect(async () => {
      if (!page.url().includes(path)) await page.goto(path)
      await expect(byTestId(page, 'mcp-history-grid')).toBeVisible({ timeout: 10000 })
    }).toPass({ timeout: 60000 })
  }

  test.beforeAll(async ({ api }) => {
    const project = await api.system('projectCreate', {
      handle: `e2e_mcp_${STAMP}`,
      meta: { name: `e2e MCP History ${STAMP}` },
    })
    projectID = project.projectID

    const { mcp, token } = await mcpEndpoint(api)

    await mcpSession(mcp, token, 'e2e-writer', [
      ['system_project_label_lookup', { projectID }],
      ['system_project_label_create', { projectID, name: LABEL, color: 'teal' }],
    ])
    await mcpSession(`${mcp}?maxRisk=read`, token, 'e2e-reader', [
      ['system_project_label_create', { projectID, name: `${LABEL} refused` }],
    ])

    await addOwnerAndBuilder(
      api,
      projectID,
      { owner: OWNER, builder: BUILDER, password: PASSWORD },
      userIDs,
    )
    const roles = await api.system('projectListRoles', { projectID })
    const builder = roles.set.find((r: any) => r.role === 'builder')
    await api.system('projectUpdateRole', {
      projectID,
      role: 'builder',
      capabilities: { ...builder.capabilities, 'setup.history': [] },
    })
  })

  test.afterAll(async ({ api }) => {
    await removeProject(api, projectID, userIDs)
  })

  test('lists each session newest first with what it amounted to', async ({ page }) => {
    await open(page)

    await expect(byTestId(page, 'section-placeholder')).toHaveCount(0)
    await expect(byTestId(page, 'mcp-history-count')).toHaveText('2 sessions')

    const denied = byTestId(page, 'mcp-session-status-denied')
    const applied = byTestId(page, 'mcp-session-status-applied')
    await expect(denied).toHaveText('Denied')
    await expect(applied).toHaveText('Applied')

    const cards = page.locator(
      '[data-test-id^="mcp-session-"]:has([data-test-id="mcp-session-who"])',
    )
    await expect(cards).toHaveCount(2)
    await expect(cards.nth(0)).toContainText('Denied')
    await expect(cards.nth(1)).toContainText(
      'system_project_label_lookup → system_project_label_create',
    )
    await expect(cards.nth(1).locator('[data-test-id="mcp-session-stats"]')).toContainText(
      '2 tool calls · 1 write',
    )
    await expect(cards.nth(1)).toContainText('Labels')
    await expect(cards.nth(1)).toContainText('e2e-writer · 1.0')
  })

  test('lists the sessions as rows too, remembered, each opening to its calls', async ({
    page,
  }) => {
    await open(page)
    await byTestId(page, 'view-list').click()

    const rows = byTestId(page, 'mcp-history-table').locator('tbody tr')
    await expect(rows).toHaveCount(2)
    await expect(rows.nth(0)).toContainText('Denied')
    await expect(rows.nth(1)).toContainText(
      'system_project_label_lookup → system_project_label_create',
    )

    await page.reload()
    await appReady(page)
    await expect(rows).toHaveCount(2)

    await rows.nth(1).click()
    await expect(byTestId(page, 'mcp-session-panel')).toBeVisible()
    await expect(byTestId(page, 'view-list')).toHaveCount(0)
  })

  test('opens a session to its calls and follows its trace into the event log', async ({
    page,
  }) => {
    await open(page)
    await byTestId(page, 'mcp-session-status-applied').click()

    await expect(byTestId(page, 'mcp-session-panel')).toBeVisible()
    await expect(byTestId(page, 'mcp-call-read')).toBeVisible()
    await expect(byTestId(page, 'mcp-call-write')).toContainText('WRITE')
    await expect(byTestId(page, 'mcp-call-write')).toContainText(LABEL)
    await expect(byTestId(page, 'mcp-session-change')).toHaveCount(1)
    await expect(byTestId(page, 'mcp-fact-client')).toContainText('e2e-writer · 1.0')

    await byTestId(page, 'mcp-fact-article12-link').click()
    await expect(page).toHaveURL(/\/manage\/eventLog\?trace=\d+/)
    const chip = byTestId(page, 'event-log-chip-trace')
    await expect(chip).toContainText('MCP session')
    await expect(byTestId(page, 'event-log-count')).toHaveText('1 event')

    await chip.locator('[data-pc-section="removeicon"]').click()
    await expect(chip).toHaveCount(0)
    await expect(page).not.toHaveURL(/trace=/)
  })

  test('shows a refused write as denied', async ({ page }) => {
    await open(page)
    await byTestId(page, 'mcp-session-status-denied').click()

    await expect(byTestId(page, 'mcp-call-denied')).toContainText('DENIED')
    await expect(byTestId(page, 'mcp-call-denied')).toContainText('capped at read')
    await expect(byTestId(page, 'mcp-session-no-changes')).toBeVisible()
  })

  test('filters the sessions by status on the server', async ({ page }) => {
    await open(page)
    await byTestId(page, 'mcp-history-filter').click()
    await byTestId(page, 'mcp-history-filter-status-denied').locator('label').click()
    await page.keyboard.press('Escape')

    await expect(byTestId(page, 'mcp-history-chip-status')).toContainText('Denied')
    await expect(byTestId(page, 'mcp-history-count')).toHaveText('1 session')
    await expect(byTestId(page, 'mcp-session-status-denied')).toBeVisible()
    await expect(byTestId(page, 'mcp-session-status-applied')).toHaveCount(0)

    await byTestId(page, 'mcp-history-chip-status')
      .locator('[data-pc-section="removeicon"]')
      .click()
    await expect(byTestId(page, 'mcp-history-count')).toHaveText('2 sessions')
  })

  test('the event log names the session behind a change and opens it', async ({ page }) => {
    await page.goto(`/projects/${projectID}/manage/eventLog`)
    const link = byTestId(page, 'event-log-mcp-session').first()
    await expect(link).toContainText('via e2e-writer · MCP session', { timeout: 20000 })

    await link.click()
    await expect(page).toHaveURL(/\/setup\/history\?panel=\d+/)
    await expect(byTestId(page, 'mcp-session-panel')).toBeVisible()
    await expect(byTestId(page, 'mcp-call-write')).toContainText(LABEL)
  })

  test.describe('as a builder whose role cannot read it', () => {
    test.use({ storageState: SIGNED_OUT })

    test('neither finds the history nor reads it', async ({ page }) => {
      await signIn(page.context(), BUILDER, PASSWORD)
      await page.goto(`/projects/${projectID}/setup/history`)
      await appReady(page)
      await expect(byTestId(page, 'section-restricted')).toContainText('Restricted for your role')
      await expect(byTestId(page, 'section-labels')).toBeVisible()
      await expect(byTestId(page, 'section-history')).toHaveCount(0)

      const refused = await clientsOn(page)
        .system('projectMcpSessions', { projectID })
        .then(
          () => 'read',
          () => 'refused',
        )
      expect(refused).toBe('refused')
    })
  })
})
