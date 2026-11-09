<template>
  <div class="flex flex-col h-full overflow-y-auto px-3 pb-4">
    <CGroupedNav :groups="groups" :current="current" />
  </div>
</template>

<script setup>
import { CONCERN_HUES, components, resourceKind, useRBACStore } from '@planetcrust/human-vue'
import { computed, inject } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute } from 'vue-router'
import { adminNav, currentEntry, reachableGroups } from './adminNav'

const { CGroupedNav } = components
const { t } = useI18n()
const route = useRoute()
const $Settings = inject('$Settings')
const rbac = useRBACStore()

const federationEnabled = computed(() => $Settings?.get('federation.enabled', false))

const nav = computed(() =>
  reachableGroups(adminNav, {
    can: (component, operation) => rbac.can(component, operation),
    federation: federationEnabled.value,
  }),
)

const groups = computed(() =>
  nav.value.map(g => ({
    key: g.key,
    label: g.concern ? t(`navigation.admin.groups.${g.key}`) : undefined,
    hue: g.concern ? CONCERN_HUES[g.concern] : 'gray',
    items: g.items.map(e => ({
      key: e.key,
      label: t(`navigation.admin.items.${e.key}`),
      icon: resourceKind(e.kind).icon,
      to: e.to,
    })),
  })),
)

const current = computed(() => currentEntry(nav.value, route.name)?.key || '')
</script>
