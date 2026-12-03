<template>
  <Teleport to="#topbar-title" defer>
    <span>{{ $t('general.workflow-list') }}</span>
  </Teleport>

  <CViewContainer>
    <CResourceList
      resource="corteza::automation:workflow"
      :title="$t('general.workflow-list')"
      :description="$t('general.workflow.description')"
      ref="resourceListRef"
      primary-key="workflowID"
      :fields="workflowFields"
      :items="workflowList"
      :filter="filter"
      :filter-defaults="filterDefaults"
      :states="['disabled', 'deleted']"
      :filter-labels="{ subWorkflow: $t('general.subworkflows') }"
      @update:filter="Object.assign(filter, $event)"
      :sorting="sorting"
      :pagination="pagination"
      :loading="loading"
      :action-items="getActionsMenuItems"
      :translations="{
        searchPlaceholder: $t('general.workflow.searchPlaceholder'),
        showingPagination: 'general.resourceList.pagination.showing',
        singlePluralPagination: 'general.resourceList.pagination.single',
        prevPagination: $t('general.resourceList.pagination.prev'),
        nextPagination: $t('general.resourceList.pagination.next'),
        recordsPerPage: $t('general.resourceList.pagination.recordsPerPage'),
        resourceSingle: $t('general.label.workflow.single'),
        resourcePlural: $t('general.label.workflow.plural'),
      }"
      clickable
      class="h-full"
      @sort="handleSort"
      @row-click="handleRowClick"
      @page-change="handlePageChange"
    >
      <template #header>
        <div class="flex gap-2">
          <CRouterLinkButton
            v-if="canCreate"
            data-test-id="button-create-workflow"
            :to="{ name: 'workflow.create' }"
            :label="$t('general.new-workflow')"
            icon="pi pi-plus"
            size="small"
          />
          <Button
            v-if="canImport"
            data-test-id="button-import-workflow"
            :label="$t('general.transfer.import.button')"
            icon="pi pi-upload"
            size="small"
            severity="secondary"
            :disabled="importProcessing"
            @click="importOpen = true"
          />
          <Export
            :workflows="workflowIDs"
            :name="t('general.transfer.export.workflows', workflowIDs.length)"
            size="small"
            severity="secondary"
          />

          <CPermissionsButton
            v-if="canGrant"
            v-tooltip.bottom="$t('general.label.permissions')"
            resource="corteza::automation:workflow/*"
          />
        </div>
      </template>

      <template #body-name="{ data }">
        <div class="flex items-center gap-3">
          <ItemTile :icon="data.meta?.icon" :color="data.meta?.color" kind="automation:workflow" />
          <div class="flex flex-col gap-1">
            <div class="flex items-center gap-2 flex-wrap">
              <span>{{ data.meta?.name || data.handle || '-' }}</span>
              <CTypeChip v-if="data.meta?.subWorkflow" :label="$t('general.subworkflow')" />
              <CLabelList :labels="data.labels" :projectID="data.projectID" />
            </div>
            <span
              v-if="data.meta?.description"
              class="text-xs text-muted-color whitespace-normal [overflow-wrap:anywhere] me-10"
            >
              <CMarkdownLine :source="data.meta.description" />
            </span>
            <div
              v-for="group in getWorkflowLabels(data)"
              :key="'group-' + group.namespaceID"
              class="flex items-center flex-wrap gap-1"
            >
              <CTypeChip
                v-tooltip.top="$t('general.filter.namespace.label')"
                resource="compose:namespace"
                :label="group.namespaceName"
              />
              <CTypeChip
                v-for="mod in group.modules"
                :key="mod.id"
                v-tooltip.top="$t('general.filter.module.label')"
                resource="compose:module"
                :label="mod.name"
              />
            </div>
          </div>
        </div>
      </template>

      <template #body-enabled="{ data }">
        <CPill :tone="data.enabled ? 'positive' : 'neutral'">
          {{ data.enabled ? $t('general.enabled') : $t('general.disabled') }}
        </CPill>
      </template>

      <template #body-steps="{ data }">
        {{ (data.steps || []).length }}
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
          @click="toggleFilterMenu"
        />
      </template>
    </CResourceList>

    <Popover ref="filterMenu">
      <div class="flex flex-col gap-4 p-2 w-72">
        <CResourceStatusFilter
          :filter="filter"
          :states="['disabled', 'deleted']"
          @update:filter="Object.assign(filter, $event)"
        />
        <CLabelFilter
          :model-value="filter.labels"
          @update:model-value="Object.assign(filter, { labels: $event })"
        />

        <!-- SubWorkflow filter -->
        <div class="flex flex-col gap-2">
          <span class="font-medium text-sm text-primary">{{ $t('general.subworkflows') }}</span>
          <CInputChoices v-model="filter.subWorkflow" :options="radioOptions" input-id="sw" />
        </div>

        <Divider class="my-0" />

        <!-- Namespace / module label filter -->
        <NamespaceModuleSelector
          :namespace-labels="selectedNamespaceLabels"
          :module-labels="selectedModuleLabels"
          @change="handleLabelFilterChange"
        />
      </div>
    </Popover>

    <ImportDialog v-model:visible="importOpen" :take-file="takeLegacyFile" @imported="onImported" />
    <ExportDialog
      v-model:visible="exportOpen"
      kind="workflow"
      :select="exportSelect"
      :name="exportName"
    />
  </CViewContainer>
