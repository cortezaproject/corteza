import { describe, it, expect, vi, afterEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { ref } from 'vue'

// The editor opens like every other editor: a header naming the namespace,
// Export on its left and Permissions at its end, over two titled sections,
// General and Presentation. The create form's header is its title alone.

const { route, settings, loaded, slotted } = vi.hoisted(() => {
  const { reactive } = require('vue')
  return {
    route: reactive({ name: 'namespace.edit', params: { slug: 'ns' }, query: {} }),

    settings: { governedOnly: false },
    loaded: () => ({
      namespaceID: 'N1',
      slug: 'ns',
      name: 'Ns',
      enabled: true,
      meta: { description: 'The sales team' },
      canExportNamespace: true,
      canGrant: true,
      canUpdateNamespace: true,
    }),
    slotted: (name, attr) => ({
      name,
      props: [
        'id',
        'title',
        'description',
        'icon',
        'hue',
        'resource',
        'fill',
        'exportable',
        'permissions',
      ],
      template: `<div ${attr}="" :data-id="id" :data-title="title" :data-description="description" :data-exportable="exportable ? '' : undefined" :data-permissions="permissions ? permissions.resource : undefined"><slot name="toolbar" /><slot /><div data-end=""><slot name="end" /></div></div>`,
    }),
  }
})

vi.mock('vue-router', () => ({
  useRoute: () => route,
  useRouter: () => ({ push: vi.fn(), replace: vi.fn(), back: vi.fn() }),
}))

vi.mock('vue-i18n', () => ({
  useI18n: () => ({ t: k => k }),
}))

vi.mock('@planetcrust/human-vue', () => ({
  useNamespaceStore: () => ({
    getByUrlPart: () => loaded(),
    load: vi.fn(() => Promise.resolve([])),
    update: vi.fn(),
    create: vi.fn(),
    clone: vi.fn(),
    delete: vi.fn(),
  }),
  useHistoryBack: () => vi.fn(),
  useBrandLogo: () => ref(''),
  useDraftGuard: () => ({
    capture: vi.fn(),
    reset: vi.fn(),
    markSaved: vi.fn(),
    isDirty: () => false,
  }),
  useSaveConflict: () => ({
    run: vi.fn(),
    overwrite: vi.fn(),
    reload: vi.fn(),
    keepEditing: vi.fn(),
    open: ref(false),
    conflict: ref(null),
    busy: ref(false),
  }),
  usePresence: () => ({ others: ref([]), count: ref(0) }),
  ITEM_ICONS: [],
  isHue: () => false,
  resourceKind: () => ({ icon: 'pi pi-box', hue: 'indigo' }),
  useFileUpload: () => ({
    uploading: ref(false),
    uploadError: ref(null),
    uploadFileRaw: vi.fn(),
    reset: vi.fn(),
  }),
  components: {
    CEditorSections: slotted('CEditorSections', 'data-sections'),
    CEditorSection: slotted('CEditorSection', 'data-section'),
    CEditorToolbar: slotted('CEditorToolbar', 'data-toolbar'),
    CSaveConflictDialog: { template: '<div />' },
    CInputDelete: { template: '<div />' },
    CInputLabel: { template: '<div />' },
    CLoadingState: { template: '<div />' },
    CViewContainer: { template: '<div><slot /></div>' },
  },
}))

vi.mock('@planetcrust/human-js', () => ({
  compose: {
    Namespace: class {
      constructor(opts = {}) {
        Object.assign(this, opts)
      }
    },
  },
}))

vi.mock('@/sections/compose/components/Namespaces/NamespaceTranslator.vue', () => ({
  default: { template: '<div />' },
}))

import Edit from './Edit.vue'

const Pass = { template: '<div><slot /></div>' }
const ExportButton = {
  props: ['label'],
  template: '<button :data-label="label"><slot /></button>',
}

let wrapper

async function mountEditor() {
  wrapper = mount(Edit, {
    global: {
      stubs: {
        teleport: true,
        Teleport: true,
        Form: Pass,
        CEditorActions: Pass,
        Button: ExportButton,
        CPermissionsButton: { template: '<span data-permissions="" />' },
        TileInput: true,
        MarkdownTextarea: true,
        NamespaceTile: true,
      },
      directives: { tooltip: {} },
      mocks: { $t: k => k },
      provide: {
        $toast: { toastSuccess: vi.fn(), toastDanger: vi.fn(), toastWarning: vi.fn() },
        $ComposeAPI: { baseURL: '', accessTokenFn: () => '' },
        $Settings: {
          get: (key, d) => (key === 'compose.namespace.governedOnly' ? settings.governedOnly : d),
        },
      },
    },
  })
  await flushPromises()
  return wrapper
}

afterEach(() => {
  wrapper?.unmount()
  wrapper = null
  route.params = { slug: 'ns' }
  settings.governedOnly = false
})

describe('Namespace Edit toolbar and sections', () => {
  it('heads an existing namespace with its name, Export and Permissions in its ⋮', async () => {
    await mountEditor()

    const toolbar = wrapper.find('[data-toolbar]')
    expect(toolbar.attributes('data-title')).toBe('Ns')
    expect(toolbar.attributes('data-description')).toBe('The sales team')
    expect(toolbar.attributes('data-exportable')).toBe('')
    expect(toolbar.attributes('data-permissions')).toMatch(/^corteza::compose:namespace\//)
    expect(toolbar.find('[data-label="namespace.manage.toolbar.buttons.createNew"]').exists()).toBe(
      false,
    )
  })

  it('splits the form into General and Presentation', async () => {
    await mountEditor()

    const sections = wrapper.findAll('[data-section]')
    expect(sections.map(s => s.attributes('data-id'))).toEqual(['general', 'presentation'])
    expect(sections[0].find('#name').exists()).toBe(true)
    expect(sections[1].find('#subtitle').exists()).toBe(true)
  })

  it('heads the create form with its title alone', async () => {
    route.params = {}
    await mountEditor()

    const toolbar = wrapper.find('[data-toolbar]')
    expect(toolbar.attributes('data-title')).toBe('namespace.create')
    expect(toolbar.find('[data-label]').exists()).toBe(false)
    expect(toolbar.find('[data-permissions]').exists()).toBe(false)
    expect(wrapper.findAll('[data-section]')).toHaveLength(2)
  })
})
