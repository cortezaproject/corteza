import { describe, it, expect, vi } from 'vitest'
import { mount } from '@vue/test-utils'

// The list has no handle column, and the description subtitle wraps to the
// room its column has, anywhere, with no width cap of its own.

const h = vi.hoisted(() => ({ capturedFields: null, items: null, rowClass: null }))

vi.mock('@planetcrust/human-vue', async () => {
  const { ref, reactive } = await import('vue')
  h.items = ref([])
  return {
    changedAtField: header => ({ key: 'changedAt', header }),
    changedAtText: () => '',
    isShippedFace: face => face?.system === 'human_assistant',
    components: {
      CViewContainer: { name: 'CViewContainer', template: '<div><slot /></div>' },
      CAgentFace: {
        name: 'CAgentFace',
        props: ['system', 'size'],
        template: '<span data-test="agent-face" :data-system="system" />',
      },
      CMarkdownLine: {
        name: 'CMarkdownLine',
        props: ['source'],
        template: '<span>{{ source }}</span>',
      },
      CResourceList: {
        name: 'CResourceList',
        props: {
          fields: { type: Array, default: () => [] },
          items: { type: Array, default: () => [] },
          rowClass: { type: Function, default: undefined },
        },
        setup(props) {
          h.capturedFields = props.fields
          h.rowClass = props.rowClass
        },
        template: `
          <div>
            <div v-for="(row, i) in items" :key="i">
              <slot name="body-name" :data="row" />
              <span data-test="status"><slot name="body-status" :data="row" /></span>
            </div>
          </div>`,
      },
      CRouterLinkButton: { template: '<div />' },
      CPill: { name: 'CPill', template: '<span><slot /></span>' },
      CTypeChip: {
        name: 'CTypeChip',
        props: { label: String, brand: Boolean, icon: String },
        template: '<span :data-brand="brand">{{ label }}</span>',
      },
    },
    useAgentStore: () => ({ updateInList: vi.fn(), removeFromList: vi.fn() }),
    useConfirmDelete: () => ({ confirmDelete: vi.fn() }),
    usePermissions: () => ({ open: vi.fn() }),
    useRBACStore: () => ({ can: () => true }),
    useResourceList: () => ({
      items: h.items,
      loading: ref(false),
      filter: reactive({ query: '' }),
      sorting: reactive({ sortBy: 'name', sortDesc: false }),
      pagination: reactive({ limit: 50 }),
      handleSort: vi.fn(),
      handlePageChange: vi.fn(),
      filterList: vi.fn(),
    }),
  }
})

const known = ['agent.list.status.active', 'agent.list.status.inactive']
vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: k => k, te: k => known.includes(k) }) }))
vi.mock('vue-router', () => ({ useRouter: () => ({ push: vi.fn() }) }))

import Home from './Home.vue'

function mountHome(rows = []) {
  h.items.value = rows
  return mount(Home, {
    global: {
      mocks: { $t: k => k },
      provide: {
        $SystemAPI: { agentListCancellable: () => ({}) },
        $toast: { toastSuccess: vi.fn(), toastDanger: vi.fn(), toastErrorHandler: () => vi.fn() },
      },
      directives: { tooltip: {} },
      stubs: {
        Teleport: true,
        Tag: true,
        CPermissionsButton: true,
        ItemTile: { template: '<span data-test="item-tile" />' },
      },
    },
  })
}

describe('agent list columns', () => {
  it('has no handle column', () => {
    mountHome()
    expect(h.capturedFields.map(f => f.key)).toEqual(['name', 'status', 'changedAt'])
  })

  it('wraps the description subtitle to the room its column has', () => {
    const wrapper = mountHome([{ meta: { short: 'Probe', description: 'x'.repeat(400) } }])
    const subtitle = wrapper.findAll('span').find(s => s.text().startsWith('xxx'))
    expect(subtitle).toBeTruthy()
    expect(subtitle.classes()).not.toContain('truncate')
    expect(subtitle.classes()).toContain('[overflow-wrap:anywhere]')
    expect(subtitle.classes().some(c => c.startsWith('max-w-'))).toBe(false)
    expect(subtitle.classes()).toContain('me-10')
  })
})

describe('agent list built-in agents', () => {
  it('marks a built-in agent with the brand chip and a tinted row, and no other', () => {
    const wrapper = mountHome([
      { meta: { short: 'Assistant', system: 'assistant' } },
      { meta: { short: 'Mine' } },
    ])
    const chips = wrapper.findAll('[data-testid="agent-builtin"]')
    expect(chips).toHaveLength(1)
    expect(chips[0].attributes('data-brand')).toBe('true')
    expect(chips[0].text()).toBe('agent.list.builtIn')
    expect(h.rowClass({ meta: { system: 'assistant' } })).toContain('[&>td]:bg-primary/5')
    expect(h.rowClass({ meta: {} })).toBe('')
  })
})

describe('agent list tiles', () => {
  it('draws the shipped assistant with its @ logo face and every other agent with its own tile', () => {
    const wrapper = mountHome([
      { meta: { short: '@Human Assistant', system: 'human_assistant' } },
      { meta: { short: 'Mine', icon: 'pi pi-briefcase', color: 'teal' } },
    ])
    const faces = wrapper.findAll('[data-test="agent-face"]')
    expect(faces).toHaveLength(1)
    expect(faces[0].attributes('data-system')).toBe('human_assistant')
    expect(wrapper.findAll('[data-test="item-tile"]')).toHaveLength(1)
  })
})

describe('agent list status', () => {
  it("adds Can't run under the status of an agent with problems, and only there", () => {
    const wrapper = mountHome([
      { status: 'active', problems: [{ code: 'provider_missing' }] },
      { status: 'active' },
    ])
    const cells = wrapper.findAll('[data-test="status"]')
    expect(cells[0].find('[data-testid="agent-cannot-run"]').exists()).toBe(true)
    expect(cells[0].find('[data-testid="agent-cannot-run"]').text()).toBe('agent.list.cannotRun')
    expect(cells[1].find('[data-testid="agent-cannot-run"]').exists()).toBe(false)
  })

  it('names a known status and shows any other as stored, never as a raw key', () => {
    const wrapper = mountHome([{ status: 'active' }, {}, { status: 'draft' }])
    expect(wrapper.findAll('[data-test="status"]').map(s => s.text())).toEqual([
      'agent.list.status.active',
      'agent.list.status.inactive',
      'draft',
    ])
  })
})
