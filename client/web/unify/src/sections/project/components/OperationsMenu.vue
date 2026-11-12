<template>
  <Button
    size="small"
    class="self-center"
    aria-haspopup="true"
    aria-controls="topbar-operations-menu"
    :title="$t('project.console.topbar.operationsHint')"
    data-test-id="topbar-operations"
    @click="menu.toggle($event)"
  >
    <i class="pi pi-gauge" />
    <span>{{ $t('project.console.topbar.operations') }}</span>
    <i class="pi pi-chevron-down text-xs" />
  </Button>
  <Menu id="topbar-operations-menu" ref="menu" :model="items" popup>
    <template #item="{ item, props: itemProps }">
      <router-link v-slot="{ href }" :to="item.route" custom>
        <a
          v-bind="itemProps.action"
          :href="href"
          target="_blank"
          rel="noopener"
          class="group flex items-center gap-2"
          :data-test-id="item.testId"
        >
          <CIconTile :icon="item.tile.icon" :hue="item.tile.hue" size="sm" lift />
          <span>{{ item.label }}</span>
        </a>
      </router-link>
    </template>
  </Menu>
</template>

<script setup>
import { components, ownTile, useApplicationsStore } from '@planetcrust/human-vue'
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { builtinKey } from '../../home/builtinApps'

const { CIconTile } = components

// The topbar's Operations menu, each item opened in a new tab: the project in
// the Service Desk, at its live requests, or in Compliance, at what it owes its
// regulators. Each item wears
// its application's tile, the shipped one until the applications load.
const SHIPPED = {
  desk: { icon: 'pi pi-ticket', hue: 'amber' },
  compliance: { icon: 'pi pi-list-check', hue: 'rose' },
}
const props = defineProps({
  deskRoute: { type: [Object, String], required: true },
  complianceRoute: { type: [Object, String], required: true },
})

const { t } = useI18n()
const menu = ref(null)
const applications = useApplicationsStore()

const tileOf = key => {
  const app = (applications.unifyOnly || []).find(a => builtinKey(a) === key)
  return app?.meta?.icon ? ownTile(app.meta, 'system:application') : SHIPPED[key]
}

const items = computed(() => [
  {
    label: t('project.console.topbar.operationsDesk'),
    tile: tileOf('desk'),
    route: props.deskRoute,
    testId: 'topbar-operations-desk',
  },
  {
    label: t('project.console.topbar.operationsCompliance'),
    tile: tileOf('compliance'),
    route: props.complianceRoute,
    testId: 'topbar-operations-compliance',
  },
])
</script>
