import type { Page } from '@playwright/test'
import { expect, test } from '../../fixtures'

// The Assistant draws a reply's tool results as views — a table, a record
// card, a chart, headline figures, the assistant's own figures — and a link
// into @Human as a chip (contract: lib/vue/src/components/agent/agent.intent.md).
// The conversation is served to this page only: no model runs and nothing is
// stored.

const CONV = '900000000000000101'
const RECORD_LINK = '/compose/namespace/crm/admin/modules/1/records/2'

const fields = [
  { name: 'name', label: 'Name', kind: 'String' },
  {
    name: 'stage',
    label: 'Stage',
    kind: 'Select',
    options: [{ value: 'neg', text: 'Negotiation' }],
  },
  { name: 'amount', label: 'Amount', kind: 'Number' },
]
const lookupData = {
  module: { name: 'Opportunities', namespace: 'Demo CRM' },
  fields,
  list: '/compose/namespace/crm/admin/modules/1/records',
}
const record = (recordID: string, name: string) => ({
  recordID,
  values: [
    { name: 'name', value: name },
    { name: 'stage', value: 'neg' },
    { name: 'amount', value: '84000' },
  ],
})

const LOOKUP = 'ui://human/compose/record-lookup'
const REPORT = 'ui://human/compose/record-report'
const SHOW = 'ui://human/system/view'

// The calls of one reply and what each returned, in order.
const calls = [
  {
    name: 'compose_record_lookup',
    data: { records: [record('1', 'Fleet renewal'), record('2', 'Clinic rollout')], total: 42 },
    view: { resource: LOOKUP, data: lookupData },
  },
  {
    name: 'compose_record_lookup',
    data: { records: [record('1', 'Fleet renewal')] },
    view: { resource: LOOKUP, data: lookupData },
  },
  {
    name: 'compose_record_report',
    data: {
      rows: [
        { dimension_0: 'neg', count: 3 },
        { dimension_0: 'won', count: 5 },
      ],
    },
    view: {
      resource: REPORT,
      data: { module: { name: 'Opportunities' }, dimension: fields[1], metrics: [] },
    },
  },
  {
    name: 'compose_record_report',
    data: {
      rows: [
        { dimension_0: '2026-10-01', count: 10 },
        { dimension_0: '2026-11-01', count: 12 },
      ],
    },
    view: {
      resource: REPORT,
      data: {
        module: { name: 'Opportunities' },
        bucket: 'MONTH',
        metrics: [],
        display: 'metrics',
      },
    },
  },
  {
    name: 'system_view_show',
    data: { shown: 'metrics', items: 1 },
    view: {
      resource: SHOW,
      data: { kind: 'metrics', metrics: [{ label: 'Projected', value: '€190k' }] },
    },
  },
]

const conversation = (agentID: string) => ({
  aiConversationID: CONV,
  agentID,
  title: 'Open deals',
  createdAt: '2026-12-01T10:00:00Z',
  updatedAt: '2026-12-01T10:00:10Z',
  messages: [
    { role: 'user', content: 'How are my open deals?', createdAt: '2026-12-01T10:00:00Z' },
    {
      role: 'assistant',
      content: '',
      toolCalls: calls.map((c, i) => ({ callID: `c${i}`, name: c.name, data: '{}' })),
    },
    ...calls.map((c, i) => ({
      role: 'tool',
      toolResults: [{ callID: `c${i}`, data: JSON.stringify(c.data), view: c.view }],
    })),
    {
      role: 'assistant',
      content: `[Fleet renewal](${RECORD_LINK}) is the largest.`,
      createdAt: '2026-12-01T10:00:10Z',
    },
  ],
})

// A conversation as it is stored after two turns answered by their views: the
// first lookup carries the skill it needed after its result, and neither turn
// wrote any text.
const viewsOnly = (agentID: string) => ({
  aiConversationID: CONV,
  agentID,
  title: 'Open deals',
  createdAt: '2026-12-01T10:00:00Z',
  updatedAt: '2026-12-01T10:01:10Z',
  messages: [
    { role: 'user', content: 'Show my open deals', createdAt: '2026-12-01T10:00:00Z' },
    {
      role: 'assistant',
      content: '',
      toolCalls: [{ callID: 'a', name: 'compose_record_lookup', data: '{}' }],
    },
    {
      role: 'tool',
      createdAt: '2026-12-01T10:00:05Z',
      toolResults: [
        {
          callID: 'a',
          data:
            '[SHOWN: the person sees this result drawn in the chat above your answer.]\n' +
            JSON.stringify(calls[0].data) +
            '\n\n## SKILL: record_handling\n\n# Records\n\nA record is a single data entry.',
          view: calls[0].view,
        },
      ],
    },
    { role: 'user', content: 'Now as figures', createdAt: '2026-12-01T10:01:00Z' },
    {
      role: 'assistant',
      content: '',
      toolCalls: [{ callID: 'b', name: 'system_view_show', data: '{}' }],
    },
    {
      role: 'tool',
      createdAt: '2026-12-01T10:01:10Z',
      toolResults: [{ callID: 'b', data: JSON.stringify(calls[4].data), view: calls[4].view }],
    },
  ],
})

