import { describe, it, expect, vi, beforeAll, beforeEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createPinia } from 'pinia'
import { reactive, ref } from 'vue'
import PrimeVue from 'primevue/config'
import ConfirmationService from 'primevue/confirmationservice'

// The agent editor's Build / Run split: the rail groups, the platform rules
// (absent is on, only false is stored), opening clean, and the Deployment
// table read from the agent's usage.

const route = reactive({ name: 'agentic.edit', params: { agentID: '7' }, query: {} })

vi.mock('vue-router', () => ({
  RouterLink: {
    name: 'RouterLink',
    props: ['to'],
    template: '<a :data-to="JSON.stringify(to)"><slot /></a>',
  },
  useRoute: () => route,
  useRouter: () => ({
    push: vi.fn(),
    replace: vi.fn(),
    resolve: () => ({ href: '#' }),
    hasRoute: () => true,
  }),
  onBeforeRouteLeave: () => {},
  onBeforeRouteUpdate: () => {},
}))

vi.mock('vue-i18n', async importOriginal => ({
  ...(await importOriginal()),
  useI18n: () => ({ t: k => k, te: () => true }),
}))

// The draft the editor guards, and the guard itself, so a test can read both.
const guard = { draft: null, isDirty: null }

const stub = name => ({ name, inheritAttrs: false, template: '<div />' })

vi.mock('@planetcrust/human-vue', async importOriginal => {
  const orig = await importOriginal()
  return {
    ...orig,
    useAgentScreen: () => {},
    useAgentStore: () => ({ updateInList: vi.fn(), removeFromList: vi.fn() }),
    useRBACStore: () => ({ can: () => true }),
    useModuleStore: () => ({ loadFor: async () => [] }),
    useHistoryBack: () => vi.fn(),
    usePresence: () => ({ others: ref([]), count: ref(0) }),
    useDraftGuard: options => {
      const g = orig.useDraftGuard(options)
      guard.draft = options.draft
      guard.isDirty = g.isDirty
      return g
    },
    useSaveConflict: ({ save }) => ({
      run: () => save(undefined),
      overwrite: () => save(undefined),
      reload: vi.fn(),
      keepEditing: vi.fn(),
      open: ref(false),
      conflict: ref(null),
      busy: ref(false),
    }),
    components: {
      ...orig.components,
      CInputLLM: stub('CInputLLM'),
      CInputModel: stub('CInputModel'),
      CInputKnowledgeBase: stub('CInputKnowledgeBase'),
      CInputRole: stub('CInputRole'),
      CInputUser: stub('CInputUser'),
      CInputNamespace: stub('CInputNamespace'),
      CInputLabel: stub('CInputLabel'),
      CInputDelete: stub('CInputDelete'),
      CResourceList: stub('CResourceList'),
      CSaveConflictDialog: stub('CSaveConflictDialog'),
    },
  }
})

const { PrimeVueComponentsPlugin } = await import('@planetcrust/human-vue')
const { default: Editor } = await import('./Editor.vue')

beforeAll(() => {
  window.matchMedia = q => ({
    matches: false,
    media: q,
    onchange: null,
    addEventListener() {},
    removeEventListener() {},
    addListener() {},
    removeListener() {},
    dispatchEvent: () => false,
  })
  globalThis.ResizeObserver ??= class {
    observe() {}
    unobserve() {}
    disconnect() {}
  }
})

const agentRecord = (extra = {}) => ({
  agentID: '7',
  handle: 'helper',
  status: 'active',
  meta: {
    short: 'Helper',
    description: 'Answers questions',
    offer: { everyone: false, roles: [], users: [] },
  },
  behavior: { systemPrompt: 'Be brief.', rules: ['Stay on topic'], knowledgeBases: [] },
  execution: {
    model: { llmProviderID: '5', model: 'm', temperature: null },
    limits: { maxIterations: 10, budget: 50000, outputTokens: 500, timeout: '30s' },
  },
  access: { tools: [], allow: [] },
  canUpdateAgent: true,
  canDeleteAgent: true,
  canGrant: false,
  ...extra,
})

const emptyUsage = {
  chatbots: [],
  workflows: [],
  taqs: [],
  pages: [],
}

let api
let automation

const sweep = {
  automationID: '41',
  handle: 'sweep',
  meta: { short: 'Nightly sweep', description: 'Closes stale leads.' },
  triggers: [
    {
      resourceType: 'automation:trigger:agentic',
      inputSchema: [{ name: 'queue', type: 'String', required: true }],
    },
  ],
}

