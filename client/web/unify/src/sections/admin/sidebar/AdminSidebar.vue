<template>
  <div class="flex flex-col h-full">
    <CSidebarNav
      :items="navItems"
      id-key="_id"
      parent-key="_parentId"
      label-key="_label"
      icon-key="_icon"
      hue-key="_hue"
      divider-key="_divider"
      route-key="_route"
      expand-all
    />
  </div>
</template>

<script setup>
import { components, resourceKind, useRBACStore } from '@planetcrust/human-vue'
import { computed, inject } from 'vue'
import { useI18n } from 'vue-i18n'

const { CSidebarNav } = components
const { t } = useI18n()
const $Settings = inject('$Settings')
const rbac = useRBACStore()

const federationEnabled = computed(() => $Settings?.get('federation.enabled', false))

const can = (component, operation) => rbac.can(component, operation)

// The icon and hue of an entry, from the kind it lists or the destination it is.
const kind = type => {
  const { icon, hue } = resourceKind(type)
  return { _icon: icon, _hue: hue }
}

// Every entry that leads somewhere states the permission that reveals it in
// `_can`; a group header states none and survives only while it still has a
// child. Entries the user cannot reach are dropped rather than disabled: the
// admin area is a list of destinations, and one that refuses on arrival is
// worse than one that was never offered.
function reachable(items) {
  const kept = items.filter(item => item._can !== false)
  const parents = new Set(kept.map(item => item._parentId))
  return kept.filter(item => item._route || parents.has(item._id))
}

