import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'

vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: k => k, te: () => false }) }))

// The guard is the grid's only route-leave behaviour, so the predicate it is
// handed IS the contract worth asserting; there is no router under a mount.
let guard = null

vi.mock('@planetcrust/human-vue', () => ({
  components: {
    CEditorSections: {
      name: 'CEditorSections',
      template: '<div><slot name="toolbar" /><slot /></div>',
    },
    CEditorSectionAnchor: { name: 'CEditorSectionAnchor', template: '<div><slot /></div>' },
    CInputRole: { name: 'CInputRole', props: ['modelValue'], template: '<div />' },
    CInputUser: { name: 'CInputUser', props: ['modelValue'], template: '<div />' },
    CLoadingState: { name: 'CLoadingState', template: '<div />' },
    CNotice: { name: 'CNotice', template: '<div><slot /></div>' },
    CPermissionExplain: {
      name: 'CPermissionExplain',
      props: [
        'visible',
        'api',
        'resource',
        'operation',
        'operationLabel',
        'roleID',
        'userID',
        'who',
      ],
      template: '<div />',
    },
    CSegmented: {
      name: 'CSegmented',
      props: ['modelValue', 'options'],
      template: '<div><slot /></div>',
    },
    CTypeChip: {
      name: 'CTypeChip',
      props: ['label', 'icon'],
      template: '<span>{{ label }}</span>',
    },
  },
  resourceKind: () => undefined,
  useUnsavedGuard: options => {
    guard = options
    return { markSaved: () => {} }
  },
}))

import CPermissionGrid from './CPermissionGrid.vue'

const RES = 'corteza::system:project/*'
const OPS = ['read', 'update', 'delete']

// permissionsRead returns only the rules a role actually stores: `delete` has
// none, which is the inherit case. permissionsTrace always answers for every
// operation, and answers `inherit`/no-match where nothing matched.
const api = {
  permissionsList: async () => OPS.map(op => ({ type: 'corteza::system:project', any: RES, op })),
  permissionsRead: async () => [
    { resource: RES, operation: 'read', access: 'allow' },
    { resource: RES, operation: 'update', access: 'deny' },
  ],
  permissionsTrace: async () => [
    { resource: RES, operation: 'read', access: 'allow' },
    { resource: RES, operation: 'update', access: 'deny' },
    { resource: RES, operation: 'delete', access: 'inherit', resolution: 'no-match' },
  ],
}

const stub = (name, props = []) => ({ name, props, template: '<div><slot /></div>' })

const EDIT_COLUMN = { mode: 'edit', ID: 'edit-R1', roleID: 'R1', name: ['Auditor'] }
const EVAL_COLUMN = { mode: 'eval', ID: 'eval-R1', roleID: ['R1'], userID: null, name: ['Auditor'] }

async function mountGrid(column, role = { roleID: 'R1' }) {
  localStorage.setItem('permissionList.roles', JSON.stringify([column]))

  const wrapper = mount(CPermissionGrid, {
    props: { api, component: 'system' },
    global: {
      provide: {
        $SystemAPI: { userList: async () => ({ set: [] }), roleRead: async () => role },
        $toast: { toastSuccess() {}, toastErrorHandler: () => () => {} },
      },
      mocks: { $t: k => k },
      directives: { tooltip: {} },
      stubs: {
        Card: { name: 'Card', template: '<div><slot name="content" /></div>' },
        Dialog: { name: 'Dialog', template: '<div />' },
        ProgressSpinner: stub('ProgressSpinner'),
        Message: stub('Message'),
        Button: stub('Button', ['label', 'icon']),
        AutoComplete: stub('AutoComplete', ['modelValue', 'suggestions']),
        Chip: stub('Chip', ['label']),
        CFormGroup: stub('CFormGroup', ['label']),
        CEditorActions: stub('CEditorActions'),
      },
    },
  })

  await flushPromises()
  await flushPromises()
  return wrapper
}

// One cell per operation row; the icon is the whole of the cell's content.
const cells = wrapper => wrapper.findAll('div.w-48.text-lg')

const cellIcons = wrapper =>
  cells(wrapper).map(c => {
    const i = c.find('i')
    return i.exists() ? i.attributes('class') : ''
  })

// What a cell says it is: its icon, or 'blank' where the rule is inherited.
const state = cell => {
  const i = cell.find('i')
  if (!i.exists()) return 'blank'
  return i.attributes('class').includes('pi-check') ? 'allow' : 'deny'
}

