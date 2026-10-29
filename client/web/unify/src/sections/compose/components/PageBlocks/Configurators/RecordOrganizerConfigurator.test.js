import { describe, it, expect, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import { ref, nextTick } from 'vue'
import { compose } from '@planetcrust/human-js'

// Block models cast moduleID through HumanID, so it has to look like one.
const MODULE_ID = '100001'

const MODULE = {
  moduleID: MODULE_ID,
  name: 'Activity',
  fields: [
    { name: 'title', label: 'Title', kind: 'String' },
    {
      name: 'status',
      label: 'Status',
      kind: 'Select',
      options: {
        selectType: 'multiple',
        options: [
          { value: 'todo', text: 'To do' },
          { value: 'done', text: 'Done' },
        ],
      },
    },
    { name: 'due', label: 'Due', kind: 'DateTime' },
  ],
  systemFields: () => [],
}

// Hoisted: vi.mock's factory is lifted above the file, so the stub it hands
// back has to exist by then.
const { FieldEditor, InputSelect } = vi.hoisted(() => ({
  InputSelect: {
    name: 'CInputSelect',
    props: { modelValue: {}, options: {}, disabled: { type: Boolean, default: false } },
    template: '<div />',
  },
  FieldEditor: {
    name: 'CFieldEditor',
    props: ['field', 'modelValue', 'namespace'],
    template: '<div />',
  },
}))

vi.mock('@planetcrust/human-vue', () => ({
  components: { CFieldEditor: FieldEditor, CInputSelect: InputSelect },
  useModuleStore: () => ({
    set: [MODULE],
    getByID: id => (id === MODULE_ID ? MODULE : undefined),
    findByID: () => Promise.resolve(MODULE),
  }),
}))

vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: k => k }) }))

vi.mock('@/sections/compose/composables/useExpressionScope', () => ({
  useExpressionScope: () => ({ scope: {}, queryFields: [] }),
}))

import RecordOrganizerConfigurator from './RecordOrganizerConfigurator.vue'

const passthrough = (name, props = []) => ({ name, props, template: '<div><slot /></div>' })

const FieldPicker = {
  name: 'CInputModuleField',
  // excludeMulti typed, the way the real picker declares it: an array prop
  // reads a valueless attribute as '' and never as true.
  props: {
    modelValue: {},
    module: {},
    moduleID: {},
    kinds: {},
    excludeMulti: { type: Boolean, default: false },
    includeSystem: { type: Boolean, default: false },
    placeholder: {},
  },
  emits: ['update:modelValue'],
  template: '<div />',
}

// Renders the title and column count as attributes so a test can say which
// section a control sits in — the point of the key field/key value pairing.
const FormSectionStub = {
  name: 'CFormSection',
  props: ['title', 'columns'],
  template: '<section :data-title="title" :data-columns="columns"><slot /></section>',
}

function mountConfigurator(options) {
  const blockDraft = ref(compose.PageBlockMaker({ kind: 'RecordOrganizer', options }))

  const w = mount(RecordOrganizerConfigurator, {
    props: { namespace: { namespaceID: 'N1' }, page: { pageID: 'P0' } },
    global: {
      provide: { blockDraft, $ComposeAPI: {} },
      directives: { tooltip: {} },
      mocks: { $t: k => k },
      stubs: {
        CInputModuleField: FieldPicker,
        CInputModule: {
          name: 'CInputModule',
          props: ['modelValue', 'namespaceID', 'placeholder'],
          emits: ['update:modelValue'],
          template: '<div><slot /></div>',
        },
        CFormGroup: passthrough('CFormGroup', ['label', 'description']),
        CFormSection: FormSectionStub,
        Divider: passthrough('Divider'),
        InputText: {
          name: 'InputText',
          props: { modelValue: {}, disabled: { type: Boolean, default: false } },
          template: '<input />',
        },
        Select: {
          name: 'Select',
          props: { modelValue: {}, options: {}, disabled: { type: Boolean, default: false } },
          template: '<div />',
        },
        CInputToggleCard: {
          name: 'CInputToggleCard',
          props: ['modelValue', 'label', 'description'],
          emits: ['update:modelValue'],
          template: '<div />',
        },
        CInputExpression: passthrough('CInputExpression', ['modelValue']),
        CExpressionHint: passthrough('CExpressionHint'),
      },
    },
  })

  return { w, blockDraft }
}

