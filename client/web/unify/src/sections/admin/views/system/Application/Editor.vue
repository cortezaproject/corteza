<template>
  <Teleport to="#topbar-title" defer>
    <TopbarTile v-bind="topbarTile" />
    <span>{{ pageTitle }}</span>
  </Teleport>

  <CLoadingState v-if="loading" fill />

  <Form
    v-else-if="application"
    :resolver="resolver"
    :initialValues="initialValues"
    @submit="handleSubmit"
    class="flex flex-col h-full"
  >
    <CViewContainer class="flex-1 min-h-0" width="sections">
      <CEditorSections fill>
        <template #toolbar>
          <CEditorToolbar
            :title="isEdit ? application.name : pageTitle"
            :description="isEdit ? application.meta?.description : ''"
            resource="system:application"
            :icon="headerTile.icon"
            :hue="headerTile.hue"
            :back-to="{ name: 'system.applications' }"
            :saved-at="savedAt"
            :dirty="isDirty()"
            :exportable="isEdit && mayExport"
            :permissions="
              isEdit && application.canGrant
                ? {
                    resource: `corteza::system:application/${application.applicationID}`,
                    title: application.name || application.applicationID,
                    target: application.name || application.applicationID,
                  }
                : null
            "
            :remove="
              isEdit && application.canDeleteApplication && !application.deletedAt
                ? {
                    label: $t('system.applications.editor.info.delete'),
                    message: $t('general.confirm.delete'),
                    header: application.name,
                  }
                : null
            "
            @export="openExport('application', application, application.name)"
            @remove="handleDelete"
          >
            <template v-if="isEdit && tileMode === 'logo' && logoPreviewUrl" #tile>
              <img
                :src="logoPreviewUrl"
                alt=""
                class="w-10 h-10 rounded-lg object-contain shrink-0"
                data-page-part="icon"
              />
            </template>
            <template #save>
              <Button
                v-if="isEdit && application.canDeleteApplication && application.deletedAt"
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
                v-else-if="canEdit || canSaveSource"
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
          id="info"
          icon="pi pi-info-circle"
          :title="$t('system.applications.editor.info.title')"
          :description="$t('system.applications.editor.info.sectionDescription')"
        >
          <CFormSection :columns="2">
            <CFormGroup
              name="name"
              :label="$t('system.applications.editor.info.name')"
              required
              class="md:col-span-2"
            >
              <InputText id="name" name="name" v-model="application.name" :disabled="!canEdit" />
            </CFormGroup>

            <CFormGroup
              :label="$t('system.applications.editor.info.description')"
              input-id="description"
              class="md:col-span-2"
            >
              <MarkdownTextarea
                id="description"
                :html="false"
                v-model="application.meta.description"
                :rows="3"
                :disabled="!canEdit"
              />
            </CFormGroup>
            <TileInput
              :mode="tileMode"
              :icon="application.meta.icon"
              :color="application.meta.color"
              :logo-url="logoPreviewUrl"
              :logo-clearable="isCustomLogo"
              :logo-uploading="logoUploading"
              :logo-error="logoError"
              :disabled="!canEdit"
              test-id="application"
              class="md:col-span-2"
              @update:mode="setTileMode"
              @update:icon="application.meta.icon = $event || undefined"
              @update:color="application.meta.color = $event || undefined"
              @logo-select="onLogoSelect"
              @logo-clear="onLogoClear"
            />

            <CFormGroup
              :label="$t('general.resourceLabels.field.label')"
              :description="$t('general.resourceLabels.field.help')"
              class="md:col-span-2"
            >
              <CInputLabel v-model="application.labels" :disabled="!canEdit" />
            </CFormGroup>

            <CInputToggleCard
              v-model="application.enabled"
              :label="$t('system.applications.editor.info.enabled')"
              :description="$t('system.applications.editor.info.enabledDescription')"
              :disabled="!canEdit"
            />
          </CFormSection>
        </CEditorSection>

        <CEditorSection
          id="unify"
          icon="pi pi-th-large"
          :title="$t('system.applications.editor.unify.title')"
          :description="$t('system.applications.editor.unify.description')"
        >
          <CFormSection :columns="2">
            <CFormGroup
              :label="$t('system.applications.editor.unify.kind.label')"
              :description="$t('system.applications.editor.unify.kind.description')"
              input-id="unifyKind"
              class="md:col-span-2"
            >
              <CSegmented
                id="unifyKind"
                v-model="kindModel"
                :options="kindOptions"
                test-id="application-kind"
                :disabled="!canEdit"
              />
            </CFormGroup>

            <CFormGroup
              :label="$t('system.applications.editor.unify.name.label')"
              input-id="unifyName"
            >
              <InputText id="unifyName" v-model="application.unify.name" :disabled="!canEdit" />
            </CFormGroup>

            <CFormGroup
              :label="$t('system.applications.editor.unify.url.label')"
              :description="
                isCustom ? $t('system.applications.editor.unify.url.customDescription') : ''
              "
              input-id="unifyUrl"
            >
              <InputText
                v-if="isCustom"
                id="unifyUrl"
                :model-value="customUrl"
                :placeholder="$t('system.applications.editor.unify.url.customPlaceholder')"
                disabled
              />
              <InputText
                v-else
                id="unifyUrl"
                v-model="application.unify.url"
                :disabled="!canEdit"
              />
            </CFormGroup>

            <CFormGroup
              v-if="isCustom"
              :label="$t('system.applications.editor.unify.sourceMaxSize.label')"
              :description="$t('system.applications.editor.unify.sourceMaxSize.description')"
              input-id="unifySourceMaxSize"
            >
              <InputNumber
                v-model="application.unify.sourceMaxSize"
                input-id="unifySourceMaxSize"
                :min="1"
                :use-grouping="false"
                :placeholder="$t('system.applications.editor.unify.sourceMaxSize.placeholder')"
                :disabled="!canEdit"
                data-test-id="unify-source-max-size"
                class="w-full"
              />
            </CFormGroup>

            <CInputToggleCard
              v-model="application.unify.listed"
              :label="$t('system.applications.editor.unify.listed')"
              :description="$t('system.applications.editor.unify.listedDescription')"
              class="self-start"
              :disabled="!canEdit"
            />

            <CInputToggleCard
              v-model="application.unify.home"
              :label="$t('system.applications.editor.unify.home')"
              :description="$t('system.applications.editor.unify.homeDescription')"
              :hint="$t('system.applications.editor.unify.homeHint')"
              class="self-start"
              :disabled="!canEdit || !canSetHome"
            />
          </CFormSection>
        </CEditorSection>
        <CEditorSection
          v-if="isEdit && isCustom"
          id="custom"
          icon="pi pi-code"
          :title="$t('system.applications.editor.custom.title')"
          :description="$t('system.applications.editor.custom.description')"
        >
          <CustomAppBuilder
            v-model:draft="draftSource"
            v-model:declaration="declaration"
            :application="application"
            :source="source"
            :problem="sourceProblem"
            :editable="canEditSource"
          />
        </CEditorSection>

        <CNotice v-if="!canEdit" tone="attention">
          {{ $t('general.editor.readOnly') }}
        </CNotice>
      </CEditorSections>
    </CViewContainer>

    <CSaveConflictDialog
      :visible="conflict.open.value"
      :subject="$t('general.editor.conflict.subject.application')"
      :conflict="conflict.conflict.value"
      :busy="conflict.busy.value"
      @keep="conflict.keepEditing()"
      @overwrite="handleOverwrite"
      @reload="conflict.reload()"
    />
  </Form>

  <ExportDialog
    v-if="isEdit"
    v-model:visible="exportOpen"
    kind="application"
    :select="exportSelect"
    :name="exportName"
  />
