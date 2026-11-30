<template>
  <PanelTabs
    v-if="tabs.length > 1"
    :model-value="current"
    :tabs="tabs"
    test-id="admin-messaging"
    @update:model-value="go"
  />
</template>

<script setup>
import { computed, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter } from 'vue-router'
import { useRBACStore } from '@planetcrust/human-vue'
import PanelTabs from '../../../../project/components/shared/PanelTabs.vue'
import { reachableTabs } from './tabs'

// Admin › Messaging's tab bar, a band in the page's header card: the parts
// this viewer may open, none at all when there is only one.
const { t } = useI18n()
const route = useRoute()
const router = useRouter()
const rbac = useRBACStore()

const reachable = computed(() => reachableTabs((...a) => rbac.can(...a)))
const tabs = computed(() =>
  reachable.value.map(tab => ({ key: tab.key, label: t(`system.messaging.area.tabs.${tab.key}`) })),
)
const current = computed(() => reachable.value.find(tab => tab.route === route.name)?.key || '')

function go(key) {
  const tab = reachable.value.find(x => x.key === key)
  if (tab && tab.route !== route.name) router.push({ name: tab.route })
}

// The other parts' code, fetched ahead so switching does not wait on it.
onMounted(() => {
  for (const tab of reachable.value) {
    const view = router.getRoutes().find(r => r.name === tab.route)?.components?.default
    if (typeof view === 'function') Promise.resolve(view()).catch(() => {})
  }
})
</script>