// A turn that checked a project: its status as the tool returned it.
const PROJECT_STATUS = 'ui://human/system/project-status'
const stage = (key: string, label: string, extra: object = {}) => ({
  stage: key,
  label,
  url: `/projects/1/${key}`,
  available: true,
  items: {},
  missing: [],
  ...extra,
})
const projectStatus = {
  project: { projectID: '1', name: 'Clinic Intake Desk', status: 'draft', version: 2 },
  stages: [
    stage('setup', 'Setup', { items: { members: 7 }, gate: 'lapsed' }),
    stage('context', 'Policies and Risk', {
      items: { policies: 1 },
      missing: ['No risk scenario yet'],
      gate: 'lapsed',
    }),
    stage('build', 'Build', { items: { modules: 4 }, missing: ['No end-user'], gate: 'lapsed' }),
    stage('govern', 'Govern', { missing: ['No AI system registered'] }),
    stage('manage', 'Manage', { items: { incidents: 2 } }),
    stage('comply', 'Comply', { available: false, gate: 'not-requested' }),
  ],
  gates: { ready: false, signed: 0, total: 4 },
  next: 'Policies and Risk: write harm and benefit scenarios with system_project_risk_scenario_create',
  url: '/projects/1',
}
const projectCheck = (agentID: string) => ({
  aiConversationID: CONV,
  agentID,
  title: 'Clinic Intake Desk',
  createdAt: '2026-12-01T10:00:00Z',
  updatedAt: '2026-12-01T10:00:05Z',
  messages: [
    { role: 'user', content: 'Where is the clinic desk at?', createdAt: '2026-12-01T10:00:00Z' },
    {
      role: 'assistant',
      content: '',
      toolCalls: [{ callID: 'p', name: 'system_project_status', data: '{}' }],
    },
    {
      role: 'tool',
      toolResults: [
        {
          callID: 'p',
          data: JSON.stringify(projectStatus),
          view: { resource: PROJECT_STATUS, data: {} },
        },
      ],
    },
    {
      role: 'assistant',
      content: 'A risk scenario is the next step.',
      createdAt: '2026-12-01T10:00:05Z',
    },
  ],
})

// A turn that read a TAQ run's trace: the frames the model read, and the run
// beside them as the server sends it.
const RUN = 'ui://human/automation/run'
const runError =
  'function "ngEmailSend", arguments: could not evaluate "": expression "approver.email" failed'
const traceCheck = (agentID: string) => ({
  aiConversationID: CONV,
  agentID,
  title: 'Quote approval',
  createdAt: '2026-12-03T10:00:00Z',
  updatedAt: '2026-12-03T10:00:05Z',
  messages: [
    { role: 'user', content: 'Why did Quote approval fail?', createdAt: '2026-12-03T10:00:00Z' },
    {
      role: 'assistant',
      content: '',
      toolCalls: [{ callID: 't', name: 'automation_taq_execution_trace', data: '{}' }],
    },
    {
      role: 'tool',
      toolResults: [
        {
          callID: 't',
          data: JSON.stringify({ frames: [], failedSteps: [{ stepID: '2', error: runError }] }),
          view: {
            resource: RUN,
            data: {
              kind: 'taq',
              name: 'Quote approval',
              url: '/taq/builder/7',
              status: 'failed',
              startedAt: '2026-12-03T10:00:01Z',
              endedAt: '2026-12-03T10:00:01.006Z',
              startedBy: 'Dev Agent',
              steps: [
                { name: 'Manual', kind: 'trigger', runs: 1, ms: 0 },
                {
                  name: 'Tell the deal owner',
                  kind: 'function',
                  function: 'Send Notification',
                  runs: 1,
                  ms: 3.6,
                },
                {
                  name: 'Email the approver',
                  kind: 'function',
                  function: 'Send Email',
                  runs: 1,
                  ms: 0.1,
                  error: runError,
                },
              ],
            },
          },
        },
      ],
    },
    {
      role: 'assistant',
      content: 'Nothing in the run sets approver.',
      createdAt: '2026-12-03T10:00:05Z',
    },
  ],
})

