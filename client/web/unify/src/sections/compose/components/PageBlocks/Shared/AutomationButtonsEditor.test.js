import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'

vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: k => k }) }))

import { compose } from '@planetcrust/human-js'

import AutomationButtonsEditor from './AutomationButtonsEditor.vue'

// What GET /compose/automation/ answers with: one client and one server script
// for compose, and one belonging to another app entirely.
const CONTACT_CONSTRAINTS = [
  { name: 'module', value: ['agent-contact'] },
  { name: 'namespace', value: ['agent-sandbox'] },
]

const SCRIPTS = [
  {
    name: '/client-scripts/compose/agent-sandbox/ContactGreet.js:default',
    label: 'Greet contact (client)',
    description: 'Shows a toast in the browser',
    triggers: [
      {
        eventTypes: ['onManual'],
        resourceTypes: ['compose:record'],
        uiProps: [{ name: 'app', value: 'compose' }],
        constraints: CONTACT_CONSTRAINTS,
      },
    ],
  },
  {
    name: '/server-scripts/agent-sandbox/ContactActivate.js:default',
    label: 'Activate contact (server)',
    triggers: [
      {
        eventTypes: ['onManual'],
        resourceTypes: ['compose:record'],
        uiProps: [{ name: 'app', value: 'compose' }],
        constraints: CONTACT_CONSTRAINTS,
      },
    ],
  },
  {
    name: '/server-scripts/agent-sandbox/RebuildSpace.js:default',
    label: 'Rebuild the space (server)',
    triggers: [
      {
        eventTypes: ['onManual'],
        resourceTypes: ['compose:namespace'],
        uiProps: [{ name: 'app', value: 'compose' }],
      },
    ],
  },
  {
    name: '/client-scripts/admin/UserGreet.js:default',
    label: 'Greet user (client)',
    triggers: [
      {
        eventTypes: ['onManual'],
        resourceTypes: ['system:user'],
        uiProps: [{ name: 'app', value: 'admin' }],
      },
    ],
  },
]

const NAMESPACE = { slug: 'agent-sandbox', name: 'Agent sandbox' }
const CONTACT_MODULE = { handle: 'agent-contact', name: 'Contact' }
const RECORD_PAGE = { pageID: '1', moduleID: '2', isRecordPage: true }
const DASHBOARD_PAGE = { pageID: '3', moduleID: '0', isRecordPage: false }

// A TAQ offering two manual triggers, each its own button.
const TAQS = [
  {
    automationID: '4001',
    handle: 'approve-deal',
    triggers: [
      { handle: 'approve', eventType: 'onManual', resourceType: 'compose:record' },
      { handle: 'reject', eventType: 'onManual', resourceType: 'compose:record' },
    ],
  },
]

const passThrough = { template: '<div><slot /></div>' }
const itemList = { name: 'CFormItemList', props: ['items'], template: '<div />' }

// The list beside the selected button's editor: like CListDetail, it selects
// the first button when nothing is selected yet.
const listDetail = {
  props: ['modelValue', 'selected'],
  emits: ['update:selected'],
  mounted() {
    if (this.selected < 0 && this.modelValue.length) this.$emit('update:selected', 0)
  },
  template: `<div><slot v-if="modelValue[selected]" name="detail" :item="modelValue[selected]" :index="selected" /></div>`,
}

let automationList

// taqPages, when given, answers the TAQ list per page cursor
function mountEditor(
  buttons = [],
  props = {},
  { taqs = [], taqPages, scripts = { set: SCRIPTS } } = {},
) {
  automationList = vi.fn(() => Promise.resolve(scripts))

  return mount(AutomationButtonsEditor, {
    props: { buttons, ...props },
    global: {
      stubs: {
        CFormGroup: passThrough,
        CFormList: passThrough,
        CListDetail: listDetail,
        CFormItemList: itemList,
        CInputExpression: true,
        CExpressionHint: true,
        Tabs: passThrough,
        TabList: passThrough,
        Tab: passThrough,
        TabPanels: passThrough,
        TabPanel: passThrough,
        InputText: true,
        Select: true,
        Button: true,
        Divider: true,
        ProgressSpinner: true,
        Tag: true,
        Message: passThrough,
      },
      directives: { tooltip: {} },
      mocks: { $t: k => k },
      provide: {
        $AutomationAPI: {
          triggerList: () => Promise.resolve({ set: [] }),
          ngAutomationListCancellable: ({ pageCursor = '' } = {}) => ({
            response: () => Promise.resolve(taqPages ? taqPages[pageCursor] : { set: taqs }),
          }),
        },
        $ComposeAPI: { automationList },
      },
    },
  })
}

