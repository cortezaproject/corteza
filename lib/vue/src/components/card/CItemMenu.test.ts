import { describe, it, expect, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import CItemMenu from './CItemMenu.vue'

const items = () => [
  { key: 'delete', label: 'Delete', icon: 'pi pi-trash', danger: true, command: vi.fn() },
  { key: 'duplicate', label: 'Duplicate', icon: 'pi pi-copy', command: vi.fn() },
  { key: 'permissions', label: 'Permissions', icon: 'pi pi-lock', command: vi.fn() },
]

const open = async (w: ReturnType<typeof mount>) => {
  await w.find('[data-test-id="rule-menu"]').trigger('click')
  await w.vm.$nextTick()
}

describe('CItemMenu', () => {
  it('shows nothing without items', () => {
    const w = mount(CItemMenu, { props: { items: [], label: 'Actions', testId: 'rule-menu' } })
    expect(w.find('[data-test-id="rule-menu"]').exists()).toBe(false)
  })

  it('labels the button and lists danger items last, after a rule', async () => {
    const w = mount(CItemMenu, {
      props: { items: items(), label: 'Actions for Bulk deletion', testId: 'rule-menu' },
      attachTo: document.body,
    })
    const button = w.find('[data-test-id="rule-menu"]')
    expect(button.attributes('aria-label')).toBe('Actions for Bulk deletion')
    expect(button.attributes('aria-haspopup')).toBe('true')
    await open(w)
    const keys = Array.from(document.querySelectorAll('[data-test-id^="rule-menu-"]')).map(e =>
      e.getAttribute('data-test-id'),
    )
    expect(keys).toEqual(['rule-menu-duplicate', 'rule-menu-permissions', 'rule-menu-delete'])
    expect(document.querySelectorAll('[role="separator"]').length).toBe(1)
    expect(document.querySelector('[data-test-id="rule-menu-delete"]')!.className).toContain(
      'text-red-600',
    )
    w.unmount()
  })

  it('runs the picked item and emits it', async () => {
    const list = items()
    const w = mount(CItemMenu, {
      props: { items: list, label: 'Actions', testId: 'rule-menu' },
      attachTo: document.body,
    })
    await open(w)
    ;(document.querySelector('[data-test-id="rule-menu-duplicate"]') as HTMLElement).click()
    await w.vm.$nextTick()
    expect(list[1].command).toHaveBeenCalledOnce()
    expect(list[0].command).not.toHaveBeenCalled()
    expect(w.emitted('select')?.[0]?.[0]).toMatchObject({ key: 'duplicate' })
    w.unmount()
  })

  it('keeps its click from reaching the card or row around it', async () => {
    const outer = vi.fn()
    const w = mount(
      {
        components: { CItemMenu },
        template: `<div @click="outer"><CItemMenu :items="items" label="Actions" test-id="rule-menu" /></div>`,
        setup: () => ({ outer, items: items() }),
      },
      { attachTo: document.body },
    )
    await w.find('[data-test-id="rule-menu"]').trigger('click')
    expect(outer).not.toHaveBeenCalled()
    w.unmount()
  })
})
