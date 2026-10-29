import { describe, it, expect } from 'vitest'
import { mount, type VueWrapper } from '@vue/test-utils'
import CInputSelect from './CInputSelect.vue'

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
})
