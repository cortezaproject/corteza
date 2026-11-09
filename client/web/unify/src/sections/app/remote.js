// A custom app's data calls, for every shell that shows one. They go to the
// server bridge — as the signed-in viewer, or as a public app's run-as user —
// which decides what they may reach and answers with what the store holds;
// here they are shaped into the page's contract. Everything else is host.js's
// own dispatch, against the shell's ctx.
import {
  allowDelete,
  allowWrite,
  describeField,
  dispatch,
  reshapeRecord,
  toStoreValues,
} from './host'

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

// Operations with no @Human around a public page to carry them out.
const UNAVAILABLE = ['records.open', 'navigate']

// What a change needs from the person using the page, before it is sent: a
// public page has nobody to ask (ctx.consent and its kin are absent), a
// signed-in viewer is asked as the declaration says.
async function agreed(op, args, ctx) {
  if (op === 'records.delete') {
    const refusal = allowDelete(ctx.meta, args.module)
    if (refusal) throw new Error(refusal)
    if (ctx.consentToDelete && !(await ctx.consentToDelete())) {
      throw new Error('the person using this app did not agree to it deleting records')
    }
    return
  }

  if (op === 'automation.run') {
    const name = String(args.automation || '').trim()
    if (!(ctx.meta?.automations || []).includes(name)) return
    if (ctx.consentToRun && !(await ctx.consentToRun())) {
      throw new Error('the viewer did not allow this app to run automations')
    }
    return
  }

  const refusal = allowWrite(ctx.meta, args.module)
  if (refusal) throw new Error(refusal)
  if (ctx.consent && !(await ctx.consent(args.module))) {
    throw new Error('the person using this app did not agree to it changing records')
  }
}

const CHANGES = [
  'records.create',
  'records.update',
  'records.delete',
  'files.upload',
  'automation.run',
]

// ctx.call(op, args) reaches the server bridge and resolves to its result or
// rejects with its refusal; ctx.version is the page's contract; ctx.public
// marks a page opened by its public link; the rest is what host.js's dispatch
// asks of a shell.
export async function dispatchRemote(op, args = {}, ctx) {
  if (ctx.public) {
    if (UNAVAILABLE.includes(op)) {
      throw new Error(`operation "${op}" is not available to a public app`)
    }
    if (op === 'user') return null
  }
  if (!REMOTE.includes(op)) return dispatch(op, args, ctx)

  if (CHANGES.includes(op)) await agreed(op, args, ctx)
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
