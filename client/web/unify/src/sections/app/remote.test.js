import { describe, expect, it, vi } from 'vitest'
import { dispatchRemote } from './remote'

const contacts = {
  handle: 'contacts',
  moduleID: '11',
  name: 'Contacts',
  writable: true,
  fields: [
    { name: 'name', label: 'Name', kind: 'String' },
    { name: 'vip', label: 'VIP', kind: 'Bool' },
    { name: 'age', label: 'Age', kind: 'Number' },
  ],
}

// A public shell whose server bridge answers from `answers`, by operation.
function shell(answers = {}, version = 2) {
  const calls = []
  const ctx = {
    version,
    call: vi.fn(async (op, args) => {
      calls.push({ op, args })
      const answer = answers[op]
      if (answer instanceof Error) throw answer
      return typeof answer === 'function' ? answer(args) : answer
    }),
    changed: vi.fn(),
    toast: vi.fn(),
    setTitle: vi.fn(),
  }
  return { ctx, calls }
}

describe('dispatchRemote', () => {
  it('describes the declared modules the server read', async () => {
    const { ctx } = shell({ modules: [contacts] })
    const [m] = await dispatchRemote('modules', {}, ctx)
    expect(m).toMatchObject({ handle: 'contacts', moduleID: '11', writable: true })
    expect(m.fields.map(f => f.name)).toEqual(['name', 'vip', 'age'])
    expect(m.fields[1]).toEqual({ name: 'vip', label: 'VIP', kind: 'Bool', multi: false })
  })

  it('shapes listed records by the page contract, with the refs the server made', async () => {
    const { ctx } = shell({
      modules: [contacts],
      'records.list': {
        set: [
          {
            recordID: '5',
            values: [
              { name: 'name', value: 'Ada' },
              { name: 'age', value: '36' },
            ],
          },
        ],
        refs: { 7: 'Grace' },
        nextPageCursor: 'next',
      },
    })
    const out = await dispatchRemote('records.list', { module: 'contacts' }, ctx)
    expect(out).toEqual({
      records: [
        {
          recordID: '5',
          values: { name: 'Ada', age: 36, vip: false },
          ownedBy: undefined,
          createdAt: undefined,
          updatedAt: undefined,
        },
      ],
      refs: { 7: 'Grace' },
      nextPageCursor: 'next',
    })
  })

  it('keeps contract 1 values as the store holds them', async () => {
    const { ctx } = shell(
      {
        modules: [contacts],
        'records.read': { record: { recordID: '5', values: [{ name: 'age', value: '36' }] } },
      },
      1,
    )
    const { record } = await dispatchRemote(
      'records.read',
      { module: 'contacts', recordID: '5' },
      ctx,
    )
    expect(record.values).toEqual({ age: '36' })
  })

  it('sends values store-shaped and reports the change', async () => {
    const { ctx, calls } = shell({
      modules: [contacts],
      'records.create': ({ values }) => ({ record: { recordID: '9', values } }),
    })
    const out = await dispatchRemote(
      'records.create',
      { module: 'contacts', values: { name: 'Ada', vip: true } },
      ctx,
    )
    expect(calls.at(-1)).toEqual({
      op: 'records.create',
      args: {
        module: 'contacts',
        values: [
          { name: 'name', value: 'Ada' },
          { name: 'vip', value: '1' },
        ],
      },
    })
    expect(out.record.values).toEqual({ name: 'Ada', vip: true })
    expect(ctx.changed).toHaveBeenCalledOnce()
  })

  it('refuses a value for a field the module does not have before calling the server', async () => {
    const { ctx, calls } = shell({ modules: [contacts] })
    await expect(
      dispatchRemote('records.create', { module: 'contacts', values: { nope: 1 } }, ctx),
    ).rejects.toThrow('"nope" is not a field of this module')
    expect(calls.map(c => c.op)).toEqual(['modules'])
  })

  it('reads the modules once per page', async () => {
    const { ctx, calls } = shell({
      modules: [contacts],
      'records.list': { set: [] },
    })
    await dispatchRemote('records.list', { module: 'contacts' }, ctx)
    await dispatchRemote('records.list', { module: 'contacts' }, ctx)
    expect(calls.filter(c => c.op === 'modules')).toHaveLength(1)
  })

  it('passes the server refusal on as it was worded', async () => {
    const { ctx } = shell({
      modules: [contacts],
      'records.list': new Error('module "secret" is not declared for this app'),
    })
    await expect(dispatchRemote('records.list', { module: 'secret' }, ctx)).rejects.toThrow(
      'module "secret" is not declared for this app',
    )
  })

  it('has no Human around the page to open records or pages in', async () => {
    const { ctx, calls } = shell()
    for (const op of ['records.open', 'navigate']) {
      await expect(dispatchRemote(op, {}, ctx)).rejects.toThrow(
        `operation "${op}" is not available to a public app`,
      )
    }
    expect(await dispatchRemote('user', {}, ctx)).toBeNull()
    expect(calls).toEqual([])
  })

  it('leaves what the shell itself does to host.js', async () => {
    const { ctx, calls } = shell()
    expect(await dispatchRemote('toast', { message: 'Saved' }, ctx)).toBe(true)
    expect(ctx.toast).toHaveBeenCalledWith('info', 'Saved', '')
    expect(await dispatchRemote('title', { text: 'Survey' }, ctx)).toBe(true)
    expect(ctx.setTitle).toHaveBeenCalledWith('Survey')
    expect(calls).toEqual([])
  })

  it('answers a report as the page contract expects', async () => {
    const rows = [{ dimension_0: '7', count: 2 }]
    const v2 = shell({ 'records.report': { rows, refs: { 7: 'Grace' } } })
    expect(await dispatchRemote('records.report', { module: 'contacts' }, v2.ctx)).toEqual({
      rows,
      refs: { 7: 'Grace' },
    })
    const v1 = shell({ 'records.report': { rows, refs: {} } }, 1)
    expect(await dispatchRemote('records.report', { module: 'contacts' }, v1.ctx)).toEqual(rows)
  })
})
