<template>
  <div class="flex items-center self-center gap-2 leading-normal" data-test-id="topbar-modes">
    <Button
      size="small"
      severity="secondary"
      variant="outlined"
      aria-haspopup="true"
      aria-controls="topbar-operations-menu"
      :aria-label="$t('project.console.topbar.operations')"
      :title="$t('project.console.topbar.operationsHint')"
      data-test-id="topbar-operations"
      @click="menu.toggle($event)"
    >
      <i class="topbar-modes__icon pi pi-gauge text-xs" />
      <span class="topbar-modes__label">{{ $t('project.console.topbar.operations') }}</span>
      <i class="pi pi-chevron-down text-xs" />
    </Button>
    <Menu id="topbar-operations-menu" ref="menu" :model="items" popup>
      <template #item="{ item, props: itemProps }">
        <router-link v-slot="{ href, navigate }" :to="item.route" custom>
          <a
            v-bind="itemProps.action"
            :href="href"
            class="flex items-center gap-2"
            :data-test-id="item.testId"
            @click="navigate"
          >
            <i :class="item.icon" />
            <span>{{ item.label }}</span>
          </a>
        </router-link>
      </template>
    </Menu>
    <VersionPicker
      :versions="versions"
      :current="current"
      active
      @enter="$emit('versions')"
      @select="$emit('select-version', $event)"
    />
  </div>
</template>

<script setup>
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import VersionPicker from './VersionPicker.vue'

// Operations, a menu opening the Service Desk at the project's live requests
// or Compliance at what the project owes its regulators, and Versions, the
// stage bar over the draft with the version list. In a top bar narrower than
// 1000px Operations keeps only its icon.
const props = defineProps({
  versions: { type: Array, required: true },
  current: { type: Object, default: null },
  deskRoute: { type: [Object, String], required: true },
  complianceRoute: { type: [Object, String], required: true },
})

defineEmits(['versions', 'select-version'])

const { t } = useI18n()
const menu = ref(null)

const items = computed(() => [
  {
    label: t('project.console.topbar.operationsDesk'),
    icon: 'pi pi-ticket',
    route: props.deskRoute,
    testId: 'topbar-operations-desk',
  },
  {
    label: t('project.console.topbar.operationsCompliance'),
    icon: 'pi pi-list-check',
    route: props.complianceRoute,
    testId: 'topbar-operations-compliance',
  },
])
</script>

<style scoped>
.topbar-modes__icon {
  display: none;
}
@container (max-width: 1000px) {
  .topbar-modes__icon {
    display: inline;
  }
  .topbar-modes__label {
    display: none;
  }
}
</style>
