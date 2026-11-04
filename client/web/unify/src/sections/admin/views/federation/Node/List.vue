<template>
  <Teleport to="#topbar-title" defer>
    <span>{{ $t('federation.nodes.list.title') }}</span>
  </Teleport>

  <CViewContainer>
    <CResourceList
      resource="corteza::federation:node"
      :title="$t('federation.nodes.list.title')"
      :description="$t('federation.nodes.list.description')"
      ref="resourceListRef"
      primary-key="nodeID"
      :fields="fields"
      :items="items"
      :filter="filter"
      :filter-defaults="filterDefaults"
      :states="['deleted']"
      :sorting="sorting"
      :pagination="pagination"
      :action-items="getActionsMenuItems"
      :loading="loading"
      :translations="{
        searchPlaceholder: $t('federation.nodes.list.filter.query.placeholder'),
        showingPagination: 'general.resourceList.pagination.showing',
        singlePluralPagination: 'general.resourceList.pagination.single',
        prevPagination: $t('general.resourceList.pagination.prev'),
        nextPagination: $t('general.resourceList.pagination.next'),
        recordsPerPage: $t('general.resourceList.pagination.recordsPerPage'),
        resourceSingle: $t('general.label.federation-node.single'),
        resourcePlural: $t('general.label.federation-node.plural'),
      }"
      clickable
      @update:filter="Object.assign(filter, $event)"
      @sort="handleSort"
      @row-click="
        ({ data }) =>
          $router.push({ name: 'federation.nodes.edit', params: { nodeID: data.nodeID } })
      "
      @page-change="handlePageChange"
    >
      <template #header>
        <div class="flex gap-2">
          <Button
            v-if="canCreate"
            :label="$t('federation.nodes.list.new')"
            icon="pi pi-plus"
            size="small"
            @click="$router.push({ name: 'federation.nodes.create' })"
          />
          <Button
            v-if="canCreate"
            :label="$t('federation.nodes.list.pair')"
            icon="pi pi-link"
            size="small"
            severity="secondary"
            @click="pairDialogVisible = true"
          />
          <CPermissionsButton
            v-if="canGrant"
            v-tooltip.bottom="$t('general.label.permissions')"
            resource="corteza::federation:node/*"
          />
        </div>
      </template>

      <template #body-status="{ data }">
        <div class="flex flex-wrap items-center gap-2">
          <CPill
            v-if="statusLook[data.status]"
            :tone="statusLook[data.status].tone"
            variant="outline"
            :icon="statusLook[data.status].icon"
          >
            {{ $t(`federation.nodes.list.status.${data.status}`) }}
          </CPill>
          <span v-else class="text-muted-color">{{ data.status || '-' }}</span>
          <Button
            v-if="data.status === 'pair_requested' && data.canManageNode && !data.deletedAt"
            :label="$t('federation.nodes.editor.pairing.confirm')"
            icon="pi pi-check"
            size="small"
            outlined
            :loading="confirmingID === data.nodeID"
            data-test-id="node-row-confirm"
            @click.stop="handleConfirmPending(data)"
          />
        </div>
      </template>
      <template #body-changedAt="{ data }">
        {{ changedAtText(data) }}
      </template>

      <template #filter>
        <Button
          :label="$t('general.filter.label')"
          icon="pi pi-filter"
          severity="secondary"
          size="small"
          outlined
          data-test-id="node-list-filter"
          @click="filterMenu.toggle($event)"
        />
      </template>
    </CResourceList>

    <Popover ref="filterMenu">
      <div class="flex flex-col gap-4 p-2 w-64">
        <CResourceStatusFilter
          :filter="filter"
          :states="['deleted']"
          @update:filter="Object.assign(filter, $event)"
        />
      </div>
    </Popover>
  </CViewContainer>

  <!-- Pair Dialog -->
  <CDialog v-model:visible="pairDialogVisible" :title="$t('federation.nodes.pair.title')" size="sm">
    <div class="flex flex-col gap-4 p-2">
      <p class="text-sm text-muted-color">{{ $t('federation.nodes.pair.description') }}</p>
      <InputText v-model="pairURL" placeholder="https://..." class="w-full" />
    </div>
    <template #footer>
      <div class="flex justify-end gap-2">
        <Button
          :label="$t('general.label.cancel')"
          severity="secondary"
          text
          size="small"
          @click="pairDialogVisible = false"
        />
        <Button
          :label="$t('federation.nodes.pair.button')"
          size="small"
          :disabled="!pairURL"
          :loading="pairing"
          @click="handlePair"
        />
      </div>
    </template>
  </CDialog>
