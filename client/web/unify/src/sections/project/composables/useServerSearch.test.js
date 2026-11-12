import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { effectScope, nextTick } from 'vue'
import { SEARCH_PAUSE, useServerSearch } from './useServerSearch'

describe('useServerSearch', () => {
  beforeEach(() => vi.useFakeTimers())
  afterEach(() => vi.useRealTimers())

  const make = () => {
    const scope = effectScope()
    return { scope, search: scope.run(() => useServerSearch()) }
  }

  it('searches the trimmed text once typing pauses', async () => {
    const { search } = make()
    search.query.value = ' pol'
    await nextTick()
    search.query.value = ' policy '
    await nextTick()
    vi.advanceTimersByTime(SEARCH_PAUSE - 1)
    expect(search.searched.value).toBe('')
    vi.advanceTimersByTime(1)
    expect(search.searched.value).toBe('policy')
    expect(search.params()).toEqual({ query: 'policy' })
  })

  it('sends no query while the box is blank', async () => {
    const { search } = make()
    search.query.value = '   '
    await nextTick()
    vi.advanceTimersByTime(SEARCH_PAUSE)
    expect(search.params()).toEqual({})
  })

  it('drops a pending search when its screen goes', async () => {
    const { scope, search } = make()
    search.query.value = 'policy'
    await nextTick()
    scope.stop()
    vi.advanceTimersByTime(SEARCH_PAUSE)
    expect(search.searched.value).toBe('')
  })
})