const triage = { workflowID: '31', handle: 'triage', meta: { name: 'Triage' } }

async function mountEditor({
  agent = agentRecord(),
  usage = emptyUsage,
  tools = [],
  taqs = [sweep],
  workflows = [triage],
} = {}) {
  automation = {
    ngAutomationList: vi.fn(async () => ({ set: taqs })),
    workflowList: vi.fn(async () => ({ set: workflows })),
  }
  api = {
    agentRead: vi.fn(async () => agent),
    agentUsage: vi.fn(async () => usage),
    mcpListTools: vi.fn(async () => tools),
    aiConversationList: vi.fn(async () => ({ set: [] })),
  }
  const w = mount(Editor, {
    attachTo: document.body,
    global: {
      plugins: [
        createPinia(),
        [PrimeVue, { unstyled: true }],
        ConfirmationService,
        PrimeVueComponentsPlugin,
      ],
      provide: {
        $SystemAPI: api,
        $AutomationAPI: automation,
        $toast: {
          toastDanger: vi.fn(),
          toastSuccess: vi.fn(),
          toastWarning: vi.fn(),
          toastErrorHandler: () => vi.fn(),
        },
      },
      mocks: { $t: k => k },
      stubs: {
        teleport: true,
        Teleport: true,
        CAgentChat: true,
        AiTrace: true,
        AgentToolDialog: true,
        CPermissionsButton: true,
        RouterLink: (await import('vue-router')).RouterLink,
      },
    },
  })
  await flushPromises()
  await flushPromises()
  return w
}

const ruleCard = (w, key) =>
  w
    .findAllComponents({ name: 'CInputToggleCard' })
    .find(c => c.attributes('data-testid') === `platform-rule-${key}`)

beforeEach(() => {
  route.params = { agentID: '7' }
  guard.draft = null
  guard.isDirty = null
})