// A lookup of clinic sites, all but one holding a location, coloured by a
// Status whose options set their colours.
const siteFields = [
  { name: 'name', label: 'Name', kind: 'String' },
  {
    name: 'status',
    label: 'Status',
    kind: 'Select',
    options: [
      { value: 'open', text: 'Open', style: { backgroundColor: '#e3f4ee', textColor: '#2f8f72' } },
      {
        value: 'waiting',
        text: 'Waiting',
        style: { backgroundColor: '#fcebe2', textColor: '#c45a2b' },
      },
    ],
  },
  { name: 'location', label: 'Location', kind: 'Geometry' },
]
const sites: [string, string, [number, number] | null][] = [
  ['Kras Clinics', 'open', [45.7097, 13.873]],
  ['Sava Health', 'waiting', [46.2389, 14.3556]],
  ['Ljubljana Centre Clinic', 'open', [46.0569, 14.5058]],
  ['Maribor Family Practice', 'open', [46.5547, 15.6459]],
  ['Koper Coastal Clinic', 'waiting', [45.5481, 13.7302]],
  ['Novo mesto Clinic', 'open', [45.803, 15.1689]],
  ['Murska Sobota Health', 'waiting', [46.6625, 16.1664]],
  ['Mobile unit 2', 'open', null],
]
const mapCheck = (agentID: string) => ({
  aiConversationID: CONV,
  agentID,
  title: 'Clinic sites',
  createdAt: '2026-12-03T10:00:00Z',
  updatedAt: '2026-12-03T10:00:05Z',
  messages: [
    { role: 'user', content: 'Where are the clinic sites?', createdAt: '2026-12-03T10:00:00Z' },
    {
      role: 'assistant',
      content: '',
      toolCalls: [{ callID: 'm', name: 'compose_record_lookup', data: '{}' }],
    },
    {
      role: 'tool',
      toolResults: [
        {
          callID: 'm',
          data: JSON.stringify({
            records: sites.map(([name, status, at], i) => ({
              recordID: String(i + 1),
              values: [
                { name: 'name', value: name },
                { name: 'status', value: status },
                ...(at ? [{ name: 'location', value: JSON.stringify({ coordinates: at }) }] : []),
              ],
            })),
          }),
          view: {
            resource: LOOKUP,
            data: {
              module: { name: 'Clinic sites', namespace: 'Clinic Intake Desk' },
              fields: siteFields,
            },
          },
        },
      ],
    },
    {
      role: 'assistant',
      content: 'Mobile unit 2 has no location.',
      createdAt: '2026-12-03T10:00:05Z',
    },
  ],
})

// A turn that looked up a saved chart: its figures as the tool returned them,
// and the report the chat draws them as.
const CHART = 'ui://human/compose/chart'
const chartCheck = (agentID: string) => ({
  aiConversationID: CONV,
  agentID,
  title: 'Pipeline chart',
  createdAt: '2026-12-03T10:00:00Z',
  updatedAt: '2026-12-03T10:00:05Z',
  messages: [
    {
      role: 'user',
      content: 'Show me the Pipeline by stage chart',
      createdAt: '2026-12-03T10:00:00Z',
    },
    {
      role: 'assistant',
      content: '',
      toolCalls: [{ callID: 'g', name: 'compose_chart_lookup', data: '{}' }],
    },
    {
      role: 'tool',
      toolResults: [
        {
          callID: 'g',
          data: JSON.stringify({
            chartID: '9',
            name: 'Pipeline by stage',
            figures: [
              {
                report: 0,
                rows: [
                  { dimension_0: 'Negotiation', count: 2, sum_amount: 185000 },
                  { dimension_0: 'Won', count: 1, sum_amount: 92000 },
                ],
                total: 2,
              },
            ],
          }),
          view: {
            resource: CHART,
            data: {
              module: { name: 'Opportunities' },
              dimension: fields[1],
              metrics: [{ key: 'sum_amount', field: 'amount', aggregate: 'SUM', label: 'Amount' }],
              chart: {
                name: 'Pipeline by stage',
                url: '/compose/namespace/crm/admin/charts/9/edit',
              },
              report: 0,
            },
          },
        },
      ],
    },
    {
      role: 'assistant',
      content: 'Negotiation holds the most.',
      createdAt: '2026-12-03T10:00:05Z',
    },
  ],
})

// The person's conversations: this one only, for whichever agent is asked
// about; and the link in it named for the reader.
const serveConversation = async (page: Page, conv = conversation) => {
  await page.route(/\/api\/system\/ai-conversations\/(\?.*)?$/, route => {
    if (route.request().method() !== 'GET') return route.continue()
    const agentID = new URL(route.request().url()).searchParams.get('agentID') || '0'
    return route.fulfill({ json: { response: { set: [conv(agentID)], filter: {} } } })
  })
  await page.route(new RegExp(`/api/system/ai-conversations/${CONV}(\\?.*)?$`), route =>
    route.fulfill({ json: { response: conv('0') } }),
  )
  await page.route(/\/api\/system\/ai-conversations\/links(\?.*)?$/, route =>
    route.fulfill({
      json: {
        response: {
          set: [
            {
              url: RECORD_LINK,
              kind: 'compose:record',
              readable: true,
              label: 'Fleet renewal',
              context: 'Opportunities',
              status: 'Negotiation',
              statusStyle: { backgroundColor: '#fcebe2', textColor: '#c45a2b' },
            },
          ],
        },
      },
    }),
  )
}

