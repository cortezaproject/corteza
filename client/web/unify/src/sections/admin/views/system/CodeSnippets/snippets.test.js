import { describe, expect, it } from 'vitest'
import { deleteSnippet, newSnippet, reorderSnippets, saveSnippet } from './snippets'

// A settings API holding one stored value, as the server returns it.
function fakeAPI(stored) {
  const api = {
    stored,
    writes: 0,
    async settingsList({ prefix }) {
      return [
        { name: `${prefix}.other`, value: 'x' },
        { name: prefix, value: structuredClone(api.stored) },
      ]
    },
    async settingsUpdate({ values }) {
      api.writes++
      api.stored = values[0].value
    },
  }
  return api
}

const a = { id: 'a', name: 'A', script: '<script>a</script>', enabled: true }
const b = { id: 'b', name: 'B', script: '<script>b</script>', enabled: false }
const c = { id: 'c', name: 'C', script: '<script>c</script>', enabled: true }

describe('code snippets setting', () => {
  it('saving replaces the snippet by id, wherever it now is', async () => {
    const api = fakeAPI([b, a])
    await saveSnippet(api, { ...a, name: 'A2' })
    expect(api.stored).toEqual([b, { ...a, name: 'A2' }])
  })

  it('saving a new snippet appends it', async () => {
    const api = fakeAPI(null)
    const s = { ...newSnippet(), name: 'N' }
    await saveSnippet(api, s)
    expect(api.stored).toEqual([s])
  })

  it('deleting removes only that id', async () => {
    const api = fakeAPI([a, b, c])
    await deleteSnippet(api, 'b')
    expect(api.stored).toEqual([a, c])
  })

  it('reordering follows the ids and keeps snippets added meanwhile at the end', async () => {
    const api = fakeAPI([a, b, c])
    await reorderSnippets(api, ['c', 'a'])
    expect(api.stored).toEqual([c, a, b])
  })

  it('new snippets get distinct ids and a script skeleton', () => {
    const x = newSnippet()
    expect(x.id).toMatch(/^[0-9a-f]{24}$/)
    expect(newSnippet().id).not.toBe(x.id)
    expect(x.script).toContain('<script>')
  })
})
