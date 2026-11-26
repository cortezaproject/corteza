import { describe, it, expect, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import { ref } from 'vue'

const PAGES = [
  { pageID: 'P1', title: 'Target Page', handle: 'target', selfID: '0', moduleID: '0' },
  { pageID: 'P2', title: 'Sub One', handle: 'sub-one', selfID: 'P1', moduleID: '0' },
  { pageID: 'P9', title: 'Thing Record', handle: 'thing', selfID: '0', moduleID: 'M1' },
]

const stub = (name, props = []) => ({ name, props, template: '<div><slot /></div>' })

vi.mock('@planetcrust/human-vue', () => ({
  components: {
    CInputExpression: { name: 'CInputExpression', template: '<div />' },
    CInputSelect: { name: 'CInputSelect', template: '<div />' },
    CInputColorPicker: { name: 'CInputColorPicker', props: ['modelValue'], template: '<div />' },
    CInputToggleCard: {
      name: 'CInputToggleCard',
      props: ['modelValue', 'label'],
      template: '<div />',
    },
  },
  usePageStore: () => ({ set: PAGES, getByID: id => PAGES.find(p => p.pageID === id) }),
  usePageLayoutStore: () => ({ getByPageID: () => [] }),
}))

vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: k => k }) }))

vi.mock('@/sections/compose/composables/useExpressionScope', () => ({
  useExpressionScope: () => ({ scope: {} }),
}))

import NavigationConfigurator from './NavigationConfigurator.vue'

// Renders every item's editor, as the open detail pane does for the selected one.
const ListDetailStub = {
  name: 'CListDetail',
  props: ['modelValue', 'selected'],
  template:
    '<div><template v-for="(item, index) in modelValue" :key="index"><slot name="detail" :item="item" :index="index" /></template></div>',
}

const SelectStub = {
  name: 'CInputSelect',
  props: ['modelValue', 'options', 'placeholder', 'disabled'],
  template: '<div />',
}

function mountConfigurator(navItem) {
  const blockDraft = ref({ options: { navigationItems: [navItem] } })

  const wrapper = mount(NavigationConfigurator, {
    props: { namespace: { namespaceID: 'N1' }, page: { pageID: 'P0' } },
    global: {
      provide: { blockDraft },
      mocks: { $t: k => k },
      stubs: {
        CInputSelect: SelectStub,
        CFormSection: stub('CFormSection', ['title']),
        Divider: stub('Divider'),
        CListDetail: ListDetailStub,
        Button: stub('Button', ['label', 'icon']),
        InputText: { name: 'InputText', props: ['modelValue'], template: '<input />' },
        CFormGroup: stub('CFormGroup', ['label']),
        CInputExpression: stub('CInputExpression', ['modelValue']),
        CExpressionHint: stub('CExpressionHint'),
      },
    },
  })

  // The page chooser is the one carrying the choose-a-page placeholder.
  const pageSelect = wrapper
    .findAllComponents(SelectStub)
    .find(s => s.props('placeholder') === 'block.navigation.selectPage')

  return { blockDraft, wrapper, pageSelect }
}

const composeItem = (label = '') => ({
  type: 'compose',
  options: { enabled: true, item: { label } },
})

const item = draft => draft.value.options.navigationItems[0].options.item

describe('NavigationConfigurator compose page', () => {
  it('names an unnamed item after the page picked for it', async () => {
    const { blockDraft, pageSelect } = mountConfigurator(composeItem(''))

    await pageSelect.vm.$emit('update:modelValue', 'P1')

    expect(item(blockDraft).label).toBe('Target Page')
    expect(item(blockDraft).pageID).toBe('P1')
  })

  it('leaves a label the author typed alone', async () => {
    const { blockDraft, pageSelect } = mountConfigurator(composeItem('My own name'))

    await pageSelect.vm.$emit('update:modelValue', 'P1')

    expect(item(blockDraft).label).toBe('My own name')
  })

  it('drops the layout, which belonged to the page being replaced', async () => {
    const navItem = composeItem('Old')
    navItem.options.item.pageLayoutID = 'L7'
    const { blockDraft, pageSelect } = mountConfigurator(navItem)

    await pageSelect.vm.$emit('update:modelValue', 'P9')

    expect(item(blockDraft).pageLayoutID).toBe('')
  })

  it('offers the sub-pages toggle only for a page that has sub-pages', () => {
    const withKids = mountConfigurator({ ...composeItem('A'), options: { item: { pageID: 'P1' } } })
    const without = mountConfigurator({ ...composeItem('B'), options: { item: { pageID: 'P9' } } })

    const subPagesToggle = w =>
      w
        .findAllComponents({ name: 'CInputToggleCard' })
        .find(c => c.props('label') === 'block.navigation.displaySubPages')

    expect(subPagesToggle(withKids.wrapper)).toBeTruthy()
    expect(subPagesToggle(without.wrapper)).toBeUndefined()
  })

  it('offers a layout chooser for a compose item', () => {
    const { wrapper } = mountConfigurator({
      ...composeItem('A'),
      options: { item: { pageID: 'P1' } },
    })

    const layoutSelect = wrapper
      .findAllComponents(SelectStub)
      .find(s => s.props('placeholder') === 'block.navigation.defaultLayout')

    expect(layoutSelect).toBeTruthy()
  })
})

