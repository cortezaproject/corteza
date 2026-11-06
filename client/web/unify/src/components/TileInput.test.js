import { describe, expect, it, vi } from 'vitest'
import { mount } from '@vue/test-utils'

vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: k => k }) }))
vi.mock('@planetcrust/human-vue', () => ({
  components: {
    CSegmented: {
      name: 'CSegmented',
      props: ['options', 'modelValue', 'testId', 'disabled'],
      emits: ['update:modelValue'],
      template: `<div><button v-for="o in options" :key="o.value" :data-test-id="testId + '-' + o.value"
        :aria-checked="o.value === modelValue" @click="$emit('update:modelValue', o.value)">{{ o.label }}</button></div>`,
    },
    CFileDropZone: {
      name: 'CFileDropZone',
      props: ['previewUrl'],
      emits: ['select', 'clear'],
      template: '<div data-test-id="drop" />',
    },
  },
}))
vi.mock('@/components/ItemTileInput.vue', () => ({
  default: {
    name: 'ItemTileInput',
    props: ['icon', 'iconLabel'],
    template: '<div data-test-id="grid" />',
  },
}))

import TileInput from './TileInput.vue'

const mountTile = props =>
  mount(TileInput, {
    props: { testId: 'ns', ...props },
    global: { stubs: { CFormGroup: { template: '<div><slot /></div>' } }, mocks: { $t: k => k } },
  })

describe('TileInput', () => {
  it('shows only the icon picker while the tile is an icon, unlabelled under the heading', () => {
    const w = mountTile({ mode: 'icon', icon: 'pi pi-folder' })
    expect(w.find('[data-test-id="grid"]').exists()).toBe(true)
    expect(w.find('[data-test-id="drop"]').exists()).toBe(false)
    expect(w.findComponent({ name: 'ItemTileInput' }).props('iconLabel')).toBe('')
  })

  it('shows only the upload while the tile is the logo, with no fitted-in-a-square line', () => {
    const w = mountTile({ mode: 'logo', logoUrl: '/logo.png' })
    expect(w.find('[data-test-id="grid"]').exists()).toBe(false)
    expect(w.findComponent({ name: 'CFileDropZone' }).props('previewUrl')).toBe('/logo.png')
  })

  it('asks for the other mode and passes the upload on', async () => {
    const w = mountTile({ mode: 'icon' })
    await w.find('[data-test-id="ns-tile-mode-logo"]').trigger('click')
    expect(w.emitted('update:mode')).toEqual([['logo']])

    const l = mountTile({ mode: 'logo' })
    l.findComponent({ name: 'CFileDropZone' }).vm.$emit('select', ['f'])
    l.findComponent({ name: 'CFileDropZone' }).vm.$emit('clear')
    expect(l.emitted('logo-select')).toEqual([[['f']]])
    expect(l.emitted('logo-clear')).toHaveLength(1)
  })
})
