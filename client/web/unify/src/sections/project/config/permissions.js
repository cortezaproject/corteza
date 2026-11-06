// Build › Permissions: what each end-user role of a project version may do in
// the running application. A capability is one cell; it folds the RBAC
// operations it takes, on this version's own resources, into one state.
//
// A capability has `ops`, which are what it is, and `needs`, operations it
// shares with another capability of the same row (writing a record's field
// values serves both Create and Edit). Its state comes from its ops; when
// they are all allowed and a need is not, it is partial. Allowing writes ops
// and needs; revoking removes its ops and every need no other held
// capability of the row uses.
//
// `shares` are operations on a platform component that capabilities of
// several rows rely on (talking to any agent starts an AI conversation).
// Allowing writes them and the state needs them, but a revoke leaves them:
// another row may still use them, and on their own they reach nothing.
//
// A record capability has a `scoped` op, the one "only their own" narrows:
// held by the role it reaches every record, held by the role's owner role (an
// op with `own` set) only the records the user owns. A field capability
// `hides`: off is a deny on that one field, on is no rule, so the field
// follows its module.

import { moduleTile, resourceKind } from '@planetcrust/human-vue'
import { agentName, sortAgents } from './agents'
import { sortAutomations, sortWorkflows, taqName, workflowName } from './automations'
import { chatbotName, sortChatbots } from './chatbots'
import { customAppName, sortCustomApps } from './customApps'
import { sortModules } from './dataLayer'
import { cardTile } from '@/utils/itemNav'
import { buildTree, flattenTree, isRecordPage } from './pages'

export const RES = {
  application: id => `corteza::system:application/${id}`,
  composeComponent: () => 'corteza::compose/',
  systemComponent: () => 'corteza::system/',
  namespace: ns => `corteza::compose:namespace/${ns}`,
  module: (ns, m) => `corteza::compose:module/${ns}/${m}`,
  records: (ns, m) => `corteza::compose:record/${ns}/${m}/*`,
  fields: (ns, m) => `corteza::compose:module-field/${ns}/${m}/*`,
  field: (ns, m, f) => `corteza::compose:module-field/${ns}/${m}/${f}`,
  page: (ns, p) => `corteza::compose:page/${ns}/${p}`,
  layouts: (ns, p) => `corteza::compose:page-layout/${ns}/${p}/*`,
  charts: ns => `corteza::compose:chart/${ns}/*`,
  agent: id => `corteza::system:agent/${id}`,
  chatbot: id => `corteza::system:chatbot/${id}`,
  taq: id => `corteza::automation:ng-automation/${id}`,
  workflow: id => `corteza::automation:workflow/${id}`,
}

// The API component that owns a resource; rules are written per component.
export const componentOf = resource =>
  String(resource).match(/^corteza::(system|compose|automation)[:/]/)?.[1] || ''

const op = (resource, operation) => ({ resource, op: operation })

export const ownOp = o => ({ resource: o.resource, op: o.op, own: true })

// The condition of a role's owner role: the user owns the record and holds
// the role. The server accepts no other condition on a project role.
export const ownerRoleExpr = roleID =>
  `has(memberOf, "${roleID}") && userID != 0 && resource.ownedBy == userID`

const OWNER_EXPR =
  /^has\(memberOf, "([1-9][0-9]*)"\) && userID != 0 && resource\.ownedBy == userID$/

// The role an owner role is for, or '' for any other role.
export const ownerRoleBase = role =>
  String(role?.meta?.context?.expr || '').match(OWNER_EXPR)?.[1] || ''

export const ownerRolePayload = (projectID, role) => ({
  projectID: String(projectID),
  name: `${role.name} (own records)`,
  handle: `${role.handle}_own`,
  meta: {
    context: { resourceTypes: ['corteza::compose:record'], expr: ownerRoleExpr(role.roleID) },
  },
})

// The records capabilities, in the order the switch offers them.
export const RECORD_VERBS = ['view', 'create', 'edit', 'delete']

// The application end-users open a project's namespace in.
export const ENTRY_APP_URL = 'compose/'

