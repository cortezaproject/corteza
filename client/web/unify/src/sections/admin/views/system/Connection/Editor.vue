<template>
  <Teleport to="#topbar-title" defer>
    <span>{{ pageTitle }}</span>
  </Teleport>

  <!-- Loading -->
  <CLoadingState v-if="loading" fill />

  <!-- Form -->
  <Form
    v-else-if="connection"
    :resolver="resolver"
    :initialValues="initialValues"
    @submit="handleSubmit"
    class="flex flex-col h-full"
  >
    <CViewContainer scroll>
      <CEditorToolbar
        :title="isEdit ? connection.meta?.short || connection.handle : pageTitle"
        :description="isEdit ? connection.meta?.description : ''"
        resource="system:connection"
        class="shrink-0"
        :back-to="{ name: 'system.connections' }"
        :saved-at="savedAt"
        :dirty="isDirty()"
        :permissions="
          isEdit && canGrant
            ? {
                resource: `corteza::system:connection/${connection.connectionID}`,
                title: connection.meta?.short || connection.handle || connection.connectionID,
                target: connection.meta?.short || connection.handle || connection.connectionID,
              }
            : null
        "
        :remove="
          isEdit && connection.canDeleteConnection && !connection.deletedAt
            ? {
                label: $t('system.connections.editor.delete'),
                message: $t('system.connections.editor.deleteConfirm'),
                header: connection.meta?.short || connection.handle,
              }
            : null
        "
        @remove="handleDelete"
      >
        <template v-if="isEdit" #status>
          <CPill :tone="connection.status === 'active' ? 'green' : 'neutral'">
            {{ $t(`system.connections.editor.statusValues.${connection.status || 'draft'}`) }}
          </CPill>
        </template>
        <template v-if="isEdit">
          <Button
            v-if="canEnable"
            :label="$t('system.connections.editor.enable')"
            icon="pi pi-check-circle"
            severity="success"
            size="small"
            outlined
            :loading="enabling"
            @click="handleEnableClick"
          />
        </template>
        <template #save>
          <Button
            v-if="isEdit && connection.canDeleteConnection && connection.deletedAt"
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
      <Card
        :pt="{
          body: { class: 'p-0 flex flex-col h-full min-h-0' },
          content: { class: 'p-0 flex flex-col h-full min-h-0' },
        }"
        class="overflow-hidden flex-1 min-h-0 flex flex-col"
      >
        <template #content>
          <Tabs v-model:value="activeTab" class="flex flex-col h-full min-h-0">
            <TabList class="rounded-t-lg shrink-0">
              <Tab value="general">{{ $t('system.connections.editor.general') }}</Tab>
              <Tab value="configuration">{{ $t('system.connections.editor.configuration') }}</Tab>
              <Tab v-if="showConfiguredTab" value="configured">
                {{ $t('system.connections.editor.configuredTab') }}
              </Tab>
            </TabList>

            <TabPanels class="flex-1 min-h-0 p-0">
              <TabPanel value="general" class="p-4 overflow-y-auto h-full">
                <div class="flex flex-col gap-6">
                  <CFormSection :columns="2">
                    <CFormGroup
                      name="name"
                      :label="$t('system.connections.editor.info.name')"
                      required
                    >
                      <InputText
                        id="name"
                        name="name"
                        v-model="connection.meta.short"
                        :disabled="!canEdit"
                      />
                    </CFormGroup>

                    <CFormGroup name="handle" :label="$t('system.connections.editor.info.handle')">
                      <InputText
                        id="handle"
                        name="handle"
                        v-model="connection.handle"
                        :disabled="!canEdit"
                      />
                    </CFormGroup>

                    <CFormGroup
                      :label="$t('system.connections.editor.info.description')"
                      input-id="description"
                      class="md:col-span-2"
                    >
                      <MarkdownTextarea
                        id="description"
                        :html="false"
                        v-model="connection.meta.description"
                        :rows="3"
                        :disabled="!canEdit"
                      />
                    </CFormGroup>

                    <CFormGroup
                      :label="$t('general.resourceLabels.field.label')"
                      :description="$t('general.resourceLabels.field.help')"
                      class="md:col-span-2"
                    >
                      <CInputLabel v-model="connection.labels" :disabled="!canEdit" />
                    </CFormGroup>
                  </CFormSection>

                  <CFormGroup name="service" :label="$t('system.connections.editor.service.title')">
                    <Textarea
                      id="service"
                      name="service"
                      v-model="rawJSON.service"
                      rows="10"
                      autoResize
                      class="font-mono text-sm"
                      @change="() => parseJSONField('service')"
                      :disabled="!canEdit"
                    />
                  </CFormGroup>
                </div>
              </TabPanel>

              <TabPanel value="configuration" class="p-4">
                <div class="flex flex-col gap-4">
                  <Panel
                    :header="$t('system.connections.editor.configurations.resources')"
                    toggleable
                    :collapsed="false"
                  >
                    <CFormGroup name="resources">
                      <Textarea
                        id="resources"
                        name="resources"
                        v-model="rawJSON.resources"
                        rows="10"
                        class="font-mono text-sm max-h-[50vh] overflow-y-auto"
                        @change="() => parseJSONField('resources')"
                        :disabled="!canEdit"
                      />
                    </CFormGroup>
                  </Panel>

                  <Panel
                    :header="$t('system.connections.editor.configurations.operations')"
                    toggleable
                    :collapsed="false"
                  >
                    <CFormGroup name="operations">
                      <Textarea
                        id="operations"
                        name="operations"
                        v-model="rawJSON.operations"
                        rows="10"
                        class="font-mono text-sm max-h-[50vh] overflow-y-auto"
                        @change="() => parseJSONField('operations')"
                        :disabled="!canEdit"
                      />
                    </CFormGroup>
                  </Panel>
                </div>
              </TabPanel>

              <TabPanel
                v-if="showConfiguredTab"
                value="configured"
                class="h-full overflow-hidden p-4"
              >
                <ConfiguredConnectionsPanel :connection="connection" />
              </TabPanel>
            </TabPanels>
          </Tabs>
        </template>
      </Card>

      <CNotice v-if="!canEdit" tone="attention">
        {{ $t('general.editor.readOnly') }}
      </CNotice>
    </CViewContainer>
  </Form>
