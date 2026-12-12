<template>
  <Teleport to="#topbar-title" defer>
    <span>{{ pageTitle }}</span>
  </Teleport>

  <CLoadingState v-if="loading" fill />

  <Form
    v-else-if="route_"
    :resolver="resolver"
    :initialValues="initialValues"
    @submit="handleSubmit"
    class="flex flex-col h-full"
  >
    <CViewContainer width="sections" class="flex-1 min-h-0">
      <CEditorSections fill>
        <template #toolbar>
          <CEditorToolbar
            :title="isEdit ? [route_.method, route_.endpoint].filter(Boolean).join(' ') : pageTitle"
            :description="isEdit ? route_.meta?.description : ''"
            resource="system:apigw-route"
            :back-to="{ name: 'system.apiGateway' }"
            :saved-at="savedAt"
            :dirty="isDirty()"
            :permissions="
              isEdit && route_.canGrant
                ? {
                    resource: `corteza::system:apigw-route/${route_.routeID}`,
                    title: route_.endpoint || route_.routeID,
                    target: route_.endpoint || route_.routeID,
                  }
                : null
            "
            :remove="
              isEdit && route_.canDeleteApigwRoute && !route_.deletedAt
                ? {
                    label: $t('system.apigw.editor.delete'),
                    message: $t('general.confirm.delete'),
                    header: route_.endpoint || route_.routeID,
                  }
                : null
            "
            @remove="handleDelete"
          >
            <template #save>
              <Button
                v-if="isEdit && route_.canDeleteApigwRoute && route_.deletedAt"
                outlined
                data-test-id="editor-restore"
                size="small"
                :label="$t('general.label.restore')"
                icon="pi pi-replay"
                severity="warn"
                :loading="restoring"
                :disabled="saving"
                @click="handleRestore"
              />
              <Button
                v-else-if="canEdit"
                data-test-id="editor-save"
                :disabled="!isDirty()"
                size="small"
                type="submit"
                :label="$t('general.label.save')"
                icon="pi pi-check"
                :loading="saving"
              />
            </template>
          </CEditorToolbar>
        </template>
        <!-- Route info panel -->
        <CEditorSection
          id="info"
          icon="pi pi-info-circle"
          :title="$t('system.apigw.editor.info.title')"
          :description="$t('system.apigw.editor.info.sectionDescription')"
        >
          <CFormSection :columns="2">
            <CFormGroup
              name="endpoint"
              :label="$t('system.apigw.editor.info.endpoint')"
              required
              class="md:col-span-2"
            >
              <InputText
                id="endpoint"
                name="endpoint"
                v-model="route_.endpoint"
                placeholder="/orders/{id}"
                :disabled="!canEdit"
              />
              <template #description>
                <span class="flex flex-wrap items-center gap-2" data-test-id="endpoint-address">
                  <span class="whitespace-normal break-words">
                    {{ $t('system.apigw.editor.info.calledAt', { address: endpointAddress }) }}
                  </span>
                  <Button
                    v-if="route_.endpoint"
                    data-test-id="endpoint-address-copy"
                    :label="$t('general.label.copy')"
                    icon="pi pi-copy"
                    severity="secondary"
                    text
                    size="small"
                    @click="copyEndpointAddress"
                  />
                </span>
              </template>
            </CFormGroup>

            <CFormGroup :label="$t('system.apigw.editor.info.method')" input-id="method">
              <CInputSelect
                id="method"
                v-model="route_.method"
                :options="methodOptions"
                option-label="label"
                option-value="value"
                :disabled="!canEdit"
              />
            </CFormGroup>

            <CInputToggleCard
              v-model="route_.enabled"
              :label="$t('system.apigw.editor.info.enabled')"
              :description="$t('system.apigw.editor.info.enabledDescription')"
              class="self-end"
              :disabled="!canEdit"
            />

            <CFormGroup
              :label="$t('system.apigw.editor.info.description')"
              input-id="description"
              class="md:col-span-2"
            >
              <MarkdownTextarea
                id="description"
                :html="false"
                v-model="route_.meta.description"
                :rows="2"
                :disabled="!canEdit"
              />
            </CFormGroup>

            <CInputToggleCard
              v-model="route_.meta.async"
              :label="$t('system.apigw.editor.info.async')"
              :description="$t('system.apigw.editor.info.asyncDescription')"
              :hint="$t('system.apigw.editor.info.asyncHint')"
              class="self-start"
              :disabled="!canEdit"
            />
          </CFormSection>
        </CEditorSection>

        <!-- Filters panel -->
        <CEditorSection
          v-if="isEdit"
          id="filters"
          icon="pi pi-filter"
          :title="$t('system.apigw.editor.filters.title')"
          :description="$t('system.apigw.editor.filters.description')"
          flush
        >
          <div>
            <!-- Step tabs: Prefilter / Processer / Postfilter -->
            <Tabs v-model:value="activeStep">
              <TabList>
                <Tab v-for="step in visibleSteps" :key="step" :value="step">
                  {{ $t(`system.apigw.editor.filters.step_title.${step}`) }}
                </Tab>
              </TabList>
            </Tabs>

            <div class="p-3">
              <CFormGroup :label="$t('system.apigw.editor.filters.list.filters')">
                <template #actions>
                  <Button
                    :label="$t('general.label.add')"
                    icon="pi pi-plus"
                    severity="secondary"
                    size="small"
                    :disabled="!canEdit || !addFilterMenuItems.length"
                    @click="toggleAddFilterMenu"
                  />
                  <Menu ref="addFilterMenu" :model="addFilterMenuItems" popup />
                </template>

                <!-- Filter list for current step -->
                <CFormItemList
                  :items="filtersForStep"
                  :loading="filtersLoading"
                  :empty-message="$t('system.apigw.editor.filters.list.noFilters')"
                  item-key="ref"
                  draggable
                  @remove="filter => onRemoveFilter(filter)"
                  @reorder="onReorderFilters"
                  :disabled="!canEdit"
                >
                  <template #default="{ item: filter }">
                    <button
                      type="button"
                      class="flex items-center gap-3 w-full text-start bg-transparent border-0 p-0 cursor-pointer"
                      @click="openFilterModal(filter)"
                    >
                      <span>
                        {{ filter.label || filter.ref || filter.kind }}
                      </span>
                      <CPill :tone="filter.enabled ? 'positive' : 'neutral'">
                        {{
                          filter.enabled
                            ? $t('system.apigw.editor.filters.enabled')
                            : $t('system.apigw.editor.filters.disabled')
                        }}
                      </CPill>
                    </button>
                  </template>
                </CFormItemList>
              </CFormGroup>
            </div>
          </div>
        </CEditorSection>
        <CNotice v-if="!canEdit" tone="attention">
          {{ $t('general.editor.readOnly') }}
        </CNotice>
      </CEditorSections>
    </CViewContainer>

    <!-- Filter config modal -->
    <CDialog
      v-model:visible="filterModalVisible"
      :title="modalFilter?.label || $t('system.apigw.editor.filters.edit')"
      size="lg"
    >
      <div v-if="modalFilter" class="flex flex-col gap-4">
        <CFilterParamsEditor :filter="modalFilter" />

        <CInputToggleCard
          v-model="modalFilter.enabled"
          :label="$t('system.apigw.editor.filters.enabled')"
          :disabled="!canEdit"
        />
      </div>

      <template #footer>
        <div class="flex justify-end gap-2">
          <Button
            :label="$t('general.label.cancel')"
            severity="secondary"
            text
            size="small"
            @click="filterModalVisible = false"
          />
          <Button :label="$t('general.label.save')" size="small" @click="onFilterModalSave" />
        </div>
      </template>
    </CDialog>
  </Form>
