import { describe, expect, it } from 'vitest'
import { nextTick, ref } from 'vue'
import { PROVIDER_URLS, keyOptional, useProviderKind } from './providerKind'

const record = (provider, promptURL = '') => ({ provider, config: { promptURL } })

describe('useProviderKind', () => {
  it("fills the kind's default URL when the kind changes", async () => {
    const p = ref(record('mistral', PROVIDER_URLS.mistral))
    useProviderKind(p)
    p.value.provider = 'anthropic'
    await nextTick()
    expect(p.value.config.promptURL).toBe(PROVIDER_URLS.anthropic)
  })

  it('keeps a URL of your own when the kind changes', async () => {
    const p = ref(record('openai', 'https://proxy.example/v1'))
    useProviderKind(p)
    p.value.provider = 'mistral'
    await nextTick()
    expect(p.value.config.promptURL).toBe('https://proxy.example/v1')
  })

  it("switches the kind when a known kind's URL is typed", async () => {
    const p = ref(record('other', ''))
    useProviderKind(p)
    p.value.config.promptURL = PROVIDER_URLS.openai
    await nextTick()
    expect(p.value.provider).toBe('openai')
  })

  it('takes a record swapped in as it is', async () => {
    const p = ref(record('mistral', PROVIDER_URLS.mistral))
    useProviderKind(p)
    p.value = record('anthropic', 'https://proxy.example')
    await nextTick()
    expect(p.value).toEqual(record('anthropic', 'https://proxy.example'))
  })
})

describe('keyOptional', () => {
  it('lets only a server of your own go without a key', () => {
    expect(keyOptional('other')).toBe(true)
    expect(keyOptional('anthropic')).toBe(false)
  })
})
