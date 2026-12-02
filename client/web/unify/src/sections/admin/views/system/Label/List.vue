<template>
  <Teleport to="#topbar-title" defer>
    <span>{{ $t('system.labels.list.title') }}</span>
  </Teleport>

  <CViewContainer>
    <CResourceList
      resource="console:labels"
      :title="$t('system.labels.list.title')"
      :description="$t('system.labels.list.description')"
      ref="resourceListRef"
      primary-key="labelDefinitionID"
      :fields="fields"
      :items="items"
      :filter="filter"
      :sorting="sorting"
      :pagination="pagination"
      :loading="loading"
      :action-items="actionItems"
      :translations="{
        searchPlaceholder: $t('system.labels.list.filterForm.query.placeholder'),
        showingPagination: 'general.resourceList.pagination.showing',
        singlePluralPagination: 'general.resourceList.pagination.single',
        prevPagination: $t('general.resourceList.pagination.prev'),
        nextPagination: $t('general.resourceList.pagination.next'),
        recordsPerPage: $t('general.resourceList.pagination.recordsPerPage'),
        resourceSingle: $t('general.label.label.single'),
        resourcePlural: $t('general.label.label.plural'),
      }"
      class="h-full"
      clickable
      @update:filter="Object.assign(filter, $event)"
      @sort="handleSort"
      @page-change="handlePageChange"
      @row-click="onRowClick"
    >
      <template #header>
        <Button
          :label="$t('system.labels.list.createLabel')"
          icon="pi pi-plus"
          size="small"
          data-test-id="label-create"
          @click="openForm()"
        />
      </template>

      <template #body-name="{ data }">
        <div class="flex flex-col gap-1 items-start">
          <CLabel :name="data.name" :color="data.color" :icon="data.icon" />
          <span
            v-if="data.description"
            class="text-xs text-muted-color whitespace-normal [overflow-wrap:anywhere] me-10"
          >
            {{ data.description }}
          </span>
        </div>
      </template>

      <template #body-key="{ data }">
        <code class="text-xs text-muted-color">{{ data.key }}</code>
      </template>

      <template #body-scope="{ data }">
        <span :class="{ 'text-muted-color': isGlobal(data) }">
          {{
            isGlobal(data) ? $t('general.resourceLabels.scope.global') : projectName(data.projectID)
          }}
        </span>
      </template>

      <template #body-resourceCount="{ data }">
        <span class="tabular-nums" :class="{ 'text-muted-color': !counts[data.key] }">
          {{ counts[data.key] || 0 }}
        </span>
      </template>
    </CResourceList>
  </CViewContainer>

  <CDialog
    v-model:visible="formVisible"
    :title="editing ? $t('system.labels.form.editTitle') : $t('system.labels.list.createLabel')"
    size="md"
  >
    <CLabelForm v-model="draft" :error="formError" @submit="saveForm" />

    <template #footer>
      <div class="flex justify-end gap-2">
        <Button
          :label="$t('general.label.cancel')"
          severity="secondary"
          text
          size="small"
          @click="formVisible = false"
        />
        <Button
          :label="$t('general.label.save')"
          size="small"
          :loading="saving"
          data-test-id="label-save"
          @click="saveForm"
        />
      </div>
    </template>
  </CDialog>
</template>

