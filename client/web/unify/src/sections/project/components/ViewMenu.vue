<template>
  <Button
    size="small"
    class="self-center"
    aria-haspopup="true"
    aria-controls="topbar-view-menu"
    data-test-id="topbar-view"
    @click="open"
  >
    <i class="pi pi-external-link" />
    <span>{{ $t('project.console.topbar.view') }}</span>
    <i class="pi pi-chevron-down text-xs" />
  </Button>
  <Menu id="topbar-view-menu" ref="menu" :model="items" popup>
    <template #item="{ item, props: itemProps }">
      <router-link v-if="item.route" v-slot="{ href }" :to="item.route" custom>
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
      <a
        v-else
        v-bind="itemProps.action"
        class="group flex items-center gap-2"
        :data-test-id="item.testId"
      >
        <CIconTile :icon="item.tile.icon" :hue="item.tile.hue" size="sm" lift />
        <span>{{ item.label }}</span>
      </a>
    </template>
  </Menu>
</template>

<script setup>
import { components, ownTile, resourceKind } from '@planetcrust/human-vue'
import { computed, inject, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { customAppName, isCustomApp, sortCustomApps } from '../config/customApps'
import { listAll } from '@/utils/listAll'

const { CIconTile } = components

// The topbar's View menu: where the project runs, each opened in a new tab —
// the version's compose namespace and its custom apps, read as the menu opens,
// each with its own tile.
const props = defineProps({
  namespaceRoute: { type: String, default: '' },
  projectId: { type: String, default: '' },
})

const { t } = useI18n()
const $SystemAPI = inject('$SystemAPI')
const menu = ref(null)
const apps = ref([])

const loadApps = async () => {
  if (!props.projectId) return
  const { set = [] } = await listAll($SystemAPI, 'applicationList', {
    projectID: props.projectId,
    limit: 1000,
  }).catch(() => ({ set: [] }))
  apps.value = sortCustomApps((set || []).filter(a => isCustomApp(a) && !a.deletedAt))
}

const open = event => {
  menu.value.toggle(event)
  loadApps()
}

const items = computed(() => [
  {
    label: t('project.console.topbar.namespace'),
    tile: resourceKind('compose:namespace'),
    route: props.namespaceRoute || undefined,
    disabled: !props.namespaceRoute,
    testId: 'topbar-view-namespace',
  },
  ...apps.value.map(a => ({
    label: customAppName(a) || t('project.console.topbar.customApp'),
    tile: ownTile(a.meta, 'system:application'),
    route: `/app/${a.applicationID}`,
    testId: `topbar-view-app-${a.applicationID}`,
  })),
])
</script>