describe('Agent editor rail', () => {
  it('lists the sections under Build and Run, and the views under Operate', async () => {
    const w = await mountEditor()
    const groups = w.findAll('[data-editor-sections-group]').map(g => g.text())
    expect(groups).toEqual([
      'agent.editor.groups.build',
      'agent.editor.groups.run',
      'general.editor.operate',
    ])
    const items = w
      .findAll('[data-editor-sections-item]')
      .map(b => b.attributes('data-editor-sections-item'))
    expect(items).toEqual([
      'general',
      'instructions',
      'knowledgeBase',
      'access',
      'execution',
      'safety',
      'inChat',
      'deployment',
    ])
    // The Run heading sits right before the first Run section.
    const run = w.findAll('[data-editor-sections-group]')[1].element
    expect(run.nextElementSibling.getAttribute('data-editor-sections-item')).toBe('execution')
  })

  it('offers the Usage view only to those who can edit the agent', async () => {
    const views = w =>
      w.findAll('[data-editor-sections-view]').map(b => b.attributes('data-editor-sections-view'))

    expect(views(await mountEditor())).toEqual(['exec', 'history', 'usage'])
    expect(views(await mountEditor({ agent: agentRecord({ canUpdateAgent: false }) }))).toEqual([
      'exec',
      'history',
    ])
  })

  it('heads each view with its title and what it shows', async () => {
    const w = await mountEditor()
    for (const [id, key] of [
      ['exec', 'agent.editor.tabs.execDescription'],
      ['history', 'agent.editor.tabs.historyDescription'],
      ['usage', 'agent.tokenUsage.agentDescription'],
    ]) {
      await w.find(`[data-editor-sections-view="${id}"]`).trigger('click')
      await flushPromises()
      const panel = w.find(`[data-editor-sections-view-panel="${id}"]`)
      // History is a list: its own header card names it
      const shown =
        id === 'history'
          ? panel.findComponent({ name: 'CResourceList' }).vm.$attrs.description
          : panel.find('[data-section-part="description"]').text()
      expect(shown).toBe(key)
    }
  })

  it('counts the conversations History lists', async () => {
    const w = await mountEditor()
    api.aiConversationList.mockResolvedValue({
      set: [{ aiConversationID: '1' }, { aiConversationID: '2' }, { aiConversationID: '3' }],
      filter: { total: 3 },
    })
    await w.find('[data-editor-sections-view="history"]').trigger('click')
    await flushPromises()

    expect(api.aiConversationList).toHaveBeenLastCalledWith(
      expect.objectContaining({ agentID: '7', incTotal: true }),
    )
    const list = w.findAllComponents({ name: 'CResourceList' }).at(-1)
    expect(list.vm.$attrs.pagination.total).toBe(3)
  })

  // History's toolbar is the list's own: the period in its header slot, the
  // Filter button in its filter slot and its search, so the console's order
  // holds (period, then Filter, then search).
  it("filters History by period, starter and title in the list's own toolbar", async () => {
    vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout', 'Date'] })
    vi.setSystemTime(new Date('2026-11-20T12:00:00Z'))
    try {
      const w = await mountEditor()
      api.aiConversationStarters = vi.fn(async () => ({
        starters: ['website', '42'],
        websiteUserID: '9',
      }))
      await w.find('[data-editor-sections-view="history"]').trigger('click')
      await flushPromises()

      const list = w.findAllComponents({ name: 'CResourceList' }).at(-1)
      expect(Object.keys(list.vm.$slots)).toEqual(expect.arrayContaining(['header', 'filter']))
      expect(list.vm.$attrs['hide-search']).toBeUndefined()
      expect(list.vm.$attrs.hideSearch).toBeUndefined()
      expect(api.aiConversationStarters).toHaveBeenCalledWith({ agentID: '7' })

      list.vm.$emit('update:filter', { ...list.vm.$attrs.filter, range: '5D' })
      await flushPromises()
      expect(api.aiConversationList).toHaveBeenLastCalledWith(
        expect.objectContaining({ agentID: '7', createdFrom: '2026-11-16T00:00:00.000Z' }),
      )

      list.vm.$emit('update:filter', { ...list.vm.$attrs.filter, startedBy: 'website' })
      await flushPromises()
      expect(api.aiConversationList).toHaveBeenLastCalledWith(
        expect.objectContaining({ startedBy: 'website', createdFrom: '2026-11-16T00:00:00.000Z' }),
      )

      const calls = api.aiConversationList.mock.calls.length
      list.vm.$emit('update:filter', { ...list.vm.$attrs.filter, query: 'lotus' })
      await flushPromises()
      expect(api.aiConversationList.mock.calls.length).toBe(calls)
      vi.advanceTimersByTime(300)
      await flushPromises()
      expect(api.aiConversationList).toHaveBeenLastCalledWith(
        expect.objectContaining({ query: 'lotus', startedBy: 'website' }),
      )

      list.vm.$emit('update:filter', { range: 'any', startedBy: '', query: '' })
      vi.advanceTimersByTime(300)
      await flushPromises()
      const last = api.aiConversationList.mock.calls.at(-1)[0]
      expect(last).not.toHaveProperty('createdFrom')
      expect(last).not.toHaveProperty('startedBy')
      expect(last).not.toHaveProperty('query')
    } finally {
      vi.useRealTimers()
    }
  })

  // A slower answer to an earlier filter never replaces a later one's rows.
  it("keeps History's rows from the latest filter when answers arrive out of order", async () => {
    const w = await mountEditor()
    await w.find('[data-editor-sections-view="history"]').trigger('click')
    await flushPromises()

    const answers = []
    api.aiConversationList = vi.fn(() => new Promise(resolve => answers.push(resolve)))
    const list = w.findAllComponents({ name: 'CResourceList' }).at(-1)
    list.vm.$emit('update:filter', { ...list.vm.$attrs.filter, range: '1D' })
    list.vm.$emit('update:filter', { ...list.vm.$attrs.filter, range: '1M' })
    await flushPromises()
    expect(answers).toHaveLength(2)

    answers[1]({ set: [{ aiConversationID: 'month' }] })
    await flushPromises()
    answers[0]({ set: [{ aiConversationID: 'day' }] })
    await flushPromises()

    const shown = w.findAllComponents({ name: 'CResourceList' }).at(-1).vm.$attrs.items
    expect(shown.map(c => c.aiConversationID)).toEqual(['month'])
  })

  // The list itself says which starter is the public chat's, so its rows read
  // as website visitors even when the starters call fails.
  it('labels website visitors from the list, without the starters call', async () => {
    const w = await mountEditor()
    api.aiConversationStarters = vi.fn(async () => {
      throw new Error('down')
    })
    api.aiConversationList.mockResolvedValue({
      set: [{ aiConversationID: '1', createdBy: '9' }],
      websiteUserID: '9',
    })
    await w.find('[data-editor-sections-view="history"]').trigger('click')
    await flushPromises()

    const s = w.vm.$.setupState
    expect(s.isWebsiteStarter('9')).toBe(true)
    expect(s.isWebsiteStarter('42')).toBe(false)
  })

  it('puts the built-in notice above the editor, not under it', async () => {
    const w = await mountEditor({
      agent: agentRecord({ meta: { short: 'Helper', system: true } }),
    })
    const html = w.html()
    const at = html.indexOf('agent.editor.builtIn')
    expect(at).toBeGreaterThan(-1)
    expect(at).toBeLessThan(html.indexOf('data-editor-sections'))
  })

  it('says above the editor why the agent cannot run, and marks the sections that fix it', async () => {
    const w = await mountEditor({
      agent: agentRecord({
        problems: [
          { code: 'model_unavailable', provider: 'Mistral AI', model: 'm-1' },
          { code: 'namespace_gone', namespaceID: '8' },
        ],
      }),
    })
    const notice = w.find('[data-testid="agent-problems"]')
    expect(notice.exists()).toBe(true)
    expect(w.html().indexOf('data-testid="agent-problems"')).toBeLessThan(
      w.html().indexOf('data-editor-sections'),
    )
    expect(notice.find('[data-testid="agent-problem-model_unavailable"]').text()).toContain(
      'agent.editor.problems.codes.model_unavailable',
    )
    expect(notice.find('[data-testid="agent-problem-fix-execution"]').exists()).toBe(true)
    expect(notice.find('[data-testid="agent-problem-fix-access"]').exists()).toBe(true)

    const marked = w
      .findAll('[data-editor-sections-item]')
      .filter(b => b.find('[data-editor-sections-attention]').exists())
      .map(b => b.attributes('data-editor-sections-item'))
    expect(marked.sort()).toEqual(['access', 'execution'])
  })

  it("lets an admin set a built-in agent's rules and limits, not its name, prompt or platform rules", async () => {
    const w = await mountEditor({
      agent: agentRecord({ meta: { short: 'Helper', system: true } }),
    })
    const disabled = sel => {
      const el = w.find(sel).element
      return (el.matches('input, textarea, button') ? el : el.querySelector('input')).disabled
    }
    expect(disabled('input#name')).toBe(true)
    expect(disabled('textarea#systemPrompt')).toBe(true)
    expect(w.find('[data-testid="platform-rule-confirmDeletes"]').classes()).toContain(
      'cursor-not-allowed',
    )
    expect(disabled('#maxIterations')).toBe(false)
    expect(w.find('#budget [role="combobox"]').attributes('aria-disabled')).not.toBe('true')
    const addRule = w
      .findAll('[data-editor-section="instructions"] button')
      .find(b => b.text().includes('general.label.add'))
    expect(addRule.element.disabled).toBe(false)
  })

  it("puts the brand chip beside a built-in agent's name in the topbar, and only there", async () => {
    const builtIn = await mountEditor({
      agent: agentRecord({ meta: { short: 'Helper', system: true } }),
    })
    const chip = builtIn.find('[data-testid="agent-builtin"]')
    expect(chip.exists()).toBe(true)
    expect(chip.text()).toBe('agent.list.builtIn')
    expect(chip.classes()).toContain('bg-primary/10')
    const own = await mountEditor()
    expect(own.find('[data-testid="agent-builtin"]').exists()).toBe(false)
  })

  it('says nothing and marks nothing for an agent that can run', async () => {
    const w = await mountEditor()
    expect(w.find('[data-testid="agent-problems"]').exists()).toBe(false)
    expect(w.find('[data-editor-sections-attention]').exists()).toBe(false)
  })

  it('keeps the name and the Active switch in the General card, not the header', async () => {
    const w = await mountEditor()
    const toolbar = w.find('[data-editor-sections-toolbar]')
    expect(toolbar.find('input#name').exists()).toBe(false)
    expect(toolbar.find('[data-testid="agent-status"]').exists()).toBe(false)

    const general = w.find('[data-editor-section="general"]')
    expect(general.find('input#name').element.value).toBe('Helper')
    const status = w
      .findAllComponents({ name: 'CInputToggleCard' })
      .find(c => c.attributes('data-testid') === 'agent-status')
    expect(general.element.contains(status.element)).toBe(true)
    expect(status.props('modelValue')).toBe(true)

    status.vm.$emit('update:modelValue', false)
    await flushPromises()
    expect(status.props('modelValue')).toBe(false)
    expect(guard.draft.value.status).toBe('inactive')
  })
})

