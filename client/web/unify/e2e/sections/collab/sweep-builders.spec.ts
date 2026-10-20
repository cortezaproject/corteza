import type { Browser, Page } from '@playwright/test'
import { BASE_URL, byTestId, clientsOn, contextAs, expect, test, type Api } from '../../fixtures'

// The three collaboration behaviours — the presence pill, the live change
// strip and the save conflict dialog — on every builder and automation editor,
// the way presence.spec.ts, live-change.spec.ts and edit-conflict.spec.ts prove
// them on the compose module editor. Each test makes its own resource, walks
// the same sequence with a second user (Bo) and deletes what it made, so a
// retry or a different order changes nothing.
const STAMP = Date.now().toString(36)
const PASSWORD = 'E2e-Strong-Passw0rd!'
const BO = { name: `Bo ${STAMP}`, email: `e2e-sweep-${STAMP}@local.dev` }

type Sweep = {
  page: Page
  browser: Browser
  editorPath: string
  // What proves the screen has loaded, on either user's page.
  ready: (_p: Page) => Promise<unknown>
  // The word the strip and the dialog call the thing: "workflow", "TAQ", "agent".
  subject: string
  // Bo's save, through the API as himself.
  boSave: (_bo: Api, _name: string) => Promise<unknown>
  // What the screen shows once it holds the version named `name`.
  shows: (_p: Page, _name: string) => Promise<unknown>
  // The first user's own edit and Save on the screen.
  edit: (_p: Page, _name: string) => Promise<unknown>
  save: (_p: Page) => Promise<unknown>
  // The screen's Save is known to fail before reaching the server (admin
  // workflow editor, backlog b55239934): assert that failure instead of the dialog.
  knownSaveFailure?: RegExp
}

async function sweep(s: Sweep) {
  const { page, editorPath, ready } = s
  const pill = byTestId(page, 'presence-pill')
  const strip = byTestId(page, 'live-change-strip')
  const dialog = byTestId(page, 'save-conflict-dialog')

  // Alone: no pill.
  await page.goto(editorPath)
  await ready(page)
  await expect(pill).toBeHidden()

  // Bo opens the same screen: both see the other.
  const boContext = await contextAs(s.browser, BO.email, PASSWORD)
  try {
    const boPage = await boContext.newPage()
    await boPage.goto(`${BASE_URL}${editorPath}`)
    await ready(boPage)
    await expect(pill).toBeVisible({ timeout: 10000 })
    await expect(pill.locator('[data-avatar-part="person"]')).toHaveAttribute('aria-label', BO.name)
    await expect(byTestId(boPage, 'presence-pill')).toBeVisible({ timeout: 10000 })

    // Bo saves: the strip names him on the first user's screen, not on his.
    const bo = clientsOn(boPage)
    const first = `Renamed by Bo ${STAMP}`
    await s.boSave(bo, first)
    await expect(strip).toBeVisible({ timeout: 10000 })
    await expect(byTestId(page, 'live-change-body')).toContainText(
      `${BO.name} saved changes to this ${s.subject}`,
    )
    await expect(byTestId(boPage, 'live-change-strip')).toBeHidden()

    // Reload takes his version and clears the strip.
    await byTestId(page, 'live-change-reload').click()
    await expect(strip).toBeHidden()
    await ready(page)
    await s.shows(page, first)

    // Bo saves again; the first user's own Save now meets a newer version.
    // The stamp the server compares has one-second resolution, so his second
    // save must land in a later second than the one the screen just loaded.
    await page.waitForTimeout(1100)
    await s.boSave(bo, `Bo again ${STAMP}`)
    await expect(strip).toBeVisible({ timeout: 10000 })
    await s.edit(page, `Mine ${STAMP}`)
    await s.save(page)

    if (s.knownSaveFailure) {
      await expect(page.locator('.p-toast-message-error')).toContainText(s.knownSaveFailure)
      await expect(dialog).toBeHidden()
      return
    }

    await expect(dialog).toBeVisible()
    await expect(byTestId(page, 'save-conflict-body')).toContainText(
      `Someone else saved this ${s.subject}`,
    )
    await byTestId(page, 'save-conflict-reload').click()
    await expect(dialog).toBeHidden()
    await ready(page)
  } finally {
    await boContext.close()
  }
}

const saveButton = (p: Page) => p.getByRole('button', { name: 'Save', exact: true }).click()

