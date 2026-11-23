import { describe, expect, it } from 'vitest'
import { nextTick, ref } from 'vue'
import { useHandleFromName } from './useHandleFromName'

describe('useHandleFromName', () => {
  it('fills the handle while the name is typed, until the handle is typed by hand', async () => {
    const item = ref({ name: '', handle: '' })
    useHandleFromName(() => item.value, { creating: () => true })

    item.value.name = 'Travel requests'
    await nextTick()
    expect(item.value.handle).toBe('travel_requests')

    item.value.name = 'Travel requests 2026'
    await nextTick()
    expect(item.value.handle).toBe('travel_requests_2026')

    item.value.handle = 'trips'
    item.value.name = 'Trips and travel'
    await nextTick()
    expect(item.value.handle).toBe('trips')
  })

  it('leaves an existing item and a handle that was there from the start', async () => {
    const existing = ref({ name: 'A', handle: '' })
    useHandleFromName(() => existing.value, { creating: () => false })
    existing.value.name = 'Renamed'
    await nextTick()
    expect(existing.value.handle).toBe('')

    const copy = ref({ name: 'Copy of A', handle: 'a_copy' })
    useHandleFromName(() => copy.value, { creating: () => true })
    copy.value.name = 'Something else'
    await nextTick()
    expect(copy.value.handle).toBe('a_copy')
  })

  it('reads and writes nested paths, and waits for the item to load', async () => {
    const item = ref(null)
    useHandleFromName(() => item.value, { name: 'meta.name', handle: 'slug', creating: () => true })
    item.value = { meta: { name: '' }, slug: '' }
    await nextTick()
    item.value.meta.name = 'Kundenübersicht'
    await nextTick()
    expect(item.value.slug).toBe('kundenubersicht')
  })
})
