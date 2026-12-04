<template>
  <Teleport to="#topbar-title" defer>
    <span>{{ pageTitle }}</span>
  </Teleport>

  <CLoadingState v-if="loading" fill />

  <Form
    v-else-if="dataSource"
    :resolver="resolver"
    :initialValues="initialValues"
    @submit="handleSubmit"
    class="flex flex-col h-full"
  >
    <CViewContainer class="flex-1 min-h-0" width="sections">
      <CEditorSections fill>
        <template #toolbar>
          <CEditorToolbar
            :title="isEdit ? dataSource.meta?.name || dataSource.handle : pageTitle"
            resource="system:dal-connection"
            :back-to="{ name: 'system.dataSources' }"
            :saved-at="savedAt"
            :dirty="isDirty()"
            :permissions="
              isEdit && canGrant
                ? {
                    resource: `corteza::system:dal-connection/${dataSource.connectionID}`,
                    title: dataSource.meta?.name || dataSource.handle,
                    target: dataSource.meta?.name || dataSource.handle,
                  }
                : null
            "
            :remove="
              isEdit && dataSource.canDeleteConnection && !dataSource.deletedAt
                ? {
                    label: $t('system.data-sources.editor.delete'),
                    message: $t('general.confirm.delete'),
                    header: dataSource.meta?.name || dataSource.handle,
                  }
                : null
            "
            @remove="handleDelete"
          >
            <template #save>
              <Button
                v-if="isEdit && dataSource.canDeleteConnection && dataSource.deletedAt"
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

        <CEditorSection
          id="basic"
          resource="system:dal-connection"
          :title="$t('system.data-sources.editor.basic.title')"
          :description="$t('system.data-sources.editor.basic.description')"
        >
          <CFormSection :columns="2">
            <CFormGroup
              name="name"
              :label="$t('system.data-sources.editor.basic.form.name.label')"
              required
            >
              <InputText
                id="name"
                name="name"
                v-model="dataSource.meta.name"
                :placeholder="$t('system.data-sources.editor.basic.form.name.placeholder')"
                :disabled="!canEdit"
              />
            </CFormGroup>

            <CFormGroup
              name="handle"
              :label="$t('system.data-sources.editor.basic.form.handle.label')"
            >
              <InputText
                id="handle"
                name="handle"
                v-model="dataSource.handle"
                :placeholder="$t('system.data-sources.editor.basic.form.handle.placeholder')"
                :disabled="!canEdit"
              />
            </CFormGroup>

            <CFormGroup
              :label="$t('system.data-sources.editor.basic.form.location-name.label')"
              :description="$t('system.data-sources.editor.basic.form.location-name.description')"
              input-id="locationName"
            >
              <InputText
                id="locationName"
                v-model="dataSource.meta.location.properties.name"
                :placeholder="$t('system.data-sources.editor.basic.form.location-name.placeholder')"
                :disabled="!canEdit"
              />
            </CFormGroup>

            <CFormGroup
              :label="$t('system.data-sources.editor.basic.form.location-geometry.label')"
              :description="
                $t('system.data-sources.editor.basic.form.location-geometry.description')
              "
              input-id="locationCoords"
            >
              <CInputLocation
                :model-value="locationPoint"
                :dialog-header="
                  dataSource.meta?.name ||
                  $t('system.data-sources.editor.basic.form.location-geometry.label')
                "
                @update:model-value="onLocationUpdate"
                :disabled="!canEdit"
              />
            </CFormGroup>

            <CFormGroup
              :label="$t('system.data-sources.editor.basic.form.ownership.label')"
              :description="$t('system.data-sources.editor.basic.form.ownership.description')"
              input-id="ownership"
            >
              <InputText
                id="ownership"
                v-model="dataSource.meta.ownership"
                :placeholder="$t('system.data-sources.editor.basic.form.ownership.placeholder')"
                :disabled="!canEdit"
              />
            </CFormGroup>
          </CFormSection>
        </CEditorSection>

        <CEditorSection
          v-if="isEdit && dataSource.meta.properties"
          id="properties"
          icon="pi pi-verified"
          :title="$t('system.data-sources.editor.properties.title')"
          :description="$t('system.data-sources.editor.properties.description')"
        >
          <small class="block text-muted-color mb-4">
            {{ $t('system.data-sources.editor.properties.intro') }}
          </small>
          <div class="flex flex-col">
            <template v-for="(prop, index) in propertyKeys" :key="prop">
              <Divider v-if="index > 0" class="my-4" />
              <div class="flex flex-col gap-3">
                <CInputToggleCard
                  v-model="dataSource.meta.properties[prop].enabled"
                  :label="
                    $t(
                      `system.data-sources.editor.properties.form.${kebabCase(prop)}.checkbox.label`,
                    )
                  "
                  :description="
                    $t(
                      `system.data-sources.editor.properties.form.${kebabCase(prop)}.checkbox.description`,
                    )
                  "
                  :disabled="!canEdit"
                />
                <CFormGroup
                  :label="
                    $t(`system.data-sources.editor.properties.form.${kebabCase(prop)}.notes.label`)
                  "
                  :description="
                    $t(
                      `system.data-sources.editor.properties.form.${kebabCase(prop)}.notes.description`,
                    )
                  "
                  :input-id="`${prop}Notes`"
                  class="ms-2"
                >
                  <Textarea
                    :id="`${prop}Notes`"
                    v-model="dataSource.meta.properties[prop].notes"
                    rows="3"
                    autoResize
                    :disabled="!canEdit"
                  />
                </CFormGroup>
              </div>
            </template>
          </div>
        </CEditorSection>

        <CEditorSection
          v-if="isEdit && canManageDal"
          id="dal"
          icon="pi pi-cog"
          :title="$t('system.data-sources.editor.dal.title')"
          :description="$t('system.data-sources.editor.dal.description')"
        >
          <div class="flex flex-col">
            <template v-if="dataSource.issues?.length">
              <CNotice
                v-for="issue in dataSource.issues"
                :key="issue.issue"
                tone="negative"
                class="mb-3"
              >
                {{ issue.issue }}
              </CNotice>
            </template>

            <CFormGroup
              :label="$t('system.data-sources.editor.dal.form.model-ident.label')"
              :description="
                $t('system.data-sources.editor.dal.form.model-ident.description', {
                  interpolation: { prefix: '{{{', suffix: '}}}' },
                })
              "
              input-id="modelIdent"
            >
              <InputText
                id="modelIdent"
                v-model="dataSource.config.dal.modelIdent"
                :placeholder="$t('system.data-sources.editor.dal.form.model-ident.placeholder')"
                :disabled="!canEdit"
              />
            </CFormGroup>

            <Divider class="my-4" />

            <CFormGroup
              :label="$t('system.data-sources.editor.dal.form.type.label')"
              :description="$t('system.data-sources.editor.dal.form.type.description')"
              input-id="dalType"
            >
              <InputText
                id="dalType"
                v-model="dalType"
                :placeholder="$t('system.data-sources.editor.dal.form.type.placeholder')"
                :disabled="!canEdit"
              />
            </CFormGroup>

            <Divider class="my-4" />

            <CFormGroup
              name="dalParams"
              :label="$t('system.data-sources.editor.dal.form.params.label')"
              :description="$t('system.data-sources.editor.dal.form.params.description')"
            >
              <Textarea
                id="dalParams"
                name="dalParams"
                v-model="rawDalParams"
                rows="5"
                autoResize
                class="font-mono text-sm"
                :placeholder="$t('system.data-sources.editor.dal.form.params.placeholder')"
                @blur="parseDalParams"
                :disabled="!canEdit"
              />
            </CFormGroup>
          </div>
        </CEditorSection>

        <CNotice v-if="!canEdit" tone="attention">
          {{ $t('system.data-sources.editor.dal.no-access-warning') }}
        </CNotice>
      </CEditorSections>
    </CViewContainer>
  </Form>
