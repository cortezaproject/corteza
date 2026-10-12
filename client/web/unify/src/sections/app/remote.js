// The public shell's end of a custom app's bridge. A page opened by its public
// link has no viewer: its data calls go to the server bridge, which decides
// what they may reach and answers with what the store holds, and come back
// here to be shaped the way host.js shapes them for a signed-in viewer.
// Everything else is host.js's own dispatch, against the public shell's ctx.
import { describeField, dispatch, reshapeRecord, toStoreValues } from './host'

// Operations answered by the server bridge.
const REMOTE = [
  'modules',
  'records.list',
  'records.read',
  'records.report',
  'records.create',
  'records.update',
  'records.delete',
  'files.list',
  'files.read',
  'files.upload',
  'automation.run',
  'users.search',
]

// Operations with no Human around the page to carry them out.
const UNAVAILABLE = ['records.open', 'navigate']

const CHANGES = [
  'records.create',
  'records.update',
  'records.delete',
  'files.upload',
  'automation.run',
]

// ctx.call(op, args) reaches the server bridge and resolves to its result or
// rejects with its refusal; ctx.version is the page's contract; the rest is
// what host.js's dispatch asks of a shell.
export async function dispatchRemote(op, args = {}, ctx) {
  if (UNAVAILABLE.includes(op)) {
    throw new Error(`operation "${op}" is not available to a public app`)
  }
  if (op === 'user') return null
  if (!REMOTE.includes(op)) return dispatch(op, args, ctx)

  const result = await remote(op, args, ctx)
  if (CHANGES.includes(op)) ctx.changed?.()
  return result
}

async function remote(op, args, ctx) {
  switch (op) {
    case 'modules': {
      const modules = await loadModules(ctx)
      return modules.map(m => ({
        handle: m.handle,
        moduleID: m.moduleID,
        writable: !!m.writable,
        fields: (m.fields || []).map(describeField),
      }))
    }

    case 'records.list': {
      const fields = await fieldsOf(ctx, args.module)
      const { set = [], refs = {}, nextPageCursor = null } = await ctx.call(op, args)
      return {
        records: set.map(r => reshapeRecord(r, fields, ctx.version)),
        refs,
        nextPageCursor,
      }
    }

    case 'records.read': {
      const fields = await fieldsOf(ctx, args.module)
      const { record, refs = {} } = await ctx.call(op, args)
      return { record: reshapeRecord(record, fields, ctx.version), refs }
    }

    case 'records.report': {
      const { rows = [], refs = {} } = await ctx.call(op, args)
      return ctx.version < 2 ? rows : { rows, refs }
    }

    case 'records.create':
    case 'records.update': {
      const fields = await fieldsOf(ctx, args.module)
      const values = toStoreValues(args.values, fields)
      const { record } = await ctx.call(op, { ...args, values })
      return { record: reshapeRecord(record, fields, ctx.version) }
    }

    default:
      return ctx.call(op, args)
  }
}

// The declared modules as the server read them, once per page.
function loadModules(ctx) {
  ctx.modules ||= ctx.call('modules', {}).catch(err => {
    ctx.modules = null
    throw err
  })
  return ctx.modules
}

async function fieldsOf(ctx, handle) {
  const modules = await loadModules(ctx)
  return modules.find(m => m.handle === handle)?.fields || []
}