// Every agent as one that answers in text only.
const viewsHidden = (page: Page) =>
  page.route(/\/api\/system\/agents\/(\?.*)?$/, async route => {
    if (route.request().method() !== 'GET') return route.continue()
    const res = await route.fetch()
    const body = await res.json()
    for (const a of body.response.set || []) a.meta = { ...(a.meta || {}), hideViews: true }
    await route.fulfill({ response: res, json: body })
  })

const reply = (page: Page) => page.locator('[data-test-id="assistant"] .chat-reply').last()

test('a reply draws its results as views and its links as chips', async ({ page }) => {
  await serveConversation(page)
  await page.goto('/assistant')

  const views = reply(page).locator('[data-test-id="chat-views"]')
  await expect(views).toBeVisible({ timeout: 20000 })

  // The last three: a chart, figures by month, the assistant's own figures.
  await expect(views.locator('[data-test-id="chat-view-report"]')).toHaveCount(2)
  await expect(views.locator('[data-test-id="chat-view-chart"] canvas')).toBeVisible()
  await expect(views.locator('[data-test-id="metric-change"]')).toHaveText('▲ 2 vs October')
  await expect(views.locator('[data-test-id="chat-view-assistant"]')).toBeVisible()
  await expect(views.locator('[data-test-id="chat-view-table"]')).toHaveCount(0)

  // The first two behind the button: the table and the one record's card.
  await views.locator('[data-test-id="chat-views-more"]').click()
  const table = views.locator('[data-test-id="chat-view-table"]')
  await expect(table).toContainText('Clinic rollout')
  await expect(table.locator('[data-test-id="chat-view-open-list"]')).toContainText('42')
  await expect(views.locator('[data-test-id="chat-view-record"]')).toContainText('Fleet renewal')
  await expect(views.locator('[data-test-id="chat-view-status"]')).toHaveText('Negotiation')

  // The link in the reply is a chip with the record's status.
  const chip = reply(page).locator('a.link-chip')
  await expect(chip).toContainText('Fleet renewal')
  await expect(chip.locator('[data-testid="link-chip-status"]')).toHaveText('Negotiation')

  // Read again from the server, the views are still there.
  await page.reload()
  await expect(reply(page).locator('[data-test-id="chat-views"]')).toBeVisible({ timeout: 20000 })
})

test('an agent set not to show views answers in text only', async ({ page }) => {
  await serveConversation(page)
  await viewsHidden(page)
  await page.goto('/assistant')

  await expect(reply(page)).toContainText('is the largest', { timeout: 20000 })
  await expect(page.locator('[data-test-id="chat-views"]')).toHaveCount(0)
})

test('turns answered by their views alone keep them, a skill after the result included', async ({
  page,
}) => {
  await serveConversation(page, viewsOnly)
  await page.goto('/assistant')

  const replies = page.locator('[data-test-id="assistant"] .chat-reply')
  await expect(replies).toHaveCount(2, { timeout: 20000 })
  await expect(replies.nth(0).locator('[data-test-id="chat-view-table"]')).toContainText(
    'Clinic rollout',
  )
  await expect(replies.nth(1).locator('[data-test-id="metric-tile"]')).toContainText('€190k')
})

test("a project check draws the project's stages, gaps and gates", async ({ page }) => {
  await serveConversation(page, projectCheck)
  await page.goto('/assistant')

  const card = reply(page).locator('[data-test-id="chat-view-project"]')
  await expect(card).toBeVisible({ timeout: 20000 })
  await expect(card.locator('[data-test-id="chat-view-version"]')).toHaveText('Version 2 · Draft')
  await expect(card.locator('[data-test-id="chat-view-stage-mark-setup"]')).toHaveAttribute(
    'data-state',
    'done',
  )
  await expect(card.locator('[data-test-id="chat-view-stage-mark-comply"]')).toHaveAttribute(
    'data-state',
    'off',
  )
  await expect(card.locator('[data-test-id="chat-view-next"]')).toContainText(
    'Policies and Risk · No risk scenario yet',
  )
  await expect(card.locator('[data-test-id="chat-view-stage-build"]')).toContainText(
    'Changed since requested',
  )
  await expect(card.locator('[data-test-id="chat-view-ready"]')).toHaveText(
    'Not ready to publish · 0 of 4 gates signed',
  )
  await expect(card).not.toContainText('system_project_')

  await page.reload()
  await expect(reply(page).locator('[data-test-id="chat-view-project"]')).toBeVisible({
    timeout: 20000,
  })
})