// The three tabs, in template order
const taqsTab = wrapper => wrapper.findAllComponents(itemList)[0]
const scriptsTab = wrapper => wrapper.findAllComponents(itemList)[2]

beforeEach(() => {
  vi.spyOn(console, 'error').mockImplementation(() => {})
})

describe('AutomationButtonsEditor scripts tab', () => {
  it('lists the manual Corredor scripts this app may offer', async () => {
    const wrapper = mountEditor()
    await flushPromises()

    expect(automationList).toHaveBeenCalledWith({
      eventTypes: ['onManual'],
      excludeInvalid: true,
    })

    expect(scriptsTab(wrapper).props('items')).toEqual([
      {
        script: '/client-scripts/compose/agent-sandbox/ContactGreet.js:default',
        label: 'Greet contact (client)',
        resourceType: 'compose:record',
        description: 'Shows a toast in the browser',
        isScript: true,
        constraints: CONTACT_CONSTRAINTS,
        constraintChips: ['module = agent-contact', 'namespace = agent-sandbox'],
        applies: true,
      },
      {
        script: '/server-scripts/agent-sandbox/ContactActivate.js:default',
        label: 'Activate contact (server)',
        resourceType: 'compose:record',
        description: undefined,
        isScript: true,
        constraints: CONTACT_CONSTRAINTS,
        constraintChips: ['module = agent-contact', 'namespace = agent-sandbox'],
        applies: true,
      },
      {
        script: '/server-scripts/agent-sandbox/RebuildSpace.js:default',
        label: 'Rebuild the space (server)',
        resourceType: 'compose:namespace',
        description: undefined,
        isScript: true,
        constraints: [],
        constraintChips: [],
        applies: true,
      },
    ])
  })

  it('leaves out a script already configured as a button', async () => {
    const wrapper = mountEditor([
      { label: 'Greet', script: '/client-scripts/compose/agent-sandbox/ContactGreet.js:default' },
    ])
    await flushPromises()

    expect(
      scriptsTab(wrapper)
        .props('items')
        .map(i => i.script),
    ).toEqual([
      '/server-scripts/agent-sandbox/ContactActivate.js:default',
      '/server-scripts/agent-sandbox/RebuildSpace.js:default',
    ])
  })

  it('adds the picked script as a button that names it', async () => {
    const wrapper = mountEditor()
    await flushPromises()

    scriptsTab(wrapper).vm.$emit('select', scriptsTab(wrapper).props('items')[0])

    expect(wrapper.emitted('update:buttons')[0][0]).toEqual([
      {
        label: 'Greet contact (client)',
        variant: 'primary',
        resourceType: 'compose:record',
        script: '/client-scripts/compose/agent-sandbox/ContactGreet.js:default',
        scriptType: 'script',
      },
    ])
  })

  it('offers a record-bound script on a record page', async () => {
    const wrapper = mountEditor([], {
      page: RECORD_PAGE,
      namespace: NAMESPACE,
      module: CONTACT_MODULE,
    })
    await flushPromises()

    expect(
      scriptsTab(wrapper)
        .props('items')
        .map(i => i.script),
    ).toEqual([
      '/client-scripts/compose/agent-sandbox/ContactGreet.js:default',
      '/server-scripts/agent-sandbox/ContactActivate.js:default',
      '/server-scripts/agent-sandbox/RebuildSpace.js:default',
    ])
  })

  it('leaves a record-bound script out on a page showing no record', async () => {
    const wrapper = mountEditor([], { page: DASHBOARD_PAGE, namespace: NAMESPACE })
    await flushPromises()

    expect(
      scriptsTab(wrapper)
        .props('items')
        .map(i => i.script),
    ).toEqual(['/server-scripts/agent-sandbox/RebuildSpace.js:default'])
  })

  it('leaves a record-bound script out for a block that hands no record', async () => {
    const wrapper = mountEditor([], {
      page: RECORD_PAGE,
      namespace: NAMESPACE,
      canSupplyRecord: false,
    })
    await flushPromises()

    expect(
      scriptsTab(wrapper)
        .props('items')
        .map(i => i.script),
    ).toEqual(['/server-scripts/agent-sandbox/RebuildSpace.js:default'])
  })

  it('lists a script the page contradicts, and refuses to add it', async () => {
    const wrapper = mountEditor([], {
      page: RECORD_PAGE,
      namespace: NAMESPACE,
      module: { handle: 'agent-deal', name: 'Deal' },
    })
    await flushPromises()

    const items = scriptsTab(wrapper).props('items')

    expect(items.map(i => i.applies)).toEqual([false, false, true])

    scriptsTab(wrapper).vm.$emit('select', items[0])

    expect(wrapper.emitted('update:buttons')).toBeUndefined()
  })

  it('adds a script whose constraints the page satisfies', async () => {
    const wrapper = mountEditor([], {
      page: RECORD_PAGE,
      namespace: NAMESPACE,
      module: CONTACT_MODULE,
    })
    await flushPromises()

    scriptsTab(wrapper).vm.$emit('select', scriptsTab(wrapper).props('items')[0])

    expect(wrapper.emitted('update:buttons')[0][0][0].script).toBe(
      '/client-scripts/compose/agent-sandbox/ContactGreet.js:default',
    )
  })

  it('takes a script list that comes back null as no scripts, without an error', async () => {
    const wrapper = mountEditor([], {}, { scripts: { set: null } })
    await flushPromises()

    expect(console.error).not.toHaveBeenCalled()
    expect(scriptsTab(wrapper).props('items')).toEqual([])
  })

  it('still lists workflows and TAQs when no script can be read', async () => {
    automationList = vi.fn(() => Promise.reject(new Error('no corredor')))

    const wrapper = mount(AutomationButtonsEditor, {
      props: { buttons: [] },
      global: {
        stubs: {
          CFormGroup: passThrough,
          CFormList: passThrough,
          CFormItemList: itemList,
          Tabs: passThrough,
          TabList: passThrough,
          Tab: passThrough,
          TabPanels: passThrough,
          TabPanel: passThrough,
          CInputExpression: true,
          CExpressionHint: true,
          InputText: true,
          Select: true,
          Button: true,
          Divider: true,
          ProgressSpinner: true,
          Tag: true,
        },
        mocks: { $t: k => k },
        provide: {
          $AutomationAPI: {
            triggerList: () => Promise.resolve({ set: [] }),
            ngAutomationListCancellable: () => ({ response: () => Promise.resolve({ set: [] }) }),
          },
          $ComposeAPI: { automationList },
        },
      },
    })
    await flushPromises()

    expect(scriptsTab(wrapper).props('items')).toEqual([])
  })
})