</template>

<script setup>
import ExportDialog from '@/components/transfer/ExportDialog.vue'
import { mayExportApplication } from '@/components/transfer/transferKinds'
import { useTransfer } from '@/components/transfer/useTransfer'
import TileInput from '@/components/TileInput.vue'
import TopbarTile from '@/components/TopbarTile.vue'
import { editorTile, itemTopbarTile } from '@/utils/itemNav'
import MarkdownTextarea from '@/components/MarkdownTextarea.vue'
import { computed, inject, nextTick, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { system } from '@planetcrust/human-js'
import {
  components,
  hasOwnAppLogo,
  useFileUpload,
  resolveAppLogoUrl,
  useDraftGuard,
  useApplicationsStore,
  useRBACStore,
  useSaveConflict,
  usePresence,
} from '@planetcrust/human-vue'
import { appIconMap } from '@/utils/appIcons'
import CustomAppBuilder from '@/sections/app/components/CustomAppBuilder.vue'
import { useCustomAppSource } from '@/sections/app/customAppSource'

const {
  CEditorSection,
  CEditorSections,
  CEditorToolbar,
  CInputLabel,
  CInputToggleCard,
  CLoadingState,
  CNotice,
  CSaveConflictDialog,
  CViewContainer,
} = components

const route = useRoute()
const router = useRouter()
const { t } = useI18n()

const $toast = inject('$toast')
const $SystemAPI = inject('$SystemAPI')
const applicationsStore = useApplicationsStore()

const loading = ref(false)
const saving = ref(false)
const deleting = ref(false)
const restoring = ref(false)
const application = ref(null)

// What the app's tile shows: its own icon, or its logo when it has one of its
// own and picked no icon.
// Switching to the logo puts the icon aside, and switching back brings it back.
const tileMode = ref('logo')
const asideIcon = ref('')
watch(
  () => application.value?.applicationID,
  () => {
    const app = application.value
    tileMode.value = app?.meta?.icon || !hasOwnAppLogo(app) ? 'icon' : 'logo'
    asideIcon.value = ''
  },
)

function setTileMode(mode) {
  const meta = application.value.meta
  tileMode.value = mode
  if (mode === 'logo') {
    asideIcon.value = meta.icon || asideIcon.value
    meta.icon = undefined
  } else if (!meta.icon && asideIcon.value) {
    meta.icon = asideIcon.value
  }
}

// The application's tile in its header: its own icon and colour, else the kind's.
const headerTile = computed(() =>
  editorTile({
    icon: application.value?.meta?.icon,
    color: application.value?.meta?.color,
    kind: 'system:application',
  }),
)

// The application's own tile before its name in the topbar; none until it picks an icon.
const topbarTile = computed(() =>
  itemTopbarTile({
    icon: application.value?.meta?.icon,
    color: application.value?.meta?.color,
  }),
)
const { capture, markSaved, isDirty } = useDraftGuard({
  draft: application,
  busy: () => saving.value || deleting.value,
  extra: () => ({ source: draftSource.value, declaration: declaration.value }),
})
// When this screen last saved, for the header.
const savedAt = ref(null)

// Logo upload
const {
  uploading: logoUploading,
  uploadError: logoUploadError,
  uploadFiles: uploadLogoFiles,
  reset: resetLogoUpload,
} = useFileUpload()

const logoError = computed(() => logoUploadError.value)

const logoPreviewUrl = computed(() => {
  if (!application.value) return ''
  return resolveAppLogoUrl(application.value, $SystemAPI.baseURL, appIconMap)
})

const isCustomLogo = computed(() => {
  const logo = application.value?.unify?.logo || application.value?.unify?.icon || ''
  if (!logo) return false
  // Built-in default icons should not be clearable
  return !appIconMap[logo]
})

const isEdit = computed(() => !!route.params.applicationID)

// The export of the application as stored; one of a project travels only in its
// project package, which the stored projectID tells, as the model drops it
const ownerProject = ref('')
const { exportOpen, exportSelect, exportName, openExport } = useTransfer()
const mayExport = computed(
  () =>
    isEdit.value && mayExportApplication({ ...application.value, projectID: ownerProject.value }),
)

const kindOptions = computed(() => [
  { label: t('system.applications.editor.unify.kind.section'), value: 'section' },
  { label: t('system.applications.editor.unify.kind.custom'), value: 'custom' },
])

// The section kind is stored as ''. Inside a Form, PrimeVue reads an empty
// string as "no value" and shows no option selected, so the control speaks
// 'section' and the draft keeps ''.
const kindModel = computed({
  get: () => application.value?.unify?.kind || 'section',
  set: kind => {
    application.value.unify.kind = kind === 'section' ? '' : kind
  },
})

const isCustom = computed(() => application.value?.unify?.kind === 'custom')

// The server stores a custom application's url as its app-view route; before
// the application exists there is no ID to put in it.
const customUrl = computed(() =>
  application.value?.applicationID ? `app/${application.value.applicationID}` : '',
)

const {
  source,
  draft: draftSource,
  declaration,
  problem: sourceProblem,
  changed: sourceChanged,
  load: loadCustomSource,
  save: saveSource,
} = useCustomAppSource({ application, $SystemAPI, t })

const canEditSource = computed(() => !!application.value?.canManageSourceOnApplication)
// Save stores the page too, once the application is a custom app, and only
// when the page or what it declares changed.
const canSaveSource = computed(() => isEdit.value && isCustom.value && canEditSource.value)

async function loadSource() {
  if (!isEdit.value || !isCustom.value) {
    source.value = ''
    draftSource.value = ''
    sourceProblem.value = ''
    return
  }
  await loadCustomSource()
}

// Read-only is one condition, used by the fields, the banner and Save alike —
// a form the user cannot save must not invite them to fill it in.
const canEdit = computed(() => !isEdit.value || !!application.value?.canUpdateApplication)

// The instance-wide home application is the global application flag's to set.
const rbac = useRBACStore()
const canSetHome = computed(() => rbac.can('system/', 'application.flag.global'))

const pageTitle = computed(() =>
  isEdit.value
    ? t('system.applications.editor.title.edit')
    : t('system.applications.editor.title.create'),
)

const initialValues = computed(() => ({
  name: application.value?.name || '',
}))

const resolver = ref(({ values }) => {
  const errors = {}

  if (!values.name || values.name.trim().length === 0) {
    errors.name = [{ message: t('general.label.required') }]
  }

  return { errors }
})

async function loadApplication() {
  const applicationID = route.params.applicationID
  if (!applicationID) {
    application.value = new system.Application({
      enabled: true,
      meta: {},
    })
    tileMode.value = 'icon'
    capture()
    return
  }

  loading.value = true
  try {
    const raw = await applicationsStore.findByID(applicationID)
    application.value = new system.Application(raw)
    ownerProject.value = raw?.projectID || ''
    await loadSource()
    capture()
  } catch (e) {
    $toast.toastErrorHandler(t('notification.application.fetch.error'))(e)
    router.push({ name: 'system.applications' })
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
    const payload = {
      name: application.value.name,
      enabled: application.value.enabled,
      weight: application.value.weight,
      meta: application.value.meta,
      unify: application.value.unify,
      labels: application.value.labels,
    }

    if (isEdit.value) {
      payload.applicationID = application.value.applicationID
      // The application first: a page is refused until it is a custom app.
      if (canEdit.value) {
        pendingPayload = payload
        const updated = await conflict.run()
        if (!updated) return
        application.value = new system.Application(updated)
      }
      await afterApplicationSaved()
    } else {
      let created = await applicationsStore.create(payload)
      // Only an update can set a custom application's url: it needs the ID.
      if (created.unify?.kind === 'custom') {
        created = await applicationsStore.update({
          ...payload,
          applicationID: created.applicationID,
        })
      }
      $toast.toastSuccess(t('notification.application.create.success'))
      markSaved()
      router.push({
        name: 'system.applications.edit',
        params: { applicationID: created.applicationID },
      })
    }
  } catch (e) {
    $toast.toastErrorHandler(
      t(
        `notification.application.${isEdit.value ? 'update' : 'create'}.error`,
        'Failed to save application',
      ),
    )(e)
  } finally {
    saving.value = false
  }
}

// What follows a saved application: the custom source, the baseline, the toast.
async function afterApplicationSaved() {
  if (canSaveSource.value && sourceChanged.value) {
    try {
      await saveSource()
    } catch (e) {
      // What was typed stays in the editor to be fixed and saved again.
      $toast.toastErrorHandler(t('system.applications.editor.custom.saveError'))(e)
      return
    }
    application.value = new system.Application(
      await applicationsStore.findByID(application.value.applicationID),
    )
  }
  await loadSource()
  capture()
  $toast.toastSuccess(t('notification.application.update.success'))
  savedAt.value = new Date()
}

// Who else has this application open, for the topbar pill.
usePresence(
  () =>
    isEdit.value && application.value?.applicationID
      ? [`corteza::system:application/${application.value.applicationID}`]
      : [],
  { reload: loadApplication },
)

// The payload handleSubmit built, kept for the conflict's overwrite.
let pendingPayload = null

// A save carries the stamp the application was loaded with; another person's
// save in between opens the conflict dialog instead of failing.
const conflict = useSaveConflict({
  stamp: () => application.value?.updatedAt ?? application.value?.createdAt,
  save: updatedAt => applicationsStore.update({ ...pendingPayload, updatedAt }),
  reload: loadApplication,
  inspect: async () => {
    const a = await applicationsStore.findByID(application.value.applicationID)
    return { updatedAt: a?.updatedAt }
  },
})

async function handleOverwrite() {
  try {
    application.value = new system.Application(await conflict.overwrite())
    await afterApplicationSaved()
  } catch (e) {
    $toast.toastErrorHandler(
      t('notification.application.update.error', 'Failed to save application'),
    )(e)
  }
}

async function handleDelete() {
  deleting.value = true
  try {
    await applicationsStore.delete(application.value.applicationID)
    $toast.toastSuccess(t('notification.application.delete.success'))
    router.push({ name: 'system.applications' })
  } catch (e) {
    $toast.toastErrorHandler(t('notification.application.delete.error'))(e)
  } finally {
    deleting.value = false
  }
}

async function handleRestore() {
  restoring.value = true
  try {
    await applicationsStore.restore(application.value.applicationID)
    await loadApplication()
    $toast.toastSuccess(t('notification.application.restore.success'))
  } catch (e) {
    console.error('Failed to restore application:', e)
    $toast.toastErrorHandler(t('notification.application.restore.error'))(e)
  } finally {
    restoring.value = false
  }
}

async function onLogoSelect(files) {
  const file = files[0]
  if (!file) return

  try {
    const results = await uploadLogoFiles([file], {
      api: $SystemAPI,
      endpoint: $SystemAPI.applicationUploadEndpoint(),
    })

    const rsp = results[0]
    if (rsp) {
      application.value.unify.logo = $SystemAPI.baseURL + rsp.url
      application.value.unify.logoID = rsp.attachmentID
    }
  } catch {
    // error is set by composable
  }
}

function onLogoClear() {
  application.value.unify.logo = ''
  application.value.unify.logoID = '0'
  resetLogoUpload()
}

onMounted(() => loadApplication())
watch(
  () => route.params.applicationID,
  () => loadApplication(),
)
</script>