</template>

<script setup>
import MarkdownTextarea from '@/components/MarkdownTextarea.vue'
import { computed, inject, nextTick, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { components, useConfirmDelete, useDraftGuard } from '@planetcrust/human-vue'
import { NoID } from '@planetcrust/human-js'
import CFilterParamsEditor from '@/sections/admin/components/ApiGateway/CFilterParamsEditor.vue'
import {
  webhookAuthFormParams,
  webhookAuthSavedParams,
} from '@/sections/admin/components/ApiGateway/webhookAuth'

const {
  CEditorSection,
  CEditorSections,
  CEditorToolbar,
  CInputSelect,
  CInputToggleCard,
  CLoadingState,
  CNotice,
  CPill,
  CViewContainer,
} = components

const vueRoute = useRoute()
const router = useRouter()
const { t } = useI18n()
const { confirmDelete } = useConfirmDelete()

const $toast = inject('$toast')
const $SystemAPI = inject('$SystemAPI')

const loading = ref(false)
const saving = ref(false)
const deleting = ref(false)
const restoring = ref(false)
const route_ = ref(null)
const { capture, markSaved, isDirty } = useDraftGuard({
  draft: route_,
  busy: () => saving.value || deleting.value,
  extra: () => hasFilterChanges.value,
})
// When this screen last saved, for the header.
const savedAt = ref(null)

// Filter state
const steps = ['prefilter', 'processer', 'postfilter']
const activeStep = ref(steps[0])
// An async route runs no postfilters; those it has are kept, out of sight.
const visibleSteps = computed(() =>
  route_.value?.meta?.async ? steps.filter(s => s !== 'postfilter') : steps,
)
watch(visibleSteps, visible => {
  if (!visible.includes(activeStep.value)) activeStep.value = steps[0]
})
const filtersLoading = ref(false)
const filters = ref([])
const availableFilters = ref([])
const filterModalVisible = ref(false)
const modalFilter = ref(null)
const hasFilterChanges = ref(false)
const addFilterMenu = ref(null)

const methodOptions = [
  { label: 'GET', value: 'GET' },
  { label: 'POST', value: 'POST' },
  { label: 'PUT', value: 'PUT' },
  { label: 'DELETE', value: 'DELETE' },
  { label: 'PATCH', value: 'PATCH' },
]

const isEdit = computed(() => !!vueRoute.params.routeID)

// Read-only is one condition, used by the fields, the banner and Save alike —
// a form the user cannot save must not invite them to fill it in.
const canEdit = computed(() => !isEdit.value || !!route_.value?.canUpdateApigwRoute)

const pageTitle = computed(() =>
  isEdit.value ? t('system.apigw.editor.title.edit') : t('system.apigw.editor.title.create'),
)

// The gateway's mount point under the API base the webapp calls.
const gatewayBase = computed(() => {
  const api = String(window.HumanAPI || '').replace(/\/$/, '')
  return new URL(`${api}/gateway`, window.location.href).href
})

const endpointAddress = computed(() => `${gatewayBase.value}${route_.value?.endpoint || '/…'}`)

async function copyEndpointAddress() {
  try {
    await navigator.clipboard.writeText(endpointAddress.value)
    $toast.toastSuccess(t('general.label.copied'))
  } catch {
    // Clipboard may be blocked; the address is selectable as a fallback.
  }
}

const initialValues = computed(() => ({
  endpoint: route_.value?.endpoint || '',
}))

const resolver = ref(({ values }) => {
  const errors = {}
  if (!values.endpoint || values.endpoint.trim().length === 0) {
    errors.endpoint = [{ message: t('general.label.required') }]
  }
  return { errors }
})

// Filters for the currently active step
const filtersForStep = computed(() =>
  filters.value
    .filter(f => f.kind === activeStep.value && !f.deleted)
    .sort((a, b) => (a.weight || 0) - (b.weight || 0)),
)

// Filter definitions offered under Add for the active step, marking already-used ones as disabled
const availableFiltersForStep = computed(() =>
  availableFilters.value
    .filter(f => f.kind === activeStep.value && !f.hidden)
    .map(f => ({
      ...f,
      disabled: filters.value.some(ef => ef.ref === f.ref && !ef.deleted),
    })),
)

// Menu items for the "Add filter" dropdown button
const addFilterMenuItems = computed(() =>
  availableFiltersForStep.value.map(f => ({
    label: f.label,
    disabled: f.disabled,
    command: () => onAddFilter(f),
  })),
)

function toggleAddFilterMenu(event) {
  addFilterMenu.value?.toggle(event)
}

// --- Data fetching ---

function newRoute() {
  return {
    endpoint: '',
    method: 'GET',
    enabled: true,
    group: '',
    meta: { description: '', async: false },
  }
}

// The stored route with the meta the form edits filled in; the rest of the
// meta (labels, debug) is sent back as loaded.
function editableRoute(raw) {
  return {
    ...raw,
    meta: {
      ...raw.meta,
      description: raw.meta?.description || '',
      async: raw.meta?.async || false,
    },
  }
}

async function loadRoute() {
  const routeID = vueRoute.params.routeID
  if (!routeID) {
    route_.value = newRoute()
    capture()
    return
  }

  loading.value = true
  try {
    route_.value = editableRoute(await $SystemAPI.apigwRouteRead({ routeID }))
    capture()
  } catch (e) {
    $toast.toastErrorHandler(t('notification.gateway.fetch.error'))(e)
    router.push({ name: 'system.apiGateway' })
  } finally {
    loading.value = false
  }
}

async function fetchAvailableFilters() {
  try {
    const defs = await $SystemAPI.apigwFilterDefFilter({})
    availableFilters.value = (defs || []).map(f => ({
      ...f,
      ref: f.name,
      enabled: true,
    }))
  } catch (e) {
    console.error('Failed to fetch filter definitions:', e)
  }
}

async function fetchFilters() {
  if (!vueRoute.params.routeID) return

  filtersLoading.value = true
  try {
    const result = await $SystemAPI.apigwFilterList({ routeID: vueRoute.params.routeID })
    const routeFilters = result?.set || []

    // Map route filters to their definitions: definition wins for kind/label/params shape,
    // only stored fields (params values, weight, filterID, enabled) carry over from the route filter.
    // storedParams holds every stored param; the declared ones the form shows are written over it on save.
    filters.value = routeFilters.map(filter => {
      const def = availableFilters.value.find(af => af.ref === filter.ref) || {}
      return {
        ...def,
        params: decodeParams(def, filter.params || {}),
        storedParams: filter.params || {},
        weight: parseInt(filter.weight) || 0,
        filterID: filter.filterID,
        enabled: !!filter.enabled,
      }
    })
    hasFilterChanges.value = false
  } catch (e) {
    $toast.toastErrorHandler(t('notification.gateway.filter.fetch.error'))(e)
  } finally {
    filtersLoading.value = false
  }
}

function decodeParams(filterDef = {}, values = {}) {
  const { params = [] } = filterDef
  return params.map(({ label, type }) => ({
    label,
    type,
    value: values[label],
  }))
}

function encodeParams(params = []) {
  return params.reduce((result, p) => {
    result[p.label] = p.value
    return result
  }, {})
}

// --- Filter CRUD ---

function onAddFilter(filterDef) {
  if (!filterDef || filterDef.disabled) return

  // Check if already exists
  const existing = filters.value.find(f => f.ref === filterDef.ref && !f.deleted)
  if (existing) {
    openFilterModal(existing)
    return
  }

  const newFilter = {
    ...filterDef,
    created: true,
    weight: filtersForStep.value.length,
    params: filterDef.params
      ? filterDef.params.map(p => ({ ...p, value: undefined, options: { ...p.options } }))
      : [],
  }
  openFilterModal(newFilter)
}

function openFilterModal(filter) {
  if (filter.ref === 'webhookAuth') {
    modalFilter.value = { ...filter, params: webhookAuthFormParams(filter) }
    filterModalVisible.value = true
    return
  }

  // Convert response filter params for FE structure
  const modalData = {
    ...filter,
    params: (filter.params || []).map(p => {
      let value = p.value

      if (filter.ref === 'response') {
        if (p.type === 'header' && value) {
          value = Object.entries(value).map(([name, v = []]) => ({
            name,
            expr: Array.isArray(v) ? v.join('') : v,
          }))
        } else if (p.type === 'input') {
          value = { type: 'Any', expr: '', ...value }
        }
      }

      return { ...p, value }
    }),
  }

  modalFilter.value = modalData
  filterModalVisible.value = true
}

function onFilterModalSave() {
  const params =
    modalFilter.value.ref === 'webhookAuth'
      ? webhookAuthSavedParams(modalFilter.value.params)
      : modalFilter.value.params || []

  // Convert response filter params back to BE structure
  const filter = {
    ...modalFilter.value,
    params: params.map(p => {
      if (modalFilter.value.ref === 'response' && p.type === 'header' && Array.isArray(p.value)) {
        return {
          ...p,
          value: p.value.reduce((obj, { name, expr = '' }) => {
            return { ...obj, [name]: [expr] }
          }, {}),
        }
      }
      return p
    }),
    updated: true,
  }

  // Update or add to filters array
  const existingIndex = filters.value.findIndex(f => f.ref === filter.ref && !f.deleted)
  if (existingIndex >= 0) {
    filters.value.splice(existingIndex, 1, filter)
  } else {
    filters.value.push(filter)
  }

  hasFilterChanges.value = true
  filterModalVisible.value = false
}

function onReorderFilters(reordered) {
  reordered.forEach((filter, idx) => {
    const original = filters.value.find(f => f.ref === filter.ref && !f.deleted)
    if (original && original.weight !== idx) {
      original.weight = idx
      original.updated = true
    }
  })
  hasFilterChanges.value = true
}

function onRemoveFilter(filter) {
  confirmDelete({
    message: t('general.confirm.delete'),
    header: filter.label || filter.ref,
    onConfirm: () => {
      if (filter.filterID) {
        // Mark existing filter for deletion
        const idx = filters.value.findIndex(f => f.filterID === filter.filterID)
        if (idx >= 0) {
          filters.value.splice(idx, 1, { ...filter, deleted: true })
        }
      } else {
        // Remove unsaved filter entirely
        const idx = filters.value.findIndex(f => f.ref === filter.ref && !f.deleted)
        if (idx >= 0) {
          filters.value.splice(idx, 1)
        }
      }
      hasFilterChanges.value = true
    },
  })
}

async function saveFilters(routeID) {
  await Promise.all(
    filters.value
      .filter(f => f.created || f.updated || f.deleted)
      .map(async filter => {
        const payload = {
          routeID,
          ref: filter.ref,
          kind: filter.kind,
          weight: String(filter.weight || 0),
          enabled: filter.enabled,
          params: { ...filter.storedParams, ...encodeParams(filter.params || []) },
        }

        if (filter.filterID && filter.filterID !== NoID) {
          if (filter.deleted) {
            return $SystemAPI.apigwFilterDelete({ filterID: filter.filterID })
          }
          payload.filterID = filter.filterID
          return $SystemAPI.apigwFilterUpdate(payload)
        } else if (!filter.deleted) {
          return $SystemAPI.apigwFilterCreate(payload)
        }
      }),
  )

  await fetchFilters()
}

// --- Route CRUD ---

async function handleSubmit({ valid }) {
  if (!valid) {
    $toast.toastWarning(t('general.notification.formErrors'))
    nextTick(() => {
      document
        .querySelector('.p-message-error')
        ?.scrollIntoView({ behavior: 'smooth', block: 'center' })
    })
    return
  }

  saving.value = true
  try {
    const payload = {
      endpoint: route_.value.endpoint,
      method: route_.value.method,
      enabled: route_.value.enabled,
      group: route_.value.group || NoID,
      meta: route_.value.meta,
    }

    if (isEdit.value) {
      payload.routeID = route_.value.routeID
      route_.value = editableRoute(await $SystemAPI.apigwRouteUpdate(payload))
      if (hasFilterChanges.value) {
        await saveFilters(route_.value.routeID)
      }
      // After the filters, whose re-fetch clears the pending-changes flag the
      // baseline has to agree with.
      capture()
      $toast.toastSuccess(t('notification.gateway.update.success'))
      savedAt.value = new Date()
    } else {
      const created = await $SystemAPI.apigwRouteCreate(payload)
      $toast.toastSuccess(t('notification.gateway.create.success'))
      markSaved()
      router.push({ name: 'system.apiGateway.edit', params: { routeID: created.routeID } })
    }
  } catch (e) {
    $toast.toastErrorHandler(t(`notification.gateway.${isEdit.value ? 'update' : 'create'}.error`))(
      e,
    )
  } finally {
    saving.value = false
  }
}

async function handleDelete() {
  deleting.value = true
  try {
    await $SystemAPI.apigwRouteDelete({ routeID: route_.value.routeID })
    $toast.toastSuccess(t('notification.gateway.delete.success'))
    router.push({ name: 'system.apiGateway' })
  } catch (e) {
    $toast.toastErrorHandler(t('notification.gateway.delete.error'))(e)
  } finally {
    deleting.value = false
  }
}

async function handleRestore() {
  restoring.value = true
  try {
    await $SystemAPI.apigwRouteUndelete({ routeID: route_.value.routeID })
    await loadRoute()
    $toast.toastSuccess(t('notification.gateway.restore.success'))
  } catch (e) {
    console.error('Failed to restore route:', e)
    $toast.toastErrorHandler(t('notification.gateway.restore.error'))(e)
  } finally {
    restoring.value = false
  }
}

// --- Lifecycle ---

async function init() {
  await loadRoute()
  if (isEdit.value) {
    await fetchAvailableFilters()
    await fetchFilters()
  }
}

onMounted(() => init())
watch(
  () => vueRoute.params.routeID,
  () => init(),
)
</script>
