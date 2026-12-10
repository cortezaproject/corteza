import { describe, it, expect, vi } from 'vitest'
import { createPinia, setActivePinia } from 'pinia'
import { createApp } from 'vue'
import { useApplicationsStore } from './useApplicationsStore'

function withAPI(api: Record<string, unknown>) {
  const app = createApp({})
  app.provide('$SystemAPI', api)
  const pinia = createPinia()
  // eslint-disable-next-line @typescript-eslint/no-explicit-any
  ;(pinia as any)._a = app
  app.use(pinia)
  setActivePinia(pinia)
  return useApplicationsStore()
}

describe('useApplicationsStore order', () => {
  it('asks for apps by weight and then name, so unplaced ones run A–Z', async () => {
    const applicationList = vi.fn().mockResolvedValue({ set: [] })
    const store = withAPI({ applicationList })
    await store.ready()
    expect(applicationList).toHaveBeenCalledWith({ sort: 'weight ASC, name ASC' })
  })
})
