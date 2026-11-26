import { describe, expect, it, vi } from 'vitest'
import { createTestPinia } from '@planetcrust/human-test-utils'
import { useNamespaceStore } from './useNamespaceStore'
import { useUserStore } from './useUserStore'

// Callers that load the same list at the same time share one request; a call
// after it has answered reads the list again.

function deferred<T>() {
  let resolve!: (v: T) => void
  const promise = new Promise<T>(r => (resolve = r))
  return { promise, resolve }
}

describe('namespace store load', () => {
  function setup() {
    const answers: Array<ReturnType<typeof deferred<any>>> = []
    const namespaceList = vi.fn(() => {
      const d = deferred<any>()
      answers.push(d)
      return d.promise
    })
    createTestPinia({ $ComposeAPI: { namespaceList } })
    return { store: useNamespaceStore(), namespaceList, answers }
  }

  it('shares the read under way between callers', async () => {
    const { store, namespaceList, answers } = setup()

    const a = store.load()
    const b = store.load()
    expect(namespaceList).toHaveBeenCalledTimes(1)

    answers[0].resolve({ set: [{ namespaceID: '1', slug: 'crm' }] })
    const [setA, setB] = await Promise.all([a, b])
    expect(setA).toBe(setB)
    expect(store.getByUrlPart('crm')?.namespaceID).toBe('1')
  })

  it('reads again once the shared read has answered', async () => {
    const { store, namespaceList, answers } = setup()

    const first = store.load()
    answers[0].resolve({ set: [] })
    await first

    const second = store.load()
    expect(namespaceList).toHaveBeenCalledTimes(2)
    answers[1].resolve({ set: [] })
    await second
  })

  it('starts a read of its own when forced', async () => {
    const { store, namespaceList, answers } = setup()

    const a = store.load()
    const b = store.load({ force: true })
    expect(namespaceList).toHaveBeenCalledTimes(2)

    answers.forEach(d => d.resolve({ set: [] }))
    await Promise.all([a, b])
  })

  it('lets every caller see a failed read, and the next call try again', async () => {
    const { store, namespaceList, answers } = setup()
    vi.spyOn(console, 'error').mockImplementation(() => {})

    const a = store.load()
    const b = store.load()
    answers[0].promise.catch(() => {})
    ;(answers[0] as any).resolve(Promise.reject(new Error('refused')))

    await expect(a).rejects.toThrow('refused')
    await expect(b).rejects.toThrow('refused')

    const c = store.load()
    expect(namespaceList).toHaveBeenCalledTimes(2)
    answers[1].resolve({ set: [] })
    await c
  })
})

describe('user store load', () => {
  it('shares a read of the same filter, not of another', async () => {
    const d = deferred<any>()
    const userList = vi.fn(() => d.promise)
    createTestPinia({ $SystemAPI: { userList } })
    const store = useUserStore()

    const a = store.load({ query: 'ann' })
    const b = store.load({ query: 'ann' })
    const c = store.load({ query: 'bo' })
    expect(userList).toHaveBeenCalledTimes(2)

    d.resolve({ set: [{ userID: '42', name: 'Ann' }] })
    await Promise.all([a, b, c])
    expect(store.findByID('42')?.name).toBe('Ann')

    await store.load({ query: 'ann' })
    expect(userList).toHaveBeenCalledTimes(3)
  })
})