describe('AutomationButtonsEditor visibility condition', () => {
  it('stores the condition on the button and drops it once cleared', async () => {
    const wrapper = mountEditor([{ label: 'Go', workflowID: 'W1', scriptType: 'workflow' }])
    await flushPromises()

    wrapper.vm.updateVisibility(0, 'record.values.status == "draft"')
    expect(wrapper.emitted('update:buttons')[0][0][0].visibility).toEqual({
      expression: 'record.values.status == "draft"',
    })

    await wrapper.setProps({ buttons: wrapper.emitted('update:buttons')[0][0] })
    wrapper.vm.updateVisibility(0, '')
    expect(wrapper.emitted('update:buttons')[1][0][0]).not.toHaveProperty('visibility')
  })
})

// Issues the builder raises against these buttons before it lets the page save.
const buttonIssues = buttons =>
  new compose.PageBlockAutomation({ options: { buttons } })
    .validate()
    .filter(i => i.option.startsWith('buttons.'))

describe('AutomationButtonsEditor placeholder', () => {
  const placeholder = {
    label: 'Dummy',
    variant: 'danger',
    resourceType: 'compose',
    scriptType: 'workflow',
    visibility: { expression: 'user.userID == "1"' },
  }

  it('tells the author the selected button runs nothing yet', async () => {
    const wrapper = mountEditor([placeholder])
    await flushPromises()

    expect(wrapper.text()).toContain('block.automation.unconfiguredButton')
  })

  it('says nothing of the kind for a button that runs something', async () => {
    const wrapper = mountEditor([{ label: 'Go', workflowID: 'W1', scriptType: 'workflow' }])
    await flushPromises()

    expect(wrapper.text()).not.toContain('block.automation.unconfiguredButton')
  })

  it('reads the TAQs past a page holding none the author may read', async () => {
    const wrapper = mountEditor(
      [placeholder],
      {},
      {
        taqPages: {
          '': { set: [], filter: { nextPage: 'past-unreadable' } },
          'past-unreadable': { set: TAQS, filter: {} },
        },
      },
    )
    await flushPromises()

    expect(
      taqsTab(wrapper)
        .props('items')
        .map(i => i.triggerHandle),
    ).toEqual(['approve', 'reject'])
  })

  it('writes the picked TAQ trigger into the selected button that runs nothing', async () => {
    const wrapper = mountEditor([placeholder], {}, { taqs: TAQS })
    await flushPromises()
    expect(buttonIssues([placeholder])).toHaveLength(1)

    const reject = taqsTab(wrapper)
      .props('items')
      .find(i => i.triggerHandle === 'reject')
    taqsTab(wrapper).vm.$emit('select', reject)

    const buttons = wrapper.emitted('update:buttons')[0][0]
    expect(buttons).toEqual([
      {
        label: 'Dummy',
        variant: 'danger',
        visibility: { expression: 'user.userID == "1"' },
        resourceType: 'compose:record',
        automationID: '4001',
        triggerHandle: 'reject',
        scriptType: 'taq',
      },
    ])
    expect(buttonIssues(buttons)).toEqual([])
  })

  it('writes the picked script into the selected button that runs nothing', async () => {
    const wrapper = mountEditor([placeholder])
    await flushPromises()

    scriptsTab(wrapper).vm.$emit('select', scriptsTab(wrapper).props('items')[0])

    expect(wrapper.emitted('update:buttons')[0][0]).toEqual([
      {
        label: 'Dummy',
        variant: 'danger',
        visibility: { expression: 'user.userID == "1"' },
        resourceType: 'compose:record',
        script: '/client-scripts/compose/agent-sandbox/ContactGreet.js:default',
        scriptType: 'script',
      },
    ])
  })

  it('still adds a new button when the selected one runs something', async () => {
    const configured = { label: 'Go', workflowID: 'W1', stepID: '2', scriptType: 'workflow' }
    const wrapper = mountEditor([configured], {}, { taqs: TAQS })
    await flushPromises()

    taqsTab(wrapper).vm.$emit('select', taqsTab(wrapper).props('items')[0])

    const buttons = wrapper.emitted('update:buttons')[0][0]
    expect(buttons).toHaveLength(2)
    expect(buttons[0]).toEqual(configured)
    expect(buttons[1]).toMatchObject({ automationID: '4001', triggerHandle: 'approve' })
  })
})

