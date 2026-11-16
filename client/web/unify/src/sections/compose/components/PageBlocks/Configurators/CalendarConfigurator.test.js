import { describe, it, expect, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import { ref } from 'vue'
import { compose } from '@planetcrust/human-js'

const MODULES = [
  { moduleID: 'M1', name: 'Activity', fields: [] },
  { moduleID: 'M2', name: 'Meetings', fields: [], meta: { icon: 'pi pi-users', color: 'blue' } },
  { moduleID: 'M3', name: 'Deadlines', fields: [], meta: { icon: 'pi pi-flag' } },
]

const stub = (name, props = []) => ({ name, props, template: '<div><slot /></div>' })

vi.mock('@planetcrust/human-vue', () => ({
  // The icon list and kinds the feed identity reads, as far as these tests use them.
  ITEM_ICONS: ['pi pi-users', 'pi pi-flag'],
  RESOURCE_KINDS: {
    'system:reminder': { icon: 'pi pi-clock', hue: 'amber' },
    'compose:module': { icon: 'pi pi-database', hue: 'indigo' },
  },
  isHue: name => ['blue', 'amber', 'indigo'].includes(name),
  components: {
    CSegmented: {
      name: 'CSegmented',
      props: ['options', 'modelValue', 'testId'],
      emits: ['update:modelValue'],
      template: '<div />',
    },
    CTypeChip: { name: 'CTypeChip', props: ['icon', 'hue', 'label'], template: '<span />' },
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
        CFormGroup: {
          name: 'CFormGroup',
          props: ['label'],
          template: '<div><slot name="actions" /><slot /></div>',
        },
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

describe('CalendarConfigurator event colour', () => {
  const segmented = w => w.findComponent({ name: 'CSegmented' })
  const picker = w => w.findComponent({ name: 'CInputColorPicker' })
  const record = (moduleID, options = {}) => ({
    resource: 'compose:record',
    options: { moduleID, ...options },
  })

  it("offers a module's own icon and colour, and shows them in place of the picker", () => {
    const { wrapper } = mountConfigurator(record('M2', { colorSource: 'module' }))

    expect(
      segmented(wrapper)
        .props('options')
        .map(o => o.label),
    ).toEqual(['block.calendar.colorSource.module', 'block.calendar.colorSource.custom'])
    expect(segmented(wrapper).props('modelValue')).toBe('module')
    expect(wrapper.findComponent({ name: 'CTypeChip' }).props()).toMatchObject({
      icon: 'pi pi-users',
      hue: 'blue',
    })
    expect(picker(wrapper).exists()).toBe(false)
  })

  it('shows an icon-only module in its sidebar colour, in place of the picker', () => {
    const { wrapper } = mountConfigurator(record('M3', { colorSource: 'module' }))

    expect(segmented(wrapper).props('options')[0].label).toBe('block.calendar.colorSource.module')
    expect(wrapper.findComponent({ name: 'CTypeChip' }).props()).toMatchObject({
      icon: 'pi pi-flag',
      hue: 'indigo',
    })
    expect(picker(wrapper).exists()).toBe(false)
  })

  it('offers only a custom colour for a module with neither', () => {
    const { wrapper } = mountConfigurator(record('M1', { colorSource: 'module' }))

    expect(segmented(wrapper).exists()).toBe(false)
    expect(picker(wrapper).exists()).toBe(true)
  })

  it('shows a feed saved before the choice as a custom colour, and leaves it untouched', () => {
    const { blockDraft, wrapper } = mountConfigurator(record('M2'))

    expect(segmented(wrapper).props('modelValue')).toBe('custom')
    expect(picker(wrapper).exists()).toBe(true)
    expect(draftFeed(blockDraft).options.colorSource).toBe('custom')
  })

  it("offers a reminder feed the reminder's own icon and colour", () => {
    const { wrapper } = mountConfigurator({ resource: 'system:reminder' })

    expect(segmented(wrapper).props('options')[0].label).toBe('block.calendar.colorSource.reminder')
  })

  it('switches the source and keeps it across the block round-trip', async () => {
    const { blockDraft, wrapper } = mountConfigurator(record('M2'))

    await segmented(wrapper).vm.$emit('update:modelValue', 'module')

    expect(draftFeed(blockDraft).options.colorSource).toBe('module')
    expect(roundTrip(blockDraft).options.colorSource).toBe('module')
  })

  it('starts a new feed following its module', async () => {
    const { blockDraft, wrapper } = mountConfigurator(record('M2'))

    const add = wrapper
      .findAllComponents({ name: 'Button' })
      .find(b => b.props('label') === 'general.label.add')
    await add.vm.$emit('click')

    expect(blockDraft.value.options.feeds).toHaveLength(2)
    const added = blockDraft.value.options.feeds.at(-1)
    expect(added.resource).toBe('compose:record')
    expect(added.options.colorSource).toBe('module')
  })
})