const section = (w, title) => w.find(`[data-title="${title}"]`)

// The picker bound to a given option value, so a test names it the way the
// configurator does rather than by position.
const pickerFor = (root, value) =>
  root.findAllComponents(FieldPicker).find(p => p.props('modelValue') === value)

describe('record organizer configurator', () => {
  it('keeps the key field and key value together under behaviour', () => {
    const { w } = mountConfigurator({ moduleID: MODULE_ID, groupField: 'status', group: 'todo' })

    const behaviour = section(w, 'block.recordOrganizer.behaviour')
    const cardFields = section(w, 'block.recordOrganizer.cardFields')

    expect(pickerFor(behaviour, 'status')).toBeTruthy()
    expect(behaviour.findComponent(FieldEditor).exists()).toBe(true)
    expect(pickerFor(cardFields, 'status')).toBeUndefined()
    expect(cardFields.findComponent(FieldEditor).exists()).toBe(false)
  })

  it('separates the controls in every section', () => {
    const { w } = mountConfigurator({ moduleID: MODULE_ID })

    for (const title of ['block.recordOrganizer.cardFields', 'block.recordOrganizer.behaviour']) {
      expect(section(w, title).find('section[data-columns="2"]').exists()).toBe(true)
    }
  })

  it('edits the key value with the key field own editor, single-valued', () => {
    const { w } = mountConfigurator({ moduleID: MODULE_ID, groupField: 'status', group: 'todo' })

    const editor = w.findComponent(FieldEditor)
    const field = editor.props('field')

    expect(editor.props('modelValue')).toBe('todo')
    expect(field.kind).toBe('Select')
    expect(field.options.options).toHaveLength(2)
    // One column holds one value; the server refuses a multi-value key field.
    expect(field.isMulti).toBe(false)
    expect(field.options.selectType).toBe('default')
  })

  it('writes what the editor emits back as the key value', async () => {
    const { w, blockDraft } = mountConfigurator({
      moduleID: MODULE_ID,
      groupField: 'status',
      group: 'todo',
    })

    await w.findComponent(FieldEditor).vm.$emit('update:modelValue', 'done')
    expect(blockDraft.value.options.group).toBe('done')

    // An editor that hands back an array contributes its first entry: the
    // block sends the key value as a string.
    await w.findComponent(FieldEditor).vm.$emit('update:modelValue', ['todo'])
    expect(blockDraft.value.options.group).toBe('todo')
  })

  it('offers a plain disabled input until a key field is picked', () => {
    const { w } = mountConfigurator({ moduleID: MODULE_ID })

    expect(w.findComponent(FieldEditor).exists()).toBe(false)
    const behaviour = section(w, 'block.recordOrganizer.behaviour')
    expect(behaviour.findComponent({ name: 'InputText' }).props('disabled')).toBe(true)
  })

  it('clears the key value when the key field changes', async () => {
    const { w, blockDraft } = mountConfigurator({
      moduleID: MODULE_ID,
      groupField: 'status',
      group: 'todo',
    })

    await pickerFor(w, 'status').vm.$emit('update:modelValue', 'due')
    await nextTick()

    expect(blockDraft.value.options.groupField).toBe('due')
    expect(blockDraft.value.options.group).toBe('')
  })

  it('keeps a saved key value when the block is opened', async () => {
    const { blockDraft } = mountConfigurator({
      moduleID: MODULE_ID,
      groupField: 'status',
      group: 'todo',
    })

    await nextTick()
    expect(blockDraft.value.options.group).toBe('todo')
  })

  it('does not offer multi-value fields as the key or sort field', () => {
    const { w } = mountConfigurator({
      moduleID: MODULE_ID,
      groupField: 'status',
      positionField: 'weight',
    })

    expect(pickerFor(w, 'status').props('excludeMulti')).toBe(true)
    expect(pickerFor(w, 'weight').props('excludeMulti')).toBe(true)
  })

  it('offers system fields as the label and description', () => {
    const { w } = mountConfigurator({
      moduleID: MODULE_ID,
      labelField: 'createdAt',
      descriptionField: 'ownedBy',
      groupField: 'status',
    })

    expect(pickerFor(w, 'createdAt').props('includeSystem')).toBe(true)
    expect(pickerFor(w, 'ownedBy').props('includeSystem')).toBe(true)
    // organize writes the key value into a module field; a system field is refused
    expect(pickerFor(w, 'status').props('includeSystem')).toBe(false)
  })

  it('clears every field option when the module changes', async () => {
    const { w, blockDraft } = mountConfigurator({
      moduleID: MODULE_ID,
      labelField: 'title',
      descriptionField: 'due',
      positionField: 'weight',
      groupField: 'status',
      group: 'todo',
    })

    await w.findComponent({ name: 'CInputModule' }).vm.$emit('update:modelValue', '100002')
    await nextTick()

    expect(blockDraft.value.options).toMatchObject({
      moduleID: '100002',
      labelField: '',
      descriptionField: '',
      positionField: '',
      groupField: '',
      group: '',
    })
  })

  it('keeps the field options of a saved block when it is opened', async () => {
    const { blockDraft } = mountConfigurator({
      moduleID: MODULE_ID,
      labelField: 'title',
      positionField: 'weight',
    })

    await nextTick()
    expect(blockDraft.value.options).toMatchObject({ labelField: 'title', positionField: 'weight' })
  })
})