test('a looked-up saved chart is drawn titled by its name, with a table and its editor', async ({
  page,
}) => {
  await serveConversation(page, chartCheck)
  await page.goto('/assistant')

  const view = reply(page).locator('[data-test-id="chat-view-report"]')
  await expect(view).toBeVisible({ timeout: 20000 })
  await expect(view).toContainText('Pipeline by stage')
  await expect(view).toContainText('Chart')
  await expect(view).not.toContainText('Opportunities')
  await expect(view.locator('[data-test-id="chat-view-chart"] canvas')).toBeVisible()
  await expect(view.locator('[data-test-id="chat-view-open-chart"]')).toHaveAttribute(
    'href',
    '/compose/namespace/crm/admin/charts/9/edit',
  )

  await view.locator('[data-test-id="chat-view-mode-table"]').click()
  await expect(view.locator('tbody tr').first()).toContainText('Negotiation')
  await expect(view.locator('tbody tr').first()).toContainText('185,000')
})

test('records holding a location open on a map that switches to a table', async ({ page }) => {
  // Blank tiles: the map is checked, not OpenStreetMap.
  await page.route(/tile\.openstreetmap\.org/, route =>
    route.fulfill({
      contentType: 'image/png',
      body: Buffer.from(
        'iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mNkYAAAAAYAAjCB0C8AAAAASUVORK5CYII=',
        'base64',
      ),
    }),
  )
  await serveConversation(page, mapCheck)
  await page.goto('/assistant')

  const view = reply(page).locator('[data-test-id="chat-view-table"]')
  const map = view.locator('[data-test-id="chat-view-map"]')
  // 7 points, each drawn on the map's three copies of the world
  await expect(map.locator('.leaflet-marker-icon')).toHaveCount(21, { timeout: 20000 })
  await expect(view.locator('[data-test-id="chat-view-map-legend"]')).toHaveText(/Open\s*Waiting/)
  await expect(view.locator('[data-test-id="chat-view-source"]')).toContainText(
    '8 records · 1 without a location',
  )

  await view.locator('[data-test-id="chat-view-mode-table"]').click()
  await expect(map).toHaveCount(0)
  await expect(view.locator('tbody')).toContainText('45.7097, 13.873')
  await expect(view.locator('tbody')).not.toContainText('coordinates')

  await page.reload()
  await expect(
    reply(page).locator('[data-test-id="chat-view-map"] .leaflet-marker-icon'),
  ).toHaveCount(21, { timeout: 20000 })
})

test('a run trace draws each step with the error under the one that failed', async ({ page }) => {
  await serveConversation(page, traceCheck)
  await page.goto('/assistant')

  const card = reply(page).locator('[data-test-id="chat-view-run"]')
  await expect(card).toBeVisible({ timeout: 20000 })
  await expect(card.locator('[data-test-id="chat-view-run-status"]')).toHaveText('Failed')
  const steps = card.locator('[data-test-id="chat-view-run-step"]')
  await expect(steps).toHaveCount(3)
  await expect(steps.nth(0)).toContainText('Started by Dev Agent')
  await expect(steps.nth(2)).toHaveAttribute('data-state', 'failed')
  await expect(steps.nth(2).locator('[data-test-id="chat-view-run-error"]')).toHaveText(runError)
  await expect(card).toContainText('Open TAQ')

  await page.reload()
  await expect(reply(page).locator('[data-test-id="chat-view-run"]')).toBeVisible({
    timeout: 20000,
  })
})

// A record update the agent stops to ask about, previewed by the server.
const pausedUpdate = {
  conversationID: CONV,
  output: '',
  status: 'awaiting_approval',
  pendingApproval: {
    tool: 'compose_record_update',
    title: 'Update record',
    risk: 'write',
    preview: {
      module: { name: 'Opportunities' },
      title: 'Brightline — POS refresh',
      fields: [
        {
          name: 'stage',
          label: 'Stage',
          kind: 'Select',
          options: [
            { value: 'proposal', text: 'Proposal' },
            { value: 'negotiation', text: 'Negotiation' },
          ],
        },
        { name: 'amount', label: 'Amount', kind: 'Number' },
        { name: 'probability', label: 'Probability', kind: 'Number' },
        { name: 'account', label: 'Account', kind: 'Record' },
        { name: 'owner', label: 'Owner', kind: 'User' },
      ],
      now: { stage: 'proposal', amount: '92000', probability: '45', account: '11', owner: '21' },
      after: {
        stage: 'negotiation',
        amount: '87400',
        probability: '60',
        account: '12',
        owner: '99',
      },
      refs: { '11': 'Brightline Retail', '12': 'Brightline Group', '21': 'Maja Novak' },
      references: {
        '11': { url: '/compose/namespace/crm/admin/modules/2/records/11' },
        '12': { url: '/compose/namespace/crm/admin/modules/2/records/12' },
        '21': {},
      },
      unchanged: 4,
    },
  },
}