<script setup>
import { inject, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import {
  components,
  invalidateLabelCatalogue,
  resourceKind,
  useConfirmDelete,
  usePermissions,
  useResourceList,
} from '@planetcrust/human-vue'

const LABEL = resourceKind('system:label-definition')

const { CLabel, CLabelForm, CResourceList, CViewContainer } = components
const { open: openPermissions } = usePermissions()

const { t } = useI18n()
const router = useRouter()
const { confirmDelete } = useConfirmDelete()
const $SystemAPI = inject('$SystemAPI')
const $toast = inject('$toast')

const resourceListRef = ref()

const fields = [
  { key: 'name', sortable: true, header: t('system.labels.list.columns.name') },
  { key: 'key', sortable: true, header: t('system.labels.list.columns.key') },
  { key: 'scope', sortable: false, header: t('system.labels.list.columns.scope') },
  {
    key: 'resourceCount',
    sortable: false,
    header: t('system.labels.list.columns.resources'),
    class: 'text-right',
    pt: { columnHeaderContent: 'justify-end' },
  },
]

// How many live resources carry each key, across every scope.
const counts = reactive({})
// The names of the projects that own a label, by project ID.
const projects = reactive({})

const isGlobal = d => !d.projectID || d.projectID === '0'
const projectName = id => projects[id] || id

async function loadCounts() {
  const res = await $SystemAPI.labelList({}).catch(() => ({ set: [] }))
  for (const k of Object.keys(counts)) delete counts[k]
  for (const { name, resourceCount } of res?.set || []) counts[name] = resourceCount
}

async function loadProjects(set) {
  const ids = [...new Set(set.filter(d => !isGlobal(d)).map(d => d.projectID))]
  await Promise.all(
    ids
      .filter(id => !(id in projects))
      .map(id =>
        $SystemAPI
          .projectRead({ projectID: id })
          .then(p => (projects[id] = p?.meta?.short || p?.handle || id))
          .catch(() => (projects[id] = id)),
      ),
  )
}

function listLabels(params) {
  const { response, cancel } = $SystemAPI.labelDefinitionListCancellable(params)
  return {
    response: async () => {
      const result = await response()
      loadCounts()
      loadProjects(result?.set || [])
      return result
    },
    cancel,
  }
}

const { items, loading, filter, sorting, pagination, handleSort, handlePageChange, filterList } =
  useResourceList(listLabels, {
    filter: { query: '' },
    sorting: { sortBy: 'name', sortDesc: false },
    pagination: { limit: 100 },
  })

function onRowClick({ data }) {
  router.push({
    name: 'system.labels.edit',
    params: { labelID: encodeURIComponent(data.key) },
    query: isGlobal(data) ? {} : { projectID: data.projectID },
  })
}

function actionItems(d) {
  const items = []
  if (d.canUpdate) {
    items.push({
      label: t('general.label.edit'),
      icon: 'pi pi-pencil',
      command: () => {
        resourceListRef.value?.hideActionsMenu?.()
        openForm(d)
      },
    })
  }
  if (d.canGrant) {
    items.push({
      label: t('general.label.permissions'),
      icon: 'pi pi-lock',
      command: () => {
        resourceListRef.value?.hideActionsMenu?.()
        openPermissions({
          resource: `corteza::system:label-definition/${d.labelDefinitionID}`,
          title: d.name,
          target: d.name,
        })
      },
    })
  }
  if (d.canDelete) {
    items.push({
      label: t('general.label.delete'),
      icon: 'pi pi-trash',
      class: 'text-red-500',
      command: () => {
        resourceListRef.value?.hideActionsMenu?.()
        remove(d)
      },
    })
  }
  return items
}

// Create and edit
const formVisible = ref(false)
const editing = ref(null)
const draft = ref({ name: '', color: LABEL.hue, icon: '' })
const formError = ref('')
const saving = ref(false)

function openForm(d = null) {
  editing.value = d
  draft.value = d
    ? { name: d.name, color: d.color, icon: d.icon }
    : { name: '', color: LABEL.hue, icon: '' }
  formError.value = ''
  formVisible.value = true
}

async function saveForm() {
  if (!draft.value.name.trim()) {
    formError.value = t('general.resourceLabels.form.nameRequired')
    return
  }
  saving.value = true
  formError.value = ''
  try {
    const body = { ...draft.value, name: draft.value.name.trim() }
    if (editing.value) {
      await $SystemAPI.labelDefinitionUpdate({
        ...body,
        labelDefinitionID: editing.value.labelDefinitionID,
        description: editing.value.description,
        updatedAt: editing.value.updatedAt,
      })
    } else {
      await $SystemAPI.labelDefinitionCreate(body)
    }
    invalidateLabelCatalogue()
    formVisible.value = false
    filterList()
  } catch (e) {
    formError.value = e?.message || t('general.resourceLabels.form.failed')
  } finally {
    saving.value = false
  }
}

function remove(d) {
  confirmDelete({
    message: t('system.labels.list.deleteConfirm'),
    header: d.name,
    onConfirm: async () => {
      try {
        await $SystemAPI.labelDefinitionDelete({ labelDefinitionID: d.labelDefinitionID })
        invalidateLabelCatalogue()
        $toast.toastSuccess(t('system.labels.list.deleted'))
        filterList()
      } catch (e) {
        $toast.toastErrorHandler(t('system.labels.editor.toast.deleteError'))(e)
      }
    },
  })
}
</script>