</template>

<script setup>
import {
  changedAtText,
  changedAtField,
  components,
  usePermissions,
  useRBACStore,
  useResourceList,
} from '@planetcrust/human-vue'
import { computed, inject, ref } from 'vue'
import { useI18n } from 'vue-i18n'

import { statusLook } from './status'

const { CPill, CResourceList, CResourceStatusFilter, CViewContainer } = components

const { t } = useI18n()
const $toast = inject('$toast')
const $FederationAPI = inject('$FederationAPI')

const rbac = useRBACStore()
const canGrant = computed(() => rbac.can('federation/', 'grant'))
const canCreate = computed(() => rbac.can('federation/', 'node.create'))
const { open: openPermissions } = usePermissions()

const resourceListRef = ref()
const filterMenu = ref()
const pairDialogVisible = ref(false)
const pairURL = ref('')
const pairing = ref(false)
const confirmingID = ref(null)

const fields = [
  { key: 'name', sortable: true, header: t('federation.nodes.list.columns.name') },
  { key: 'status', sortable: true, header: t('federation.nodes.list.columns.status') },
  { key: 'baseURL', header: t('federation.nodes.list.columns.baseURL') },
  changedAtField(t('general.columns.changedAt')),
]

const {
  items,
  loading,
  filter,
  filterDefaults,
  sorting,
  pagination,
  handleSort,
  handlePageChange,
  filterList,
} = useResourceList(params => $FederationAPI.nodeSearchCancellable(params), {
  filter: { query: '', deleted: '0' },
  pagination: { limit: 20 },
})

function getActionsMenuItems(node) {
  const actions = []

  if (node.canGrant || canGrant.value) {
    actions.push({
      label: t('general.label.permissions'),
      icon: 'pi pi-lock',
      command: () => {
        resourceListRef.value?.hideActionsMenu?.()
        openPermissions({
          resource: `corteza::federation:node/${node.nodeID}`,
          title: node.name || node.nodeID,
        })
      },
    })
  }

  if (node.deletedAt && node.canManageNode) {
    actions.push({
      label: t('general.label.restore'),
      icon: 'pi pi-replay',
      command: () => handleRestore(node),
    })
  }

  if (node.status === 'pair_requested' && !node.deletedAt) {
    actions.push({
      label: t('federation.nodes.pair.confirm'),
      icon: 'pi pi-check',
      command: () => handleConfirmPending(node),
    })
  }

  return actions
}

async function handleRestore(node) {
  resourceListRef.value?.hideActionsMenu?.()
  try {
    await $FederationAPI.nodeUndelete({ nodeID: node.nodeID })
    $toast.toastSuccess(t('federation.nodes.editor.restore.success'))
    filterList()
  } catch (e) {
    $toast.toastErrorHandler(t('federation.nodes.editor.restore.error'))(e)
  }
}

async function handlePair() {
  if (!pairURL.value) return

  pairing.value = true
  try {
    const node = await $FederationAPI.nodeCreate({ pairingURI: pairURL.value })
    await $FederationAPI.nodePair(node)
    $toast.toastSuccess(t('federation.nodes.pair.success'))
    pairDialogVisible.value = false
    pairURL.value = ''
    filterList()
  } catch (e) {
    $toast.toastErrorHandler(t('federation.nodes.pair.error'))(e)
  } finally {
    pairing.value = false
  }
}

async function handleConfirmPending(node) {
  confirmingID.value = node.nodeID
  try {
    await $FederationAPI.nodeHandshakeConfirm({ nodeID: node.nodeID })
    $toast.toastSuccess(t('federation.nodes.pair.confirmSuccess'))
    filterList()
  } catch (e) {
    $toast.toastErrorHandler(t('federation.nodes.pair.confirmError'))(e)
  } finally {
    confirmingID.value = null
  }
}
</script>