test('the permission card shows what a record update would change', async ({ page }) => {
  await serveConversation(page)
  await page.route(/\/api\/system\/agents\/[^/]+\/exec-stream$/, route =>
    route.fulfill({
      status: 200,
      headers: { 'Content-Type': 'text/event-stream' },
      body: `event: done\ndata: ${JSON.stringify(pausedUpdate)}\n\n`,
    }),
  )
  await page.route(/\/api\/system\/agents\/[^/]+\/exec$/, route =>
    route.fulfill({ status: 200, json: { response: pausedUpdate } }),
  )
  await page.goto('/assistant')

  const assistant = page.locator('[data-test-id="assistant"]')
  await expect(reply(page)).toBeVisible({ timeout: 20000 })
  await assistant
    .locator('textarea')
    .fill('Move Brightline to Negotiation at 87,400, probability 60.')
  await assistant.locator('[data-testid="chat-composer-send"]').click()

  const card = page.locator('[data-testid="agent-approval"]')
  await expect(card).toBeVisible({ timeout: 20000 })
  await expect(card.locator('[data-testid="agent-approval-body"]')).toHaveText(
    'The agent wants to update Brightline — POS refresh in Opportunities. It has not run yet.',
  )
  const rows = card.locator('[data-test-id="chat-view-change-row"]')
  await expect(rows).toHaveCount(4)
  await expect(rows.nth(0)).toContainText('Stage')
  await expect(rows.nth(0).locator('[data-test-id="chat-view-change-now"]')).toHaveText('Proposal')
  await expect(rows.nth(0).locator('[data-test-id="chat-view-change-after"]')).toHaveText(
    'Negotiation',
  )
  await expect(rows.nth(1).locator('[data-test-id="chat-view-change-after"]')).toHaveText('87,400')
  await expect(card.locator('[data-test-id="chat-view-change-summary"]')).toContainText(
    '5 fields change. The other 4 stay as they are.',
  )
  await card.locator('[data-test-id="chat-view-change-more"]').click()
  await expect(rows).toHaveCount(5)

  // The Account and Owner as compact chips: the new account opens, the
  // person the reader cannot see is named by kind, never by ID.
  const account = rows.nth(3)
  await expect(account.locator('[data-test-id="chat-view-change-now"]')).toHaveText(
    'Brightline Retail',
  )
  await expect(
    account.locator('[data-test-id="chat-view-change-after"] a.link-chip'),
  ).toHaveAttribute('href', '/compose/namespace/crm/admin/modules/2/records/12')
  const owner = rows.nth(4)
  await expect(owner.locator('[data-test-id="chat-view-change-now"]')).toHaveText('Maja Novak')
  await expect(
    owner.locator('[data-test-id="chat-view-change-after"] .link-chip-muted'),
  ).toHaveText('Person')
  await expect(card.locator('[data-testid="agent-approval-tool"]')).toContainText('Update record')
})

// A deal's Account and Owner as a lookup returns them: named by refs, linked
// and given a status by the view's references; owner 99 is a person the
// reader may not see.
const ACCOUNT_LINK = '/compose/namespace/crm/admin/modules/2/records/11'
const refsConversation = (agentID: string) => {
  const refFields = [
    fields[0],
    { name: 'account', label: 'Account', kind: 'Record' },
    { name: 'owner', label: 'Owner', kind: 'User' },
  ]
  const deal = (recordID: string, name: string, account: string, owner: string) => ({
    recordID,
    values: [
      { name: 'name', value: name },
      { name: 'account', value: account },
      { name: 'owner', value: owner },
    ],
  })
  const refs = { '11': 'Northwind Freight', '21': 'Maja Novak' }
  const data = {
    ...lookupData,
    fields: refFields,
    links: { '1': RECORD_LINK, '2': RECORD_LINK },
    references: {
      '11': {
        url: ACCOUNT_LINK,
        status: 'Active',
        statusStyle: { backgroundColor: '#e3f4ee', textColor: '#2f8f72' },
      },
      '21': {},
    },
  }
  const lookups = [
    [deal('1', 'Fleet renewal', '11', '21'), deal('2', 'Clinic rollout', '11', '99')],
    [deal('1', 'Fleet renewal', '11', '21')],
  ]
  return {
    aiConversationID: CONV,
    agentID,
    title: 'Open deals',
    createdAt: '2026-12-01T10:00:00Z',
    updatedAt: '2026-12-01T10:00:10Z',
    messages: [
      { role: 'user', content: 'Who are my deals with?', createdAt: '2026-12-01T10:00:00Z' },
      {
        role: 'assistant',
        content: '',
        toolCalls: lookups.map((_, i) => ({
          callID: `r${i}`,
          name: 'compose_record_lookup',
          data: '{}',
        })),
      },
      ...lookups.map((records, i) => ({
        role: 'tool',
        toolResults: [
          {
            callID: `r${i}`,
            data: JSON.stringify({ records, refs }),
            view: { resource: LOOKUP, data },
          },
        ],
      })),
      { role: 'assistant', content: 'Both are with Northwind.', createdAt: '2026-12-01T10:00:10Z' },
    ],
  }
}

