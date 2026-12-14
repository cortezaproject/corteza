import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { mount, type VueWrapper } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import ToastEventBus from 'primevue/toasteventbus'
import { h, nextTick } from 'vue'
import { useToastStackStore } from '../../stores/useToastStackStore'
import { useRightSidebarStore } from '../../stores/useRightSidebarStore'
import CToastStack from './CToastStack.vue'
import { fromPrimeMessage } from './primeMessage'

let wrapper: VueWrapper | undefined

function mountStack() {
  const pinia = createPinia()
  setActivePinia(pinia)
  wrapper = mount(CToastStack, { global: { plugins: [pinia] } })
  return { wrapper, stack: useToastStackStore() }
}

const cards = () => wrapper!.findAll('[data-toast]')

beforeEach(() => vi.useFakeTimers())
afterEach(() => {
  wrapper?.unmount()
  wrapper = undefined
  vi.useRealTimers()
})

describe('fromPrimeMessage', () => {
  it('takes severity as the kind and summary as the title', () => {
    expect(
      fromPrimeMessage({ severity: 'warn', summary: 'Careful', detail: 'x', life: 3000 }),
    ).toMatchObject({ kind: 'warn', title: 'Careful', detail: 'x', life: 3000 })
  })

  it('titles a message without a summary by its detail, and keeps one without life', () => {
    expect(fromPrimeMessage({ severity: 'secondary', detail: 'Only detail' })).toMatchObject({
      kind: 'info',
      title: 'Only detail',
      detail: '',
      life: undefined,
    })
  })
})

