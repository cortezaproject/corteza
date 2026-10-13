import { describe, expect, it } from 'vitest'
import { fillMissing, getPath, setPath, templateVariables } from './previewVariables'

describe('templateVariables', () => {
  it('reads plain and nested fields', () => {
    const v = templateVariables('<h1>{{.name}}</h1>{{ upper .order.total }} {{- .name -}}')
    expect(v).toEqual({ fields: ['name', 'order.total'], lists: {} })
  })

  it('makes a ranged field a list of the fields used inside it', () => {
    const v = templateVariables('{{range .items}}<li>{{.title}} x{{.qty}}</li>{{end}}{{.total}}')
    expect(v).toEqual({ fields: ['total'], lists: { items: ['qty', 'title'] } })
  })

  it('prefixes fields inside with, and $ reaches the root from anywhere', () => {
    const v = templateVariables('{{with .order}}{{.id}}{{$.name}}{{end}}{{if .ok}}{{.x}}{{end}}')
    expect(v.fields).toEqual(['name', 'ok', 'order.id', 'x'])
  })

  it('keeps only the deepest path and ignores comments, variables and numbers', () => {
    const v = templateVariables(
      '{{.a}}{{.a.b}}{{/* .hidden */}}{{ $x := .c }}{{$x.d}}{{printf "%.2f" .e}}',
    )
    expect(v.fields).toEqual(['a.b', 'c', 'e'])
  })

  it('leaves a range over something it cannot follow to the JSON view', () => {
    const v = templateVariables('{{range $i, $e := .rows}}{{.inner}}{{end}}{{.after}}')
    expect(v).toEqual({ fields: ['after'], lists: {} })
  })
})

describe('paths and defaults', () => {
  it('sets and reads nested paths', () => {
    const o = {}
    setPath(o, 'order.total', '9')
    expect(o).toEqual({ order: { total: '9' } })
    expect(getPath(o, 'order.total')).toBe('9')
    expect(getPath(o, 'missing.x')).toBeUndefined()
  })

  it('fills only what has no value, naming each value after its field', () => {
    const vars = { name: 'Ana' }
    const changed = fillMissing(vars, { fields: ['name', 'order.id'], lists: { items: ['title'] } })
    expect(changed).toBe(true)
    expect(vars).toEqual({ name: 'Ana', order: { id: 'id' }, items: [{ title: 'title' }] })
    expect(fillMissing(vars, { fields: ['name'], lists: {} })).toBe(false)
  })
})
