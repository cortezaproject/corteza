import { describe, it, expect, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'

// The workflow section's own list offered enable/disable, delete and undelete
// on every row, while the admin section's list of the same resource gated all
// three. These assert the two now agree with each other and with the backend.

const h = vi.hoisted(() => ({ capturedActionItems: null, openPermissions: null }))

vi.mock('@planetcrust/human-vue', async () => {
  const { ref, reactive } = await import('vue')
  return {
    changedAtField: header => ({ key: 'changedAt', header }),
    changedAtText: () => '',
    components: {
      CViewContainer: { name: 'CViewContainer', template: '<div><slot /></div>' },
      CResourceList: {
        name: 'CResourceList',
        props: { actionItems: { type: Function, default: null } },
        setup(props) {
          h.capturedActionItems = props.actionItems
        },
        template: '<div />',
      },
      CRouterLinkButton: { template: '<div />' },
    },
    filters: { locFullDateTime: () => '' },
    useConfirmDelete: () => ({ confirmDelete: vi.fn() }),
    useRBACStore: () => ({ can: () => true }),
    usePermissions: () => ({ open: (...a) => h.openPermissions?.(...a) }),
    useWorkflowStore: () => ({ set: [], load: vi.fn() }),
    useResourceList: () => ({
      items: ref([]),
      loading: ref(false),
      filter: reactive({ query: '', subWorkflow: '1', disabled: '1', deleted: '0' }),
      sorting: reactive({ sortBy: 'name', sortDesc: false }),
      pagination: reactive({ limit: 50 }),
      handleSort: vi.fn(),
      handlePageChange: vi.fn(),
      filterList: vi.fn(),
    }),
  }
})

vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: k => k }) }))
vi.mock('vue-router', () => ({ useRouter: () => ({ push: vi.fn() }) }))
vi.mock('primevue/usetoast', () => ({ useToast: () => ({ add: vi.fn() }) }))
vi.mock('file-saver', () => ({ saveAs: vi.fn() }))
vi.mock('../stores/labels', () => ({
  useLabelsStore: () => ({ namespaceLabels: [], moduleLabels: [], load: vi.fn() }),
}))
vi.mock('@/components/transfer/ImportDialog.vue', () => ({
  default: { name: 'ImportDialog', props: ['visible', 'takeFile'], template: '<div />' },
}))
vi.mock('@/components/transfer/ExportDialog.vue', () => ({
  default: {
    name: 'ExportDialog',
    props: ['visible', 'kind', 'select', 'name'],
    template: '<div />',
  },
}))
vi.mock('../components/Export.vue', () => ({ default: { template: '<div />' } }))
vi.mock('../components/NamespaceModuleSelector.vue', () => ({ default: { template: '<div />' } }))

import Home from './Home.vue'

let api = { workflowListCancellable: () => ({}) }

function mountHome() {
  return mount(Home, {
    global: {
      mocks: { $t: k => k },
      provide: {
        $AutomationAPI: api,
        $ComposeAPI: {},
        $Auth: { user: { userID: 'U1' } },
      },
      directives: { tooltip: {} },
      stubs: {
        Teleport: true,
        Button: true,
        Popover: true,
        RadioButton: true,
        InputText: true,
        CPermissionsButton: true,
        Tag: true,
        Divider: true,
      },
    },
  })
}

const EXPORT = 'general.export'
const PERMISSIONS = 'general.label.permissions'
const DELETE = 'general.label.delete'
const RESTORE = 'general.label.restore'
const DISABLE = 'general.disable'
const ENABLE = 'general.enable'

function labelsFor(workflow) {
  mountHome()
  return (h.capturedActionItems(workflow) || []).map(i => i.label).filter(Boolean)
}