describe('record organizer configurator add button', () => {
  const toggle = w =>
    w
      .findAllComponents({ name: 'CInputToggleCard' })
      .find(c => c.props('label') === 'block.recordOrganizer.showAddButton.label')
  const addSelect = w =>
    w
      .findAllComponents({ name: 'CInputSelect' })
      .find(s =>
        s.props('options')?.[0]?.label?.startsWith('block.recordOrganizer.addRecordDisplayOption'),
      )

  it('shows the add button unless the block hides it', () => {
    expect(toggle(mountConfigurator({ moduleID: MODULE_ID }).w).props('modelValue')).toBe(true)
    expect(
      toggle(mountConfigurator({ moduleID: MODULE_ID, hideAddButton: true }).w).props('modelValue'),
    ).toBe(false)
  })

  it('writes hideAddButton when the add button is switched off', async () => {
    const { w, blockDraft } = mountConfigurator({ moduleID: MODULE_ID })
    await toggle(w).vm.$emit('update:modelValue', false)
    expect(blockDraft.value.options.hideAddButton).toBe(true)
  })

  it('offers same tab, new tab and modal for a new record', () => {
    const { w } = mountConfigurator({ moduleID: MODULE_ID })
    expect(
      addSelect(w)
        .props('options')
        .map(o => o.value),
    ).toEqual(['sameTab', 'newTab', 'modal'])
  })

  it('shows where a clicked card opens while the add option is unset, without writing it', () => {
    const { w, blockDraft } = mountConfigurator({ moduleID: MODULE_ID, displayOption: 'modal' })
    expect(addSelect(w).props('modelValue')).toBe('modal')
    expect(blockDraft.value.options.addRecordDisplayOption).toBe('')
  })

  it('shows and writes the add option once set', async () => {
    const { w, blockDraft } = mountConfigurator({
      moduleID: MODULE_ID,
      displayOption: 'modal',
      addRecordDisplayOption: 'newTab',
    })
    expect(addSelect(w).props('modelValue')).toBe('newTab')

    await addSelect(w).vm.$emit('update:modelValue', 'sameTab')
    expect(blockDraft.value.options.addRecordDisplayOption).toBe('sameTab')
  })

  it('disables the add option while the add button is hidden', () => {
    expect(addSelect(mountConfigurator({ moduleID: MODULE_ID }).w).props('disabled')).toBe(false)
    expect(
      addSelect(mountConfigurator({ moduleID: MODULE_ID, hideAddButton: true }).w).props(
        'disabled',
      ),
    ).toBe(true)
  })
})

describe('record organizer configurator navigation', () => {
  const toggle = w =>
    w
      .findAllComponents({ name: 'CInputToggleCard' })
      .find(c => c.props('label') === 'block.recordOrganizer.enableRecordPageNavigation.label')

  it('shows navigation on unless the block switches it off', () => {
    expect(toggle(mountConfigurator({ moduleID: MODULE_ID }).w).props('modelValue')).toBe(true)
    expect(
      toggle(mountConfigurator({ moduleID: MODULE_ID, enableRecordPageNavigation: false }).w).props(
        'modelValue',
      ),
    ).toBe(false)
  })

  it('writes the navigation option when switched', async () => {
    const { w, blockDraft } = mountConfigurator({ moduleID: MODULE_ID })
    await toggle(w).vm.$emit('update:modelValue', false)
    expect(blockDraft.value.options.enableRecordPageNavigation).toBe(false)
  })
})
