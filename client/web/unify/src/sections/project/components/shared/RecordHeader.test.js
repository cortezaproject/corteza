import { mount } from '@vue/test-utils'
import { computed } from 'vue'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import RecordHeader from './RecordHeader.vue'

const require = vi.fn()
vi.mock('primevue/useconfirm', () => ({ useConfirm: () => ({ require }) }))
vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: k => k, locale: { value: 'en' } }) }))

const Button = {
  emits: ['click'],
  template: '<button v-bind="$attrs" @click="$emit(\'click\', $event)" />',
}

const SECTION = { label: 'Policies', icon: 'pi pi-book', hue: 'blue' }

const mountHeader = (props, section = SECTION) =>
  mount(RecordHeader, {
    props: { title: 'Data protection policy', backLabel: 'All policies', ...props },
    global: {
      components: { Button },
      directives: { tooltip: {} },
      provide: { projectPaneSection: computed(() => section) },
      mocks: { $t: k => k },
    },
  })

describe('RecordHeader', () => {
  beforeEach(() => require.mockReset())

  it('names the item, with the section and its own subtitle under it', () => {
    const w = mountHeader({ subtitle: 'Data protection' })
    expect(w.find('[data-test-id="record-title"]').text()).toBe('Data protection policy')
    expect(w.find('[data-test-id="record-subtitle"]').text()).toBe('Policies · Data protection')
  })

  it('names just the section when the item adds nothing', () => {
    const w = mountHeader({})
    expect(w.find('[data-test-id="record-subtitle"]').text()).toBe('Policies')
  })

  it("takes the section's tile when the item names no icon", () => {
    expect(mountHeader({}).find('i.pi-book').exists()).toBe(true)
    const own = mountHeader({ icon: 'pi pi-user', tint: 'emerald' })
    expect(own.find('i.pi-user').exists()).toBe(true)
    expect(own.find('i.pi-book').exists()).toBe(false)
  })

  it('goes back straight away with nothing unsaved', async () => {
    const w = mountHeader({})
    await w.find('[data-test-id="record-back"]').trigger('click')
    expect(w.emitted('back')).toHaveLength(1)
    expect(require).not.toHaveBeenCalled()
  })

  it('asks before dropping unsaved changes, and goes back only on accept', async () => {
    const w = mountHeader({ dirty: true })
    await w.find('[data-test-id="record-back"]').trigger('click')
    expect(w.emitted('back')).toBeUndefined()
    expect(require).toHaveBeenCalledTimes(1)
    require.mock.calls[0][0].accept()
    expect(w.emitted('back')).toHaveLength(1)
  })
})