export const appVerbs = (ns, applicationID) => ({
  open: {
    ops: [
      ...(applicationID
        ? [op(RES.application(applicationID), 'read'), op(RES.application(applicationID), 'access')]
        : []),
      op(RES.composeComponent(), 'namespaces.search'),
      op(RES.namespace(ns), 'read'),
      op(RES.namespace(ns), 'pages.search'),
      op(RES.namespace(ns), 'modules.search'),
      op(RES.namespace(ns), 'charts.search'),
      // Every chart of the namespace: what one draws is still the records
      // each module row lets the role see.
      op(RES.charts(ns), 'read'),
    ],
  },
})

export const recordVerbs = (ns, m) => {
  const writeValues = op(RES.fields(ns, m), 'record.value.update')
  const read = op(RES.records(ns, m), 'read')
  const update = op(RES.records(ns, m), 'update')
  const del = op(RES.records(ns, m), 'delete')
  return {
    view: {
      ops: [
        op(RES.module(ns, m), 'read'),
        op(RES.module(ns, m), 'records.search'),
        read,
        op(RES.fields(ns, m), 'record.value.read'),
      ],
      scoped: read,
    },
    create: { ops: [op(RES.module(ns, m), 'record.create')], needs: [writeValues] },
    edit: { ops: [update], needs: [writeValues], scoped: update },
    delete: { ops: [del], scoped: del },
  }
}

// One module field's: view and edit its value.
export const fieldVerbs = (ns, m, f) => ({
  view: { ops: [op(RES.field(ns, m, f), 'record.value.read')], hides: true },
  edit: { ops: [op(RES.field(ns, m, f), 'record.value.update')], hides: true },
})

// The field capability a record capability shows: reading for view, writing
// for create and edit, none for delete.
export const fieldVerbFor = recordVerb =>
  ({ view: 'view', create: 'edit', edit: 'edit' })[recordVerb] || ''

export const pageVerbs = (ns, p) => ({
  view: { ops: [op(RES.page(ns, p), 'read'), op(RES.layouts(ns, p), 'read')] },
})

export const agentVerbs = id => ({
  use: {
    ops: [op(RES.agent(id), 'read')],
    shares: [op(RES.systemComponent(), 'ai-conversation.create')],
  },
})

export const chatbotVerbs = id => ({
  answer: {
    ops: [
      op(RES.chatbot(id), 'read'),
      op(RES.chatbot(id), 'sessions.view'),
      op(RES.chatbot(id), 'sessions.manage'),
      op(RES.chatbot(id), 'sessions.handoff.manage'),
    ],
  },
})

export const taqVerbs = id => ({
  run: { ops: [op(RES.taq(id), 'read'), op(RES.taq(id), 'execute')] },
})

// A custom app of the version: read to list it, access to open it.
export const customAppVerbs = id => ({
  open: { ops: [op(RES.application(id), 'read'), op(RES.application(id), 'access')] },
})

export const workflowVerbs = id => ({
  run: { ops: [op(RES.workflow(id), 'read'), op(RES.workflow(id), 'execute')] },
})

// The groups, in the order they are listed, with the icon and hue each
// carries in the Build menu: its resource kind's.
export const PERMISSION_GROUPS = [
  { key: 'app', icon: 'pi pi-sign-in', hue: 'emerald' },
  { key: 'records', ...resourceKind('compose:module') },
  { key: 'pages', ...resourceKind('compose:page') },
  { key: 'agents', ...resourceKind('system:agent') },
  { key: 'chatbots', ...resourceKind('system:chatbot') },
  { key: 'automations', ...resourceKind('automation:ng-automation') },
  { key: 'customApps', ...resourceKind('system:application') },
]

