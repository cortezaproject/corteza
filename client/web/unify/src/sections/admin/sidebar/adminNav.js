import { resourceKind } from '@planetcrust/human-vue'
import { MANAGE as MESSAGING_MANAGE, MESSAGING_ROUTES } from '../views/system/Messaging/tabs'

// The admin drawer: entries grouped by the concern they are about, each
// entry drawn in its kind's icon and hue (resourceKinds). The group without a
// concern opens the drawer, headless: the entries that look across every
// concern.
//
// An entry names its label key (navigation.admin.items.<key>), the resource
// kind its icon comes from, its route, the routes it stays current on (its
// own name and every route named under it), and the permission that reveals
// it. `federation` marks an entry shown only while federation is on.

const entry = (key, kind, name, check, extra = {}) => ({
  key,
  kind,
  to: { name, ...(extra.params ? { params: extra.params } : {}) },
  match: [name],
  check: typeof check === 'function' ? check : can => can(...check),
  ...extra,
})

const SETTINGS = ['system/', 'settings.read']

// Permissions shows while any one of its parts can be granted.
export const PERMISSION_PARTS = [
  { key: 'system', component: 'system/' },
  { key: 'compose', component: 'compose/' },
  { key: 'automation', component: 'automation/' },
  { key: 'federation', component: 'federation/', federation: true },
]

export const adminNav = [
  {
    key: 'overview',
    items: [
      // Reaching the admin area at all is the permission for its landing page.
      entry('dashboard', 'console:dashboard', 'dashboard', () => true),
      entry('eventLog', 'console:action-log', 'system.actionLog', ['system/', 'action-log.read']),
    ],
  },
  {
    key: 'access',
    concern: 'access',
    items: [
      entry('users', 'system:user', 'system.users', ['system/', 'users.search']),
      entry('userGroups', 'system:user-group', 'system.userGroups', [
        'system/',
        'user-groups.search',
      ]),
      entry('roles', 'system:role', 'system.roles', ['system/', 'roles.search']),
      {
        ...entry('permissions', 'console:permissions', 'admin.permissions', () => false),
        permissions: true,
      },
      entry('signIn', 'console:security', 'system.settings', SETTINGS),
      entry('authClients', 'system:auth-client', 'system.authClients', [
        'system/',
        'auth-clients.search',
      ]),
    ],
  },
  {
    key: 'ai',
    concern: 'ai',
    items: [
      entry('llmProviders', 'system:llm-provider', 'system.llmProviders', [
        'system/',
        'llm-providers.search',
      ]),
      entry('assistant', 'system:ai-conversation', 'system.assistant', SETTINGS),
      entry('mcpHistory', 'console:mcp-history', 'system.mcpHistory', [
        'system/',
        'action-log.read',
      ]),
    ],
  },
  {
    key: 'data',
    concern: 'data',
    items: [
      entry('dataSources', 'system:dal-connection', 'system.dataSources', [
        'system/',
        'dal-connections.search',
      ]),
      entry('connections', 'system:connection', 'system.connections', [
        'system/',
        'connections.search',
      ]),
      entry('email', 'console:email', 'system.email', SETTINGS),
      entry(
        'federationNodes',
        'federation:node',
        'federation.nodes',
        ['federation/', 'nodes.search'],
        {
          federation: true,
        },
      ),
      entry('files', 'console:files', 'compose.settings', ['compose/', 'settings.read']),
      entry('projects', 'console:projects', 'compose.projects', ['compose/', 'settings.read']),
      entry('labels', 'console:labels', 'system.labels', ['system/', 'labels.search']),
      entry('integrationGateway', 'system:apigw-route', 'system.apiGateway', [
        'system/',
        'apigw-routes.search',
      ]),
    ],
  },
  {
    key: 'automation',
    concern: 'automation',
    items: [
      entry('taq', 'automation:ng-automation', 'automation.taq', [
        'automation/',
        'ng-automations.search',
      ]),
      entry('workflows', 'automation:workflow', 'automation.workflows', [
        'automation/',
        'workflows.search',
      ]),
      entry('scripts', 'corredor:script', 'automation.scripts', [
        'system/',
        'corredor-scripts.search',
      ]),
      entry('runs', 'automation:session', 'automation.sessions', [
        'automation/',
        'sessions.search',
      ]),
      entry('messagingQueues', 'system:queue', 'system.queues', ['system/', 'queues.search']),
    ],
  },
  {
    key: 'interfaces',
    concern: 'interface',
    items: [
      entry('applications', 'system:application', 'system.applications', [
        'system/',
        'applications.search',
      ]),
      entry('appearance', 'console:theming', 'ui.appearance', SETTINGS),
      entry(
        'messaging',
        'system:chat-room',
        'system.messaging',
        can => can(...SETTINGS) || can(...MESSAGING_MANAGE),
        { match: MESSAGING_ROUTES },
      ),
      entry('templates', 'system:template', 'system.templates', ['system/', 'templates.search']),
      entry('codeSnippets', 'console:code-snippets', 'system.codeSnippets', SETTINGS),
    ],
  },
]

// The permission parts this viewer may grant, federation's only while it is on.
export const reachablePermissionParts = ({ can, federation }) =>
  PERMISSION_PARTS.filter(p => (!p.federation || federation) && can(p.component, 'grant'))

// The drawer this viewer sees: entries they cannot reach are dropped rather
// than disabled, and a group left empty goes with them. Permissions opens on
// the first part the viewer may grant.
export function reachableGroups(nav, { can, federation }) {
  return nav
    .map(g => ({
      ...g,
      items: g.items.flatMap(e => {
        if (e.federation && !federation) return []
        if (e.permissions) {
          const [first] = reachablePermissionParts({ can, federation })
          return first ? [{ ...e, to: { name: e.to.name, params: { component: first.key } } }] : []
        }
        return e.check(can) ? [e] : []
      }),
    }))
    .filter(g => g.items.length)
}

// The entry a route belongs to: the one whose route it is, or the one it is
// named under (system.users.edit belongs to Users).
export function currentEntry(groups, routeName) {
  const name = String(routeName || '')
  for (const g of groups) {
    for (const e of g.items) {
      if (e.match.some(m => name === m || name.startsWith(`${m}.`))) return e
    }
  }
  return null
}

// The hue a route's screen is drawn in: its drawer entry's kind's; none for a
// route under no entry.
export function routeHue(nav, routeName) {
  const e = currentEntry(nav, routeName)
  return e ? resourceKind(e.kind)?.hue || '' : ''
}