</template>

<script setup>
import { useHandleFromName } from '@/utils/useHandleFromName'
import { computed, inject, nextTick, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { system } from '@planetcrust/human-js'
import { components, plainKeys, useDraftGuard, useRBACStore } from '@planetcrust/human-vue'
import { kebabCase } from 'lodash-es'

const {
  CEditorSection,
  CEditorSections,
  CEditorToolbar,
  CInputLocation,
  CInputToggleCard,
  CLoadingState,
  CNotice,
  CViewContainer,
} = components

const route = useRoute()
const rbac = useRBACStore()
const canGrant = computed(() => rbac.can('system/', 'grant'))
const router = useRouter()
const { t } = useI18n()

const $toast = inject('$toast')
const $SystemAPI = inject('$SystemAPI')

const loading = ref(false)
const saving = ref(false)
const deleting = ref(false)
const restoring = ref(false)
const dataSource = ref(null)
const { capture, markSaved, isDirty } = useDraftGuard({
  draft: dataSource,
  busy: () => saving.value || deleting.value,
  extra: () => rawDalParams.value,
})
// When this screen last saved, for the header.
const savedAt = ref(null)
const rawDalParams = ref('{}')

// The connection type as typed and shown, without the prefix its stored key
// carries.
const dalType = computed({
  get: () => plainKeys(dataSource.value?.config?.dal?.type),
  set: v => {
    const type = plainKeys(v).trim()
    dataSource.value.config.dal.type = type ? `corteza::${type}` : ''
  },
})

const propertyKeys = [
  'dataAtRestEncryption',
  'dataAtRestProtection',
  'dataAtTransitEncryption',
  'dataRestoration',
]

const isEdit = computed(() => !!route.params.connectionID)

// Read-only is one condition, used by the fields, the banner and Save alike —
// a form the user cannot save must not invite them to fill it in.
const canEdit = computed(() => !isEdit.value || canManageDal.value)

const canManageDal = computed(() => !!dataSource.value?.canManageDalConfig)

const pageTitle = computed(() =>
  isEdit.value
    ? t('system.data-sources.editor.title.edit')
    : t('system.data-sources.editor.title.create'),
)

const locationPoint = computed(() => {
  const coords = dataSource.value?.meta?.location?.geometry?.coordinates
  if (!Array.isArray(coords) || coords.length !== 2) return null
  const [lng, lat] = coords
  if (typeof lng !== 'number' || typeof lat !== 'number') return null
  return { type: 'Point', coordinates: [lng, lat] }
})

function onLocationUpdate(point) {
  if (!dataSource.value) return
  ensureLocationShape()
  if (!point?.coordinates) {
    dataSource.value.meta.location.geometry.coordinates = []
    return
  }
  dataSource.value.meta.location.geometry.coordinates = [...point.coordinates]
}

function ensureLocationShape() {
  const meta = dataSource.value.meta
  if (!meta.location || typeof meta.location !== 'object') {
    meta.location = {
      type: 'Feature',
      geometry: { type: 'Point', coordinates: [] },
      properties: { name: '' },
    }
    return
  }
  if (!meta.location.type) meta.location.type = 'Feature'
  if (!meta.location.geometry || typeof meta.location.geometry !== 'object') {
    meta.location.geometry = { type: 'Point', coordinates: [] }
  } else if (!meta.location.geometry.type) {
    meta.location.geometry.type = 'Point'
  }
  if (!meta.location.properties || typeof meta.location.properties !== 'object') {
    meta.location.properties = { name: '' }
  }
}

const initialValues = computed(() => ({
  name: dataSource.value?.meta?.name || '',
  handle: dataSource.value?.handle || '',
  dalParams: rawDalParams.value,
}))

const resolver = ref(({ values }) => {
  const errors = {}

  if (!values.name || values.name.trim().length === 0) {
    errors.name = [{ message: t('general.label.required') }]
  }

  if (values.handle && !/^[A-Za-z][0-9A-Za-z_\-.]*[A-Za-z0-9]$|^[A-Za-z]$/.test(values.handle)) {
    errors.handle = [
      { message: t('system.data-sources.editor.basic.form.handle.invalid-characters') },
    ]
  }

  if (values.dalParams) {
    try {
      const parsed = JSON.parse(values.dalParams)
      if (typeof parsed !== 'object' || parsed === null || Array.isArray(parsed)) {
        errors.dalParams = [
          { message: t('system.data-sources.editor.dal.form.params.description') },
        ]
      }
    } catch {
      errors.dalParams = [{ message: t('system.data-sources.editor.dal.form.params.description') }]
    }
  }

  return { errors }
})

function parseDalParams() {
  try {
    const parsed = JSON.parse(rawDalParams.value || '{}')
    if (parsed && typeof parsed === 'object' && !Array.isArray(parsed) && dataSource.value) {
      if (!dataSource.value.config.dal) dataSource.value.config.dal = {}
      dataSource.value.config.dal.params = parsed
    }
  } catch {
    // resolver will surface the error
  }
}

function initRawFields() {
  if (!dataSource.value) return
  rawDalParams.value = JSON.stringify(dataSource.value.config?.dal?.params || { dsn: '' }, null, 2)
  ensureLocationShape()
}

async function loadDataSource() {
  const connectionID = route.params.connectionID
  if (!connectionID) {
    dataSource.value = new system.DalConnection({})
    initRawFields()
    capture()
    return
  }

  loading.value = true
  try {
    const raw = await $SystemAPI.dalConnectionRead({ connectionID })
    dataSource.value = new system.DalConnection(raw)
    initRawFields()
    capture()
  } catch (e) {
    $toast.toastErrorHandler(t('notification.data-source.fetch.error'))(e)
    router.push({ name: 'system.dataSources' })
  } finally {
    loading.value = false
  }
}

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
    parseDalParams()

    // DAL wiring is set on the saved connection, never on create
    const { dal: _dal, ...configWithoutDal } = dataSource.value.config
    const payload = {
      handle: dataSource.value.handle,
      type: dataSource.value.type,
      meta: dataSource.value.meta,
      config: isEdit.value ? dataSource.value.config : configWithoutDal,
    }

    if (isEdit.value) {
      payload.connectionID = dataSource.value.connectionID
      const raw = await $SystemAPI.dalConnectionUpdate(payload)
      dataSource.value = new system.DalConnection(raw)
      initRawFields()
      capture()
      $toast.toastSuccess(t('notification.data-source.update.success'))
      savedAt.value = new Date()
    } else {
      const created = await $SystemAPI.dalConnectionCreate(payload)
      $toast.toastSuccess(t('notification.data-source.create.success'))
      markSaved()
      router.push({
        name: 'system.dataSources.edit',
        params: { connectionID: created.connectionID },
      })
    }
  } catch (e) {
    $toast.toastErrorHandler(
      t(
        `notification.data-source.${isEdit.value ? 'update' : 'create'}.error`,
        'Failed to save data source',
      ),
    )(e)
  } finally {
    saving.value = false
  }
}

async function handleDelete() {
  deleting.value = true
  try {
    await $SystemAPI.dalConnectionDelete({ connectionID: dataSource.value.connectionID })
    $toast.toastSuccess(t('notification.data-source.delete.success'))
    router.push({ name: 'system.dataSources' })
  } catch (e) {
    $toast.toastErrorHandler(t('notification.data-source.delete.error'))(e)
  } finally {
    deleting.value = false
  }
}

async function handleRestore() {
  restoring.value = true
  try {
    await $SystemAPI.dalConnectionUndelete({ connectionID: dataSource.value.connectionID })
    await loadDataSource()
    $toast.toastSuccess(t('notification.data-source.restore.success'))
  } catch (e) {
    console.error('Failed to restore data source:', e)
    $toast.toastErrorHandler(t('notification.data-source.restore.error'))(e)
  } finally {
    restoring.value = false
  }
}

onMounted(() => loadDataSource())

watch(
  () => route.params.connectionID,
  () => loadDataSource(),
)

// A new one's handle follows its name until the handle is typed by hand.
useHandleFromName(() => dataSource.value, { name: 'meta.name', creating: () => !isEdit.value })
</script>