describe('Platform rules', () => {
  it('opens with every rule on and the draft untouched', async () => {
    const w = await mountEditor()
    for (const key of ['grounding', 'citations', 'confirmDeletes']) {
      expect(ruleCard(w, key).props('modelValue')).toBe(true)
    }
    expect(guard.draft.value.behavior.platformRules).toEqual({})
    expect(guard.isDirty()).toBe(false)
  })

  it('stores false for a rule turned off, and removes the key when turned back on', async () => {
    const w = await mountEditor()

    ruleCard(w, 'citations').vm.$emit('update:modelValue', false)
    await flushPromises()
    expect(guard.draft.value.behavior.platformRules).toEqual({ citations: false })
    expect(ruleCard(w, 'citations').props('modelValue')).toBe(false)
    expect(guard.isDirty()).toBe(true)

    ruleCard(w, 'citations').vm.$emit('update:modelValue', true)
    await flushPromises()
    expect(guard.draft.value.behavior.platformRules).toEqual({})
    expect('citations' in guard.draft.value.behavior.platformRules).toBe(false)
    expect(ruleCard(w, 'citations').props('modelValue')).toBe(true)
    expect(guard.isDirty()).toBe(false)
  })

  it('shows a rule the agent stores false for as off, leaving the rest on', async () => {
    const agent = agentRecord()
    agent.behavior.platformRules = { grounding: false }
    const w = await mountEditor({ agent })
    expect(ruleCard(w, 'grounding').props('modelValue')).toBe(false)
    expect(ruleCard(w, 'citations').props('modelValue')).toBe(true)
    expect(guard.isDirty()).toBe(false)
  })
})

