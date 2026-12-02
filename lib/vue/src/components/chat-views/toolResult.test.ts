import { describe, expect, it } from 'vitest'
import { resultOf, viewDataKey } from './toolResult'

describe('resultOf', () => {
  // TL;DR: a chat view draws from the text the model read, with the view's
  // own data beside it, the way an MCP Apps host hands both to its page.
  it('reads the result object and puts the view data under its key', () => {
    const r = resultOf({ resource: 'ui://x', data: { title: 'T' }, result: '{"rows":[1]}' })
    expect(r).toEqual({
      structuredContent: { rows: [1] },
      _meta: { [viewDataKey]: { title: 'T' } },
    })
  })

  // TL;DR: a result cut to fit opens with a note line; the view draws what
  // follows it.
  it('skips the note lines the runtime puts in front', () => {
    const r = resultOf({ resource: 'ui://x', result: '[PARTIAL DATA: cut]\n{"records":[]}' })
    expect(r?.structuredContent).toEqual({ records: [] })
    expect(r?._meta).toBeUndefined()
  })

  // TL;DR: the first result to need a skill carries it after the JSON, in
  // the stored conversation; the view still draws the result.
  it('reads the result in front of a skill the runtime appended', () => {
    const r = resultOf({
      resource: 'ui://x',
      result:
        '[SHOWN: the person sees this]\n{"records":[{"name":"a } \\" {"}]}\n\n## SKILL: record_handling\n\n{ not json',
    })
    expect(r?.structuredContent).toEqual({ records: [{ name: 'a } " {' }] })
  })

  it('draws nothing from text that is not one JSON object', () => {
    expect(resultOf({ resource: 'ui://x', result: '[1,2]' })).toBeUndefined()
    expect(resultOf({ resource: 'ui://x', result: 'Error: boom' })).toBeUndefined()
    expect(resultOf({ resource: 'ui://x', result: '{"cut": ' })).toBeUndefined()
    expect(resultOf({ resource: 'ui://x', result: '' })).toBeUndefined()
  })
})
