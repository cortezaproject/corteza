import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { createPinia, setActivePinia } from 'pinia'
import { useToastStackStore } from './useToastStackStore'

beforeEach(() => {
  setActivePinia(createPinia())
  vi.useFakeTimers()
})

afterEach(() => {
  vi.useRealTimers()
})

describe('useToastStackStore', () => {
  it('counts a repeat up instead of adding a card', () => {
    const stack = useToastStackStore()
    for (let i = 0; i < 5; i++) stack.push({ kind: 'success', title: 'Saved', detail: 'Lead' })
    stack.push({ kind: 'success', title: 'Saved', detail: 'Contact' })

    expect(stack.items).toHaveLength(2)
    expect(stack.items.find(it => it.detail === 'Lead')?.count).toBe(5)
  })

  it('keeps an error until it is closed, and times the others out', () => {
    const stack = useToastStackStore()
    stack.push({ kind: 'error', title: 'Could not save', life: 7000 })
    stack.push({ kind: 'success', title: 'Saved', life: 7000 })

    vi.advanceTimersByTime(10_000)

    expect(stack.items.map(it => it.kind)).toEqual(['error'])
  })

  it('keeps an item that has no life', () => {
    const stack = useToastStackStore()
    stack.push({ kind: 'info', title: 'Stays' })
    vi.advanceTimersByTime(60_000)
    expect(stack.items).toHaveLength(1)
  })

  it('restarts the timer on a repeat', () => {
    const stack = useToastStackStore()
    stack.push({ kind: 'info', title: 'Hi', life: 7000 })
    vi.advanceTimersByTime(5000)
    stack.push({ kind: 'info', title: 'Hi', life: 7000 })
    vi.advanceTimersByTime(5000)
    expect(stack.items).toHaveLength(1)
    vi.advanceTimersByTime(2500)
    expect(stack.items).toHaveLength(0)
  })

  it('stops the clock while paused and runs out the rest after', () => {
    const stack = useToastStackStore()
    stack.push({ kind: 'info', title: 'Hi', life: 7000 })
    vi.advanceTimersByTime(5000)
    stack.pause()
    vi.advanceTimersByTime(30_000)
    expect(stack.items).toHaveLength(1)

    stack.resume()
    vi.advanceTimersByTime(1900)
    expect(stack.items).toHaveLength(1)
    vi.advanceTimersByTime(200)
    expect(stack.items).toHaveLength(0)
  })

  it('puts leading items first, then the newest first', () => {
    const stack = useToastStackStore()
    stack.push({ kind: 'success', title: 'one' })
    stack.push({ id: 'p', kind: 'prompt', title: 'answer me', leads: true })
    stack.push({ kind: 'error', title: 'two' })

    expect(stack.ordered.map(it => it.title)).toEqual(['answer me', 'two', 'one'])
  })

  it('tells the owner on close and timeout, never on a silent remove', () => {
    const stack = useToastStackStore()
    const onClose = vi.fn()
    const a = stack.push({ kind: 'info', title: 'a', onClose })
    stack.push({ kind: 'info', title: 'b', life: 1000, onClose })
    const c = stack.push({ kind: 'info', title: 'c', onClose })

    stack.close(a)
    vi.advanceTimersByTime(1000)
    stack.remove(c, { silent: true })

    expect(onClose).toHaveBeenCalledTimes(2)
    expect(stack.items).toHaveLength(0)
  })

  it('never merges an item that renders its own component', () => {
    const stack = useToastStackStore()
    stack.push({ kind: 'prompt', title: 'Approve?', component: { render: () => null } })
    stack.push({ kind: 'prompt', title: 'Approve?', component: { render: () => null } })
    expect(stack.items).toHaveLength(2)
  })
})
