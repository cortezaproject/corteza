import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { mount, type VueWrapper } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import ToastEventBus from 'primevue/toasteventbus'
import { h, nextTick } from 'vue'
import { useToastStackStore } from '../../stores/useToastStackStore'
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

    await wrapper!.find('[data-toast-stack]').trigger('mouseenter')
    expect(wrapper!.find('[data-toast-stack]').attributes('data-expanded')).toBe('true')
    expect(slots().some(s => s.attributes('style')?.includes('visibility: hidden'))).toBe(false)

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

  it('shows a reminder with a clock on an amber tile', async () => {
    const { stack } = mountStack()
    stack.push({ kind: 'reminder', title: 'Call Acme' })
    await nextTick()

    expect(cards()[0].attributes('data-toast')).toBe('reminder')
    expect(cards()[0].find('[data-icon-tile] i').classes()).toContain('pi-clock')
    expect(cards()[0].find('[data-icon-tile]').classes().join(' ')).toContain('amber')
  })

  it('drops each card in and lifts it off the bar on a ring in its kind’s hue', async () => {
    const { stack } = mountStack()
    stack.push({ kind: 'error', title: 'Broken' })
    stack.push({ kind: 'notification', title: 'Assigned' })
    await nextTick()

    const [notification, error] = cards().map(c => c.classes())
    expect(notification).toEqual(expect.arrayContaining(['toast-drop', '!shadow-xl', 'ring-1']))
    expect(notification).toContain('ring-indigo-200')
    expect(error).toContain('ring-red-200')
    expect(notification).toContain('motion-reduce:animate-none')
  })
})
