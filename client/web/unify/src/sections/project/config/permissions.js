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

import { agentName, sortAgents } from './agents'
import { sortAutomations, sortWorkflows, taqName, workflowName } from './automations'
import { chatbotName, sortChatbots } from './chatbots'
import { customAppName, sortCustomApps } from './customApps'
import { sortModules } from './dataLayer'
import { buildTree, flattenTree, isRecordPage } from './pages'

export const RES = {
  application: id => `corteza::system:application/${id}`,
  composeComponent: () => 'corteza::compose/',
  namespace: ns => `corteza::compose:namespace/${ns}`,
  module: (ns, m) => `corteza::compose:module/${ns}/${m}`,
  records: (ns, m) => `corteza::compose:record/${ns}/${m}/*`,
  fields: (ns, m) => `corteza::compose:module-field/${ns}/${m}/*`,
  page: (ns, p) => `corteza::compose:page/${ns}/${p}`,
  layouts: (ns, p) => `corteza::compose:page-layout/${ns}/${p}/*`,
  agent: id => `corteza::system:agent/${id}`,
  chatbot: id => `corteza::system:chatbot/${id}`,
  taq: id => `corteza::automation:ng-automation/${id}`,
  workflow: id => `corteza::automation:workflow/${id}`,
}

// The API component that owns a resource; rules are written per component.
export const componentOf = resource =>
  String(resource).match(/^corteza::(system|compose|automation)[:/]/)?.[1] || ''

const op = (resource, operation) => ({ resource, op: operation })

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
    ],
  },
})

export const recordVerbs = (ns, m) => {
  const writeValues = op(RES.fields(ns, m), 'record.value.update')
  return {
    view: {
      ops: [
        op(RES.module(ns, m), 'read'),
        op(RES.module(ns, m), 'records.search'),
        op(RES.records(ns, m), 'read'),
        op(RES.fields(ns, m), 'record.value.read'),
      ],
    },
    create: { ops: [op(RES.module(ns, m), 'record.create')], needs: [writeValues] },
    edit: { ops: [op(RES.records(ns, m), 'update')], needs: [writeValues] },
    delete: { ops: [op(RES.records(ns, m), 'delete')] },
  }
}

export const pageVerbs = (ns, p) => ({
  view: { ops: [op(RES.page(ns, p), 'read'), op(RES.layouts(ns, p), 'read')] },
})

export const agentVerbs = id => ({ use: { ops: [op(RES.agent(id), 'read')] } })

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
// carries in the Build menu.
export const PERMISSION_GROUPS = [
  { key: 'app', icon: 'pi pi-sign-in', hue: 'emerald' },
  { key: 'records', icon: 'pi pi-database', hue: 'indigo' },
  { key: 'pages', icon: 'pi pi-th-large', hue: 'blue' },
  { key: 'agents', icon: 'pi pi-sparkles', hue: 'violet' },
  { key: 'chatbots', icon: 'pi pi-comments', hue: 'red' },
  { key: 'automations', icon: 'pi pi-bolt', hue: 'orange' },
  { key: 'customApps', icon: 'pi pi-window-maximize', hue: 'teal' },
]

// Every group with its rows, from what the version holds. A row is
// { key, kind, name, depth, verbs }; a group with no rows is left out.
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
      depth: 0,
      verbs: recordVerbs(ns, String(m.moduleID)),
    })),
    pages: flattenTree(buildTree(pages)).map(({ page, depth }) => ({
      key: `page:${page.pageID}`,
      kind: isRecordPage(page) ? 'recordPage' : 'page',
      name: page.title || page.handle || String(page.pageID),
      depth,
      verbs: pageVerbs(ns, String(page.pageID)),
    })),
    agents: sortAgents(agents).map(a => ({
      key: `agent:${a.agentID}`,
      kind: 'agent',
      name: agentName(a) || String(a.agentID),
      depth: 0,
      verbs: agentVerbs(String(a.agentID)),
    })),
    chatbots: sortChatbots(chatbots).map(c => ({
      key: `chatbot:${c.chatbotID}`,
      kind: 'chatbot',
      name: chatbotName(c) || String(c.chatbotID),
      depth: 0,
      verbs: chatbotVerbs(String(c.chatbotID)),
    })),
    automations: [
      ...sortAutomations(taqs).map(a => ({
        key: `taq:${a.automationID}`,
        kind: 'taq',
        name: taqName(a) || String(a.automationID),
        depth: 0,
        verbs: taqVerbs(String(a.automationID)),
      })),
      ...sortWorkflows(workflows).map(w => ({
        key: `workflow:${w.workflowID}`,
        kind: 'workflow',
        name: workflowName(w) || String(w.workflowID),
        depth: 0,
        verbs: workflowVerbs(String(w.workflowID)),
      })),
    ],
    customApps: sortCustomApps(customApps).map(a => ({
      key: `customApp:${a.applicationID}`,
      kind: 'customApp',
      name: customAppName(a) || String(a.applicationID),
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

const accessKey = (roleID, resource, operation) => `${roleID}|${resource}|${operation}`

// Traces as a lookup of `roleID|resource|op` → allow, deny or inherit.
export const absorbTraces = (into, roleID, traces) => {
  for (const tr of traces || []) {
    if (!tr?.resource || !tr.operation) continue
    into[accessKey(roleID, tr.resource, tr.operation)] = String(tr.access || '')
  }
  return into
}

// A role's access to one operation, or undefined when it was not loaded.
export const accessIn = (access, roleID) => o => access[accessKey(roleID, o.resource, o.op)]

const held = state => state === 'allow'

// One capability's state for one role: allow, deny, partial or unknown.
// `accessOf(op)` answers allow, deny or inherit (no rule, so not held).
export const verbState = (verb, accessOf) => {
  const own = verb.ops.map(accessOf)
  if (own.some(s => s === undefined)) return 'unknown'
  const allowed = own.filter(held).length
  if (!allowed) return 'deny'
  if (allowed < own.length) return 'partial'
  const needs = (verb.needs || []).map(accessOf)
  if (needs.some(s => s === undefined)) return 'unknown'
  return needs.every(held) ? 'allow' : 'partial'
}

const opKey = o => `${o.resource}|${o.op}`

// The rules one toggle writes for a role: allowing writes the capability's
// ops and needs as allow; revoking removes its ops, and every need no other
// capability of the row that the role holds in full also needs. A revoke is
// an inherit, not a deny: a deny on one role would override another role's
// allow for anyone holding both.
export const togglePlan = (row, verbKey, allow, accessOf) => {
  const verb = row.verbs[verbKey]
  const access = allow ? 'allow' : 'inherit'
  if (allow) {
    return [...verb.ops, ...(verb.needs || [])].map(o => ({
      resource: o.resource,
      operation: o.op,
      access,
    }))
  }

  const kept = new Set(
    Object.entries(row.verbs)
      .filter(([key, v]) => key !== verbKey && v.ops.every(o => held(accessOf(o))))
      .flatMap(([, v]) => [...v.ops, ...(v.needs || [])].map(opKey)),
  )

  return [...verb.ops, ...(verb.needs || []).filter(o => !kept.has(opKey(o)))].map(o => ({
    resource: o.resource,
    operation: o.op,
    access,
  }))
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
      Object.values(r.verbs).flatMap(v => [...v.ops, ...(v.needs || [])].map(o => o.resource)),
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
// one component's rules at a time.
export const writePermissions = (apis, roleID, rules) =>
  Promise.all(
    Object.entries(byComponent(rules)).map(([component, list]) =>
      apis[component].permissionsUpdate({ roleID, rules: list }),
    ),
  )
