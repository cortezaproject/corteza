import { afterEach, describe, expect, it, vi } from 'vitest'
import { createTestPinia } from '@planetcrust/human-test-utils'
import { useNamespaceStore } from './useNamespaceStore'
import { useUserStore } from './useUserStore'
import { useRBACStore } from '../composables/useRBAC'

// Lookups by ID answer from an index: the same answers a scan of the list
// gives, without walking the list on every call.

const scans = () => [vi.spyOn(Array.prototype, 'find'), vi.spyOn(Array.prototype, 'filter')]
const scanned = (spies: ReturnType<typeof scans>) => spies.some(s => s.mock.calls.length > 0)

afterEach(() => vi.restoreAllMocks())

function namespaces(n: number) {
  return Array.from({ length: n }, (_, i) => ({
    namespaceID: String(1000 + i),
    slug: `ns-${i}`,
    name: `Namespace ${i}`,
    enabled: true,
  }))
}

function users(n: number) {
  return Array.from({ length: n }, (_, i) => ({
    userID: String(5000 + i),
    username: `user${i}`,
    email: `user${i}@example.test`,
    name: `User ${i}`,
  }))
}

describe('namespace store lookups', () => {
  async function loaded(set = namespaces(200)) {
    createTestPinia({ $ComposeAPI: { namespaceList: vi.fn().mockResolvedValue({ set }) } })
    const store = useNamespaceStore()
    await store.load()
    return store
  }

  it('answers getByID and getByUrlPart from the loaded set', async () => {
    const store = await loaded()
    expect(store.getByID('1150')?.slug).toBe('ns-150')
    expect(store.getByUrlPart('ns-7')?.namespaceID).toBe('1007')
    expect(store.getByUrlPart('1007')?.slug).toBe('ns-7')
    expect(store.getByID('nope')).toBeUndefined()
    expect(store.getByUrlPart('nope')).toBeUndefined()
  })

  it('does not scan the list per lookup', async () => {
    const store = await loaded()
    store.getByID('1000')
    const spies = scans()
    for (let i = 0; i < 50; i++) {
      store.getByID(String(1000 + i))
      store.getByUrlPart(`ns-${i}`)
    }
    expect(scanned(spies)).toBe(false)
  })

  it('sees a namespace added after the first lookup', async () => {
    const store = await loaded(namespaces(2))
    expect(store.getByID('2000')).toBeUndefined()
    store.set.push(Object.freeze({ namespaceID: '2000', slug: 'late' }) as any)
    expect(store.getByUrlPart('late')?.namespaceID).toBe('2000')
  })
})

describe('user store lookups', () => {
  function withUsers(set = users(500)) {
    createTestPinia({ $SystemAPI: { userList: vi.fn().mockResolvedValue({ set: [] }) } })
    const store = useUserStore()
    store.storeUsers(set)
    return store
  }

  it('answers findByID and findByUsername from the cache', () => {
    const store = withUsers()
    expect(store.findByID('5321')?.username).toBe('user321')
    expect(store.findByUsername('user42')?.userID).toBe('5042')
    expect(store.findByID('nope')).toBeUndefined()
    expect(store.findByUsername('nope')).toBeUndefined()
  })

  it('does not scan the list per lookup', () => {
    const store = withUsers()
    store.findByID('5000')
    const spies = scans()
    for (let i = 0; i < 50; i++) {
      store.findByID(String(5000 + i))
      store.findByUsername(`user${i}`)
    }
    expect(scanned(spies)).toBe(false)
  })

  it('drops a removed user from the answers', () => {
    const store = withUsers(users(3))
    expect(store.findByID('5001')).toBeDefined()
    store.removeUsers('5001')
    expect(store.findByID('5001')).toBeUndefined()
  })
})

describe('permission lookups', () => {
  async function withRules(rules: Array<{ resource: string; operation: string; allow: boolean }>) {
    createTestPinia({ $SystemAPI: { permissionsEffective: vi.fn().mockResolvedValue(rules) } })
    const store = useRBACStore()
    await store.load()
    return store
  }

  const many = Array.from({ length: 300 }, (_, i) => ({
    resource: `corteza::compose/namespace/${i}`,
    operation: 'read',
    allow: i % 2 === 0,
  }))

  it('answers each resource and operation, denying what has no rule', async () => {
    const store = await withRules(many)
    expect(store.can('compose/namespace/10', 'read')).toBe(true)
    expect(store.can('compose/namespace/11', 'read')).toBe(false)
    expect(store.can('compose/namespace/10', 'update')).toBe(false)
    expect(store.can('compose/namespace/9999', 'read')).toBe(false)
  })

  it('keeps the first rule for a pair', async () => {
    const store = await withRules([
      { resource: 'corteza::system/user', operation: 'read', allow: true },
      { resource: 'corteza::system/user', operation: 'read', allow: false },
    ])
    expect(store.can('system/user', 'read')).toBe(true)
  })

  it('does not scan the rules per check', async () => {
    const store = await withRules(many)
    store.can('compose/namespace/0', 'read')
    const spies = scans()
    for (let i = 0; i < 50; i++) store.can(`compose/namespace/${i}`, 'read')
    expect(scanned(spies)).toBe(false)
  })
})