const showCard = (w, id) =>
  w
    .findAllComponents({ name: 'CInputToggleCard' })
    .find(c => c.attributes('data-testid') === `agent-show-${id}`)

describe('What the chat shows', () => {
  it('opens with thinking and tool usage on and the draft untouched', async () => {
    const w = await mountEditor()
    expect(showCard(w, 'thinking').props('modelValue')).toBe(true)
    expect(showCard(w, 'tool-usage').props('modelValue')).toBe(true)
    expect(guard.isDirty()).toBe(false)
  })

  it('keeps the switches in the In chat section, not in Deployment', async () => {
    const w = await mountEditor()
    for (const id of ['thinking', 'tool-usage', 'views']) {
      expect(w.find(`#section-inChat [data-testid="agent-show-${id}"]`).exists()).toBe(true)
      expect(w.find(`#section-deployment [data-testid="agent-show-${id}"]`).exists()).toBe(false)
    }
  })

  it('stores each switch on its own and removes it when turned back on', async () => {
    const w = await mountEditor()

    showCard(w, 'tool-usage').vm.$emit('update:modelValue', false)
    await flushPromises()
    expect(guard.draft.value.meta.hideToolUsage).toBe(true)
    expect('hideReasoning' in guard.draft.value.meta).toBe(false)
    expect(showCard(w, 'thinking').props('modelValue')).toBe(true)
    expect(guard.isDirty()).toBe(true)

    showCard(w, 'thinking').vm.$emit('update:modelValue', false)
    await flushPromises()
    expect(guard.draft.value.meta.hideReasoning).toBe(true)

    showCard(w, 'tool-usage').vm.$emit('update:modelValue', true)
    showCard(w, 'thinking').vm.$emit('update:modelValue', true)
    await flushPromises()
    expect('hideToolUsage' in guard.draft.value.meta).toBe(false)
    expect('hideReasoning' in guard.draft.value.meta).toBe(false)
    expect(guard.isDirty()).toBe(false)
  })

  // TL;DR: an agent can answer in text only; its views switch is stored like
  // the other two.
  it('stores the views switch as hideViews and removes it when turned back on', async () => {
    const w = await mountEditor()

    showCard(w, 'views').vm.$emit('update:modelValue', false)
    await flushPromises()
    expect(guard.draft.value.meta.hideViews).toBe(true)
    expect(showCard(w, 'tool-usage').props('modelValue')).toBe(true)

    showCard(w, 'views').vm.$emit('update:modelValue', true)
    await flushPromises()
    expect('hideViews' in guard.draft.value.meta).toBe(false)
    expect(guard.isDirty()).toBe(false)
  })

  // TL;DR: files are off until switched on, and an off is stored as such, so
  // the shipped Assistant's provisioning leaves it off.
  // Example: an agent never set shows the switch off; on stores true, off
  // stores false.
  it('stores the files switch as acceptFiles, off as false', async () => {
    const w = await mountEditor()
    const card = () =>
      w.find('[data-testid="agent-accept-files"]').findComponent({ name: 'CInputToggleCard' })
    expect(card().props('modelValue')).toBe(false)

    card().vm.$emit('update:modelValue', true)
    await flushPromises()
    expect(guard.draft.value.meta.acceptFiles).toBe(true)
    expect(card().props('modelValue')).toBe(true)

    card().vm.$emit('update:modelValue', false)
    await flushPromises()
    expect(guard.draft.value.meta.acceptFiles).toBe(false)
  })

  // TL;DR: reading scans is off until switched on, and needs files: with
  // files off it is locked and dimmed, says so, and keeps what it stores.
  // Example: an agent that reads scans has files switched off; the card shows
  // off and locked, and switching files back on shows it on again.
  it('stores the scans switch as readScans, locked while files are off', async () => {
    const agent = agentRecord()
    agent.meta.acceptFiles = true
    const w = await mountEditor({ agent })
    const card = () =>
      w.find('[data-testid="agent-read-scans"]').findComponent({ name: 'CInputToggleCard' })
    const files = () =>
      w.find('[data-testid="agent-accept-files"]').findComponent({ name: 'CInputToggleCard' })
    expect(card().props('modelValue')).toBe(false)
    expect(card().props('disabled')).toBe(false)
    expect('readScans' in guard.draft.value.meta).toBe(false)
    expect(guard.isDirty()).toBe(false)

    card().vm.$emit('update:modelValue', true)
    await flushPromises()
    expect(guard.draft.value.meta.readScans).toBe(true)

    files().vm.$emit('update:modelValue', false)
    await flushPromises()
    expect(card().props('modelValue')).toBe(false)
    expect(card().props('disabled')).toBe(true)
    expect(card().props('dim')).toBe(true)
    expect(w.find('[data-testid="agent-read-scans-needs-files"]').text()).toBe(
      'agent.editor.readScans.needsFiles',
    )
    expect(guard.draft.value.meta.readScans).toBe(true)

    files().vm.$emit('update:modelValue', true)
    await flushPromises()
    expect(card().props('modelValue')).toBe(true)
    expect(w.find('[data-testid="agent-read-scans-needs-files"]').exists()).toBe(false)
  })

  it('shows a switch the agent stores as hidden as off', async () => {
    const agent = agentRecord()
    agent.meta.hideToolUsage = true
    const w = await mountEditor({ agent })
    expect(showCard(w, 'tool-usage').props('modelValue')).toBe(false)
    expect(showCard(w, 'thinking').props('modelValue')).toBe(true)
    expect(guard.isDirty()).toBe(false)
  })
})