describe('workflow list row actions', () => {
  it('offers permissions on a workflow one may grant on, before export, on its own resource', () => {
    h.openPermissions = vi.fn()
    mountHome()
    const items = h.capturedActionItems({
      workflowID: 'W1',
      handle: 'wf1',
      meta: { name: 'Escalate' },
      canGrant: true,
      canExportWorkflow: true,
    })
    const labels = items.map(i => i.label).filter(Boolean)
    expect(labels.indexOf(PERMISSIONS)).toBeGreaterThan(-1)
    expect(labels.indexOf(PERMISSIONS)).toBeLessThan(labels.indexOf(EXPORT))

    items.find(i => i.label === PERMISSIONS).command()
    expect(h.openPermissions).toHaveBeenCalledWith({
      resource: 'corteza::automation:workflow/W1',
      title: 'Escalate',
      target: 'Escalate',
    })
  })

  it('hides permissions without the grant permission', () => {
    expect(labelsFor({ workflowID: 'W1', canGrant: false })).not.toContain(PERMISSIONS)
  })

  it('hides enable/disable without update permission', () => {
    const labels = labelsFor({ workflowID: 'W1', enabled: true, canUpdateWorkflow: false })
    expect(labels).not.toContain(DISABLE)
    expect(labels).not.toContain(ENABLE)
  })

  it('offers disable on an enabled workflow with update permission', () => {
    const labels = labelsFor({ workflowID: 'W1', enabled: true, canUpdateWorkflow: true })
    expect(labels).toContain(DISABLE)
  })

  it('offers enable on a disabled workflow with update permission', () => {
    const labels = labelsFor({ workflowID: 'W1', enabled: false, canUpdateWorkflow: true })
    expect(labels).toContain(ENABLE)
  })

  it('hides delete without delete permission', () => {
    const labels = labelsFor({ workflowID: 'W1', canDeleteWorkflow: false })
    expect(labels).not.toContain(DELETE)
  })

  it('offers delete with delete permission', () => {
    const labels = labelsFor({ workflowID: 'W1', canDeleteWorkflow: true })
    expect(labels).toContain(DELETE)
  })

  it('hides restore on a deleted workflow without undelete permission', () => {
    const labels = labelsFor({
      workflowID: 'W1',
      deletedAt: '2026-01-01T00:00:00Z',
      canUndeleteWorkflow: false,
    })
    expect(labels).not.toContain(RESTORE)
  })

  it('offers restore on a deleted workflow with undelete permission', () => {
    const labels = labelsFor({
      workflowID: 'W1',
      deletedAt: '2026-01-01T00:00:00Z',
      canUndeleteWorkflow: true,
    })
    expect(labels).toContain(RESTORE)
  })

  it("offers no export of a project's workflow, which travels with its project", () => {
    const labels = labelsFor({ workflowID: 'W1', projectID: '42', canExportWorkflow: true })
    expect(labels).toContain('general.label.edit')
    expect(labels).not.toContain(EXPORT)
  })

  it('keeps edit and export without write permission, export with the export permission', () => {
    const labels = labelsFor({ workflowID: 'W1', canExportWorkflow: true })
    expect(labels).toContain('general.label.edit')
    expect(labels).toContain(EXPORT)
  })

  it('offers no export of a workflow the caller may not export', () => {
    const labels = labelsFor({ workflowID: 'W1' })
    expect(labels).toContain('general.label.edit')
    expect(labels).not.toContain(EXPORT)
  })
})

describe('workflow list export and import', () => {
  it("opens the export dialog on a row's workflow", async () => {
    const w = mountHome()
    const exp = (
      h.capturedActionItems({
        workflowID: 'W1',
        meta: { name: 'Nightly' },
        canExportWorkflow: true,
      }) || []
    ).find(i => i.label === EXPORT)
    exp.command()
    await w.vm.$nextTick()

    const dialog = w.findComponent({ name: 'ExportDialog' })
    expect(dialog.props()).toMatchObject({
      visible: true,
      kind: 'workflow',
      select: ['workflow:W1'],
      name: 'Nightly',
    })
  })

  it('takes a JSON file the browser used to write and creates its workflows', async () => {
    api = {
      workflowListCancellable: () => ({}),
      workflowCreate: vi.fn().mockResolvedValue({ workflowID: 'N1' }),
      triggerCreate: vi.fn(),
    }
    const w = mountHome()
    const take = w.findComponent({ name: 'ImportDialog' }).props('takeFile')
    const file = text => ({ name: 'old.json', text: () => Promise.resolve(text) })

    expect(await take(file(JSON.stringify({ workflows: [{ handle: 'old' }] })))).toBe(true)
    await flushPromises()
    expect(api.workflowCreate).toHaveBeenCalledWith(expect.objectContaining({ handle: 'old' }))

    // a project package, an empty export or another file goes to the import session
    expect(await take(file(JSON.stringify({ format: 'human-project-package' })))).toBe(false)
    expect(await take(file(JSON.stringify({ workflows: [] })))).toBe(false)
    expect(await take({ name: 'release.zip', text: () => Promise.resolve('') })).toBe(false)
  })
})