// Every group with its rows, from what the version holds. A row is
// { key, kind, name, depth, verbs }, plus the `icon` and `hue` its register
// shows, the `state` that sets it apart when it is off ('hidden', 'inactive'
// or 'disabled'), and on a field its `fieldKind`. A group with no rows is
// left out.
export const buildPermissionGroups = ({
  namespaceID,
  applicationID = '',
  modules = [],
  pages = [],
  agents = [],
  chatbots = [],
  taqs = [],
  workflows = [],
  customApps = [],
}) => {
  const ns = String(namespaceID)
  const rows = {
    app: [{ key: 'app', kind: 'app', name: '', depth: 0, verbs: appVerbs(ns, applicationID) }],
    records: sortModules(modules).map(m => ({
      key: `module:${m.moduleID}`,
      kind: 'module',
      name: m.name || m.handle || String(m.moduleID),
      ...moduleTile(m),
      depth: 0,
      verbs: recordVerbs(ns, String(m.moduleID)),
      fields: (m.fields || []).map(f => ({
        key: `field:${m.moduleID}:${f.fieldID}`,
        kind: 'field',
        name: f.label || f.name || String(f.fieldID),
        fieldKind: f.kind || '',
        depth: 1,
        verbs: fieldVerbs(ns, String(m.moduleID), String(f.fieldID)),
      })),
    })),
    pages: flattenTree(buildTree(pages)).map(({ page, depth }) => ({
      key: `page:${page.pageID}`,
      kind: isRecordPage(page) ? 'recordPage' : 'page',
      name: page.title || page.handle || String(page.pageID),
      state: page.visible ? '' : 'hidden',
      depth,
      verbs: pageVerbs(ns, String(page.pageID)),
    })),
    agents: sortAgents(agents).map(a => ({
      key: `agent:${a.agentID}`,
      kind: 'agent',
      name: agentName(a) || String(a.agentID),
      ...cardTile({ icon: a.meta?.icon, color: a.meta?.color, kind: 'system:agent' }),
      state: a.status === 'active' ? '' : 'inactive',
      depth: 0,
      verbs: agentVerbs(String(a.agentID)),
    })),
    chatbots: sortChatbots(chatbots).map(c => ({
      key: `chatbot:${c.chatbotID}`,
      kind: 'chatbot',
      name: chatbotName(c) || String(c.chatbotID),
      ...cardTile({ icon: c.icon, color: c.color, kind: 'system:chatbot' }),
      state: c.enabled ? '' : 'disabled',
      depth: 0,
      verbs: chatbotVerbs(String(c.chatbotID)),
    })),
    automations: [
      ...sortAutomations(taqs).map(a => ({
        key: `taq:${a.automationID}`,
        kind: 'taq',
        name: taqName(a) || String(a.automationID),
        ...cardTile({ icon: a.meta?.icon, color: a.meta?.color, kind: 'automation:ng-automation' }),
        state: a.enabled === false ? 'disabled' : '',
        depth: 0,
        verbs: taqVerbs(String(a.automationID)),
      })),
      ...sortWorkflows(workflows).map(w => ({
        key: `workflow:${w.workflowID}`,
        kind: 'workflow',
        name: workflowName(w) || String(w.workflowID),
        ...cardTile({ icon: w.meta?.icon, color: w.meta?.color, kind: 'automation:workflow' }),
        state: w.enabled ? '' : 'disabled',
        depth: 0,
        verbs: workflowVerbs(String(w.workflowID)),
      })),
    ],
    customApps: sortCustomApps(customApps).map(a => ({
      key: `customApp:${a.applicationID}`,
      kind: 'customApp',
      name: customAppName(a) || String(a.applicationID),
      ...resourceKind('system:application'),
      state: a.enabled ? '' : 'disabled',
      depth: 0,
      verbs: customAppVerbs(String(a.applicationID)),
    })),
  }

  return PERMISSION_GROUPS.map(g => ({ ...g, rows: rows[g.key] })).filter(g => g.rows.length)
}

// The capability a row shows: a module row the switched one, every other
// row its only one.
export const rowVerb = (row, recordVerb) =>
  row.kind === 'module' ? recordVerb : Object.keys(row.verbs)[0]

const accessKey = (roleID, resource, operation, own) =>
  `${roleID}|${own ? 'own:' : ''}${resource}|${operation}`

// Marks a role whose owner role's rules were read: an own op with no rule is
// then inherit rather than unknown.
const ownReadKey = roleID => `${roleID}|own:*`

// Traces as a lookup of `roleID|resource|op` → allow, deny or inherit.
export const absorbTraces = (into, roleID, traces) => {
  for (const tr of traces || []) {
    if (!tr?.resource || !tr.operation) continue
    into[accessKey(roleID, tr.resource, tr.operation)] = String(tr.access || '')
  }
  return into
}

