import { describe, it, expect, vi } from 'vitest'
import { useInstanceSetup } from './useInstanceSetup'

describe('useInstanceSetup', () => {
  it('counts only active AI providers', async () => {
    const llmProviderList = vi.fn().mockResolvedValue({ set: [] })
    const { instance, load } = useInstanceSetup({
      $SystemAPI: { llmProviderList },
      can: op => op === 'llm-provider.create',
    })
    await load()
    expect(llmProviderList).toHaveBeenCalledWith(expect.objectContaining({ status: 'active' }))
    expect(instance.aiProviders).toBe(0)
  })
})