describe('CToastStack', () => {
  it('shows what $toast and useToast() add through the PrimeVue bus', async () => {
    mountStack()
    ToastEventBus.emit('add', {
      severity: 'success',
      summary: 'Success',
      detail: 'Saved',
      life: 7000,
    })
    ToastEventBus.emit('add', { severity: 'error', summary: 'Error', detail: 'Nope', life: 7000 })
    await nextTick()

    expect(cards().map(c => c.attributes('data-toast'))).toEqual(['error', 'success'])
    expect(cards()[0].find('[data-toast-title]').text()).toBe('Error')
    expect(cards()[0].find('[data-toast-detail]').text()).toBe('Nope')
  })

  it('leaves a grouped message to its own <Toast group>', async () => {
    mountStack()
    ToastEventBus.emit('add', { severity: 'info', summary: 'Grouped', group: 'tl' })
    await nextTick()
    expect(cards()).toHaveLength(0)
  })

  it('drops a message PrimeVue removes, and all of them on remove-all-groups', async () => {
    const { stack } = mountStack()
    const a = { severity: 'info', summary: 'a' }
    ToastEventBus.emit('add', a)
    ToastEventBus.emit('add', { severity: 'info', summary: 'b' })
    stack.push({ kind: 'notification', title: 'mine' })
    ToastEventBus.emit('remove', a)
    expect(stack.items.map(it => it.title)).toEqual(['b', 'mine'])

    ToastEventBus.emit('remove-all-groups')
    expect(stack.items.map(it => it.title)).toEqual(['mine'])
  })

  it('shows a repeat once, with its count', async () => {
    const { stack } = mountStack()
    for (let i = 0; i < 3; i++) stack.push({ kind: 'success', title: 'Saved' })
    await nextTick()
    expect(cards()).toHaveLength(1)
    expect(wrapper!.find('[data-toast-count]').text()).toBe('×3')
  })

  it('peeks two cards under the front one and fans all out while hovered', async () => {
    const { stack } = mountStack()
    ;['a', 'b', 'c', 'd'].forEach(title => stack.push({ kind: 'info', title, life: 7000 }))
    await nextTick()

    const slots = () => wrapper!.findAll('[data-toast-slot]')
    expect(slots().map(s => s.attributes('style')?.includes('visibility: hidden'))).toEqual([
      false,
      false,
      false,
      true,
    ])

    // A peeking card shows its edge, never its text.
    expect(cards().map(c => c.classes().includes('[&>*]:invisible'))).toEqual([
      false,
      true,
      true,
      true,
    ])

    await wrapper!.find('[data-toast-stack]').trigger('mouseenter')
    expect(wrapper!.find('[data-toast-stack]').attributes('data-expanded')).toBe('true')
    expect(slots().some(s => s.attributes('style')?.includes('visibility: hidden'))).toBe(false)
    expect(cards().some(c => c.classes().includes('[&>*]:invisible'))).toBe(false)

    // Hovered, nothing times out.
    vi.advanceTimersByTime(30_000)
    expect(stack.items).toHaveLength(4)

    await wrapper!.find('[data-toast-stack]').trigger('mouseleave')
    expect(wrapper!.find('[data-toast-stack]').attributes('data-expanded')).toBeUndefined()
    vi.advanceTimersByTime(7000)
    expect(stack.items).toHaveLength(0)
  })

  it('closes a card from its close button, and runs an action once', async () => {
    const { stack } = mountStack()
    const run = vi.fn()
    stack.push({ kind: 'info', title: 'closable' })
    stack.push({ kind: 'notification', title: 'Assigned', action: { label: 'Open', run } })
    await nextTick()

    await cards()[0].find('[data-toast-action]').trigger('click')
    expect(run).toHaveBeenCalledTimes(1)
    expect(stack.items.map(it => it.title)).toEqual(['closable'])

    await cards()[0].find('[data-toast-close]').trigger('click')
    expect(stack.items).toHaveLength(0)
  })

  it('renders a prompt card ahead of newer messages, with its component inside', async () => {
    const { stack } = mountStack()
    stack.push({
      kind: 'info',
      title: 'Approve?',
      leads: true,
      component: {
        props: ['payload'],
        render(this: any) {
          return h('p', { 'data-prompt-body': '' }, this.payload)
        },
      },
      bind: () => ({ payload: 'body' }),
    })
    stack.push({ kind: 'success', title: 'Saved' })
    await nextTick()

    expect(cards()[0].attributes('data-toast-prompt')).toBe('')
    expect(cards()[0].find('[data-prompt-body]').text()).toBe('body')
  })

  it('sits 8px from the top of the window, over the top bar', async () => {
    const { stack } = mountStack()
    stack.push({ kind: 'info', title: 'Hello' })
    await nextTick()

    expect(wrapper!.find('[data-toast-stack]').classes()).toContain('top-2')
  })

  it('shows a reminder with a clock on a blue tile', async () => {
    const { stack } = mountStack()
    stack.push({ kind: 'reminder', title: 'Call Acme' })
    await nextTick()

    expect(cards()[0].attributes('data-toast')).toBe('reminder')
    expect(cards()[0].find('[data-icon-tile] i').classes()).toContain('pi-clock')
    expect(cards()[0].find('[data-icon-tile]').classes().join(' ')).toContain('blue')
  })

  it('keeps the fanned-out list inside the window and scrolls it', async () => {
    const { stack } = mountStack()
    ;['a', 'b'].forEach(title => stack.push({ kind: 'info', title }))
    await nextTick()
    const scroller = () => wrapper!.find('[data-toast-scroller]')
    expect(scroller().attributes('style')).toBeUndefined()

    await wrapper!.find('[data-toast-stack]').trigger('mouseenter')
    expect(scroller().classes()).toEqual(expect.arrayContaining(['overflow-y-auto']))
    expect(scroller().attributes('style')).toContain('max-height: calc(100dvh - 16px)')

    stack.push({ kind: 'info', title: 'c' })
    await nextTick()
    // The header row above takes 44px and its 8px gap.
    expect(scroller().attributes('style')).toContain('max-height: calc(100dvh - 68px)')
  })

  it('shows three lines of a detail folded and all of it fanned out', async () => {
    const { stack } = mountStack()
    stack.push({ kind: 'error', title: 'Broken', detail: 'long '.repeat(200) })
    await nextTick()
    const detail = () => wrapper!.find('[data-toast-detail]')
    expect(detail().classes()).toContain('line-clamp-3')

    await wrapper!.find('[data-toast-stack]').trigger('mouseenter')
    expect(detail().classes()).not.toContain('line-clamp-3')
  })

  it('fans out under a total and a Clear all that leaves a waiting prompt', async () => {
    const { stack } = mountStack()
    const onClose = vi.fn()
    stack.push({ kind: 'info', title: 'Approve?', leads: true, component: { render: () => null } })
    stack.push({ kind: 'success', title: 'Saved' })
    await nextTick()
    await wrapper!.find('[data-toast-stack]').trigger('mouseenter')
    expect(wrapper!.find('[data-toast-header]').exists()).toBe(false)

    stack.push({ kind: 'error', title: 'Broken', onClose })
    await nextTick()
    const header = wrapper!.find('[data-toast-header]')
    expect(header.exists()).toBe(true)
    expect(header.element.nextElementSibling?.hasAttribute('data-toast-scroller')).toBe(true)
    expect(header.find('[data-toast-total]').text()).toBe('general.toastStack.total')
    // 42px inside the panel's border, as the scroller's cap reckons it.
    expect(header.find('[data-section-part="body"]').classes()).not.toContain('p-4')
    expect(header.find('[data-toast-total]').element.parentElement!.classList).toContain(
      'h-[2.625rem]',
    )

    await header.find('[data-toast-clear-all]').trigger('click')
    expect(stack.items.map(it => it.title)).toEqual(['Approve?'])
    expect(onClose).toHaveBeenCalledTimes(1)
  })

  it('counts the cards behind the two peeks while folded', async () => {
    const { stack } = mountStack()
    ;['a', 'b', 'c'].forEach(title => stack.push({ kind: 'info', title }))
    await nextTick()
    expect(wrapper!.find('[data-toast-more]').exists()).toBe(false)
    ;['d', 'e'].forEach(title => stack.push({ kind: 'info', title }))
    await nextTick()
    expect(wrapper!.find('[data-toast-more]').text()).toBe('+2')

    await wrapper!.find('[data-toast-stack]').trigger('mouseenter')
    expect(wrapper!.find('[data-toast-more]').exists()).toBe(false)
  })

  it('stands two notifications as one card that opens their panel', async () => {
    const { stack } = mountStack()
    const sidebar = useRightSidebarStore()
    const run = vi.fn()
    stack.push({ kind: 'error', title: 'Broken' })
    stack.push({ kind: 'notification', title: 'First', life: 7000, action: { label: 'Open', run } })
    await nextTick()
    expect(cards().map(c => c.attributes('data-toast-group'))).toEqual([undefined, undefined])

    stack.push({
      kind: 'notification',
      title: 'Second',
      life: 9000,
      action: { label: 'Open', run },
    })
    await nextTick()
    expect(cards()).toHaveLength(2)
    const group = cards()[0]
    expect(group.attributes('data-toast')).toBe('notification')
    expect(group.attributes('data-toast-group')).toBe('2')
    expect(group.find('[data-toast-title]').text()).toBe('general.toastStack.groups.notification')
    expect(group.find('[data-toast-detail]').text()).toBe('Second · First')

    // Each member keeps its own time: one left is a plain card again.
    vi.advanceTimersByTime(7000)
    await nextTick()
    expect(cards()[0].attributes('data-toast-group')).toBeUndefined()
    expect(cards()[0].find('[data-toast-title]').text()).toBe('Second')

    stack.push({ kind: 'notification', title: 'Third', action: { label: 'Open', run } })
    await nextTick()
    await cards()[0].find('[data-toast-action]').trigger('click')
    expect(sidebar.activePanel).toBe('notifications')
    expect(run).not.toHaveBeenCalled()
    expect(stack.items.map(it => it.title)).toEqual(['Broken'])
  })

  it('closes every reminder of a group from its close button, never a prompt', async () => {
    const { stack } = mountStack()
    const onClose = vi.fn()
    stack.push({ kind: 'reminder', title: 'Call Acme', onClose })
    stack.push({ kind: 'reminder', title: 'Call Beta', onClose })
    stack.push({ kind: 'info', title: 'Approve?', leads: true, component: { render: () => null } })
    await nextTick()
    expect(cards()).toHaveLength(2)
    expect(cards()[1].attributes('data-toast-group')).toBe('2')

    await cards()[1].find('[data-toast-close]').trigger('click')
    expect(onClose).toHaveBeenCalledTimes(2)
    expect(stack.items.map(it => it.title)).toEqual(['Approve?'])
  })

  it('drops each card in and lifts it off the bar on a ring in its kind’s hue', async () => {
    const { stack } = mountStack()
    stack.push({ kind: 'error', title: 'Broken' })
    stack.push({ kind: 'notification', title: 'Assigned' })
    await nextTick()

    const [notification, error] = cards().map(c => c.classes())
    expect(notification).toEqual(expect.arrayContaining(['toast-drop', '!shadow-xl', 'ring-1']))
    expect(notification).toContain('ring-blue-200')
    expect(error).toContain('ring-red-200')
    expect(notification).toContain('motion-reduce:animate-none')
  })
})
