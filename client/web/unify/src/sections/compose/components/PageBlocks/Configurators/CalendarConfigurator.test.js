import { describe, it, expect, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import { ref } from 'vue'
import { compose } from '@planetcrust/human-js'

const MODULES = [{ moduleID: 'M1', name: 'Activity', fields: [] }]

const stub = (name, props = []) => ({ name, props, template: '<div><slot /></div>' })

vi.mock('@planetcrust/human-vue', () => ({
  components: {
    CInputSelect: { name: 'CInputSelect', template: '<div />' },
    CInputColorPicker: { name: 'CInputColorPicker', props: ['modelValue'], template: '<div />' },
    CInputToggleCard: {
      name: 'CInputToggleCard',
      props: ['modelValue', 'label'],
      emits: ['update:modelValue'],
      template: '<div />',
    },
  },
  useModuleStore: () => ({
    set: MODULES,
    getByID: id => MODULES.find(m => m.moduleID === id),
  }),
}))

vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: k => k }) }))

vi.mock('@/sections/compose/composables/useExpressionScope', () => ({
  useExpressionScope: () => ({ scope: {} }),
}))

import CalendarConfigurator from './CalendarConfigurator.vue'

const SelectStub = {
  name: 'CInputSelect',
  props: ['modelValue', 'options', 'placeholder', 'disabled'],
  template: '<div />',
}

// The feed's module and field mapping go through the shared pickers.
const PickerStub = {
  name: 'CInputModule',
  props: ['modelValue', 'placeholder', 'disabled'],
  template: '<div />',
}

const FieldPickerStub = {
  name: 'CInputModuleField',
  props: ['modelValue', 'moduleID', 'kinds', 'placeholder', 'disabled'],
  template: '<div />',
}

// Renders every feed's editor, as the open detail pane does for the selected one.
const ListDetailStub = {
  name: 'CListDetail',
  props: ['modelValue', 'selected'],
  template:
    '<div><template v-for="(item, index) in modelValue" :key="index"><slot name="detail" :item="item" :index="index" /></template></div>',
}

function mountConfigurator(feed = {}, options = {}) {
  const blockDraft = ref(
    new compose.PageBlockCalendar({
      kind: 'Calendar',
      options: { feeds: [compose.PageBlockCalendar.makeFeed(feed)], ...options },
    }),
  )

  const wrapper = mount(CalendarConfigurator, {
    props: { namespace: { namespaceID: 'N1' }, page: { pageID: 'P0' } },
    global: {
      provide: { blockDraft },
      mocks: { $t: k => k },
      stubs: {
        CInputSelect: SelectStub,
        CFormSection: stub('CFormSection', ['title']),
        CListDetail: ListDetailStub,
        Divider: stub('Divider'),
        Button: stub('Button', ['label', 'icon']),
        Checkbox: { name: 'Checkbox', props: ['modelValue'], template: '<input />' },
        CFormGroup: stub('CFormGroup', ['label']),
        CInputModule: PickerStub,
        CInputModuleField: FieldPickerStub,
        CInputExpression: stub('CInputExpression', ['modelValue']),
        CExpressionHint: stub('CExpressionHint'),
      },
    },
  })

  const sourceSelect = wrapper
    .findAllComponents(SelectStub)
    .find(s => (s.props('options') || []).some(o => o.value === 'system:reminder'))

  return { blockDraft, wrapper, sourceSelect }
}

const draftFeed = draft => draft.value.options.feeds[0]

// The block is re-made from its draft on every open and every save
// (Builder.vue editBlock/commitEditingBlock), so a feed field the model does
// not declare does not survive being chosen.
const roundTrip = draft =>
  compose.PageBlockMaker(JSON.parse(JSON.stringify(draft.value))).options.feeds[0]

describe('CalendarConfigurator event source', () => {
  it('offers every resource the model knows, labelled from its own key', () => {
    const { sourceSelect } = mountConfigurator()

    expect(sourceSelect.props('options')).toEqual([
      { value: 'compose:record', label: 'block.calendar.recordFeed.optionLabel' },
      { value: 'system:reminder', label: 'block.calendar.reminderFeed.optionLabel' },
    ])
  })

  it('starts a new feed on records', () => {
    const { sourceSelect } = mountConfigurator()

    expect(sourceSelect.props('modelValue')).toBe('compose:record')
  })

  it('keeps a reminder source across the block round-trip', async () => {
    const { blockDraft, sourceSelect } = mountConfigurator()

    await sourceSelect.vm.$emit('update:modelValue', 'system:reminder')

    expect(draftFeed(blockDraft).resource).toBe('system:reminder')
    expect(roundTrip(blockDraft).resource).toBe('system:reminder')
  })

  it('shows a stored reminder source as reminders, not records', () => {
    const { sourceSelect } = mountConfigurator({ resource: 'system:reminder' })

    expect(sourceSelect.props('modelValue')).toBe('system:reminder')
  })

  it('asks for a module and field mapping only for a record feed', () => {
    const record = mountConfigurator()
    const reminder = mountConfigurator({ resource: 'system:reminder' })

    const placeholders = w =>
      [...w.findAllComponents(SelectStub), ...w.findAllComponents(PickerStub)]
        .map(s => s.props('placeholder'))
        .filter(Boolean)

    expect(placeholders(record.wrapper)).toContain('block.calendar.recordFeed.modulePlaceholder')
    expect(placeholders(reminder.wrapper)).not.toContain(
      'block.calendar.recordFeed.modulePlaceholder',
    )
  })
})

describe('calendar configurator navigation', () => {
  const toggle = w =>
    w
      .findAllComponents({ name: 'CInputToggleCard' })
      .find(c => c.props('label') === 'block.calendar.view.enableRecordPageNavigation')

  it('shows navigation on unless the block switches it off', () => {
    expect(toggle(mountConfigurator().wrapper).props('modelValue')).toBe(true)
    expect(
      toggle(mountConfigurator({}, { enableRecordPageNavigation: false }).wrapper).props(
        'modelValue',
      ),
    ).toBe(false)
  })

  it('writes the navigation option when switched', async () => {
    const { blockDraft, wrapper } = mountConfigurator()
    await toggle(wrapper).vm.$emit('update:modelValue', false)
    expect(blockDraft.value.options.enableRecordPageNavigation).toBe(false)
  })
})