describe('AutomationButtonsEditor variants', () => {
  it('offers the light and dark variants beside the others', async () => {
    const SelectStub = { name: 'Select', props: ['modelValue', 'options'], template: '<div />' }
    const wrapper = mount(AutomationButtonsEditor, {
      props: { buttons: [{ label: 'Go', workflowID: 'W1', variant: 'primary' }] },
      global: {
        stubs: {
          CFormGroup: passThrough,
          CListDetail: listDetail,
          CFormItemList: itemList,
          CInputExpression: true,
          CExpressionHint: true,
          Tabs: passThrough,
          TabList: passThrough,
          Tab: passThrough,
          TabPanels: passThrough,
          TabPanel: passThrough,
          InputText: true,
          Select: SelectStub,
          Button: true,
          Message: passThrough,
          ProgressSpinner: true,
        },
        directives: { tooltip: {} },
        mocks: { $t: k => k },
        provide: { $AutomationAPI: null, $ComposeAPI: null },
      },
    })
    await flushPromises()

    const variantSelect = wrapper
      .findAllComponents(SelectStub)
      .find(c => c.props('modelValue') === 'primary')

    expect(variantSelect.props('options').map(o => o.value)).toEqual(
      expect.arrayContaining(['light', 'dark']),
    )
  })
})

describe('AutomationButtonsEditor TAQ list', () => {
  it('reads every page of TAQs, not only the first hundred', async () => {
    const taq = id => ({
      automationID: id,
      handle: `taq-${id}`,
      triggers: [{ handle: 'go', eventType: 'onManual', resourceType: 'compose' }],
    })
    const pages = {
      '': { filter: { nextPage: 'c2' }, set: [taq('1'), taq('2')] },
      c2: { filter: { nextPage: '' }, set: [taq('3')] },
    }
    const calls = []

    const wrapper = mount(AutomationButtonsEditor, {
      props: { buttons: [] },
      global: {
        stubs: {
          CFormGroup: passThrough,
          CListDetail: listDetail,
          CFormItemList: itemList,
          Tabs: passThrough,
          TabList: passThrough,
          Tab: passThrough,
          TabPanels: passThrough,
          TabPanel: passThrough,
          InputText: true,
          Message: passThrough,
          ProgressSpinner: true,
        },
        directives: { tooltip: {} },
        mocks: { $t: k => k },
        provide: {
          $AutomationAPI: {
            triggerList: () => Promise.resolve({ set: [] }),
            ngAutomationListCancellable: args => {
              calls.push(args)
              return { response: () => Promise.resolve(pages[args.pageCursor || '']) }
            },
          },
          $ComposeAPI: { automationList: () => Promise.resolve({ set: [] }) },
        },
      },
    })
    await flushPromises()

    expect(calls.map(c => c.pageCursor)).toEqual([undefined, 'c2'])
    expect(
      taqsTab(wrapper)
        .props('items')
        .map(i => i.automationID),
    ).toEqual(['1', '2', '3'])
  })
})
