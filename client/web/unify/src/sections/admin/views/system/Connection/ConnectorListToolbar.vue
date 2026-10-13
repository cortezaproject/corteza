<template>
  <div class="w-full flex flex-wrap items-center justify-between gap-3">
    <div class="flex-1 min-w-0 flex items-center gap-2">
      <CRouterLinkButton
        :to="{ name: 'system.connections.oauthApps' }"
        :label="$t('system.oauthApps.title')"
        severity="secondary"
        icon="pi pi-key"
        size="small"
      />
      <CRouterLinkButton
        v-if="canCreate"
        :to="{ name: 'system.connections.create' }"
        :label="$t('system.connections.list.createCustom')"
        severity="secondary"
        icon="pi pi-plus"
        size="small"
      />
      <CPermissionsButton
        v-if="canGrant"
        resource="corteza::system:connection/*"
        v-tooltip.bottom="$t('general.label.permissions')"
      />
    </div>
    <div class="flex-1 flex items-center justify-end gap-2">
      <ScopeSegment v-model="viewMode" :options="viewModeOptions" test-id="connection-view" />
      <Divider layout="vertical" class="!mx-1 !my-0 h-6" />
      <Button
        :label="
          activeFilters
            ? $t('system.connections.list.filter.labelCount', { count: activeFilters })
            : $t('general.filter.label')
        "
        icon="pi pi-filter"
        :severity="activeFilters ? 'primary' : 'secondary'"
        size="small"
        outlined
        class="shrink-0"
        data-test-id="connection-filter"
        @click="$emit('filter', $event)"
      />
      <CInputSearch
        v-model="search"
        :placeholder="$t('system.connections.list.searchConnectors')"
        size="small"
        class="flex-1 min-w-0 max-w-xl"
      />
    </div>
  </div>
</template>

<script setup>
// The connector library's toolbar, shared by the cards and the list view.
import { components } from '@planetcrust/human-vue'
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import ScopeSegment from '../../../../project/components/ScopeSegment.vue'
import CInputSearch from '@planetcrust/human-vue/src/components/input/CInputSearch.vue'

const { CPermissionsButton, CRouterLinkButton } = components

defineProps({
  activeFilters: { type: Number, default: 0 },
  canCreate: { type: Boolean, default: false },
  canGrant: { type: Boolean, default: false },
})
defineEmits(['filter'])

const viewMode = defineModel('viewMode', { type: String, default: 'cards' })
const search = defineModel('search', { type: String, default: '' })

const { t } = useI18n()
const viewModeOptions = computed(() => [
  { key: 'cards', icon: 'pi pi-th-large', label: t('system.connections.list.viewMode.cards') },
  { key: 'list', icon: 'pi pi-list', label: t('system.connections.list.viewMode.list') },
])
</script>