test('Record and User values are chips that open what they name', async ({ page }) => {
  await serveConversation(page, refsConversation)
  await page.goto('/assistant')

  const views = reply(page).locator('[data-test-id="chat-views"]')
  await expect(views).toBeVisible({ timeout: 20000 })

  // The card: the account as the reply's chip with its status, the owner
  // as a chip that is not a link.
  const card = views.locator('[data-test-id="chat-view-record"]')
  const account = card.locator('a[data-kind="compose:record"]')
  await expect(account).toContainText('Northwind Freight')
  await expect(account.locator('[data-testid="link-chip-status"]')).toHaveText('Active')
  await expect(card.locator('span[data-kind="system:user"]')).toHaveText('Maja Novak')

  // The table: compact chips without a status; a person the reader cannot
  // see names their kind, never their ID.
  const table = views.locator('[data-test-id="chat-view-table"]')
  await expect(table.locator('.link-chip-compact').first()).toBeVisible()
  await expect(table.locator('[data-testid="link-chip-status"]')).toHaveCount(0)
  await expect(table.locator('.link-chip-muted')).toHaveText('Person')
  await expect(table).not.toContainText('99')

  // A chip opens the account, and only it: not the deal its row opens.
  const opened: string[] = []
  page.on('popup', p => opened.push(new URL(p.url()).pathname))
  await table.locator('a[data-kind="compose:record"]').first().click()
  await expect.poll(() => opened.length).toBeGreaterThan(0)
  await page.waitForTimeout(1000)
  expect(opened).toEqual([ACCOUNT_LINK])
})

// A report grouped by Account as a table: 11 opens, 12 the reader may read
// but open nowhere, 519 they may not read, and an empty group.
const reportRefsConversation = (agentID: string) => ({
  aiConversationID: CONV,
  agentID,
  title: 'Pipeline by account',
  createdAt: '2026-12-01T10:00:00Z',
  updatedAt: '2026-12-01T10:00:10Z',
  messages: [
    { role: 'user', content: 'Deals by account, as a table', createdAt: '2026-12-01T10:00:00Z' },
    {
      role: 'assistant',
      content: '',
      toolCalls: [{ callID: 'p0', name: 'compose_record_report', data: '{}' }],
    },
    {
      role: 'tool',
      toolResults: [
        {
          callID: 'p0',
          data: JSON.stringify({
            rows: [
              { dimension_0: '11', count: 4 },
              { dimension_0: '12', count: 3 },
              { dimension_0: '519', count: 1 },
              { dimension_0: '', count: 1 },
            ],
            refs: { '11': 'Northwind Freight', '12': 'Sava Health' },
          }),
          view: {
            resource: REPORT,
            data: {
              module: { name: 'Opportunities' },
              dimension: { name: 'account', label: 'Account', kind: 'Record' },
              metrics: [],
              display: 'table',
              references: { '11': { url: ACCOUNT_LINK }, '12': {} },
            },
          },
        },
      ],
    },
    { role: 'assistant', content: 'Northwind leads.', createdAt: '2026-12-01T10:00:10Z' },
  ],
})

test('a report grouped by a Record field names its groups as chips', async ({ page }) => {
  await serveConversation(page, reportRefsConversation)
  await page.goto('/assistant')

  const view = reply(page).locator('[data-test-id="chat-view-report"]')
  await expect(view).toBeVisible({ timeout: 20000 })
  const chips = view.locator('tbody .link-chip-compact')
  await expect(chips).toHaveText(['Northwind Freight', 'Sava Health', 'Record'])
  await expect(view.locator('tbody span[data-kind="compose:record"]').first()).toHaveText(
    'Sava Health',
  )
  await expect(view.locator('.link-chip-muted')).toHaveText('Record')
  await expect(view.locator('tbody')).not.toContainText('519')

  const opened: string[] = []
  page.on('popup', p => opened.push(new URL(p.url()).pathname))
  await view.locator('tbody a[data-kind="compose:record"]').click()
  await expect.poll(() => opened).toEqual([ACCOUNT_LINK])
})