// One of the Deployment's offer choices, by its input id.
const offerChoices = (w, inputId) =>
  w
    .find('[data-testid="agent-offer"]')
    .findAllComponents({ name: 'CInputChoices' })
    .find(c => c.props('inputId') === inputId)

describe('Deployment', () => {
  it('lists every surface that uses the agent, each linking to its editor', async () => {
    const w = await mountEditor({
      usage: {
        chatbots: [{ chatbotID: '21', name: 'Website bot', scenarios: ['Returns', 'Billing'] }],
        workflows: [{ workflowID: '31', name: 'Triage' }],
        taqs: [{ taqID: '41', name: 'Nightly sweep' }],
        pages: [{ pageID: '51', namespaceID: '61', title: 'Help desk' }],
      },
    })
    expect(api.agentUsage).toHaveBeenCalledWith({ agentID: '7' })

    const rows = w.findAll('[data-testid="usage"] li')
    expect(rows.map(r => r.attributes('data-testid'))).toEqual([
      'usage-chatbot',
      'usage-workflow',
      'usage-taq',
      'usage-page',
    ])
    expect(rows.map(r => r.findComponent({ name: 'CTypeChip' }).text())).toEqual([
      'agent.editor.deployment.kinds.chatbot',
      'agent.editor.deployment.kinds.workflow',
      'agent.editor.deployment.kinds.taq',
      'agent.editor.deployment.kinds.page',
    ])
    expect(rows.map(r => r.find('a').text())).toEqual([
      'Website bot',
      'Triage',
      'Nightly sweep',
      'Help desk',
    ])
    expect(JSON.parse(rows[0].find('a').attributes('data-to'))).toEqual({
      name: 'chatbot.edit',
      params: { chatbotID: '21' },
    })
    expect(JSON.parse(rows[3].find('a').attributes('data-to'))).toEqual({
      name: 'admin.pages.builder',
      params: { slug: '61', pageID: '51' },
    })
    expect(rows[0].text()).toContain('agent.editor.deployment.scenarios')
  })

  it('offers to everyone or to the roles and people chosen, keeping the lists across a switch', async () => {
    const agent = agentRecord({
      meta: { short: 'Helper', offer: { everyone: false, roles: ['11'], users: ['12'] } },
    })
    const w = await mountEditor({ agent })
    const choices = offerChoices(w, 'offerMode')
    expect(choices.props('modelValue')).toBe('chosen')
    expect(w.find('[data-testid="agent-offer-chosen"]').exists()).toBe(true)
    expect(guard.isDirty()).toBe(false)

    choices.vm.$emit('update:modelValue', 'everyone')
    await flushPromises()
    expect(w.find('[data-testid="agent-offer-chosen"]').exists()).toBe(false)
    expect(guard.isDirty()).toBe(true)

    choices.vm.$emit('update:modelValue', 'chosen')
    await flushPromises()
    const roles = w.findComponent({ name: 'CInputRole' })
    const users = w.findComponent({ name: 'CInputUser' })
    expect(roles.vm.$attrs.modelValue).toEqual(['11'])
    expect(users.vm.$attrs.modelValue).toEqual(['12'])
  })

  it('offers in both places until one is unticked, stored as the places it is left out of', async () => {
    const agent = agentRecord({ meta: { short: 'Helper', offer: { everyone: true } } })
    const w = await mountEditor({ agent })
    const places = offerChoices(w, 'offerPlaces')
    expect(places.props('modelValue')).toEqual(['home', 'assistant'])
    expect(guard.isDirty()).toBe(false)

    places.vm.$emit('update:modelValue', ['assistant'])
    await flushPromises()
    expect(places.props('modelValue')).toEqual(['assistant'])
    expect(w.vm.agent.meta.offer.notIn).toEqual(['home'])
    expect(guard.isDirty()).toBe(true)

    places.vm.$emit('update:modelValue', ['assistant', 'home'])
    await flushPromises()
    expect(w.vm.agent.meta.offer).not.toHaveProperty('notIn')
  })

  it('opens an agent left out of Home with only the Assistant ticked, and clean', async () => {
    const agent = agentRecord({
      meta: { short: 'Helper', offer: { everyone: true, notIn: ['home'] } },
    })
    const w = await mountEditor({ agent })
    expect(offerChoices(w, 'offerPlaces').props('modelValue')).toEqual(['assistant'])
    expect(guard.isDirty()).toBe(false)
  })

  it('leaves Used by out when nothing uses the agent, whoever it is offered to', async () => {
    const agent = agentRecord({ meta: { short: 'Helper', offer: { everyone: true } } })
    const w = await mountEditor({ agent })
    expect(api.agentUsage).toHaveBeenCalled()
    expect(w.find('[data-testid="usage"]').exists()).toBe(false)
    expect(w.text()).not.toContain('agent.editor.deployment.label')
  })

  it('asks for no usage while the agent is being created', async () => {
    route.params = {}
    const w = await mountEditor()
    expect(api.agentUsage).not.toHaveBeenCalled()
    expect(w.find('[data-testid="usage"]').exists()).toBe(false)
  })
})