const navItems = computed(() =>
  reachable([
    {
      _id: 'dashboard',
      _parentId: '0',
      _label: t('navigation.dashboard'),
      ...kind('console:dashboard'),
      _route: { name: 'dashboard' },
      // The landing route: reaching the admin area at all is the permission,
      // and it was already checked before this sidebar rendered.
      _can: true,
    },

    // ── System ──────────────────────────────────────────────
    {
      _id: 'system',
      _parentId: '0',
      _label: t('navigation.system.group'),
      ...kind('console:system'),
    },
    // Identity & Access
    {
      _id: 'users',
      _parentId: 'system',
      _label: t('navigation.system.items.users'),
      ...kind('system:user'),
      _route: { name: 'system.users' },
      _can: can('system/', 'users.search'),
    },
    {
      _id: 'roles',
      _parentId: 'system',
      _label: t('navigation.system.items.roles'),
      ...kind('system:role'),
      _route: { name: 'system.roles' },
      _can: can('system/', 'roles.search'),
    },
    {
      _id: 'user-groups',
      _parentId: 'system',
      _label: t('navigation.system.items.usergroups'),
      ...kind('system:user-group'),
      _route: { name: 'system.userGroups' },
      _can: can('system/', 'user-groups.search'),
    },
    {
      _id: 'labels',
      _parentId: 'system',
      _label: 'Projects (Labels)',
      ...kind('console:labels'),
      _route: { name: 'system.labels' },
      _can: can('system/', 'labels.search'),
    },
    {
      _id: 'llm-providers',
      _parentId: 'system',
      _label: t('navigation.system.items.llm-providers'),
      ...kind('system:llm-provider'),
      _route: { name: 'system.llmProviders' },
      _can: can('system/', 'llm-providers.search'),
    },

    // Infrastructure
    {
      _id: 'connections',
      _parentId: 'system',
      _label: t('navigation.system.items.connections'),
      ...kind('system:connection'),
      _route: { name: 'system.connections' },
      _can: can('system/', 'connections.search'),
    },
    {
      _id: 'data-sources',
      _parentId: 'system',
      _label: t('navigation.system.items.data-sources'),
      ...kind('system:dal-connection'),
      _route: { name: 'system.dataSources' },
      _can: can('system/', 'dal-connections.search'),
    },

    // Resources
    {
      _id: 'applications',
      _parentId: 'system',
      _label: t('navigation.system.items.applications'),
      ...kind('system:application'),
      _route: { name: 'system.applications' },
      _can: can('system/', 'applications.search'),
    },
    {
      _id: 'auth-clients',
      _parentId: 'system',
      _label: t('navigation.system.items.authclients'),
      ...kind('system:auth-client'),
      _route: { name: 'system.authClients' },
      _can: can('system/', 'auth-clients.search'),
    },
    {
      _id: 'templates',
      _parentId: 'system',
      _label: t('navigation.system.items.templates'),
      ...kind('system:template'),
      _route: { name: 'system.templates' },
      _can: can('system/', 'templates.search'),
    },
    {
      _id: 'code-snippets',
      _parentId: 'system',
      _label: t('navigation.system.items.code-snippets'),
      ...kind('console:code-snippets'),
      _route: { name: 'system.codeSnippets' },
      _can: can('system/', 'settings.read'),
    },
    {
      _id: 'queues',
      _parentId: 'system',
      _label: t('navigation.system.items.queues'),
      ...kind('system:queue'),
      _route: { name: 'system.queues' },
      _can: can('system/', 'queues.search'),
    },
    {
      _id: 'api-gateway',
      _parentId: 'system',
      _label: t('navigation.system.items.apigw'),
      ...kind('system:apigw-route'),
      _route: { name: 'system.apiGateway' },
      _can: can('system/', 'apigw-routes.search'),
    },
    {
      _id: 'email',
      _parentId: 'system',
      _label: t('navigation.system.items.email'),
      ...kind('console:email'),
      _route: { name: 'system.email' },
      _can: can('system/', 'settings.read'),
    },

    // Policy & Monitoring
    {
      _id: 'action-log',
      _parentId: 'system',
      _label: t('navigation.system.items.actionlog'),
      ...kind('console:action-log'),
      _route: { name: 'system.actionLog' },
      _can: can('system/', 'action-log.read'),
    },

    // Configuration
    {
      _id: 'settings',
      _parentId: 'system',
      _label: t('navigation.system.items.settings'),
      ...kind('console:settings'),
      _route: { name: 'system.settings' },
      _can: can('system/', 'settings.read'),
    },
    {
      _id: 'system-permissions',
      _parentId: 'system',
      _label: t('navigation.system.items.permissions'),
      ...kind('console:permissions'),
      _route: { name: 'system.permissions' },
      _can: can('system/', 'grant'),
    },

    // ── Compose ─────────────────────────────────────────────
    {
      _id: 'compose',
      _parentId: '0',
      _label: t('navigation.compose.group'),
      ...kind('console:compose'),
    },
    {
      _id: 'compose-settings',
      _parentId: 'compose',
      _label: t('navigation.compose.items.settings'),
      ...kind('console:settings'),
      _route: { name: 'compose.settings' },
      _can: can('compose/', 'settings.read'),
    },
    {
      _id: 'compose-permissions',
      _parentId: 'compose',
      _label: t('navigation.compose.items.permissions'),
      ...kind('console:permissions'),
      _route: { name: 'compose.permissions' },
      _can: can('compose/', 'grant'),
    },

    // ── Automation ───────────────────────────────────────────
    {
      _id: 'automation',
      _parentId: '0',
      _label: t('navigation.automation.group'),
      ...kind('console:automation'),
    },
    {
      _id: 'automation-taq',
      _parentId: 'automation',
      _label: t('navigation.automation.items.taq'),
      ...kind('automation:ng-automation'),
      _route: { name: 'automation.taq' },
      _can: can('automation/', 'ng-automations.search'),
    },
    {
      _id: 'automation-workflows',
      _parentId: 'automation',
      _label: t('navigation.automation.items.workflows'),
      ...kind('automation:workflow'),
      _route: { name: 'automation.workflows' },
      _can: can('automation/', 'workflows.search'),
    },
    {
      _id: 'automation-sessions',
      _parentId: 'automation',
      _label: t('navigation.automation.items.sessions'),
      ...kind('automation:session'),
      _route: { name: 'automation.sessions' },
      _can: can('automation/', 'sessions.search'),
    },
    {
      _id: 'automation-scripts',
      _parentId: 'automation',
      _label: t('navigation.automation.items.scripts'),
      ...kind('corredor:script'),
      _route: { name: 'automation.scripts' },
      _can: can('system/', 'corredor-scripts.search'),
    },
    {
      _id: 'automation-permissions',
      _parentId: 'automation',
      _label: t('navigation.automation.items.permissions'),
      ...kind('console:permissions'),
      _route: { name: 'automation.permissions' },
      _can: can('automation/', 'grant'),
    },

    // ── Federation ───────────────────────────────────────────
    ...(federationEnabled.value
      ? [
          {
            _id: 'federation',
            _parentId: '0',
            _label: t('navigation.federation.group'),
            ...kind('console:federation'),
          },
          {
            _id: 'federation-nodes',
            _parentId: 'federation',
            _label: t('navigation.federation.items.nodes'),
            ...kind('federation:node'),
            _route: { name: 'federation.nodes' },
            _can: can('federation/', 'nodes.search'),
          },
          {
            _id: 'federation-permissions',
            _parentId: 'federation',
            _label: t('navigation.federation.items.permissions'),
            ...kind('console:permissions'),
            _route: { name: 'federation.permissions' },
            _can: can('federation/', 'grant'),
          },
        ]
      : []),

    // ── UI ───────────────────────────────────────────────────
    {
      _id: 'ui',
      _parentId: '0',
      _label: t('navigation.ui.group'),
      ...kind('console:ui'),
    },
    {
      _id: 'ui-theming',
      _parentId: 'ui',
      _label: t('navigation.ui.items.theming'),
      ...kind('console:theming'),
      _route: { name: 'ui.theming' },
      _can: can('system/', 'settings.read'),
    },
    {
      _id: 'ui-navigation',
      _parentId: 'ui',
      _label: t('navigation.ui.items.navigation'),
      ...kind('console:navigation'),
      _route: { name: 'ui.navigation' },
      _can: can('system/', 'settings.read'),
    },
    {
      _id: 'ui-location',
      _parentId: 'ui',
      _label: t('navigation.ui.items.location'),
      ...kind('console:location'),
      _route: { name: 'ui.location' },
      _can: can('system/', 'settings.read'),
    },
  ]),
)
</script>