// Headline figures three ways: totals, a tile per group, five by month.
const amount = { key: 'sum_amount', field: 'amount', aggregate: 'SUM', label: 'Amount' }
const tileMetrics = [
  amount,
  { key: 'count' },
  { key: 'avg_amount', field: 'amount', aggregate: 'AVG', label: 'Amount' },
]
const fiveMetrics = [
  ...tileMetrics,
  { key: 'max_amount', field: 'amount', aggregate: 'MAX', label: 'Amount' },
  { key: 'min_amount', field: 'amount', aggregate: 'MIN', label: 'Amount' },
]
const figure = (count: number, sum: number) => ({
  count,
  sum_amount: sum,
  avg_amount: sum / count,
  max_amount: sum / 2,
  min_amount: sum / 8,
})
const tileCalls = [
  {
    data: { rows: [figure(38, 1284500)], units: { amount: { prefix: '€' } } },
    metrics: tileMetrics,
  },
  {
    data: {
      rows: [
        { dimension_0: 'neg', ...figure(4, 184000) },
        { dimension_0: 'won', ...figure(3, 96500) },
        { dimension_0: 'lost', ...figure(1, 18200) },
      ],
      units: { amount: { prefix: '€' } },
    },
    metrics: tileMetrics,
    dimension: fields[1],
  },
  {
    data: {
      rows: [
        { dimension_0: '2026-09-01', ...figure(7, 251000) },
        { dimension_0: '2026-10-01', ...figure(5, 162300) },
        { dimension_0: '2026-11-01', ...figure(8, 298400) },
      ],
      units: { amount: { prefix: '€' } },
    },
    metrics: fiveMetrics,
    dimension: { name: 'closeDate', label: 'Close date', kind: 'DateTime' },
    bucket: 'MONTH',
  },
]
const figures = (agentID: string) => ({
  aiConversationID: CONV,
  agentID,
  title: 'Pipeline figures',
  createdAt: '2026-12-04T10:00:00Z',
  updatedAt: '2026-12-04T10:00:10Z',
  messages: [
    { role: 'user', content: 'Pipeline figures', createdAt: '2026-12-04T10:00:00Z' },
    {
      role: 'assistant',
      content: '',
      toolCalls: tileCalls.map((_, i) => ({
        callID: `t${i}`,
        name: 'compose_record_report',
        data: '{}',
      })),
    },
    ...tileCalls.map(({ data, ...view }, i) => ({
      role: 'tool',
      toolResults: [
        {
          callID: `t${i}`,
          data: JSON.stringify(data),
          view: {
            resource: REPORT,
            data: { module: { name: 'Opportunities' }, display: 'metrics', ...view },
          },
        },
      ],
    })),
    { role: 'assistant', content: 'November closed highest.', createdAt: '2026-12-04T10:00:10Z' },
  ],
})

test('headline figures fill their rows, one tile to a row in a narrow reply', async ({ page }) => {
  await serveConversation(page, figures)
  await page.goto('/assistant')

  const views = reply(page).locator('[data-test-id="chat-views"]')
  const grids = views.locator('[data-test-id="metric-tiles"]')
  await expect(grids).toHaveCount(3, { timeout: 20000 })

  // Each tile's box against its grid's.
  const boxes = () =>
    grids.evaluateAll(els =>
      els.map(g => {
        const r = g.getBoundingClientRect()
        return {
          left: r.left,
          right: r.right,
          tiles: [...g.querySelectorAll('[data-test-id="metric-tile"]')].map(t => {
            const b = t.getBoundingClientRect()
            return { left: b.left, right: b.right, top: b.top }
          }),
        }
      }),
    )

  // Wide: three share a row; five are three and two, the two filling theirs.
  const [totals, groups, five] = await boxes()
  for (const g of [totals, groups]) {
    expect(new Set(g.tiles.map(t => Math.round(t.top))).size).toBe(1)
    expect(g.tiles[2].right).toBeCloseTo(g.right, 0)
  }
  expect(five.tiles[3].top).toBeGreaterThan(five.tiles[2].top)
  expect(five.tiles[3].left).toBeCloseTo(five.left, 0)
  expect(five.tiles[4].right).toBeCloseTo(five.right, 0)

  // A phone-width reply: every tile spans its grid.
  await views.evaluate(el => (el.style.width = '400px'))
  for (const g of await boxes())
    for (const t of g.tiles) {
      expect(t.left).toBeCloseTo(g.left, 0)
      expect(t.right).toBeCloseTo(g.right, 0)
    }
})
