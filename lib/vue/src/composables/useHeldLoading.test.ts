import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { effectScope, nextTick, ref } from 'vue'
import { useHeldLoading } from './useHeldLoading'

describe('useHeldLoading', () => {
  beforeEach(() => vi.useFakeTimers())
  afterEach(() => vi.useRealTimers())

  const held = () => {
    const loading = ref(true)
    const scope = effectScope()
    const pending = scope.run(() => useHeldLoading(loading))!
    return { loading, pending }
  }

  it('ends with the work when it beats the delay', async () => {
    const { loading, pending } = held()
    vi.advanceTimersByTime(80)
    loading.value = false
    await nextTick()
    expect(pending.value).toBe(false)
  })

  it('keeps placeholders that appeared up for the minimum', async () => {
    const { loading, pending } = held()
    vi.advanceTimersByTime(200)
    loading.value = false
    await nextTick()
    expect(pending.value).toBe(true)
    vi.advanceTimersByTime(449)
    expect(pending.value).toBe(true)
    vi.advanceTimersByTime(1)
    expect(pending.value).toBe(false)
  })

  it('ends with the work once the minimum has passed', async () => {
    const { loading, pending } = held()
    vi.advanceTimersByTime(900)
    loading.value = false
    await nextTick()
    expect(pending.value).toBe(false)
  })
})
