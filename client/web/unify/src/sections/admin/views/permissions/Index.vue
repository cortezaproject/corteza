<template>
  <Teleport to="#topbar-title" defer>
    <span>{{ $t('permissions.ui.title.all') }}</span>
  </Teleport>

  <div v-if="!part" class="flex items-center justify-center h-full">
    <CNotice tone="negative">{{ $t('permissions.ui.not-allowed') }}</CNotice>
  </div>

  <div v-else class="flex flex-col h-full">
    <div
      class="flex flex-wrap gap-1 px-4 md:px-6 pt-4 md:pt-6"
      role="tablist"
      :aria-label="$t('permissions.ui.title.all')"
      data-test-id="permission-parts"
    >
      <button
        v-for="p in parts"
        :key="p.key"
        type="button"
        role="tab"
        :aria-selected="p.key === part.key"
        class="py-1.5 px-4 rounded-lg border text-sm transition-colors"
        :class="
          p.key === part.key
            ? 'bg-teal-50 border-teal-200 font-semibold dark:bg-teal-950/30 dark:border-teal-800/60'
            : 'bg-surface border-surface font-medium hover:bg-emphasis'
        "
        :data-test-id="`permission-part-${p.key}`"
        @click="pick(p.key)"
      >
        {{ $t(`permissions.ui.parts.${p.key}`) }}
      </button>
    </div>
    <div class="flex-1 min-h-0">
      <CPermissionGrid :key="part.key" :api="apis[part.key]" :component="part.key" />
    </div>
  </div>
</template>

<script setup>
import { components, useRBACStore } from '@planetcrust/human-vue'
import { computed, inject, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import CPermissionGrid from '../../components/Permissions/CPermissionGrid.vue'
import { reachablePermissionParts } from '../../sidebar/adminNav'

const { CNotice } = components
const route = useRoute()
const router = useRouter()
const rbac = useRBACStore()
const $Settings = inject('$Settings')

const apis = {
  system: inject('$SystemAPI'),
  compose: inject('$ComposeAPI'),
  automation: inject('$AutomationAPI'),
  federation: inject('$FederationAPI', null),
}

// The parts this viewer may grant; federation's only while federation is on.
const parts = computed(() =>
  reachablePermissionParts({
    can: (component, operation) => rbac.can(component, operation),
    federation: !!$Settings?.get('federation.enabled', false),
  }),
)

const part = computed(() => parts.value.find(p => p.key === route.params.component) || null)

// A missing or unreachable part opens the first one the viewer may grant.
watch(
  [() => route.params.component, parts],
  () => {
    if (part.value || !parts.value.length) return
    router.replace({ name: 'admin.permissions', params: { component: parts.value[0].key } })
  },
  { immediate: true },
)

// The grid's unsaved-changes guard asks before the part changes.
const pick = key => router.push({ name: 'admin.permissions', params: { component: key } })
</script>