</template>

<script setup>
import MarkdownTextarea from '@/components/MarkdownTextarea.vue'
import { computed, inject, nextTick, onMounted, ref, watch, reactive } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { system } from '@planetcrust/human-js'
import { components, useConfirmDelete, useDraftGuard, useRBACStore } from '@planetcrust/human-vue'
import ConfiguredConnectionsPanel from './ConfiguredConnectionsPanel.vue'

const { CEditorToolbar, CInputLabel, CLoadingState, CNotice, CPill, CViewContainer } = components

const route = useRoute()
const rbac = useRBACStore()
const canGrant = computed(() => rbac.can('system/', 'grant'))
const router = useRouter()
const { t } = useI18n()

const $toast = inject('$toast')
const $SystemAPI = inject('$SystemAPI')

const { confirmDelete: confirmAction } = useConfirmDelete()

// State
const loading = ref(false)
const saving = ref(false)
const deleting = ref(false)
const restoring = ref(false)
const enabling = ref(false)
const connection = ref(null)
const { capture, markSaved, isDirty } = useDraftGuard({
  draft: connection,
  busy: () => saving.value || deleting.value,
  extra: () => ({ ...rawJSON }),
})
// When this screen last saved, for the header.
const savedAt = ref(null)
const activeTab = ref('general')

const rawJSON = reactive({
  service: '{}',
  resources: '[]',
  standardOperations: '{}',
  operations: '[]',
})

// Computed
const isEdit = computed(() => !!route.params.connectionID)

// Read-only is one condition, used by the fields, the banner and Save alike —
// a form the user cannot save must not invite them to fill it in.
const canEdit = computed(() => !isEdit.value || !!connection.value?.canUpdateConnection)

const canEnable = computed(
  () =>
    isEdit.value &&
    connection.value?.source === 'local' &&
    connection.value?.status === 'draft' &&
    connection.value?.canUpdateConnection,
)

const showConfiguredTab = computed(() => isEdit.value && connection.value?.status === 'active')

const pageTitle = computed(() => {
  return isEdit.value
    ? t('system.connections.editor.title.edit')
    : t('system.connections.editor.title.create')
})

const initialValues = computed(() => {
  return {
    name: connection.value?.meta?.short || '',
    handle: connection.value?.handle || '',
    service: rawJSON.service,
    resources: rawJSON.resources,
    standardOperations: rawJSON.standardOperations,
    operations: rawJSON.operations,
  }
})

const resolver = ref(({ values }) => {
  const errors = {}

  if (!values.name || values.name.trim().length === 0) {
    errors.name = [{ message: t('general.label.required') }]
  }

  if (values.handle && !/^[A-Za-z][0-9A-Za-z_\-.]*[A-Za-z0-9]$|^[A-Za-z]$/.test(values.handle)) {
    errors.handle = [{ message: t('system.connections.editor.info.invalid-characters') }]
  }

  const jsonFields = ['service', 'resources', 'standardOperations', 'operations']
  jsonFields.forEach(field => {
    try {
      if (values[field]) {
        JSON.parse(values[field])
      }
    } catch {
      errors[field] = [{ message: t('system.connections.editor.configurations.invalidJSON') }]
    }
  })

  return { errors }
})

// Methods
function parseJSONField(field) {
  try {
    const parsed = JSON.parse(rawJSON[field] || 'null')

    if (parsed) {
      if (field === 'service') connection.value.service = parsed
      if (field === 'resources') connection.value.resources = parsed
      if (field === 'standardOperations') connection.value.standardOperations = parsed
      if (field === 'operations') connection.value.operations = parsed
    }
  } catch {
    // Leave alone, parser failure will be caught by resolver
  }
}