describe('NavigationConfigurator item colours', () => {
  it('writes the colours onto the item options', async () => {
    const { blockDraft, wrapper } = mountConfigurator({
      type: 'url',
      options: { enabled: true, textColor: '#00FF00', item: { label: 'Out', url: 'x' } },
    })
    const [text, background] = wrapper.findAllComponents({ name: 'CInputColorPicker' })

    expect(text.props('modelValue')).toBe('#00FF00')

    await background.vm.$emit('update:modelValue', '#0000FF')

    const options = blockDraft.value.options.navigationItems[0].options
    expect(options.backgroundColor).toBe('#0000FF')
    expect(options.textColor).toBe('#00FF00')
    expect(options.item.backgroundColor).toBeUndefined()
  })
})

const toggle = (w, label) =>
  w.findAllComponents({ name: 'CInputToggleCard' }).find(c => c.props('label') === label)

describe('NavigationConfigurator alignment', () => {
  const alignmentSelect = w =>
    w.findAllComponents(SelectStub).find(s => s.props('options')?.[0]?.value === 'left')

  function mountWithDisplay(display) {
    const blockDraft = ref({ options: { display, navigationItems: [] } })
    return mount(NavigationConfigurator, {
      props: { namespace: { namespaceID: 'N1' }, page: { pageID: 'P0' } },
      global: {
        provide: { blockDraft },
        mocks: { $t: k => k },
        stubs: {
          CInputSelect: SelectStub,
          CFormSection: stub('CFormSection', ['title']),
          CListDetail: ListDetailStub,
          Button: stub('Button', ['label', 'icon']),
          CFormGroup: stub('CFormGroup', ['label']),
        },
      },
    })
  }

  it('is off while the items are justified, where it has no effect', () => {
    expect(alignmentSelect(mountWithDisplay({ justify: 'justify' })).props('disabled')).toBe(true)
  })

  it('is on when the items are not justified', () => {
    expect(alignmentSelect(mountWithDisplay({ justify: 'none' })).props('disabled')).toBe(false)
  })
})

describe('NavigationConfigurator enabled', () => {
  it('turns a disabled item back on', async () => {
    const { blockDraft, wrapper } = mountConfigurator({
      type: 'url',
      options: { enabled: false, item: { label: 'Out', url: 'x' } },
    })
    const enabled = toggle(wrapper, 'block.navigation.enabled')

    expect(enabled.props('modelValue')).toBe(false)
    await enabled.vm.$emit('update:modelValue', true)

    expect(blockDraft.value.options.navigationItems[0].options.enabled).toBe(true)
  })
})

describe('NavigationConfigurator dropdown', () => {
  const dropdownItem = (dropdown = { label: 'Stock', items: [] }, extra = {}) => ({
    type: 'dropdown',
    options: { enabled: true, item: { dropdown, ...extra } },
  })
  const labelInput = w => w.findAllComponents({ name: 'InputText' })[0]

  it('edits the label the dropdown keeps', async () => {
    const { blockDraft, wrapper } = mountConfigurator(dropdownItem())

    expect(labelInput(wrapper).props('modelValue')).toBe('Stock')
    await labelInput(wrapper).vm.$emit('update:modelValue', 'Warehouses')

    expect(item(blockDraft).dropdown.label).toBe('Warehouses')
    expect(item(blockDraft).label).toBeUndefined()
  })

  it('picks the side the dropdown opens on', async () => {
    const { blockDraft, wrapper } = mountConfigurator(dropdownItem(undefined, { align: 'bottom' }))
    const align = wrapper
      .findAllComponents(SelectStub)
      .find(s => s.props('options')?.some(o => o.value === 'top'))

    expect(align.props('modelValue')).toBe('bottom')
    await align.vm.$emit('update:modelValue', 'right')

    expect(item(blockDraft).align).toBe('right')
  })

  it('keeps an entry marked as a delimiter editable', () => {
    const { wrapper } = mountConfigurator(
      dropdownItem({ label: 'Stock', items: [{ label: 'A', url: 'a', delimiter: true }] }),
    )

    expect(
      wrapper.findAllComponents({ name: 'InputText' }).map(i => i.props('modelValue')),
    ).toContain('A')
  })

  it('takes an entry URL in an interpolation input', () => {
    const { wrapper } = mountConfigurator(
      dropdownItem({ label: 'Stock', items: [{ label: 'A', url: '/r/${recordID}' }] }),
    )
    const url = wrapper
      .findAllComponents({ name: 'CInputExpression' })
      .find(c => c.props('modelValue') === '/r/${recordID}')

    expect(url).toBeTruthy()
    expect(url.attributes('dialect')).toBe('interpolation')
  })
})
