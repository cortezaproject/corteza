import { appReady, byTestId, clientsOn, contextAs, expect, test } from '../../fixtures'

// Contract under test: a project's connectors (dev/gotchas/project.md,
// Connections). The project owner adds a connector to the project in Setup ›
// Connections; a builder, who is no administrator, opens it in Build ›
// Connections and sets up the project's own connection of it in the pane; the
// TAQ builder offers that project's automations its own connections and not
// another project's.
//
// A local connector with an API key and one operation, two draft projects, a
// builder user and the connections are made through the API and deleted again
// in `afterAll`.

const STAMP = Date.now()
const PASSWORD = 'E2e-Strong-Passw0rd!'
const BUILDER_EMAIL = `e2e-conn-builder-${STAMP}@local.dev`
const MINE = `e2e-mine-${STAMP}`
const THEIRS = `e2e-theirs-${STAMP}`
const CONNECTOR = `E2E Connector ${STAMP}`

test.describe.serial('a project connects to the connectors it permits', () => {
  let connector = ''
  let projectID = ''
  let otherID = ''
  let builderID = ''

  test.beforeAll(async ({ api }) => {
    const c = await api.system('connectionCreate', {
      handle: `e2e_conn_connector_${STAMP}`,
      meta: { short: CONNECTOR, description: 'A connector made for one e2e run.' },
      service: {
        baseURL: { value: 'https://example.invalid' },
        protocol: 'https',
        contentType: 'application/json',
        auth: {
          method: 'apikey',
          params: { key: { value: '{{apikey}}', authHeader: 'X-Api-Key' } },
        },
      },
      operations: [
        {
          handle: 'ping',
          meta: { short: 'Ping', description: 'Calls the service once.' },
          steps: [{ type: 'http', http: { method: 'GET', path: { value: '/ping' } } }],
        },
      ],
    })
    connector = c.connectionID
    await api.system('connectionEnable', { connectionID: connector })

    const p = await api.system('projectCreate', {
      handle: `e2e_conn_${STAMP}`,
      meta: { short: `e2e-conn-${STAMP}` },
    })
    projectID = p.projectID
    const q = await api.system('projectCreate', {
      handle: `e2e_conn_other_${STAMP}`,
      meta: { short: `e2e-conn-other-${STAMP}` },
    })
    otherID = q.projectID

    const u = await api.system('userCreate', {
      email: BUILDER_EMAIL,
      name: `e2e-conn-builder-${STAMP}`,
      userGroupID: '0',
    })
    builderID = u.userID
    await api.system('userSetPassword', { userID: builderID, password: PASSWORD })
    await api.system('projectAddMember', { projectID, userID: builderID, role: 'builder' })

    // Another project's enabled connection of the same connector.
    await api.system('projectSetConnections', { projectID: otherID, connectionIDs: [connector] })
    const theirs = await api.system('connectionConfigure', {
      connectionID: connector,
      projectID: otherID,
      name: THEIRS,
      config: { params: [] },
    })
    await api.system('configuredConnectionEnable', { connectionID: theirs.configurationID })
  })

  test.afterAll(async ({ api }) => {
    // Teardown is best-effort: e2e- leftovers are noise, not a failure.
    for (const id of [projectID, otherID]) {
      if (!id) continue
      const { set = [] } = await api
        .system('configuredConnectionList', { projectID: id })
        .catch(() => ({ set: [] }))
      for (const cc of set) {
        await api
          .system('configuredConnectionDelete', { connectionID: cc.configurationID })
          .catch(() => {})
      }
      await api.system('projectDelete', { projectID: id }).catch(() => {})
    }
    if (builderID) await api.system('userDelete', { userID: builderID }).catch(() => {})
    if (connector) await api.system('connectionDelete', { connectionID: connector }).catch(() => {})
  })

  test('the project owner adds the connector in Setup › Connections', async ({ page }) => {
    await page.goto(`/projects/${projectID}/setup/connections`)
    const add = byTestId(page, `cp-add-${connector}`)
    await expect(add).toBeVisible({ timeout: 30000 })

    await add.click()
    await expect(byTestId(page, `cp-remove-${connector}`)).toBeVisible()
    await expect(byTestId(page, 'cp-count')).toContainText('1 of')
  })

  test('a builder may not change the permits', async ({ browser }) => {
    const context = await contextAs(browser, BUILDER_EMAIL, PASSWORD)
    const page = await context.newPage()
    try {
      await page.goto(`/projects/${projectID}/setup/connections`)
      await appReady(page)
      await expect(byTestId(page, `cp-row-${connector}`)).toBeVisible({
        timeout: 30000,
      })
      await expect(byTestId(page, 'cp-read-only')).toBeVisible()
      await expect(byTestId(page, `cp-row-${connector}`).locator('button')).toHaveCount(0)
    } finally {
      await context.close()
    }
  })

  test("a builder sets up the project's own connection in Build, in the pane", async ({
    browser,
  }) => {
    const context = await contextAs(browser, BUILDER_EMAIL, PASSWORD)
    const page = await context.newPage()
    try {
      await page.goto(`/projects/${projectID}/build/connections`)
      await appReady(page)
      const open = byTestId(page, `cc-card-open-${connector}`)
      await expect(open).toBeVisible({ timeout: 30000 })
      await expect(page.locator('[data-test-id^="cc-card-open-"]')).toHaveCount(1)

      // With no connection yet, the connector opens on the form for the first.
      await open.click()
      await expect(page).toHaveURL(new RegExp(`[?&]panel=${connector}`))
      await expect(byTestId(page, 'panel-subtitle')).toContainText(CONNECTOR)
      const form = byTestId(page, 'cs-form')
      await expect(form).toBeVisible()
      await page.locator('#cs-name').fill(MINE)
      await page.locator('#cs-param-apikey').fill('e2e-not-a-real-key')
      await byTestId(page, 'cs-save').click()

      // Saved, it is checked: a made-up key at a made-up host fails, and the
      // form says why. The builder enables it through their own API session.
      await expect(byTestId(page, 'cs-problems')).toBeVisible({ timeout: 30000 })
      const builder = clientsOn(page)
      const { set = [] } = await builder.system('configuredConnectionList', { projectID })
      const mine = set.find((cc: any) => cc.name === MINE)
      expect(mine, 'the connection is saved with the project').toBeTruthy()
      await builder.system('configuredConnectionEnable', { connectionID: mine.configurationID })

      // Back goes to the connector's cards first, then to the section.
      await byTestId(page, 'cs-back').click()
      await expect(byTestId(page, `cs-connection-${mine.configurationID}`)).toBeVisible()

      // Back leaves the section as it was: its header, and nothing in the URL.
      await byTestId(page, 'cs-back').click()
      await expect(page.locator('[data-test-id="pane-header"] h2')).toHaveText('Connections')
      expect(new URL(page.url()).search).toBe('')
    } finally {
      await context.close()
    }
  })

  test('the Build catalogue lists the connector as a row that opens it', async ({ browser }) => {
    const context = await contextAs(browser, BUILDER_EMAIL, PASSWORD)
    const page = await context.newPage()
    try {
      await page.goto(`/projects/${projectID}/build/connections`)
      await appReady(page)
      await byTestId(page, 'view-list').click()

      const row = byTestId(page, `cc-row-${connector}`)
      await expect(row).toContainText(CONNECTOR, { timeout: 30000 })
      await expect(byTestId(page, `cc-row-configured-${connector}`)).toHaveText(
        '1 connection set up',
      )
      await expect(byTestId(page, 'cc-grid')).toHaveCount(0)

      await row.click()
      await expect(page).toHaveURL(new RegExp(`[?&]panel=${connector}`))
    } finally {
      await context.close()
    }
  })

  test('a TAQ of the project is offered only its own connection', async ({ page }) => {
    await page.goto(`/taq/builder?projectID=${projectID}`)
    await page.getByRole('button', { name: 'Add Trigger' }).click()
    const firstTrigger = page.getByRole('dialog').locator('.node-item').first()
    await expect(firstTrigger).toBeVisible({ timeout: 30000 })
    await firstTrigger.click()

    await page.locator('.edge-button button').first().click()
    const picker = page.getByRole('dialog')
    await expect(picker.locator('.node-item').first()).toBeVisible({ timeout: 30000 })
    await picker.getByRole('button', { name: CONNECTOR }).first().click()
    await picker.locator('.node-item').first().click()

    const configuration = page.getByText('Select Configuration', { exact: true })
    await expect(configuration).toBeVisible({ timeout: 30000 })
    await configuration.click()
    const options = page.getByRole('option')
    await expect(options.filter({ hasText: MINE })).toHaveCount(1)
    await expect(options.filter({ hasText: THEIRS })).toHaveCount(0)
  })
})