test.describe.serial('collaboration on the builders and automation editors', () => {
  // Every test boots the app three times and waits out a second boundary.
  test.describe.configure({ timeout: 90000 })

  let boID: string
  let me: string

  test.beforeAll(async ({ api }) => {
    const bo = await api.system('userCreate', { ...BO, userGroupID: '0' })
    boID = bo.userID
    await api.system('userSetPassword', { userID: boID, password: PASSWORD })
    const { set: roles } = await api.system('roleList', { query: 'super-admin' })
    await api.system('roleMemberAdd', { roleID: roles[0].roleID, userID: boID })

    // The e2e administrator's own ID, for workflows that must name an owner.
    me = await api.page.evaluate(
      () =>
        (document.querySelector('#app') as any).__vue_app__.config.globalProperties.$Auth?.user
          ?.userID,
    )
    if (!me) {
      const { set } = await api.system('userList', { email: process.env.E2E_USER })
      me = set[0].userID
    }
  })

  test.afterAll(async ({ api }) => {
    if (boID) await api.system('userDelete', { userID: boID }).catch(() => {})
  })

  // ── Workflows ──────────────────────────────────────────────────────────

  async function makeWorkflow(api: Api, tag: string) {
    const wf = await api.automation('workflowCreate', {
      handle: `e2e_sweep_${tag}_${STAMP}`,
      meta: { name: `E2E sweep ${tag} ${STAMP}`, description: '' },
      enabled: true,
      runAs: '0',
      ownedBy: me,
      steps: [],
      paths: [],
    })
    return wf.workflowID as string
  }

  async function boRenamesWorkflow(bo: Api, workflowID: string, name: string) {
    const wf = await bo.automation('workflowRead', { workflowID })
    await bo.automation('workflowUpdate', {
      ...wf,
      meta: { ...wf.meta, name },
      runAs: wf.runAs || '0',
      ownedBy: wf.ownedBy || me,
    })
  }

  test('workflow canvas', async ({ page, browser, api }) => {
    const workflowID = await makeWorkflow(api, 'canvas')
    try {
      await sweep({
        page,
        browser,
        editorPath: `/workflow/${workflowID}/edit`,
        ready: p =>
          expect(byTestId(p, 'button-configure-workflow')).toBeVisible({ timeout: 30000 }),
        subject: 'workflow',
        boSave: (bo, name) => boRenamesWorkflow(bo, workflowID, name),
        shows: (p, name) => expect(p.locator('#topbar-title')).toContainText(name),
        edit: async (p, name) => {
          await byTestId(p, 'button-configure-workflow').click()
          await expect(byTestId(p, 'input-description')).toBeVisible()
          await byTestId(p, 'input-description').fill(name)
        },
        // The configuration panel's own Save; the canvas toolbar's carries
        // "Changes detected" and shows only for graph edits.
        save: p =>
          byTestId(p, 'button-save-workflow')
            .filter({ hasText: /^Save$/ })
            .click(),
      })
    } finally {
      await api.automation('workflowDelete', { workflowID }).catch(() => {})
    }
  })

  test('admin workflow metadata editor', async ({ page, browser, api }) => {
    const workflowID = await makeWorkflow(api, 'admin')
    try {
      await sweep({
        page,
        browser,
        editorPath: `/admin/automation/workflows/${workflowID}`,
        ready: p => expect(p.locator('#name')).toHaveValue(/E2E sweep|Bo/, { timeout: 30000 }),
        subject: 'workflow',
        boSave: (bo, name) => boRenamesWorkflow(bo, workflowID, name),
        shows: (p, name) => expect(p.locator('#name')).toHaveValue(name),
        edit: (p, name) => p.locator('#name').fill(name),
        save: saveButton,
        // Backlog b55239934: the payload names no runAs/ownedBy, so the client
        // refuses it before any request is made.
        knownSaveFailure: /field runAs is empty/,
      })
    } finally {
      await api.automation('workflowDelete', { workflowID }).catch(() => {})
    }
  })

  // ── TAQs ───────────────────────────────────────────────────────────────

  async function makeTaq(api: Api, tag: string) {
    const taq = await api.automation('ngAutomationCreate', {
      handle: `e2e_sweep_${tag}_${STAMP}`,
      meta: { short: `E2E sweep ${tag} ${STAMP}`, description: '' },
      enabled: false,
      triggers: [
        {
          triggerID: '1',
          handle: 'trigger_1',
          meta: { short: 'Manual' },
          enabled: true,
          resourceType: 'compose:record',
          eventType: 'onManual',
          constraints: [],
        },
      ],
      steps: [
        {
          stepID: '2',
          handle: 'step_2',
          meta: { short: 'Tell nobody' },
          kind: 'function',
          ref: 'notificationSend',
          arguments: [
            { argumentName: 'recipient', value: '1', type: 'ID' },
            { argumentName: 'title', value: 'Hello', type: 'String' },
          ],
        },
        { stepID: '3', handle: 'step_3', kind: 'termination', ref: 'termination', arguments: [] },
      ],
      paths: [
        { parentID: '1', childID: '2' },
        { parentID: '2', childID: '3' },
      ],
    })
    return taq.automationID as string
  }

  async function boRenamesTaq(bo: Api, automationID: string, name: string) {
    const taq = await bo.automation('ngAutomationRead', { automationID })
    await bo.automation('ngAutomationUpdate', { ...taq, meta: { ...taq.meta, short: name } })
  }

  test('TAQ builder', async ({ page, browser, api }) => {
    const automationID = await makeTaq(api, 'builder')
    try {
      await sweep({
        page,
        browser,
        editorPath: `/taq/builder/${automationID}`,
        ready: p => expect(p.locator('.vue-flow__node-step')).toHaveCount(1, { timeout: 30000 }),
        subject: 'TAQ',
        boSave: (bo, name) => boRenamesTaq(bo, automationID, name),
        shows: (p, name) => expect(p.locator('#topbar-title')).toContainText(name),
        // The name lives in the settings dialog behind the topbar title; the
        // server skips a save whose payload is unchanged, so this edit is real.
        edit: async (p, name) => {
          await p.locator('#topbar-title').click()
          const settings = p.getByRole('dialog')
          await settings.locator('input').first().fill(name)
          await settings.getByRole('button', { name: 'Apply' }).click()
          await expect(p.locator('#topbar-title')).toContainText(name)
        },
        save: p => byTestId(p, 'taq-save').click(),
      })
    } finally {
      await api.automation('ngAutomationDelete', { automationID }).catch(() => {})
    }
  })

  test('admin TAQ metadata editor', async ({ page, browser, api }) => {
    const automationID = await makeTaq(api, 'admin')
    try {
      await sweep({
        page,
        browser,
        editorPath: `/admin/automation/taq/${automationID}`,
        ready: p => expect(p.locator('#name')).toHaveValue(/E2E sweep|Bo/, { timeout: 30000 }),
        subject: 'TAQ',
        boSave: (bo, name) => boRenamesTaq(bo, automationID, name),
        shows: (p, name) => expect(p.locator('#name')).toHaveValue(name),
        edit: (p, name) => p.locator('#name').fill(name),
        save: saveButton,
      })
    } finally {
      await api.automation('ngAutomationDelete', { automationID }).catch(() => {})
    }
  })

  // ── Agents ─────────────────────────────────────────────────────────────

  test('agent editor', async ({ page, browser, api }) => {
    // The editor's Save validates a provider and a model, so the agent names
    // the instance's own provider rather than relying on the sole-provider fallback.
    const { set: providers } = await api.system('llmProviderList', {})
    const provider = providers.find((p: any) => p.status === 'active') ?? providers[0]
    expect(
      provider,
      'the dev stack needs an LLM provider for the agent editor to save',
    ).toBeTruthy()

    const agent = await api.system('agentCreate', {
      handle: `e2e_sweep_agent_${STAMP}`,
      meta: { short: `E2E sweep agent ${STAMP}`, description: '' },
      behavior: { systemPrompt: 'Answer briefly.' },
      execution: {
        model: { llmProviderID: provider.llmProviderID, model: 'mistral-small-latest' },
      },
    })
    const agentID = agent.agentID as string
    try {
      await sweep({
        page,
        browser,
        editorPath: `/agentic/${agentID}/edit`,
        ready: p => expect(p.locator('#name')).toHaveValue(/E2E sweep|Bo/, { timeout: 30000 }),
        subject: 'agent',
        shows: (p, name) => expect(p.locator('#name')).toHaveValue(name),
        boSave: async (bo, name) => {
          const current = await bo.system('agentRead', { agentID })
          await bo.system('agentUpdate', { ...current, meta: { ...current.meta, short: name } })
        },
        edit: (p, name) => p.locator('#name').fill(name),
        save: saveButton,
      })
    } finally {
      await api.system('agentDelete', { agentID }).catch(() => {})
    }
  })
})