const isChanged = cell => cell.attributes('class').includes('bg-amber-500/15')

const clickThrough = async (cell, times) => {
  const seen = []
  for (let n = 0; n < times; n++) {
    await cell.trigger('click')
    seen.push(state(cell))
  }
  return seen
}

describe('CPermissionGrid cell states', () => {
  beforeEach(() => {
    localStorage.clear()
    guard = null
  })

  it('renders an edit column as green allow, red deny and a blank inherit', async () => {
    const wrapper = await mountGrid(EDIT_COLUMN)

    const [read, update, del] = cellIcons(wrapper)
    expect(read).toContain('pi-check')
    expect(read).toContain('text-green-500')
    expect(update).toContain('pi-times')
    expect(update).toContain('text-red-500')
    expect(del).toBe('')
  })

  it('never leaves an evaluation column blank: inherit evaluates to a deny', async () => {
    const wrapper = await mountGrid(EVAL_COLUMN)

    const icons = cellIcons(wrapper)
    expect(icons).toHaveLength(3)
    expect(icons.every(c => c !== '')).toBe(true)
    expect(icons[2]).toContain('pi-times')
    expect(icons[2]).toContain('text-red-500')
  })

  it('opens what decided an evaluated cell, for its resource, operation and roles', async () => {
    const wrapper = await mountGrid(EVAL_COLUMN)
    const explain = wrapper.findComponent({ name: 'CPermissionExplain' })
    expect(explain.props('visible')).toBe(false)

    const [, update] = cells(wrapper)
    await update.trigger('click')

    expect(explain.props('visible')).toBe(true)
    expect(explain.props('resource')).toBe(RES)
    expect(explain.props('operation')).toBe('update')
    expect(explain.props('roleID')).toEqual(['R1'])
    expect(explain.props('userID')).toBe('')
    expect(explain.props('who')).toBe('Auditor')
    expect(state(update)).toBe('deny')
  })

  it('cycles an edited cell and never opens what decided it', async () => {
    const wrapper = await mountGrid(EDIT_COLUMN)
    const [, , del] = cells(wrapper)
    await del.trigger('click')

    expect(wrapper.findComponent({ name: 'CPermissionExplain' }).props('visible')).toBe(false)
  })

  it('cycles a cell inherit -> allow -> deny -> inherit', async () => {
    const wrapper = await mountGrid(EDIT_COLUMN)
    const [, , del] = cells(wrapper)

    expect(state(del)).toBe('blank')
    expect(await clickThrough(del, 4)).toEqual(['allow', 'deny', 'blank', 'allow'])
  })

  it('cycles a cell that starts on an explicit rule from where it stands', async () => {
    const wrapper = await mountGrid(EDIT_COLUMN)
    const [read] = cells(wrapper)

    expect(state(read)).toBe('allow')
    expect(await clickThrough(read, 3)).toEqual(['deny', 'blank', 'allow'])
  })

  it('tints a cell amber while it differs from what was loaded', async () => {
    const wrapper = await mountGrid(EDIT_COLUMN)
    const [, , del] = cells(wrapper)

    expect(isChanged(del)).toBe(false)

    await del.trigger('click') // allow
    expect(isChanged(del)).toBe(true)
    await del.trigger('click') // deny
    expect(isChanged(del)).toBe(true)

    // Round-tripped back to the loaded value: no longer a pending change.
    await del.trigger('click') // inherit
    expect(isChanged(del)).toBe(false)
  })

  it('warns about leaving only while a cell differs from what was loaded', async () => {
    const wrapper = await mountGrid(EDIT_COLUMN)
    const [, , del] = cells(wrapper)

    expect(guard.messageKey).toBe('general.editor.unsavedChanges')
    expect(guard.isDirty()).toBe(false)

    await del.trigger('click') // allow
    expect(guard.isDirty()).toBe(true)
    await del.trigger('click') // deny
    expect(guard.isDirty()).toBe(true)

    // Cycled back to its loaded value: nothing to warn about.
    await del.trigger('click') // inherit
    expect(guard.isDirty()).toBe(false)
  })

  it('warns on any dirty cell, not just the last one touched', async () => {
    const wrapper = await mountGrid(EDIT_COLUMN)
    const [read, , del] = cells(wrapper)

    await read.trigger('click') // allow -> deny, stays dirty
    await del.trigger('click') // inherit -> allow
    await del.trigger('click') // -> deny
    await del.trigger('click') // -> inherit, clean again on its own
    expect(isChanged(del)).toBe(false)
    expect(guard.isDirty()).toBe(true)
  })

  it("leaves a deleted role's column read-only and says why", async () => {
    const wrapper = await mountGrid(EDIT_COLUMN, {
      roleID: 'R1',
      deletedAt: '2026-08-20T10:00:00Z',
    })
    const [, , del] = cells(wrapper)

    expect(wrapper.text()).toContain('permissions.ui.inactive.label')

    // the rules it holds still show; clicking one changes nothing
    expect(state(cells(wrapper)[0])).toBe('allow')
    expect(await clickThrough(del, 2)).toEqual(['blank', 'blank'])
    expect(guard.isDirty()).toBe(false)
  })

  it('treats an archived role the same as a deleted one', async () => {
    const wrapper = await mountGrid(EDIT_COLUMN, {
      roleID: 'R1',
      archivedAt: '2026-08-20T10:00:00Z',
    })

    expect(wrapper.text()).toContain('permissions.ui.inactive.label')
    expect(await clickThrough(cells(wrapper)[2], 1)).toEqual(['blank'])
  })

  it("leaves a live role's column alone", async () => {
    const wrapper = await mountGrid(EDIT_COLUMN)

    expect(wrapper.text()).not.toContain('permissions.ui.inactive.label')
    expect(await clickThrough(cells(wrapper)[2], 1)).toEqual(['allow'])
  })

  it("shows a bypass role's column as allowed throughout, read-only, and says why", async () => {
    const wrapper = await mountGrid(EDIT_COLUMN, { roleID: 'R1', isBypass: true })

    expect(wrapper.text()).toContain('permissions.ui.bypass.label')
    expect(cells(wrapper).map(state)).toEqual(['allow', 'allow', 'allow'])
    expect(await clickThrough(cells(wrapper)[1], 2)).toEqual(['allow', 'allow'])
    expect(guard.isDirty()).toBe(false)
  })

  it('leaves an evaluation column inert', async () => {
    const wrapper = await mountGrid(EVAL_COLUMN)
    const [, , del] = cells(wrapper)

    expect(await clickThrough(del, 2)).toEqual(['deny', 'deny'])
    expect(isChanged(del)).toBe(false)
  })
})