// The ops an owner role takes.
const OWNER_OPS = ['read', 'update', 'delete']

// The rules of a role's owner role, as its own ops; none when it has no owner
// role yet. Every op on the resources read and holding no rule is inherit.
export const absorbOwnerRules = (into, roleID, rules, resources = []) => {
  into[ownReadKey(roleID)] = 'read'
  for (const resource of resources) {
    for (const operation of OWNER_OPS)
      into[accessKey(roleID, resource, operation, true)] = 'inherit'
  }
  for (const r of rules || []) {
    if (!r?.resource || !r.operation) continue
    into[accessKey(roleID, r.resource, r.operation, true)] = String(r.access || '')
  }
  return into
}

// A role's access to one operation, or undefined when it was not loaded.
export const accessIn = (access, roleID) => o => {
  const got = access[accessKey(roleID, o.resource, o.op, o.own)]
  if (got !== undefined || !o.own) return got
  return access[ownReadKey(roleID)] ? 'inherit' : undefined
}

const held = state => state === 'allow'

// A capability's ops in a scope: own puts its scoped op on the owner role.
export const opsFor = (verb, scope) =>
  verb.ops.map(o =>
    scope === 'own' && verb.scoped && o.resource === verb.scoped.resource && o.op === verb.scoped.op
      ? ownOp(o)
      : o,
  )

// The scope a capability is held in: own when its scoped op is held by the
// owner role and not by the role, all otherwise; '' without a scoped op.
export const verbScope = (verb, accessOf) => {
  if (!verb.scoped) return ''
  if (held(accessOf(verb.scoped))) return 'all'
  if (held(accessOf(ownOp(verb.scoped)))) return 'own'
  return 'all'
}

// One capability's state for one role, in the scope it is held in: allow,
// deny, partial or unknown; a field capability is hidden when its field is
// denied. `accessOf(op)` answers allow, deny or inherit (no rule, so not held).
export const verbState = (verb, accessOf) => {
  if (verb.hides) {
    const states = verb.ops.map(accessOf)
    if (states.some(s => s === undefined)) return 'unknown'
    if (states.some(s => s === 'deny')) return 'hidden'
  }
  const own = opsFor(verb, verbScope(verb, accessOf)).map(accessOf)
  if (own.some(s => s === undefined)) return 'unknown'
  const allowed = own.filter(held).length
  if (!allowed) return 'deny'
  if (allowed < own.length) return 'partial'
  const needs = [...(verb.needs || []), ...(verb.shares || [])].map(accessOf)
  if (needs.some(s => s === undefined)) return 'unknown'
  return needs.every(held) ? 'allow' : 'partial'
}

const opKey = o => `${o.own ? 'own:' : ''}${o.resource}|${o.op}`

const ruleOf = (o, access) => ({
  resource: o.resource,
  operation: o.op,
  access,
  ...(o.own ? { own: true } : {}),
})

// The rules one toggle writes for a role: allowing writes the capability's
// ops, needs and shares as allow, in `scope` (all when not own), and clears
// its scoped op from the other scope; revoking removes its ops in both
// scopes, and every need no other capability of the row that the role holds
// in full also needs, and leaves its shares. A revoke is an inherit, not a
// deny: a deny on one role would
// override another role's allow for anyone holding both.
//
// A field capability is the one exception: hiding it (revoke) is a deny on
// that field, showing it (allow) removes the deny.
export const togglePlan = (row, verbKey, allow, accessOf, scope = '') => {
  const verb = row.verbs[verbKey]
  if (verb.hides) return verb.ops.map(o => ruleOf(o, allow ? 'inherit' : 'deny'))

  if (allow) {
    const s = scope === 'own' ? 'own' : 'all'
    const rules = [...opsFor(verb, s), ...(verb.needs || []), ...(verb.shares || [])].map(o =>
      ruleOf(o, 'allow'),
    )
    if (verb.scoped) {
      rules.push(ruleOf(s === 'all' ? ownOp(verb.scoped) : verb.scoped, 'inherit'))
    }
    return rules
  }

  const kept = new Set(
    Object.entries(row.verbs)
      .filter(
        ([key, v]) =>
          key !== verbKey && opsFor(v, verbScope(v, accessOf)).every(o => held(accessOf(o))),
      )
      .flatMap(([, v]) => [...v.ops, ...(v.needs || [])].map(opKey)),
  )

  return [
    ...verb.ops,
    ...(verb.scoped ? [ownOp(verb.scoped)] : []),
    ...(verb.needs || []).filter(o => !kept.has(opKey(o))),
  ].map(o => ruleOf(o, 'inherit'))
}

