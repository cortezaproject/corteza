import { describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'
import { defineComponent, h, nextTick, onMounted, ref } from 'vue'
import PrimeVue from 'primevue/config'
import CEditorAside from './CEditorAside.vue'

let mounts = 0
const Content = defineComponent({
  setup() {
    onMounted(() => mounts++)
    return () => h('input', { 'data-test': 'content' })
  },
})

function mountAside(props: Record<string, unknown>) {
  const open = ref(!!props.open)
  const wrapper = mount(CEditorAside, {
    props: {
      ...props,
      open: open.value,
      'onUpdate:open': (v: boolean) => {
        open.value = v
        wrapper.setProps({ open: v })
      },
    },
    attrs: { class: 'docked-column', style: 'width: 480px' },
    slots: { default: () => h(Content) },
    global: { plugins: [PrimeVue], mocks: { $t: (k: string) => k } },
    attachTo: document.body,
  })
  return { wrapper, open }
}

const panel = (w: ReturnType<typeof mount>) => w.find('[data-editor-aside]')
const shown = (w: ReturnType<typeof mount>) =>
  (panel(w).element as HTMLElement).style.display !== 'none'

describe('CEditorAside', () => {
  it('is the docked column with its given classes, no scrim and no header', () => {
    const { wrapper } = mountAside({ docked: true, label: 'Chat' })
    expect(panel(wrapper).attributes('data-editor-aside')).toBe('docked')
    expect(panel(wrapper).classes()).toContain('docked-column')
    expect(shown(wrapper)).toBe(true)
    expect(wrapper.find('[data-editor-aside-scrim]').exists()).toBe(false)
    expect(wrapper.find('[data-editor-aside-header]').exists()).toBe(false)
    wrapper.unmount()
  })

  it('undocked, is a hidden dialog until opened, without the docked classes', async () => {
    const { wrapper } = mountAside({ docked: false, label: 'Chat' })
    expect(panel(wrapper).attributes('data-editor-aside')).toBe('drawer')
    expect(panel(wrapper).attributes('role')).toBe('dialog')
    expect(panel(wrapper).attributes('aria-label')).toBe('Chat')
    expect(panel(wrapper).classes()).not.toContain('docked-column')
    expect(shown(wrapper)).toBe(false)

    await wrapper.setProps({ open: true })
    expect(shown(wrapper)).toBe(true)
    expect(wrapper.find('[data-editor-aside-header]').text()).toContain('Chat')
    wrapper.unmount()
  })

  it('closes on Escape, the scrim and the close button', async () => {
    const { wrapper, open } = mountAside({ docked: false, open: true, label: 'Chat' })
    await nextTick()

    document.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape' }))
    await nextTick()
    expect(open.value).toBe(false)
    expect(shown(wrapper)).toBe(false)

    await wrapper.setProps({ open: true })
    await wrapper.find('[data-editor-aside-scrim]').trigger('click')
    expect(open.value).toBe(false)

    await wrapper.setProps({ open: true })
    await wrapper.find('[data-editor-aside-close]').trigger('click')
    expect(open.value).toBe(false)
    wrapper.unmount()
  })

  it('keeps its content mounted while closed and across docking', async () => {
    mounts = 0
    const { wrapper } = mountAside({ docked: false, open: true, label: 'Chat' })
    const input = wrapper.find('[data-test="content"]')
    ;(input.element as HTMLInputElement).value = 'draft'

    await wrapper.setProps({ open: false })
    await wrapper.setProps({ open: true })
    await wrapper.setProps({ docked: true })

    expect(mounts).toBe(1)
    expect((wrapper.find('[data-test="content"]').element as HTMLInputElement).value).toBe('draft')
    wrapper.unmount()
  })

  it('closes itself once docked', async () => {
    const { wrapper, open } = mountAside({ docked: false, open: true, label: 'Chat' })
    await wrapper.setProps({ docked: true })
    expect(open.value).toBe(false)
    expect(shown(wrapper)).toBe(true)
    wrapper.unmount()
  })
})
