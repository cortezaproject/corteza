import { describe, expect, it } from 'vitest'
import { createApp } from 'vue'
import { createPinia, setActivePinia } from 'pinia'
import { useRBACStore } from '../../composables/useRBAC'
import { useMessagingStarts } from './starts'

const rule = (operation: string, allow: boolean) => ({
  resource: 'corteza::system/',
  operation,
  allow,
})

function startsWith(rules: Array<ReturnType<typeof rule>> | null) {
  const app = createApp({})
  app.provide('$SystemAPI', { permissionsEffective: async () => rules || [] })
  const pinia = createPinia()
  app.use(pinia)
  setActivePinia(pinia)
  return app.runWithContext(async () => {
    if (rules) await useRBACStore().load()
    return useMessagingStarts()
  })
}

describe('useMessagingStarts', () => {
  it('offers both until the permissions are read', async () => {
    const s = await startsWith(null)
    expect([s.room.value, s.direct.value, s.any.value]).toEqual([true, true, true])
  })

  it('offers each start only to who may make it', async () => {
    const s = await startsWith([
      rule('messaging-room.create', false),
      rule('messaging-direct.create', true),
    ])
    expect([s.room.value, s.direct.value, s.any.value]).toEqual([false, true, true])
  })

  it('offers nothing to who may start neither', async () => {
    const s = await startsWith([])
    expect(s.any.value).toBe(false)
  })
})