</template>

<script setup>
import ItemTile from '@/components/ItemTile.vue'
import {
  changedAtText,
  changedAtField,
  components,
  useConfirmDelete,
  usePermissions,
  useRBACStore,
  useResourceList,
} from '@planetcrust/human-vue'
import { inject, ref, computed, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import { useToast } from 'primevue/usetoast'
import { useLabelsStore } from '../stores/labels'
import { useWorkflowStore } from '@planetcrust/human-vue'
import Export from '../components/Export.vue'
import ExportDialog from '@/components/transfer/ExportDialog.vue'
import ImportDialog from '@/components/transfer/ImportDialog.vue'
import { exportSelector, mayExportWorkflow } from '@/components/transfer/transferKinds'
import NamespaceModuleSelector from '../components/NamespaceModuleSelector.vue'

const {
  CLabelFilter,
  CLabelList,
  CMarkdownLine,
  CPill,
  CResourceList,
  CResourceStatusFilter,
  CRouterLinkButton,
  CTypeChip,
  CViewContainer,
} = components

const router = useRouter()
const { t } = useI18n()
const { confirmDelete } = useConfirmDelete()
const { open: openPermissions } = usePermissions()
const toast = useToast()
const $AutomationAPI = inject('$AutomationAPI')
const $ComposeAPI = inject('$ComposeAPI')
const $Auth = inject('$Auth')
const labelsStore = useLabelsStore()
const workflowStore = useWorkflowStore()

// Dialog / popover visibility
const filterMenu = ref()
const importProcessing = ref(false)
const importOpen = ref(false)
const exportOpen = ref(false)
const exportSelect = ref([])
const exportName = ref('')

function toggleFilterMenu(event) {
  filterMenu.value.toggle(event)
}

// Label filter state
const selectedNamespaceLabels = ref([])
const selectedModuleLabels = ref([])
const labelsFilter = ref([])

const radioOptions = [
  { label: t('general.without'), value: '0' },
  { label: t('general.including'), value: '1' },
  { label: t('general.only'), value: '2' },
]

const userID = computed(() => $Auth?.user?.userID)

const resourceListRef = ref()

// RBAC
const rbacStore = useRBACStore()
const canCreate = computed(() => rbacStore.can('automation/', 'workflow.create'))
const canImport = computed(() => rbacStore.can('automation/', 'workflows.import'))
const canGrant = computed(() => rbacStore.can('automation/', 'grant'))

// Column definitions
const workflowFields = [
  {
    key: 'name',
    sortable: true,
    header: t('general.columns.name'),
  },
  {
    key: 'enabled',
    sortable: false,
    header: t('general.columns.enabled'),
    class: 'text-center w-28',
  },
  {
    key: 'steps',
    sortable: false,
    header: t('general.columns.steps'),
    class: 'text-center w-20',
  },
  changedAtField(t('general.columns.changedAt')),
]

// Resource list composable
const {
  items: workflowList,
  loading,
  filter,
  filterDefaults,
  sorting,
  pagination,
  handleSort,
  handlePageChange,
  filterList,
} = useResourceList(
  params =>
    $AutomationAPI.workflowListCancellable({
      ...params,
      labels: [...(params.labels || []), ...labelsFilter.value],
    }),
  {
    filter: { query: '', subWorkflow: '1', disabled: '0', deleted: '0', labels: [] },
    pagination: { limit: 50 },
  },
)

// The listed workflows an export may take: a project's travels with its project
const workflowIDs = computed(() =>
  workflowList.value.filter(mayExportWorkflow).map(w => w.workflowID),
)

// Resolve namespace/module names whenever the list changes
watch(workflowList, workflows => {
  if (!workflows?.length) return

  const namespaceIDs = new Set()
  const modules = []

  workflows.forEach(wf => {
    if (!wf.labels) return
    const ns = [wf.labels.ref_namespace].flat().filter(Boolean)
    const mod = [wf.labels.ref_module].flat().filter(Boolean)

    ns.forEach(l => {
      const id = l.split('/')[1]
      if (id) namespaceIDs.add(id)
    })
    mod.forEach(l => {
      const [, nsID, modID] = l.split('/')
      if (nsID) namespaceIDs.add(nsID)
      if (modID) modules.push({ moduleID: modID, namespaceID: nsID })
    })
  })

  if (namespaceIDs.size) {
    labelsStore.resolveMultipleNamespaces({ namespaceIDs: [...namespaceIDs] })
  }
  if (modules.length) {
    labelsStore.resolveMultipleModules({ modules })
  }
})

// Methods
function getWorkflowLabels(workflow) {
  if (!workflow.labels) return []

  const nsIDs = []
  const modsByNs = {}

  ;[workflow.labels.ref_namespace]
    .flat()
    .filter(Boolean)
    .forEach(l => {
      const id = l.split('/')[1]
      if (id && !nsIDs.includes(id)) nsIDs.push(id)
    })
  ;[workflow.labels.ref_module]
    .flat()
    .filter(Boolean)
    .forEach(l => {
      const [, nsID, modID] = l.split('/')
      if (!nsID || !modID) return
      if (!nsIDs.includes(nsID)) nsIDs.push(nsID)
      if (!modsByNs[nsID]) modsByNs[nsID] = []
      modsByNs[nsID].push({ id: modID, name: labelsStore.getModule(modID) || modID })
    })

  return nsIDs.map(id => ({
    namespaceID: id,
    namespaceName: labelsStore.getNamespace(id) || id,
    modules: modsByNs[id] || [],
  }))
}

function handleLabelFilterChange({ namespaceLabels, moduleLabels }) {
  selectedNamespaceLabels.value = namespaceLabels || []
  selectedModuleLabels.value = moduleLabels || []

  const labels = []
  if (selectedNamespaceLabels.value.length) {
    labels.push(`ref_namespace=${JSON.stringify(selectedNamespaceLabels.value)}`)
  }
  if (selectedModuleLabels.value.length) {
    labels.push(`ref_module=${JSON.stringify(selectedModuleLabels.value)}`)
  }
  labelsFilter.value = labels
  filterList()
}

async function handleStatusChange(workflow) {
  const enabled = !workflow.enabled
  const key = enabled ? 'enable' : 'disable'
  try {
    const w = await $AutomationAPI.workflowRead({ workflowID: workflow.workflowID })
    const updated = await $AutomationAPI.workflowUpdate({ ...w, enabled })
    workflowStore.updateInList(updated)
    toast.add({ severity: 'success', summary: t(`notification.list.${key}.success`), life: 3000 })
    filterList()
  } catch {
    toast.add({ severity: 'error', summary: t(`notification.list.${key}.failed`), life: 5000 })
  }
}

function handleExportWorkflow(workflow) {
  exportSelect.value = [exportSelector('workflow', workflow.workflowID)]
  exportName.value = workflow.meta?.name || workflow.handle || workflow.workflowID
  exportOpen.value = true
}

// What the server wrote from an imported file is listed in the dialog; the
// list and the sidebar's store take it in
function onImported() {
  workflowStore.fetchList({ disabled: 1 })
  filterList()
}

// The workflows of a JSON export the browser used to write, or nothing when
// the file is not one
async function legacyWorkflows(file) {
  if (!/\.json$/i.test(file?.name || '')) return undefined
  try {
    const { workflows } = JSON.parse(await file.text())
    return Array.isArray(workflows) && workflows.length ? workflows : undefined
  } catch {
    return undefined
  }
}

// Takes a JSON export the browser used to write before it reaches the import
// session, which reads project packages from .json files
async function takeLegacyFile(file) {
  const workflows = await legacyWorkflows(file)
  if (!workflows) return false
  importJSON(workflows)
  return true
}

// Creates the workflows of a JSON export the browser used to write
async function importJSON(workflows = []) {
  importProcessing.value = true
  const skipped = []

  await Promise.all(
    workflows.map(({ triggers = [], ...wf }) =>
      $AutomationAPI
        .workflowCreate({ ownedBy: userID.value, runAs: '0', ...wf })
        .then(created => {
          // An import is a create like any other: the sidebar reads the store,
          // so an imported workflow that never lands there is invisible until
          // the next reload.
          workflowStore.updateInList(created)
          return Promise.all(
            triggers.map(tr =>
              $AutomationAPI.triggerCreate({
                ...tr,
                workflowID: created.workflowID,
                workflowStepID: tr.stepID,
                ownedBy: userID.value,
              }),
            ),
          )
        })
        .catch(({ message }) => {
          if (wf.handle) skipped.push(`${wf.handle}${message ? ' - ' + message : ''}`)
        }),
    ),
  )

  if (skipped.length) {
    toast.add({
      severity: 'warn',
      summary: t('notification.import.skipped-workflows'),
      detail: skipped.join('; '),
      life: 5000,
    })
  } else {
    toast.add({
      severity: 'success',
      summary: t('notification.import.imported-workflows'),
      life: 3000,
    })
  }

  importProcessing.value = false
  filterList()
}

function handleRowClick({ data }) {
  router.push({
    name: 'workflow.edit',
    params: { workflowID: data.workflowID },
  })
}

function getActionsMenuItems(workflow) {
  const items = []

  items.push({
    label: t('general.label.edit'),
    icon: 'pi pi-pencil',
    route: {
      name: 'workflow.edit',
      params: { workflowID: workflow.workflowID },
    },
  })

  // Enable/disable writes the workflow, so it needs the update permission —
  // the same flags the admin section's workflow list already gates on.
  if (!workflow.deletedAt && workflow.canUpdateWorkflow) {
    items.push({
      label: workflow.enabled ? t('general.disable') : t('general.enable'),
      icon: workflow.enabled ? 'pi pi-power-off' : 'pi pi-check-circle',
      command: () => handleStatusChange(workflow),
    })
  }

  if (workflow.canGrant) {
    const name = workflow.meta?.name || workflow.handle || workflow.workflowID
    items.push({
      label: t('general.label.permissions'),
      icon: 'pi pi-lock',
      command: () =>
        openPermissions({
          resource: `corteza::automation:workflow/${workflow.workflowID}`,
          title: name,
          target: name,
        }),
    })
  }

  if (mayExportWorkflow(workflow)) {
    items.push({
      label: t('general.export'),
      icon: 'pi pi-download',
      command: () => handleExportWorkflow(workflow),
    })
  }

  if (workflow.deletedAt ? workflow.canUndeleteWorkflow : workflow.canDeleteWorkflow) {
    items.push({ separator: true })

    if (workflow.deletedAt) {
      items.push({
        label: t('general.label.restore'),
        icon: 'pi pi-replay',
        command: () => handleRestore(workflow),
      })
    } else {
      items.push({
        label: t('general.label.delete'),
        icon: 'pi pi-trash',
        class: 'text-red-500',
        command: () => onConfirmDelete(workflow),
      })
    }
  }

  return items
}

function onConfirmDelete(workflow) {
  confirmDelete({
    message: t('notification.delete.confirm'),
    header: workflow.meta?.name || workflow.handle || t('general.label.delete'),
    onConfirm: () => handleDelete(workflow),
  })
}

async function handleDelete(workflow) {
  resourceListRef.value.hideActionsMenu()
  try {
    await $AutomationAPI.workflowDelete({
      workflowID: workflow.workflowID,
    })
    workflowStore.removeFromList(workflow.workflowID)
    toast.add({ severity: 'success', summary: t('notification.delete.success'), life: 3000 })
    filterList()
  } catch (e) {
    console.error('Failed to delete workflow:', e)
    toast.add({ severity: 'error', summary: t('notification.delete.failed'), life: 5000 })
  }
}

async function handleRestore(workflow) {
  resourceListRef.value.hideActionsMenu()
  try {
    // Undelete answers with a bare OK, so the row that comes back into the
    // sidebar is the one the list is holding, with its deletion cleared.
    await $AutomationAPI.workflowUndelete({ workflowID: workflow.workflowID })
    workflowStore.updateInList({ ...workflow, deletedAt: null })
    toast.add({
      severity: 'success',
      summary: t('notification.workflow.restore.success'),
      life: 3000,
    })
    filterList()
  } catch (e) {
    console.error('Failed to restore workflow:', e)
    toast.add({ severity: 'error', summary: t('notification.workflow.restore.error'), life: 5000 })
  }
}
</script>