// Rules grouped by the component that owns them, components in a fixed order.
export const byComponent = rules => {
  const out = {}
  for (const r of rules) {
    const c = componentOf(r.resource)
    if (!c) continue
    ;(out[c] ||= []).push(r)
  }
  return Object.fromEntries(
    ['system', 'compose', 'automation'].filter(c => out[c]).map(c => [c, out[c]]),
  )
}

// Every resource the groups read, by component, each once.
export const traceResources = groups => {
  const all = groups.flatMap(g =>
    g.rows.flatMap(r =>
      Object.values(r.verbs).flatMap(v =>
        [...v.ops, ...(v.needs || []), ...(v.shares || [])].map(o => o.resource),
      ),
    ),
  )
  const out = {}
  for (const resource of new Set(all)) (out[componentOf(resource)] ||= []).push(resource)
  return out
}

export const chunk = (list, size) => {
  const out = []
  for (let i = 0; i < list.length; i += size) out.push(list.slice(i, i + size))
  return out
}

// Resources per trace call, so the query string stays short.
export const TRACE_CHUNK = 40

// Traces every role on every resource: one call per role, component and
// chunk. A call that fails leaves its cells unknown. `apis` maps a component
// to its API client.
export const tracePermissions = async (apis, roleIDs, resources) => {
  const access = {}
  const calls = roleIDs.flatMap(roleID =>
    Object.entries(resources).flatMap(([component, list]) =>
      chunk(list, TRACE_CHUNK).map(part =>
        apis[component]
          .permissionsTrace({ roleID: [roleID], resource: part })
          .then(traces => absorbTraces(access, roleID, traces))
          .catch(() => null),
      ),
    ),
  )
  await Promise.all(calls)
  return access
}

// Writes a role's rules, one call per component, since a rule write takes
// one component's rules at a time. The own rules go to the owner role that
// `ownerRoleID()` resolves, making one when a rule allows; with none to
// write to, they are dropped.
export const writePermissions = async (apis, roleID, rules, ownerRoleID = async () => '') => {
  const own = rules.filter(r => r.own).map(({ own: _, ...r }) => r)
  const base = rules.filter(r => !r.own)
  const write = (id, list) =>
    Promise.all(
      Object.entries(byComponent(list)).map(([component, part]) =>
        apis[component].permissionsUpdate({ roleID: id, rules: part }),
      ),
    )
  if (own.length) {
    const ownerID = await ownerRoleID(own.some(r => r.access === 'allow'))
    if (ownerID) await write(ownerID, own)
  }
  if (base.length) await write(roleID, base)
}

// The record resources of the groups: the only ones an owner role holds
// rules on.
export const ownerResources = groups =>
  (traceResources(groups).compose || []).filter(r => r.startsWith('corteza::compose:record/'))

// Reads each owner role's rules on `resources` into `access`, under its base
// role; a role without an owner role reads as holding none of the own ops.
// `owners` maps a base role's ID to its owner role's, or '' when it has none.
// A rule read names its resources exactly, so they are passed in chunks.
export const readOwnerRules = async (apis, owners, resources, access = {}) => {
  await Promise.all(
    Object.entries(owners).map(async ([roleID, ownerID]) => {
      if (!ownerID) return absorbOwnerRules(access, roleID, [], resources)
      const parts = await Promise.all(
        chunk(resources, TRACE_CHUNK).map(resource =>
          apis.compose.permissionsRead({ roleID: ownerID, resource }),
        ),
      ).catch(() => null)
      if (parts) absorbOwnerRules(access, roleID, parts.flat(), resources)
    }),
  )
  return access
}
