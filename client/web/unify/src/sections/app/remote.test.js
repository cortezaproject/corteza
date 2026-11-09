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
    public: true,
    meta: { modules: ['contacts'], writes: ['contacts'], deletes: ['contacts'] },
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

  it('has no @Human around the page to open records or pages in', async () => {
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

  describe('for a signed-in viewer', () => {
    const viewer = (answers = {}, extra = {}) => {
      const { ctx, calls } = shell(answers)
      delete ctx.public
      Object.assign(ctx, extra)
      return { ctx, calls }
    }

    it('asks before a change, and sends nothing when the viewer says no', async () => {
      const consent = vi.fn(async () => false)
      const { ctx, calls } = viewer({ modules: [contacts] }, { consent })
      await expect(
        dispatchRemote('records.create', { module: 'contacts', values: { name: 'Ada' } }, ctx),
      ).rejects.toThrow('did not agree to it changing records')
      expect(consent).toHaveBeenCalledWith('contacts')
      expect(calls.map(c => c.op)).not.toContain('records.create')
    })

    it('refuses an undeclared change before asking anybody', async () => {
      const consent = vi.fn(async () => true)
      const { ctx, calls } = viewer({}, { consent, meta: { modules: ['contacts'], writes: [] } })
      await expect(
        dispatchRemote('records.update', { module: 'contacts', recordID: '1', values: {} }, ctx),
      ).rejects.toThrow('not declared as one this app may change')
      expect(consent).not.toHaveBeenCalled()
      expect(calls).toEqual([])
    })

    it('asks before a delete with its own question', async () => {
      const consentToDelete = vi.fn(async () => true)
      const { ctx, calls } = viewer({ 'records.delete': true }, { consentToDelete })
      expect(
        await dispatchRemote('records.delete', { module: 'contacts', recordID: '1' }, ctx),
      ).toBe(true)
      expect(consentToDelete).toHaveBeenCalledOnce()
      expect(calls.map(c => c.op)).toEqual(['records.delete'])
    })

    it('asks before running a declared automation', async () => {
      const consentToRun = vi.fn(async () => false)
      const { ctx, calls } = viewer({}, { consentToRun, meta: { automations: ['close_deal'] } })
      await expect(
        dispatchRemote('automation.run', { automation: 'close_deal' }, ctx),
      ).rejects.toThrow('did not allow this app to run automations')
      expect(calls).toEqual([])
    })

    it('opens records and pages in @Human, and names the viewer', async () => {
      const openRecord = vi.fn(async () => {})
      const navigate = vi.fn(async () => {})
      const user = vi.fn(() => ({ userID: '7', name: 'Ada' }))
      const { ctx, calls } = viewer(
        {},
        { openRecord, navigate, user, moduleIDs: { contacts: '11' } },
      )
      expect(await dispatchRemote('user', {}, ctx)).toEqual({ userID: '7', name: 'Ada' })
      await dispatchRemote('records.open', { module: 'contacts', recordID: '5' }, ctx)
      expect(openRecord).toHaveBeenCalledOnce()
      expect(calls).toEqual([])
    })
  })

  it('tells the host after a change succeeds, and stays quiet for a read or a failed change', async () => {
    const { ctx } = shell({
      modules: [contacts],
      'records.list': { set: [] },
      'records.create': () => {
        throw new Error('refused')
      },
      'records.delete': true,
    })
    await dispatchRemote('records.list', { module: 'contacts' }, ctx)
    await expect(
      dispatchRemote('records.create', { module: 'contacts', values: { name: 'x' } }, ctx),
    ).rejects.toThrow('refused')
    expect(ctx.changed).not.toHaveBeenCalled()
    await dispatchRemote('records.delete', { module: 'contacts', recordID: '1' }, ctx)
    expect(ctx.changed).toHaveBeenCalledOnce()
  })
})