describe('Actions', () => {
  it('offers every readable TAQ and workflow to the tool dialog as its own tool', async () => {
    const w = await mountEditor()
    const dialog = w.findComponent({ name: 'AgentToolDialog' })

    expect(dialog.props('actions')).toEqual([
      {
        name: 'taq_41',
        kind: 'taq',
        title: 'Nightly sweep',
        description: 'Closes stale leads.',
        params: [{ name: 'queue', type: 'String', required: true }],
      },
      { name: 'workflow_31', kind: 'workflow', title: 'Triage', description: '', params: [] },
    ])
    expect(automation.ngAutomationList).toHaveBeenCalledWith({ sort: 'handle ASC' })
  })

  it("offers an agent in a project only that project's automations", async () => {
    await mountEditor({ agent: agentRecord({ projectID: '900' }) })
    expect(automation.ngAutomationList).toHaveBeenLastCalledWith({
      projectID: '900',
      sort: 'handle ASC',
    })
    expect(automation.workflowList).toHaveBeenLastCalledWith({
      projectID: '900',
      sort: 'handle ASC',
    })
  })

  it('counts granted actions as their own row in the readout', async () => {
    const w = await mountEditor({
      agent: agentRecord({
        access: {
          tools: [{ name: 'taq_41', permission: 'always' }, { name: 'workflow_31' }],
          allow: [],
        },
      }),
    })

    const row = w.find('[data-testid="tool-summary-actions"]')
    expect(row.exists()).toBe(true)
    expect(row.text()).toContain('agent.editor.tools.dialog.domain.actions')
    expect(guard.isDirty()).toBe(false)
  })

  it('has no separate TAQ or workflow picker', async () => {
    const w = await mountEditor()
    expect(w.findComponent({ name: 'CInputTAQ' }).exists()).toBe(false)
    expect(w.findComponent({ name: 'CInputWorkflow' }).exists()).toBe(false)
  })
})

