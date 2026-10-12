import { describe, expect, it } from 'vitest'
import { gaps, operations } from './publicAccess'

const t = (key, params) => `${key} ${JSON.stringify(params)}`

describe('public access checklist', () => {
  it('reads a missing right as a gap only where the page needs it', () => {
    const ops = operations({ read: true, list: false, create: false, update: true, writes: false })
    expect(ops.find(o => o.name === 'list')).toEqual({
      name: 'list',
      allowed: false,
      needed: false,
    })
    expect(ops.find(o => o.name === 'create').needed).toBe(false)
    expect(operations({ writes: true }).find(o => o.name === 'create').needed).toBe(true)
    const form = operations({ writes: true, create: true })
    expect(form.find(o => o.name === 'update').needed).toBe(false)
    expect(operations({ deletes: true }).find(o => o.name === 'delete').needed).toBe(true)
  })

  it('names a module the user cannot reach at all, and nothing else about it', () => {
    expect(gaps({ handle: 'leads', missing: true, writes: true }, t)).toEqual([
      'app.publicAccess.gap.missing {"name":"leads"}',
    ])
  })

  it('names the fields a writing page cannot fill', () => {
    const m = {
      handle: 'leads',
      name: 'Leads',
      read: true,
      create: true,
      writes: true,
      fields: [
        { name: 'name', label: 'Name', write: true },
        { name: 'email', label: 'Email', write: false },
        { name: 'note', write: false },
      ],
    }
    expect(gaps(m, t)).toEqual([
      'app.publicAccess.gap.fields {"name":"Leads","fields":"Email, note"}',
    ])
  })

  it('needs create or change for writes, delete for deletes, read where it only reads', () => {
    const m = { handle: 'x', read: false, writes: true, deletes: true, fields: [] }
    expect(gaps(m, t).map(g => g.split(' ')[0])).toEqual([
      'app.publicAccess.gap.write',
      'app.publicAccess.gap.delete',
    ])
    expect(gaps({ handle: 'x', read: false, fields: [] }, t).map(g => g.split(' ')[0])).toEqual([
      'app.publicAccess.gap.read',
    ])
    expect(operations({ writes: true }).find(o => o.name === 'read').needed).toBe(false)
    expect(gaps({ handle: 'x', read: true, update: true, writes: true, fields: [] }, t)).toEqual([])
  })

  it('does not hold unwritable fields against a page that only reads', () => {
    expect(gaps({ handle: 'x', read: true, fields: [{ name: 'a', write: false }] }, t)).toEqual([])
  })

  it("warns that what visitors send is everybody's when the run-as user owns it", () => {
    const words = (key, params) =>
      params ? `${key} ${JSON.stringify(params)}` : key.split('.').pop()
    const m = {
      handle: 'x',
      name: 'Answers',
      read: true,
      create: true,
      writes: true,
      fields: [],
      ownRead: true,
      ownDelete: true,
    }
    expect(gaps(m, words)).toEqual([
      'app.publicAccess.gap.others {"name":"Answers","rights":"read, delete"}',
    ])
    expect(gaps({ ...m, writes: false }, words)).toEqual([])
  })
})
