import { describe, it, expect, vi } from 'vitest'
import { createPinia, setActivePinia } from 'pinia'
import { createApp } from 'vue'
import { useAutomationStore } from './useAutomationStore'

// The construct library is held per project: a project's TAQs see its own
// configured connections, the ones outside projects those outside projects.

function withAPI() {
  const constructLibraryFunctions = vi.fn(async (p: { projectID?: string } = {}) => ({
    set: [{ ref: `fn-${p.projectID || 'global'}` }],
  }))
  const constructLibraryTriggers = vi.fn(async (p: { projectID?: string } = {}) => ({
    set: [{ ref: `tr-${p.projectID || 'global'}` }],
  }))
  const app = createApp({})
  app.provide('$AutomationAPI', { constructLibraryFunctions, constructLibraryTriggers })
  const pinia = createPinia()
  // eslint-disable-next-line @typescript-eslint/no-explicit-any
  ;(pinia as any)._a = app
  app.use(pinia)
  setActivePinia(pinia)
  return { store: useAutomationStore(), constructLibraryFunctions, constructLibraryTriggers }
}

const refs = (list: { ref: string }[]) => list.map(f => f.ref)

describe('useAutomationStore catalog', () => {
  it('asks for a project catalog with its projectID and the global one without', async () => {
    const { store, constructLibraryFunctions, constructLibraryTriggers } = withAPI()

    await store.loadCatalog('42')
    expect(constructLibraryFunctions).toHaveBeenLastCalledWith({ projectID: '42' })
    expect(constructLibraryTriggers).toHaveBeenLastCalledWith({ projectID: '42' })
    expect(refs(store.functions)).toEqual(['fn-42'])
    expect(refs(store.triggers)).toEqual(['tr-42'])
    expect(store.catalogReady).toBe(true)

    for (const outside of [undefined, '', '0']) {
      await store.loadCatalog(outside)
      expect(constructLibraryFunctions).toHaveBeenLastCalledWith({})
      expect(refs(store.functions)).toEqual(['fn-global'])
    }
  })

  it('serves a held catalog without asking again, one per project', async () => {
    const { store, constructLibraryFunctions } = withAPI()

    await store.ensureCatalog('42')
    await store.ensureCatalog('7')
    expect(refs(store.functions)).toEqual(['fn-7'])

    await store.ensureCatalog('42')
    expect(refs(store.functions)).toEqual(['fn-42'])
    expect(constructLibraryFunctions).toHaveBeenCalledTimes(2)

    store.clearCatalogs()
    await store.ensureCatalog('42')
    expect(constructLibraryFunctions).toHaveBeenCalledTimes(3)
  })

  it('keeps a slower answer for another project out of the current catalog', async () => {
    const { store, constructLibraryFunctions } = withAPI()
    let release!: () => void
    constructLibraryFunctions.mockImplementationOnce(
      () =>
        new Promise(resolve => {
          release = () => resolve({ set: [{ ref: 'fn-slow' }] })
        }),
    )

    const slow = store.loadCatalog('42')
    await store.loadCatalog('7')
    release()
    await slow

    expect(store.catalogKey).toBe('7')
    expect(refs(store.functions)).toEqual(['fn-7'])
    await store.ensureCatalog('42')
    expect(refs(store.functions)).toEqual(['fn-slow'])
  })

  it('refreshes the current catalog when no project is named', async () => {
    const { store, constructLibraryFunctions } = withAPI()

    await store.loadCatalog('42')
    await store.loadFunctions()
    expect(constructLibraryFunctions).toHaveBeenLastCalledWith({ projectID: '42' })
  })
})
