import { describe, expect, it } from 'vitest'
import { nextTick, ref } from 'vue'
import { readViewMode, useViewMode, writeViewMode } from './useViewMode'

const memory = () => {
  const data = {}
  return {
    getItem: k => (k in data ? data[k] : null),
    setItem: (k, v) => {
      data[k] = String(v)
    },
  }
}

const broken = {
  getItem: () => {
    throw new Error('blocked')
  },
  setItem: () => {
    throw new Error('blocked')
  },
}

// The Cards / List choice is remembered per register; a browser that will
// not store it still shows cards and still lets the choice hold.
describe('view mode', () => {
  it('defaults to cards and remembers each register on its own', () => {
    const storage = memory()
    expect(readViewMode('policies', storage)).toBe('cards')
    writeViewMode('policies', 'list', storage)
    expect(readViewMode('policies', storage)).toBe('list')
    expect(readViewMode('sensitiveData', storage)).toBe('cards')
  })

  it('reads junk or blocked storage as cards and never throws', () => {
    const junk = memory()
    junk.setItem('project.console.views', '{not json')
    expect(readViewMode('policies', junk)).toBe('cards')
    writeViewMode('policies', 'shelves', junk)
    expect(readViewMode('policies', junk)).toBe('cards')
    expect(readViewMode('policies', broken)).toBe('cards')
    expect(() => writeViewMode('policies', 'list', broken)).not.toThrow()
    expect(readViewMode('policies', null)).toBe('cards')
  })

  it('follows the register key and keeps the choice without storage', async () => {
    const storage = memory()
    writeViewMode('riskScenarios', 'list', storage)
    const key = ref('policies')
    const { mode, setMode } = useViewMode(key, storage)
    expect(mode.value).toBe('cards')
    key.value = 'riskScenarios'
    await nextTick()
    expect(mode.value).toBe('list')

    const offline = useViewMode('policies', broken)
    offline.setMode('list')
    expect(offline.mode.value).toBe('list')
    offline.setMode('shelves')
    expect(offline.mode.value).toBe('list')
    setMode('cards')
    expect(readViewMode('riskScenarios', storage)).toBe('cards')
  })
})
