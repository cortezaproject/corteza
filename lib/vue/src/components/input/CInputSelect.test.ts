import { describe, it, expect } from 'vitest'
import { mount, type VueWrapper } from '@vue/test-utils'
import CInputSelect from './CInputSelect.vue'
import CFormGroup from './CFormGroup.vue'

const OPTIONS = [
  { value: 'db', label: 'Database field', icon: 'pi pi-database', hue: 'blue', tone: 'positive' },
  { value: 'file', label: 'Uploaded file', icon: 'pi pi-file', count: 3 },
]

type Props = Record<string, unknown>

const mountSelect = (props: Props = {}) =>
  mount(CInputSelect, { props: { options: OPTIONS, optionValue: 'value', ...props } })

// The option slot Select is handed, rendered for one option.
function option(w: VueWrapper, opt: unknown) {
  const slot = w.findComponent({ name: 'Select' }).vm.$slots.option!
  return mount({ render: () => slot({ option: opt }) })
}

const value = (w: VueWrapper) => w.find('[data-option-part="value"]')

describe('CInputSelect', () => {
  it('emits the value read through optionValue, or the whole option without one', async () => {
    const w = mountSelect()
    w.findComponent({ name: 'Select' }).vm.$emit('update:modelValue', 'file')
    expect(w.emitted('update:modelValue')?.[0]).toEqual(['file'])

    const whole = mount(CInputSelect, { props: { options: OPTIONS, modelValue: OPTIONS[1] } })
    expect(value(whole).text()).toBe('Uploaded file')
  })

  it('draws a plain option as its glyph and label, the count muted after it', () => {
    const w = mountSelect()
    const o = option(w, OPTIONS[1])
    expect(o.find('[data-option-look="plain"]').exists()).toBe(true)
    expect(o.find('[data-option-part="icon"]').classes()).toContain('pi-file')
    expect(o.text()).toContain('Uploaded file')
    expect(o.find('[data-option-part="count"]').text()).toBe('3')
  })

  it('draws the chosen value as its option, without the count', () => {
    const w = mountSelect({ modelValue: 'file' })
    expect(value(w).find('[data-option-part="icon"]').classes()).toContain('pi-file')
    expect(value(w).text()).toBe('Uploaded file')
    expect(value(w).find('[data-option-part="count"]').exists()).toBe(false)
  })

  it('draws a tile option as a soft icon tile in its hue beside the label', () => {
    const w = mountSelect({ optionLook: 'tile', modelValue: 'db' })
    const o = option(w, OPTIONS[0])
    const tile = o.find('[data-icon-tile]')
    expect(tile.classes()).toEqual(expect.arrayContaining(['w-8', 'h-8']))
    expect(tile.find('i').classes()).toContain('pi-database')
    expect(o.find('[data-entity-part="title"]').text()).toBe('Database field')
    expect(value(w).find('[data-icon-tile]').exists()).toBe(true)
    expect(value(w).find('[data-entity-part="title"]').text()).toBe('Database field')
    expect(value(w).classes()).toContain('-my-1')
  })

  it('draws a chip option as a type chip, its glyph tinted in its hue', () => {
    const w = mountSelect({ optionLook: 'chip', modelValue: 'db' })
    const chip = option(w, OPTIONS[0]).find('span.rounded-md')
    expect(chip.text()).toBe('Database field')
    expect(chip.find('i').classes()).toContain('pi-database')
    expect(value(w).find('span.rounded-md').text()).toBe('Database field')
  })

  it('draws a pill option as a pill in its tone', () => {
    const w = mountSelect({ optionLook: 'pill', modelValue: 'db' })
    const pill = option(w, OPTIONS[0]).find('[data-tone]')
    expect(pill.attributes('data-tone')).toBe('green')
    expect(pill.find('[data-pill-part="label"]').text()).toBe('Database field')
    expect(value(w).find('[data-tone]').attributes('data-tone')).toBe('green')
  })

  it("makes each option a hover group, so a tile option's soft tile fills while it is hovered", () => {
    const w = mountSelect({ optionLook: 'tile' })
    const pt = w.findComponent({ name: 'Select' }).props('pt') as { option: { class: string } }
    expect(pt.option.class).toContain('group')
    const tile = option(w, OPTIONS[0]).find('[data-icon-tile]').classes()
    expect(tile).toContain('bg-blue-100')
    expect(tile).toContain('group-hover:bg-blue-600')
  })

  it('falls back when an option lacks an icon, a hue or a tone', () => {
    const bare = { value: 'x', label: 'Bare' }
    const tile = option(mountSelect({ optionLook: 'tile' }), bare)
    expect(tile.find('[data-icon-tile]').exists()).toBe(false)
    expect(tile.text()).toBe('Bare')

    const chip = option(mountSelect({ optionLook: 'chip' }), bare)
    expect(chip.find('i').exists()).toBe(false)
    expect(chip.text()).toBe('Bare')

    const pill = option(mountSelect({ optionLook: 'pill' }), bare)
    expect(pill.find('[data-tone]').attributes('data-tone')).toBe('neutral')

    const plain = option(mountSelect(), bare)
    expect(plain.find('[data-option-part="icon"]').exists()).toBe(false)

    const grey = option(mountSelect({ optionLook: 'tile' }), { ...bare, icon: 'pi pi-tag' })
    expect(grey.find('[data-icon-tile]').exists()).toBe(true)
  })

  it('reads icon, hue and tone through functions', () => {
    const w = mountSelect({
      optionLook: 'pill',
      optionIcon: () => 'pi pi-star',
      optionTone: () => 'negative',
      modelValue: 'file',
    })
    expect(value(w).find('[data-tone]').attributes('data-tone')).toBe('rose')
    expect(value(w).find('i').classes()).toContain('pi-star')
  })

  it('finds the chosen value inside its group when options are grouped', () => {
    const groups = [
      { label: 'Fields', items: OPTIONS },
      { label: 'Other', items: [{ value: 'link', label: 'Link' }] },
    ]
    const w = mountSelect({ options: groups, optionGroupChildren: 'items', modelValue: 'file' })
    expect(value(w).text()).toBe('Uploaded file')
    expect(w.findComponent({ name: 'Select' }).props('optionGroupChildren')).toBe('items')
  })

  it('keeps the placeholder plain while nothing is chosen', () => {
    for (const look of ['plain', 'tile', 'chip', 'pill']) {
      const w = mountSelect({ optionLook: look, modelValue: '', placeholder: 'Pick a place' })
      expect(value(w).exists()).toBe(false)
      expect(w.text()).toContain('Pick a place')
      expect(w.find('[data-icon-tile], [data-tone], i.pi').exists()).toBe(false)
    }
  })

  it('lets the option slot draw an option its own way', () => {
    const w = mount(CInputSelect, {
      props: { options: OPTIONS },
      slots: { option: '<b>custom</b>' },
    })
    expect(option(w, OPTIONS[0]).html()).toContain('<b>custom</b>')
  })

  it('offers no clear button unless asked', () => {
    expect(mountSelect().findComponent({ name: 'Select' }).props('showClear')).toBe(false)
    expect(
      mountSelect({ showClear: true }).findComponent({ name: 'Select' }).props('showClear'),
    ).toBe(true)
  })

  it('hands other attributes to the PrimeVue select and merges its pt with the wrapping', () => {
    const w = mount(CInputSelect, {
      props: { options: OPTIONS },
      attrs: {
        size: 'small',
        inputId: 'place',
        pt: { label: { class: 'mine' }, root: { id: 'r' } },
      },
    })
    const select = w.findComponent({ name: 'Select' })
    expect(select.props('size')).toBe('small')
    expect(select.props('inputId')).toBe('place')
    const pt = select.props('pt') as Record<string, { class?: unknown; id?: string }>
    expect(pt.label.class).toEqual(['whitespace-normal break-words', 'mine'])
    expect(pt.option.class).toBe('group whitespace-normal break-words')
    expect(pt.root.id).toBe('r')
  })

  it('passes a footer through that only appears after the first render', async () => {
    const Host = {
      components: { CInputSelect },
      props: { withFooter: Boolean },
      template: `<CInputSelect :options="[]"><template v-if="withFooter" #footer><u>foot</u></template></CInputSelect>`,
    }
    const w = mount(Host, { props: { withFooter: false } })
    const slots = () => Object.keys(w.findComponent({ name: 'Select' }).vm.$slots)
    expect(slots()).not.toContain('footer')
    await w.setProps({ withFooter: true })
    expect(slots()).toContain('footer')
  })

  it('passes the value, header, footer and empty slots through', () => {
    const w = mount(CInputSelect, {
      props: { options: OPTIONS, optionValue: 'value', modelValue: 'db' },
      slots: { value: '<i>mine</i>', footer: '<u>foot</u>' },
    })
    const slots = w.findComponent({ name: 'Select' }).vm.$slots
    expect(w.html()).toContain('<i>mine</i>')
    expect(value(w).exists()).toBe(false)
    expect(Object.keys(slots)).toEqual(expect.arrayContaining(['footer']))
    expect(Object.keys(slots)).not.toContain('header')
  })

  it('hands PrimeVue no option label for plain values, so they read as themselves', () => {
    const plain = mount(CInputSelect, {
      props: { options: ['English', 'Irish'], modelValue: 'Irish' },
    })
    expect(plain.findComponent({ name: 'Select' }).props('optionLabel')).toBeUndefined()
    expect(value(plain).text()).toBe('Irish')
    expect(mountSelect().findComponent({ name: 'Select' }).props('optionLabel')).toBe('label')
  })

  describe('multiple', () => {
    const mountMany = (props: Props = {}) =>
      mount(CInputSelect, {
        props: { options: OPTIONS, optionValue: 'value', multiple: true, ...props },
      })

    it('is a PrimeVue MultiSelect showing chips, its model an array', () => {
      const w = mountMany({ modelValue: ['db'] })
      const many = w.findComponent({ name: 'MultiSelect' })
      expect(many.exists()).toBe(true)
      expect(many.props('display')).toBe('chip')
      many.vm.$emit('update:modelValue', ['db', 'file'])
      expect(w.emitted('update:modelValue')?.[0]).toEqual([['db', 'file']])
    })

    it('keeps a caller-chosen display, and PrimeVue chips for the plain look', () => {
      const w = mountMany({ modelValue: ['db'] })
      expect(w.findComponent({ name: 'MultiSelect' }).vm.$slots.chip).toBeUndefined()
      const comma = mount(CInputSelect, {
        props: { options: OPTIONS, multiple: true },
        attrs: { display: 'comma' },
      })
      expect(comma.findComponent({ name: 'MultiSelect' }).props('display')).toBe('comma')
    })

    it('draws each chosen value in its look with a remove button', async () => {
      const w = mountMany({ optionLook: 'chip', modelValue: ['db', 'file'] })
      const chips = w.findAll('[data-option-part="value"]')
      expect(chips).toHaveLength(2)
      expect(chips[0].classes()).toContain('rounded-md')
      expect(chips[0].text()).toBe('Database field')
      expect(chips[0].find('i.pi-database').exists()).toBe(true)
      const x = chips[0].find('[data-option-part="remove"]')
      expect(x.attributes('aria-label')).toBe('general.label.removeTag')
      await x.trigger('click')
      expect(w.emitted('update:modelValue')?.[0]).toEqual([['file']])
    })

    it('draws a chosen pill in its tone, and no remove button when disabled', () => {
      const w = mountMany({ optionLook: 'pill', modelValue: ['db'], disabled: true })
      const pill = w.find('[data-option-part="value"]')
      expect(pill.attributes('data-tone')).toBe('green')
      expect(pill.find('[data-option-part="remove"]').exists()).toBe(false)
    })
  })
})