function initJSONFields() {
  if (!connection.value) return

  rawJSON.service = JSON.stringify(connection.value.service || {}, null, 2)
  rawJSON.resources = JSON.stringify(connection.value.resources || [], null, 2)
  rawJSON.standardOperations = JSON.stringify(connection.value.standardOperations || {}, null, 2)
  rawJSON.operations = JSON.stringify(connection.value.operations || [], null, 2)
}

async function loadConnection() {
  const connectionID = route.params.connectionID
  if (!connectionID) {
    // Create new
    connection.value = new system.Connection({
      service: {
        baseURL: { value: '' },
        auth: { method: 'none' },
      },
    })
    initJSONFields()
    capture()
    return
  }

  loading.value = true
  try {
    const raw = await $SystemAPI.connectionRead({ connectionID })
    if (raw?.source === 'catalog') {
      router.replace({
        name: 'system.connections.configure',
        params: { connectionID },
      })
      return
    }
    connection.value = new system.Connection(raw)
    initJSONFields()
    capture()
  } catch (e) {
    console.error('Failed to load connection:', e)
    $toast.toastErrorHandler(t('notification.connection.fetch.error'))(e)
    router.push({ name: 'system.connections' })
  } finally {
    loading.value = false
  }
}

async function handleSubmit({ valid }) {
  if (!valid) {
    activeTab.value = 'general'
    $toast.toastWarning(t('general.notification.formErrors'))
    nextTick(() => {
      document
        .querySelector('.p-message-error')
        ?.scrollIntoView({ behavior: 'smooth', block: 'center' })
    })
    return
  }

  if (isEdit.value && !connection.value?.canUpdateConnection) return

  saving.value = true
  try {
    // Attempt parse one last time to ensure connection has latest data
    parseJSONField('service')
    parseJSONField('resources')
    parseJSONField('standardOperations')
    parseJSONField('operations')

    const payload = {
      handle: connection.value.handle,
      status: connection.value.status,
      meta: connection.value.meta,
      service: connection.value.service,
      resources: connection.value.resources,
      standardOperations: connection.value.standardOperations,
      operations: connection.value.operations,
      labels: connection.value.labels,
    }

    if (isEdit.value) {
      payload.connectionID = connection.value.connectionID
      const raw = await $SystemAPI.connectionUpdate(payload)
      connection.value = new system.Connection(raw)
      initJSONFields()
      capture()
      $toast.toastSuccess(t('notification.connection.update.success'))
      savedAt.value = new Date()
    } else {
      const created = await $SystemAPI.connectionCreate(payload)
      $toast.toastSuccess(t('notification.connection.create.success'))
      markSaved()
      router.push({
        name: 'system.connections.edit',
        params: { connectionID: created.connectionID },
      })
    }
  } catch (e) {
    console.error('Failed to save connection:', e)
    $toast.toastErrorHandler(
      t(`notification.connection.${isEdit.value ? 'update' : 'create'}.error`),
    )(e)
  } finally {
    saving.value = false
  }
}

async function handleDelete() {
  deleting.value = true
  try {
    await $SystemAPI.connectionDelete({ connectionID: connection.value.connectionID })
    $toast.toastSuccess(t('notification.connection.delete.success'))
    router.push({ name: 'system.connections' })
  } catch (e) {
    console.error('Failed to delete connection:', e)
    $toast.toastErrorHandler(t('notification.connection.delete.error'))(e)
  } finally {
    deleting.value = false
  }
}

async function handleRestore() {
  restoring.value = true
  try {
    await $SystemAPI.connectionUndelete({ connectionID: connection.value.connectionID })
    await loadConnection()
    $toast.toastSuccess(t('notification.connection.restore.success'))
  } catch (e) {
    console.error('Failed to restore connection:', e)
    $toast.toastErrorHandler(t('notification.connection.restore.error'))(e)
  } finally {
    restoring.value = false
  }
}

function handleEnableClick() {
  confirmAction({
    header: t('system.connections.editor.enableConfirm.header'),
    message: t('system.connections.editor.enableConfirm.message'),
    icon: 'pi pi-check-circle',
    acceptProps: {
      label: t('system.connections.editor.enableConfirm.accept'),
      severity: 'success',
    },
    onConfirm: handleEnable,
  })
}

async function handleEnable() {
  enabling.value = true
  try {
    const raw = await $SystemAPI.connectionEnable({
      connectionID: connection.value.connectionID,
    })
    connection.value = new system.Connection(raw)
    initJSONFields()
    capture()
    $toast.toastSuccess(t('notification.connection.enable.success'))
  } catch (e) {
    console.error('Failed to enable connection:', e)
    $toast.toastErrorHandler(t('notification.connection.enable.error'))(e)
  } finally {
    enabling.value = false
  }
}

// Lifecycle
onMounted(() => {
  loadConnection()
})

watch(
  () => route.params.connectionID,
  () => {
    loadConnection()
  },
)
</script>
