<template>
  <Teleport to="#topbar-title" defer>
    <span>{{ $t('permissions.ui.title.all') }}</span>
  </Teleport>

  <div v-if="!part" class="flex items-center justify-center h-full">
    <CNotice tone="negative">{{ $t('permissions.ui.not-allowed') }}</CNotice>
  </div>

  <!-- The header heads the grid's own pinned top, so it shares the grid's
       column with or without a scrollbar; one grid reloads in place per part. -->
  <CPermissionGrid v-else :api="apis[part.key]" :component="part.key">
    <template #header="{ save }">
      <CPageHeader
        resource="console:permissions"
        :title="$t('permissions.ui.title.all')"
        :description="$t('permissions.ui.description')"
        data-test-id="permissions-header"
      >
        <template #actions>
          <CSegmented
            :model-value="part.key"
            :options="partOptions"
            option-value="key"
            test-id="permission-part"
            @update:model-value="pick"
          />
          <template v-if="save.can">
            <CSavedAt :at="save.savedAt" :dirty="save.dirty" />
            <Button
              size="small"
              :label="$t('permissions.ui.save')"
              icon="pi pi-check"
              :loading="save.saving"
              :disabled="!save.dirty"
              data-test-id="editor-save"
              @click="save.submit"
            />
          </template>
        </template>
      </CPageHeader>
    </template>
  </CPermissionGrid>
</template>

<script setup>
import { components, useRBACStore } from '@planetcrust/human-vue'
import { computed, inject, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter } from 'vue-router'
import CPermissionGrid from '../../components/Permissions/CPermissionGrid.vue'
import { reachablePermissionParts } from '../../sidebar/adminNav'

const { CNotice, CPageHeader, CSegmented, CSavedAt } = components
const { t } = useI18n()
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

const partOptions = computed(() =>
  parts.value.map(p => ({ key: p.key, label: t(`permissions.ui.parts.${p.key}`) })),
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