describe('CInputSelect in a CFormGroup', () => {
  const inGroup = (group: Props, select: Props = {}) =>
    mount({
      components: { CFormGroup, CInputSelect },
      data: () => ({ group, select, options: OPTIONS }),
      template:
        '<CFormGroup v-bind="group"><CInputSelect :options="options" placeholder="Pick one" v-bind="select" /></CFormGroup>',
    })
  const select = (w: VueWrapper) => w.findComponent({ name: 'Select' })

  it('is named by the group label, with or without an input id', () => {
    const w = inGroup({ label: 'Source', inputId: 'src' })
    expect(w.find('label').attributes('id')).toBe('src-label')
    expect(select(w).props('ariaLabelledby')).toBe('src-label')
    expect(w.find('[role="combobox"]').attributes('aria-labelledby')).toBe('src-label')

    const bare = inGroup({ label: 'Source' })
    const id = bare.find('label').attributes('id')
    expect(id).toMatch(/-label$/)
    expect(select(bare).props('ariaLabelledby')).toBe(id)
  })

  it('keeps a name the caller gave, and takes none from a group without a label', () => {
    expect(
      select(inGroup({ label: 'Source' }, { 'aria-label': 'Mine' })).props('ariaLabelledby'),
    ).toBeFalsy()
    expect(select(inGroup({})).props('ariaLabelledby')).toBeFalsy()
  })
})