// TL;DR: the editor's chat is the Assistant's, offering only this agent, and
// Inspect still shows how each answer was produced.
// Example: an admin testing Helper asked a question and got a streamed answer
// with its steps; Inspect showed the tool it called and the tokens it used.
describe('Chat', () => {
  it('runs the Assistant chat on this agent alone', async () => {
    const w = await mountEditor()
    const chat = w.findComponent({ name: 'CAgentChat' })
    expect(chat.exists()).toBe(true)
    expect(chat.props('allowedAgentIDs')).toEqual(['7'])
  })

  it("shows a turn's decisions in Inspect for the conversation the chat has open", async () => {
    const w = await mountEditor()
    const s = w.vm.$.setupState
    s.agentChatStore.openConversationFromHistory('7', { aiConversationID: 'c1', messages: [] })

    s.onChatTurn({
      agentID: '7',
      conversationID: 'c1',
      prompt: 'Who is blocked?',
      response: {
        decisions: [{ type: 'tool_call' }],
        usage: { inputTokens: 12 },
        systemPrompt: 'Be brief.',
      },
    })
    await flushPromises()

    expect(s.inspected.traceHistory).toEqual([
      expect.objectContaining({ prompt: 'Who is blocked?', decisions: [{ type: 'tool_call' }] }),
    ])
    expect(s.inspected.systemPrompt).toBe('Be brief.')
    expect(s.activeView).toBe('exec')

    s.agentChatStore.startNewConversation('7')
    await flushPromises()
    expect(s.inspected.traceHistory).toEqual([])
  })

  it('opens a History row in the chat', async () => {
    const w = await mountEditor()
    api.aiConversationRead = vi.fn(async () => ({
      aiConversationID: 'c2',
      messages: [{ role: 'user', content: 'Summarise the role' }],
      systemPrompt: 'Be brief.',
    }))
    const s = w.vm.$.setupState
    await s.openHistoryChat({ data: { aiConversationID: 'c2' } })

    expect(s.agentChatStore.getConversation('7').conversationID).toBe('c2')
    expect(s.inspected.systemPrompt).toBe('Be brief.')
  })
})

describe('Provider', () => {
  const unnamed = (extra = {}) =>
    agentRecord({
      execution: { model: { llmProviderID: '0', model: '' }, limits: {} },
      ...extra,
    })
  const shipped = () => unnamed({ meta: { short: 'Helper', system: 'human_assistant' } })

  async function submit(w) {
    api.agentUpdate = vi.fn(async a => a)
    await w.find('form').trigger('submit')
    await flushPromises()
    await flushPromises()
  }

  it('shows the provider the agent names and nothing in its place when it names none', async () => {
    const w = await mountEditor({ agent: shipped() })
    const input = w.findComponent({ name: 'CInputLLM' })
    expect(input.vm.$attrs.modelValue).toBe('0')
    expect(input.vm.$attrs).not.toHaveProperty('resolveSole')
    expect(input.vm.$attrs).not.toHaveProperty('resolve-sole')
    expect(w.findComponent({ name: 'CInputModel' }).vm.$attrs.llmProviderID).toBe('')
  })

  it('refuses to save a shipped agent naming no provider', async () => {
    const w = await mountEditor({ agent: shipped() })
    await submit(w)
    expect(api.agentUpdate).not.toHaveBeenCalled()
    expect(w.text()).toContain('agent.editor.provider.required')
  })

  it('saves a shipped agent naming a provider and no model', async () => {
    const a = shipped()
    a.execution.model.llmProviderID = '5'
    const w = await mountEditor({ agent: a })
    await submit(w)
    expect(api.agentUpdate).toHaveBeenCalledTimes(1)
  })
})