describe('CPermissionGrid switching parts', () => {
  beforeEach(() => {
    localStorage.clear()
    guard = null
  })

  // A part with its own operations; `gate` holds its list back until released.
  const part = (ops, gate) => ({
    ...api,
    permissionsList: async () => {
      if (gate) await gate
      return ops.map(op => ({ type: 'corteza::system:project', any: RES, op }))
    },
  })

  it('reloads in place: the new part replaces the columns rather than adding to them', async () => {
    const wrapper = await mountGrid(EDIT_COLUMN)
    expect(cells(wrapper)).toHaveLength(3)

    await wrapper.setProps({ api: part(['read', 'update']), component: 'compose' })
    await flushPromises()
    await flushPromises()

    expect(cells(wrapper)).toHaveLength(2)
    expect(cells(wrapper).map(state)).toEqual(['allow', 'deny'])
  })

  it('shows the last part picked even when an earlier one answers later', async () => {
    const wrapper = await mountGrid(EDIT_COLUMN)
    let release
    const slow = part(['read'], new Promise(r => (release = r)))

    await wrapper.setProps({ api: slow, component: 'compose' })
    await wrapper.setProps({ api: part(['read', 'update']), component: 'automation' })
    await flushPromises()
    release()
    await flushPromises()
    await flushPromises()

    expect(cells(wrapper)).toHaveLength(2)
  })

  it('keeps the header showing for a part that cannot be granted', async () => {
    localStorage.setItem('permissionList.roles', JSON.stringify([EDIT_COLUMN]))
    const denied = {
      ...api,
      permissionsList: async () => {
        throw new Error('denied')
      },
    }
    const wrapper = mount(CPermissionGrid, {
      props: { api: denied, component: 'system' },
      slots: { header: '<div data-test-id="the-header">Header</div>' },
      global: {
        provide: { $SystemAPI: {}, $toast: { toastErrorHandler: () => () => {} } },
        mocks: { $t: k => k },
        directives: { tooltip: {} },
        stubs: { Button: stub('Button'), CEditorActions: stub('CEditorActions') },
      },
    })
    await flushPromises()

    expect(wrapper.find('[data-test-id="the-header"]').exists()).toBe(true)
    expect(wrapper.text()).toContain('permissions.ui.not-allowed')
    expect(cells(wrapper)).toHaveLength(0)
  })
})
