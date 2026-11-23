import { ref } from 'vue'
import { projectColor, projectIcon } from '@/sections/project/config/projects'

// What an event-log entry names by ID — its actor and invoker, agent, auth
// client, project and the resource it acted on — read once each and kept for
// the page's lifetime. The IDs are historical, so a read that fails (a deleted
// user) leaves the ID showing, silently.

// The name a read resource goes by, whatever its kind calls it.
const nameOf = r =>
  r?.name || r?.title || r?.meta?.name || r?.meta?.short || r?.handle || r?.slug || r?.email

const KINDS = {
  user: (apis, id) => apis.system.userRead({ userID: id }),
  agent: (apis, id) => apis.system.agentRead({ agentID: id }),
  client: (apis, id) => apis.system.authClientRead({ clientID: id }),
  project: (apis, id) => apis.system.projectRead({ projectID: id }),
  role: (apis, id) => apis.system.roleRead({ roleID: id }),
  // id is a resourceTarget key
  resource: (apis, id) => TARGETS[id.slice(0, id.indexOf('/'))](apis, id.split('/').slice(1)),
}

// How the object a resource string names is read, by resource type, from the
// IDs after the type. A record is named by its module, a field by its module.
const TARGETS = {
  'compose:namespace': (apis, [namespaceID]) => apis.compose.namespaceRead({ namespaceID }),
  'compose:module': (apis, [namespaceID, moduleID]) =>
    apis.compose.moduleRead({ namespaceID, moduleID }),
  'compose:page': (apis, [namespaceID, pageID]) => apis.compose.pageRead({ namespaceID, pageID }),
  'compose:chart': (apis, [namespaceID, chartID]) =>
    apis.compose.chartRead({ namespaceID, chartID }),
  'automation:workflow': (apis, [workflowID]) => apis.automation.workflowRead({ workflowID }),
  'automation:ng-automation': (apis, [automationID]) =>
    apis.automation.ngAutomationRead({ automationID }),
  'system:user': (apis, [userID]) => apis.system.userRead({ userID }),
  'system:role': (apis, [roleID]) => apis.system.roleRead({ roleID }),
  'system:user-group': (apis, [userGroupID]) => apis.system.userGroupRead({ userGroupID }),
  'system:agent': (apis, [agentID]) => apis.system.agentRead({ agentID }),
  'system:project': (apis, [projectID]) => apis.system.projectRead({ projectID }),
  'system:auth-client': (apis, [clientID]) => apis.system.authClientRead({ clientID }),
  'system:application': (apis, [applicationID]) => apis.system.applicationRead({ applicationID }),
  'system:template': (apis, [templateID]) => apis.system.templateRead({ templateID }),
  'system:chatbot': (apis, [chatbotID]) => apis.system.chatbotRead({ chatbotID }),
  'system:llm-provider': (apis, [llmProviderID]) => apis.system.llmProviderRead({ llmProviderID }),
  'system:knowledge-base': (apis, [knowledgeBaseID]) =>
    apis.system.knowledgeBaseRead({ knowledgeBaseID }),
  'system:connection': (apis, [connectionID]) => apis.system.connectionRead({ connectionID }),
}

// Resource types named by an object above them: [type, its IDs to keep].
const NAMED_BY = {
  'compose:record': ['compose:module', 2],
  'compose:module-field': ['compose:module', 2],
}

const given = id => id && id !== '0'

// resourceTarget is the key of what names a resource string — `type/id…` —
// or '' when nothing does: a type with no reader, a wildcard, a missing ID.
export function resourceTarget(resource) {
  if (!resource) return ''
  const [head, ...ids] = resource.split('/')
  let type = head.replace(/^corteza::/, '')
  let keep = ids.length
  if (NAMED_BY[type]) [type, keep] = NAMED_BY[type]
  const path = ids.slice(0, keep)
  if (!TARGETS[type] || path.length < keep || path.length === 0) return ''
  if (path.some(id => !given(id) || id === '*')) return ''
  return [type, ...path].join('/')
}

// What a run entry ran, by the meta key that holds its ID. A run's resource
// is its bare type.
const RAN = {
  'automation:workflow': 'workflowID',
  'automation:ng-automation': 'automationID',
}

// entryTarget is the key of what names an entry's resource: the resource
// string's own, or for a run the workflow or TAQ its meta names.
export function entryTarget(e) {
  const target = resourceTarget(e?.resource)
  if (target) return target
  const type = (e?.resource || '').replace(/^corteza::/, '')
  const id = RAN[type] && e.meta?.[RAN[type]]
  return id ? resourceTarget(`${type}/${id}`) : ''
}

// namedByParent says a resource's name is its parent's — a record's is its
// module's — so the name alone does not single it out.
export function namedByParent(resource) {
  const type = (resource || '').split('/')[0].replace(/^corteza::/, '')
  return !!NAMED_BY[type]
}

// The IDs of each kind an entry names.
export const namedIn = e => ({
  user: [e.actorID, e.invokerID, e.meta?.impersonatorID],
  agent: [e.agentID],
  client: [e.authClientID],
  project: [e.projectID],
  role: Array.isArray(e.meta?.actorRoleIDs) ? e.meta.actorRoleIDs : [],
  resource: [entryTarget(e)],
})

export function useNames(apis) {
  const cache = ref(Object.fromEntries(Object.keys(KINDS).map(k => [k, new Map()])))
  // A read project's tag: its name, version, icon and colour.
  const projects = ref(new Map())
  const asked = new Set()

  async function resolve(entries) {
    const wanted = []
    for (const e of entries) {
      for (const [kind, ids] of Object.entries(namedIn(e))) {
        for (const id of ids) {
          const key = `${kind}:${id}`
          if (given(id) && !asked.has(key)) {
            asked.add(key)
            wanted.push([kind, id])
          }
        }
      }
    }
    if (!wanted.length) return

    const read = await Promise.all(
      wanted.map(([kind, id]) => KINDS[kind](apis, id).catch(() => null)),
    )

    const next = Object.fromEntries(Object.entries(cache.value).map(([k, m]) => [k, new Map(m)]))
    const nextProjects = new Map(projects.value)
    read.forEach((r, i) => {
      const [kind, id] = wanted[i]
      const name = r && nameOf(r)
      if (!name) return
      next[kind].set(id, name)
      if (kind === 'project') {
        nextProjects.set(id, {
          name,
          version: `v${(Number(r.revision) || 0) + 1}`,
          icon: projectIcon(r),
          hue: projectColor(r),
        })
      }
    })
    cache.value = next
    projects.value = nextProjects
  }

  // name is what the page calls kind/id: its name once read, else the ID.
  function name(kind, id) {
    if (!given(id)) return ''
    return cache.value[kind].get(id) || id
  }

  // resourceName is the name of what a resource string names, '' until read
  // or when nothing names it.
  function resourceName(resource) {
    const target = resourceTarget(resource)
    return (target && cache.value.resource.get(target)) || ''
  }

  // entryName is the name of what an entry acted on, '' until read or when
  // nothing names it.
  function entryName(e) {
    const target = entryTarget(e)
    return (target && cache.value.resource.get(target)) || ''
  }

  // project is the tag of a read project, null until read.
  function project(id) {
    return (given(id) && projects.value.get(id)) || null
  }

  return { resolve, name, resourceName, entryName, project }
}
